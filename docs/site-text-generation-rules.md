# Site text generation rules

The source is `textGenRules.xlsx`. The own-site catalogue entry has
`marketplaces.code = 'site'`. Creating that marketplace record alone does not
create its card-generation configuration.

Apply `000171_site_card_text_rules.up.sql` after migrations through 170. The
migration creates missing site text blocks, their lines, template mappings and
four kind-specific default templates, using the existing card configuration
model. It does not create another product parser, publish site pages or save
complete site-card content.

## Existing generation pipeline

`card_templates` selects the marketplace and optional product kind.
`card_template_blocks` assigns reusable `card_blocks` to a template, with order,
separator and title/description output field. `card_block_lines` supplies static
text, a registered Go `renderer_code`, a JSON condition, parameters and optional
selection-group priority.

Configuration triggers increment the template revision and capture a complete
JSON snapshot in `card_template_revisions`. Preview rendering uses that current
snapshot through `cardgen.Engine.RenderBlocks`; marketplace generation uses the
same engine through `Render`. Snapshot capture also marks applicable existing
product offers dirty for normal marketplace regeneration. The site preview
itself does not create marketplace drafts or modify generation counters.

The parsing catalogue for supplier product imports is separate from these
output rules. No supplier parsing sections are needed merely to support the
`site` marketplace. Existing supplier fields and structured glass-feature data
are normalized as renderer inputs. New static copy and existing renderers can
be configured in the GUI; a new dynamic renderer needs a registered Go function.

## Seeded templates and preservation

| Product kind | Default template code |
|---|---|
| `windshield` | `windshield_site_ru` |
| `rear_glass` | `rear_glass_site_ru` |
| `side_glass` | `side_glass_site_ru` |
| `other` | `other_glass_site_ru` |

A default template is inserted only when no existing `site` template covers that
kind. This includes inactive templates and generic templates whose
`product_kind_id` is null, so a deliberate deactivation is preserved. Mouldings
are not a supported Photos glass-kind scope and receive no default template.

Existing marketplace, template, block, line and mapping values are never
updated by this migration. The recognized current rules are copied into
site-specific split blocks, retaining their text, conditions, activity,
renderers, priority and selection groups. New provenance parameters identify
the current workbook ranges. Avito, Drom and other templates keep their existing
blocks. Unknown custom line codes on combined blocks are not assigned to a site
layout cell by guesswork; copy or map them explicitly in the editor.

The seed adds 22 site-specific blocks, 72 recognized copied lines and 11 new
lines to a database with the earlier default rule seeds. Eleven blocks are
active and eleven are inactive placeholders. Eighty-two lines are active; the
wooden-packaging line remains inactive. A fresh database receives 22 mappings
per default template. Existing custom configuration may change these counts.
All inserts use conflict-ignore behavior, so reapplying the seed preserves
subsequent edits and does not create additional revisions for unchanged rows.

## Worksheet-to-block mapping

| Card section | Rule block | Workbook source |
|---|---|---|
| Base introduction | `site_base_intro` | 52–63: type/brand/options, glass properties, vehicle applicability |
| Base clarification | `site_base_clarification` | 65–96: matching characteristics, acoustic and solar-control explanations |
| General technical characteristics | `site_technical_general` | 98–125: type, installation, manufacture, dimensions, brand and producer |
| Additional technical equipment | `site_technical_equipment` | 127–178: fittings, windows, cameras, heating, antennas, mouldings and changes |
| Technical certification | `site_technical_certification` | 180–191 |
| Catalogue numbers | `site_catalogue_numbers` | 193–212 |
| Vehicle applicability | `site_applicability` | 214–225 |
| Notes | `site_notes` | 226–249 |
| Options | `site_options` | 251–326 |
| Package contents | `site_package_contents` | 328–339 and P336 |
| Important clarification | `site_important_clarification` | AGC Plug and Play paragraph in P336 |

The base and technical sections have explicit blocks because the site template
places each part in a different cell. A combined `base_description` or
`technical_characteristics` block is still valid for other marketplaces but is
not automatically duplicated into these cells.

For site cards, applicability uses the matched offer's actual distributed
coverage within the current Photos variant. Rich body descriptions use the
existing vehicle/body formatter, retaining available make/model translations,
generation, body index/series and body type. Compact introductory applicability
merges the covered production interval across restylings and absorbs regional
variants only when worldwide coverage exists. It does not grant a product the
complete merged card interval when that product covers only part of it.

## Added dynamic rules

The workbook's previously postponed red rules are enabled:

| Renderer | Input and behavior |
|---|---|
| `applicability_quality_note` | Glass brand, OEM/ARG class and actual applicable vehicle make names select the original/ARG/analogue explanation from rows 230–233. Missing brand or make names produces no invented copy. |
| `applicability_technical_notes` | Explicit `products.source_tech_data` supplies the technical-features text in rows 246–249. A blank value produces no line. |
| `package_glass` | The Eurocode glass type selects the supplied glass and quantity from rows 332–335. Unsupported types produce no glass-type claim. |

Other notes retain the existing steering restrictions, subgroup condition /
difference / feature annotations and camera-calibration warning. Product class,
brand and feature conditions remain configurable on the corresponding lines.

Package contents use the provided certificate, company gift, financial/report
and accompanying-document text from P336. The AGC-only paragraph appears in
the separate important-clarification section. The wooden-packaging sentence is
an inactive line because the formula's `K4` inclusion flag has no defined data
source. A processed packaging photo is not evidence of that flag.

## Editing in the existing administration GUI

Use these existing collections; their current permissions continue to apply:

1. `/card-templates`: select or create a template whose marketplace is `site`
   and whose product kind is appropriate, or leave the kind empty for a generic
   template.
2. `/card-blocks`: edit section-level blocks and their active states.
3. `/card-block-lines`: edit the block's static text, renderer, conditions,
   parameters, order and selection-group priority.
4. `/card-template-blocks`: attach section blocks to the template, using
   `output_field = 'description'` and an explicit sort order. Card titles use
   the variant naming rules described in `site-card-contract.md`.
5. Refresh **Предпросмотр карточек сайта** on Photos to render the current
   template revision.

Custom-code site templates are preserved and do not receive automatic new
mappings. Attach the required block codes from the table above through
`/card-template-blocks`; otherwise the corresponding preview cells remain
pending. Once a template already applies to a kind, no duplicate default is
created for that kind. Setting `is_active = false` excludes a template or block
from generation.

## Rules awaiting source definitions

`site_glass_title` remains an inactive legacy placeholder from migration 171.
The subsequently supplied naming rules are implemented directly for each
Photos variant; the generated title appears in `cards[].title` and the
`glass_title` section. It does not depend on a per-product template block.

These inactive empty blocks are available for later configuration:
`site_arg`, `site_original_glass`, `site_delivery`, `site_warranty_quality`,
`site_return_warranty`, `site_payment`, `site_advertisement`,
`site_other_glass_variants`, `site_additional_products` and `site_legal_footer`.
The payment, delivery, warranty, ARG, own-company and advertisement headings
in rows 355–376 do not specify their texts. Alternative-glass variants are
explicitly deferred by row 385.

The shared contacts/schedule section is already generated directly from all
active `work_schedules` records, independently of template blocks. It must not
be duplicated into a `site_contacts_schedule` block. Map, checkout and legal
sources still need their own site configuration.

Workbook base values for availability and selling price are not inferred from
product activity or supplier base price. `Z * (1 - d) * (1 + N)` requires defined
purchase cost, discount, marketplace profit margin and smart-rounding rules;
those sale-price settings are not currently represented by a complete input
contract. No sample stock state, phone number or price is published as fact.

## Rollback

Migration 171 is a data seed. Its down migration deliberately retains the
editable configuration and immutable snapshots: rows may predate the seed,
contain later user edits or be referenced by existing marketplace drafts.
Changing the migration version back does not disable these templates. Disable
site generation explicitly by deactivating its templates or the `site`
marketplace in the GUI. Reapplying 171 inserts only missing configuration.
