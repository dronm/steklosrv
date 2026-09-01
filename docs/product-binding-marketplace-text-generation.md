# Product binding and marketplace text generation

## Purpose

This process starts when an operator distributes products from the Vehicle Group Glasses editor. It creates auditable product-to-vehicle applicability, expands that applicability to analogue vehicle groups, creates offers only for active groups, and generates marketplace drafts from immutable template revisions.

The primary binding logic is in `internal/services/vehicleGroupGlass.go`, in `VehicleGroupGlassService.Distribute` and `createAnalogueVehicleGroupBindings`.

Marketplace generation is split between:

- `internal/services/productOffer.go` — offer synchronization and the generate/drafts API;
- `internal/services/productOfferGeneration.go` — loads product and vehicle data, selects a template revision, renders, and stores drafts;
- `internal/cardgen/render.go` — template execution, conditions, block order, and selection groups;
- `internal/cardgen/renderers.go` — the dynamic Russian text rules;
- `migrations/000142_texts_workbook_rules.up.sql` — the current `texts.xlsx` rule configuration.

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

Photos remain offer-specific and are attached later through `product_offers.media_set_id`, matching the workbook's instruction that each own article receives its own photographs. The workbook also states that the created positions share pricing; this repository does not yet contain a pricing aggregate for these offers, so the text/binding process deliberately does not invent one.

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
- active vehicle applicability reached through the same twin graph, with model/body codes and year intervals merged per restyling phase;
- original OEM numbers and other glass-manufacturer articles.

For each active template matching the product kind, the generator loads the snapshot whose revision equals the template's current revision and renders it through `internal/cardgen`.

The resulting row in `product_offer_marketplace_drafts` stores both `card_template_id` and `card_template_revision`. Regeneration after a template edit:

1. retains the old draft and its text;
2. inserts or updates a draft for the new revision;
3. marks only the new revision as `is_current = true`.

`product_offer_marketplace_cards` is reserved as the publication target. It can copy a selected draft and pin the same template revision; no marketplace publishing endpoint is introduced by this change.

## 7. Rules imported from `texts.xlsx`

Migration `000142_texts_workbook_rules.up.sql` represents the workbook dated 2026-08-31.

Implemented sections:

- base description, including acoustic and thermal conditional marketing text;
- all populated technical-characteristic lines, including fittings, sensors, cameras, heating, antennas, VIN, encapsulation, and certification;
- catalogue numbers: primary OEM, cross-numbers, written variants, Eurocode, and manufacturer articles;
- applicability heading and the base-description rule that merges years/codes while keeping distinct facelift phases and non-world regions.

Avito and Drom title blocks remain inactive because their title rules are empty in the workbook. Ozon remains inactive for the same reason.

The workbook's Russian term `детермальное` maps to the database property `solar_control`. It must not use `athermal`; that enum value represents the separate athermal property. Migration `000142` corrects the older seed conditions accordingly.

Rows that are headings only remain placeholders. No text has been invented for workbook sections without rules.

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
- A draft always refers to an existing immutable template revision.
- Template edits do not mutate old draft or card text.
- Empty workbook rules do not generate invented content.

## 10. Verification coverage

- `internal/cardgen/render_test.go` checks base rendering and mutually exclusive conditional-line selection.
- `internal/services/productOfferGeneration_test.go` checks applicability year/code merging, current ordering, and world-market merging per region.
- `internal/apitest/product_offers_test.go` checks source offer creation, activation behavior, and propagation to an inactive analogue followed by activation.
- `internal/apitest/card_configuration_seed_test.go` checks the populated technical and catalogue rules from the updated workbook.
- `internal/apitest/card_configuration_test.go` checks that configuration edits advance template revisions.
