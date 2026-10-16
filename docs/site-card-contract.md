# Site cards: preview contract, version 1

This first implementation defines the content consumed by the future Nuxt site.
It provides an authenticated preview; it does not publish pages, create offers,
update marketplace drafts, reserve image assets or run a Nuxt build.
Explicit card saving, permanent IDs/slugs, single-content storage and image
protection are described in [site-card-storage.md](site-card-storage.md).
Publication, source-change handling and the separate public projection are
described in [site-card-publication.md](site-card-publication.md).

## Endpoint

`GET /api/vehicle-groups/{vehicleGroupID}/site-cards?glass_kind=windshield`

The endpoint uses the existing `vehicleGroup.detail` permission. Omitting
`glass_kind` uses the saved Photos selection. Supported kinds are `windshield`,
`rear_glass`, `side_glass` and `other`. Apply migration 170 after the existing
Photos migrations through 169 to create the shared work-schedules catalogue.
Apply migration 171 to seed the site text-rule configuration described in
[site-text-generation-rules.md](site-text-generation-rules.md).

The response follows [site-card-contract.schema.json](site-card-contract.schema.json).
Its envelope contains `contract_version: 1`, `marketplace_code: "site"`,
`vehicle_group_id`, `glass_kind`, `generated_at`, `cards` and `diagnostics`.
Collection fields are always arrays, including when empty.

## Card identity and product fitment

There is exactly one card for each active vehicle variant in the selected Photos
scope. Its `vehicle.id` is the persisted photo variant ID, and its stable `key`
has the form `site:42:windshield:123`. Empty distribution produces an empty
`cards` array. Missing or inactive product offers do not remove Photos variants
from the preview; their metadata and diagnostics remain available for review.

The card's `vehicle` carries the same merged region, restylings, body type and
production interval as Photos. Its `coverage` retains the concrete source
intervals used to form that variant. Each entry contains:

| Field | Meaning |
|---|---|
| `body_id` | Effective distributed body ID, or null for a bodyless subgroup |
| `subgroup_id` | Effective subgroup ID |
| `region_code`, `restyling_num` | The original target's region and restyling |
| `year_from`, `year_to` | Body years, or subgroup years when no body was covered; null end means open-ended |
| `body_type_id`, `body_type_name` | The exact covered body type, or null/empty for a subgroup fallback |

`offers` contains the current bindings whose effective body/subgroup target IDs
match this coverage, filtered by owner group and product kind. There is no
recursive analogue expansion and no inferred applicability from names, regions
or overlapping years. `coverage_status: "full"` means every source target of the
Photos variant is explicitly covered; otherwise it is `"partial"`. Each offer
retains its own exact coverage. A product covering R0 is not assigned the merged
R0+R1 production interval.

A selected windshield subgroup with no mapped bodies can overlap a body-backed
card only as partial, with a `subgroup_body_coverage_unspecified` diagnostic and
its subgroup years. Other glass kinds cannot infer a body-specific match from
such a selection. This preserves the snapshot of the actual distribution.

## Ordered workbook sections

`sections` follows the 42 named cells of `siteTemplate(1).xlsx`, in reading order.
`page_number`, `layout_row`, `layout_column`, `layout_columns` and
`worksheet_cell` preserve its nine-page grouping and paired/three-column rows.
`order` is the final sequential order. The purchase section label excludes the
workbook's example brand and price; no price or checkout behavior is invented.

| Section codes | Source |
|---|---|
| `site_header` | Active photo-bank entry whose code is exactly `site_header` |
| `glass_title` | Generated from the Photos variant, product-kind caption and vehicle naming metadata |
| `main`, `catalog`, `customer` | That active variant's saved processed photos |
| `glass_inside`, `options_inside`, `options_external` | Saved common photos for this group and glass kind |
| `equipment_1`…`equipment_6` | The six equipment cells in the workbook |
| `equipment_7`…`equipment_10` | Supplemental sections only when a saved processed image exists |
| `brand_properties` | Saved common brand-properties result |
| `comparison`, `packaging` | Saved group-level results |
| `certificates` | Saved certificates belonging to matched bindings; saved group certificate is the fallback for bindings without one |
| `purchase_action`, `map` | Pending site configuration |
| `contacts_schedule` | All active `work_schedules` rows ordered by `sort_order`, then `id`; shared across every card |
| Other white text cells | Explicitly mapped active `site` card-template blocks |

Only saved left-side results are selected from Photos. Raw AGC carousel items,
temporary previews, selected bank templates and archived variants are excluded.
The explicitly requested `site_header` is the sole direct bank-image exception.
The workbook contains no equipment-collage cell, so collage results are not
substituted for individual equipment images.

An image includes its `media_asset_id`, original `image_url`, source scope/slot,
generation time and binding provenance where applicable. The `needs_review`
flag and review reasons use the existing Photos rules. A stale image remains
visible with section status `needs_review`; it is never silently regenerated.

## Text rules

The same `card_templates`, revision snapshots, block conditions and renderer
engine used by marketplace offer generation render the white text sections.
Only current active templates for marketplace `site` and the selected product
kind are used, and `site` itself must be active. Preview rendering never changes
generation counters or writes `product_offer_marketplace_drafts`.

`offers[].texts` retains every rendered block's code, output field, order,
separator and template revision, including blocks not yet mapped to a worksheet
cell. Rendering uses normalized product data with applicability replaced by
that matched offer's exact targets. Copy remains separate per offer and template;
one product's brand or features are not promoted to universal page claims.

These section-specific blocks are accepted:

| Worksheet section | Block code |
|---|---|
| Base introduction | `site_base_intro` |
| Base clarification | `site_base_clarification` |
| General technical characteristics | `site_technical_general` |
| Additional technical equipment | `site_technical_equipment` |
| Technical certification | `site_technical_certification` |
| Catalogue numbers | `site_catalogue_numbers` |
| Vehicle applicability | `site_applicability` |
| Notes | `site_notes` |
| Options | `site_options` |
| Package contents | `site_package_contents` |
| Important clarification | `site_important_clarification` |
| Return warranty | `site_return_warranty` |
| Other glass variants | `site_other_glass_variants` |
| Additional products | `site_additional_products` |
| Legal footer | `site_legal_footer` |

Unambiguous existing blocks map directly: `catalogue_numbers`, `applicability`,
`options`, `arg`, `original_glass`, `delivery`, `package_contents`,
`warranty_quality`, `payment` and `advertisement`. For each, a corresponding
`site_`-prefixed block takes precedence within the same template.

Combined `base_description` and `technical_characteristics` blocks are retained
in offer text output but are not duplicated into several worksheet cells.
Migration 171 creates the explicit split blocks from recognized current lines;
custom site templates can attach them through the existing editor. The site
title is generated directly from its Photos variant. Marketplace offer-title
blocks do not replace this common card title.

`sections[].text_variants` carries `binding_id`, `product_offer_id`, `product_id`,
`card_template_id`, `card_template_revision`, `block_code` and the generated
plain text. Consumers render this text as text, not as trusted HTML.

## Card titles

The optional `cards[].title` field and the common `glass_title` section text
carry the same generated title. Title text has no product, binding or template
IDs. The title section uses `source: "vehicle_variant"`; valid complete metadata
produces `ready`, while missing naming data is explained by review messages.
The preview selector and card heading prefer this title, with the vehicle label
as a fallback for older payloads or an unavailable title.

The title reads the source vehicle group's naming selections. Make and model
independently use their selected Russian or Latin names. Missing selected names
are reported rather than silently changing the language. `product_kinds.photo_caption`
supplies the glass caption, with its first letter capitalized.

When `generation_descr_type = 'num'`, the generation number appears before the
years, respecting the existing Arabic/Roman selection. When the selection is
`code`, the generation code appears after the years. Years come from the merged
Photos variant: `(YYYY-YY)`, including a one-year range or a century boundary.
An open ending uses the UTC year of the preview's `generated_at` value.

A variant containing pre-restyling coverage (`R0`) has no restyling suffix.
Restyling-only coverage uses `рест.` when its source generation has one distinct
active positive restyling number. With several active restylings, the covered
number is shown, for example `рест. 2`; several covered positive numbers use
`рест. 1+2`. Duplicate regional subgroup rows do not increase that count.

Worldwide (`WD`) adds no region suffix. Regional cards use Russian text such as
`для России`. A custom market needs an appropriate configured Russian phrase;
an unknown phrase is reported for review rather than guessed.

Body labels are needed when this source vehicle has more than one distinct body
type in the actual distribution for the selected glass kind. A card then adds
its covered `vehicle_body_types.title` values after a comma. A windshield card
covering several types lists their unique titles separated by ` / `; body-specific
cards use their own title. Multiple body records with the same type do not cause
a suffix, and unrelated or undistributed catalogue bodies do not affect it.

Examples:

```text
Лобовое стекло Тойота Камри (2017-24) XV70
Лобовое стекло Тойота Камри (2021-24) XV70 рест. для России
Лобовое стекло Форд Фокус 3 (2015-19) рест., 3D хэтчбек
Заднее стекло БМВ Х7 (2018-26) G07, 5D SUV
```

Titles are computed on the server on each preview request, including cards with
no product offer or site template. The explicit save action uses these titles
to reserve permanent slugs on first save; subsequent title changes replace the
sole stored content while keeping the existing slug. Apply migrations through
174 for card storage and publication. Live preview alone does not save a card.

## Contacts and work schedule

The `contacts_schedule` section reads the `work_schedules` catalogue once in
the preview transaction, independently of marketplace template rules and
matched product offers. The same ordered text appears once on every active
Photos-variant card, including cards with no product offer yet. Inactive rows
are excluded. Editing the in-grid catalogue changes the next preview without
regenerating marketplace drafts.

The additive optional `sections[].text` field holds common plain text, with
`source: "work_schedules"` and an empty `text_variants` array. It has no invented
binding, product or template identifiers. Other section contracts are unchanged.
The client renders common text directly before any product text variants and
escapes it as ordinary text.

Each entry renders its name, work days and `HH:MM–HH:MM` interval with the stored
time-zone label, then available city/address, phone and contact person. Entries
are separated by a blank line. Hours are local wall-clock values; no conversion
to the browser's or server's timezone is performed, including overnight ranges.

Blank city, address, phone and contact values are omitted. Any field containing
an unfinished `?` or `？` placeholder is omitted and reported for review; the raw
catalogue record is preserved. Blank required name, days, hours or timezone and
invalid time values also produce review messages. Confirmed remaining fields
stay visible, and `status` is `needs_review` with a `work_schedule_incomplete`
preview diagnostic per incomplete entry. A clean active catalogue produces
`ready`. An empty active catalogue produces `missing_source`, no `text`, and a
`work_schedules_missing` diagnostic. There is no fallback to a legacy
`site_contacts_schedule` template block.

## States and future publication

`ready` means a source was resolved; `missing_source` means a required saved
image or shared contact catalogue is absent; `pending_rules` means a text mapping/rule has not produced copy;
`pending_configuration` identifies site configuration still to be supplied;
`needs_review` exposes stale processed-photo metadata or incomplete contact data; `render_error` preserves
template failures without discarding other card content. Diagnostics explain
missing offers, inactive products/offers, unavailable site templates and partial
subgroup/body coverage.

All reads share a repeatable transaction snapshot after the existing global
Photos source lock. Serialization conflicts are retried up to three attempts.
Photos variants are automatically reconciled as on the Photos endpoint; this
derived-cache write is the only permitted preview mutation.

Explicit saving stores one current payload per Photos variant and protects its
referenced image assets. Publication exposes that saved content through the
public API. This preview uses current admin data and URLs and does not modify
the sole saved payload. Text-template revisions are separate renderer provenance
and remain part of the existing generation engine.
