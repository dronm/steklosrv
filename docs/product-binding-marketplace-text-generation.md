# Product binding and marketplace text generation

## Purpose

This process starts when an operator distributes products from the Vehicle Group Glasses editor. It creates auditable product-to-vehicle applicability, expands that applicability to analogue vehicle groups, creates offers only for active groups, and generates marketplace drafts from immutable template revisions.

The primary binding logic is in `internal/services/vehicleGroupGlass.go`, in `VehicleGroupGlassService.Distribute` and `createAnalogueVehicleGroupBindings`.

Marketplace generation is split between:

- `internal/services/productOffer.go` — offer synchronization and the generate/drafts API;
- `internal/services/productOfferGeneration.go` — loads product and vehicle data, selects a template revision, renders, and stores drafts;
- `internal/cardgen/render.go` — template execution, conditions, block order, and selection groups;
- `internal/cardgen/renderers.go` — the dynamic Russian text rules;
- `migrations/000142_texts_workbook_rules.up.sql` — the base, technical, and catalogue rule configuration;
- `migrations/000143_texts_workbook_applicability_options.up.sql` — the detailed applicability and options rules from the updated `Тексты` sheet.

## End-to-end flow

```mermaid
flowchart TD
    A["Distribute selected products"] --> B["Normalize group / variant / body scope"]
    B --> C["Create source distribution snapshot and bindings"]
    C --> D["Traverse variant-twin graph"]
    D --> E["Create analogue group snapshots and bindings"]
    E --> F{"Vehicle group active?"}
    F -- No --> G["Keep binding; do not create offer"]
    F -- Yes --> H["Upsert product offer"]
    H --> I["Load immutable template revision"]
    I --> J["Render marketplace text"]
    J --> K["Store revision-pinned draft"]
```

All source and analogue writes, offer synchronization, and automatic draft generation run in the same database transaction. A rendering or persistence error rolls back the distribution instead of leaving partially bound products.

## 1. Normalize the selected scope

`VehicleGroupGlassService.Distribute` validates that every selected product is active, has a compatible four-character Eurocode prefix, is not already bound to the edited group, and has all required feature parameters.

The UI selection becomes a canonical snapshot:

| Input | Persisted variant scope | Persisted body scope |
|---|---|---|
| Whole group | Every current variant | Every current body |
| Variant | Selected variant | Every body of that variant |
| Individual bodies | Variant only when all its bodies are selected | Selected bodies |

The immutable request snapshot is stored in:

- `vehicle_group_product_distributions`;
- `vehicle_group_product_distribution_variants`;
- `vehicle_group_product_distribution_bodies`.

The current effective applicability used by the application is stored separately in:

- `product_vehicle_groups`;
- `product_vehicle_group_variants`;
- `product_vehicle_group_bodies`.

Keeping the request snapshot and current applicability separate allows later analogue propagation to extend an existing binding without changing the historical distribution that originally created it.

## 2. Expand to analogue groups

`createAnalogueVehicleGroupBindings` uses a recursive CTE over `vehicle_group_variant_twins`. The relation is treated as undirected and transitive. If A is a twin of B and B is a twin of C, a selection containing A reaches B and C.

The traversal seeds are:

- explicitly or canonically selected variants; and
- the owning variants of individually selected bodies.

Every reached active target variant in another vehicle group produces a group-local analogue distribution. A separate distribution is necessary because database constraints intentionally reject a variant or body belonging to a different group than its distribution.

`vehicle_group_product_distributions.source_distribution_id` links each analogue snapshot back to the operator's source distribution.

There is no cross-group body identity map. Therefore an analogue target variant receives all of its own active bodies. Source body IDs are never copied into another group.

If the product already has a binding in an analogue group, the process does not create a duplicate. It extends the existing effective variant/body scope with `ON CONFLICT DO NOTHING` semantics.

## 3. Active and inactive vehicle groups

A product binding is created for every reached analogue group, even when that vehicle group is inactive. A product offer is created only when the group is active.

This distinction is intentional:

- inactive group: applicability exists, but no marketplace offer exists;
- activation through `VehicleGroupService.Update`: the existing bindings are synchronized and offers/drafts are created;
- deactivation: offers for that group are removed while the bindings remain available for a future activation.

This implements the `texts.xlsx` example in which an active Toyota group receives an offer immediately and an inactive Daihatsu analogue waits until activation.

## 4. Seller article and base offer

`syncProductOffersForBindingIDs` creates one `product_offers` row per `product_vehicle_groups` row.

The seller article is deterministic:

```text
<vehicle_groups.article_num>-<products.article_num>
```

The unique constraints on the binding and seller article make synchronization idempotent. The base offer title/description remain marketplace-independent fallback fields. Marketplace-specific generated content is stored in drafts instead of overwriting the base offer.

Photos remain offer-specific and are attached later through `product_offers.media_set_id`, matching the workbook's instruction that each own article receives its own photographs. All positions generated from one source product retain the same `product_id` through their bindings; that product identity is the shared pricing-group key and prevents vehicle-specific offers from acquiring independent price ownership. Offer rows therefore do not duplicate price fields.

## 5. Immutable template revisions

The editable configuration remains in:

- `card_templates`;
- `card_blocks`;
- `card_template_blocks`;
- `card_block_lines`.

The existing configuration triggers increment `card_templates.revision` when the template, a mapped block, a mapping, or a line changes. Migration `000141_product_offer_generation.up.sql` adds `card_template_revisions` and captures the complete layout as JSON after every revision change.

The snapshot contains the template metadata, ordered blocks, ordered lines, conditions, parameters, renderer codes, active flags, and separators. Rows in `card_template_revisions` are never updated.

## 6. Generate marketplace drafts

`productOfferGeneration.go` builds `cardgen.Input` from the effective database state:

- product kind, Eurocode, article, dimensions, weight, construction, mount, and steering position;
- product brand, country, manufacturer, and brand group;
- selected product classes, features, and glass properties;
- feature parameter values;
- glass color, sun-strip text, and glass change;
- vehicle applicability reached through the same twin graph, both as compact model/year entries and as individual body-level descriptions; inactive analogue groups remain in the description even though offer synchronization still excludes them;
- per-subgroup applicability annotations containing condition, difference, and feature/equipment text;
- original OEM numbers and other glass-manufacturer articles.

For each active template matching the product kind, the generator loads the snapshot whose revision equals the template's current revision and renders it through `internal/cardgen`.

The resulting row in `product_offer_marketplace_drafts` stores both `card_template_id` and `card_template_revision`. Regeneration after a template edit:

1. retains the old draft and its text;
2. inserts or updates a draft for the new revision;
3. marks only the new revision as `is_current = true`.

`product_offer_marketplace_cards` is reserved as the publication target. It can copy a selected draft and pin the same template revision; no marketplace publishing endpoint is introduced by this change.

## 7. Rules imported from the `Тексты` sheet

Migration `000142_texts_workbook_rules.up.sql` provides the base description, technical characteristics, catalogue numbers, and the original applicability heading. Migration `000143_texts_workbook_applicability_options.up.sql` applies the newly supplied black-text rules without modifying the earlier migration.

The active generated description now contains:

- base description, including acoustic and thermal conditional marketing text;
- populated technical-characteristic lines, including fittings, sensors, cameras, heating, antennas, VIN, encapsulation, and certification;
- catalogue numbers: primary OEM, cross-numbers, written variants, Eurocode, and manufacturer articles;
- detailed applicability: an introduction, one expanded line per applicable body, the note heading, steering restriction, subgroup condition/difference/feature annotations, and the camera-calibration warning;
- detailed factory-option explanations selected from product features, glass properties, sun-strip catalogue data, and steering position.

The compact base-description applicability and the final detailed applicability serve different purposes. The compact representation merges compatible years/codes per restyling phase while keeping non-world regions distinct. The detailed representation enumerates individual bodies and can include generation, restyling, production years, market, body codes/indexes, and body type.

Subgroup annotations are already scoped by the offer's applicable variant IDs. Their summary-column code records where the distinction was entered; it is not used as a positive feature predicate, because annotations may validly describe the absence of an option (`без ...`) or one particular value among several.

The workbook's Russian term `детермальное` maps to the database property `solar_control`. It must not use `athermal`; that enum value represents the separate athermal property. The options section therefore has distinct `solar_control` and `athermal` conditions.

### Deferred and placeholder rules

Migration `000143` adds only populated black-text rules. It deliberately excludes the red/deferred Avito and Drom title sections, the red OTK/OEM applicability narrative, and the red package, payment, delivery, and warranty/quality sections. Ozon also remains inactive because the sheet supplies no Ozon rule.

The black ARG, original-glass, advertisement, and work-schedule headings have no accompanying content rules. Their blocks remain inactive instead of inventing text.

Migration `000142` had already activated the base and technical sun-strip fragments that are red in the updated sheet. Migration `000143` retains that legacy behavior; the separately black sun-strip explanation in the options section is newly active.

## 8. API operations

Automatic generation occurs during distribution, summary regeneration, and group activation synchronization.

An administrator can explicitly regenerate and inspect an offer:

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/api/product-offers/{id}/generate` | Generate drafts from current template revisions |
| `GET` | `/api/product-offers/{id}/drafts` | List current and historical revision-pinned drafts |

`product_offers.generation_state` supports `dirty`, `processing`, `ready`, and `error`; synchronous generation records attempts and the successful generation timestamp. A generation failure rolls back its surrounding transaction and is returned to the caller.

## 9. Important invariants

- One product/group pair has at most one effective binding.
- Every distribution contains variants and bodies from exactly one vehicle group.
- Analogue traversal is undirected and transitive.
- Target bodies always belong to the target analogue variant.
- An inactive group has bindings but no offer.
- An inactive analogue can still appear in the active offer's applicability text.
- A draft always refers to an existing immutable template revision.
- Template edits do not mutate old draft or card text.
- Empty workbook rules do not generate invented content.
- Red/deferred rules are not introduced by migration `000143`.

## 10. Verification coverage

- `internal/cardgen/render_test.go` checks base rendering and mutually exclusive conditional-line selection.
- `internal/cardgen/workbook_rules_test.go` checks the detailed-applicability renderers, applicability annotations, calibration text, the sun-strip option, steering conditions, and certification branding.
- `internal/services/productOfferGeneration_test.go` checks compact applicability year/code merging, current ordering, and world-market merging per region.
- `internal/services/vehicleGroupBodyAnalogue_test.go` checks the expanded body-level vehicle descriptions reused by detailed applicability.
- `internal/apitest/product_offers_test.go` checks source offer creation, activation behavior, and propagation to an inactive analogue followed by activation.
- `internal/apitest/card_configuration_seed_test.go` checks the populated technical, catalogue, applicability, and options rules from the updated workbook.
- `internal/apitest/card_configuration_test.go` checks that configuration edits advance template revisions.
