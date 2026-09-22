# Marketplace card generation: Avito example

## Purpose and current result

Marketplace text generation converts one `product_offers` row into revision-pinned marketplace drafts. Avito uses the active template `windscreen_avito_ru`, which applies to products of kind `windshield`.

The current implementation generates an Avito **draft**, not a published marketplace card:

- the result is stored in `product_offer_marketplace_drafts`;
- `product_offer_marketplace_cards` is reserved for a later publication/approval step;
- the Avito title block `marketplace_title_avito` is currently inactive because the updated `Тексты` sheet marks that section red/deferred;
- consequently, the current Avito draft has an empty `title` and a generated `description`.

The generation entry points are:

- automatic generation after product distribution, summary regeneration, or vehicle-group activation;
- manual regeneration through `POST /api/product-offers/{id}/generate`.

The orchestration is implemented in `internal/services/productOfferGeneration.go`. Generic template execution is in `internal/cardgen/render.go`, and dynamic line renderers are in `internal/cardgen/renderers.go`.

## 1. Select the offer and template revision

Before text generation, distribution creates or updates the effective product-to-vehicle-group binding in `product_vehicle_groups`. For each binding that belongs to an active vehicle group, `syncProductOffersForBindingIDs` creates one `product_offers` row.

Generation then performs the following steps for each offer:

1. Lock the offer row.
2. Set `generation_state = 'processing'`.
3. Clear `generation_error`.
4. Increment `generation_attempts`.
5. Load all product, brand, feature, parameter, vehicle, and catalogue-number input data.
6. Select every active template whose `product_kind_id` is either empty or equal to the offer product kind.
7. Load the immutable `card_template_revisions.snapshot` whose revision equals the template's current revision.
8. Mark the offer's previous drafts as non-current.
9. Render and store one current draft per selected marketplace template.
10. Set the offer state to `ready` and update `generated_at`.

For a windshield, the selected templates normally include Avito and Drom. Ozon is skipped because `windscreen_ozon_ru` is inactive.

## 2. Build the renderer input

`loadProductOfferGenerationInput` builds one `cardgen.Input`. The most important sources are:

| Input area | Source data |
| --- | --- |
| Offer | Offer ID and seller article |
| Product | Product ID, kind, article, Eurocode, glass type, size, weight, construction, mounting type, steering position, and active state |
| Brand | Brand code/name, explicit workbook marketplace label, country, production company, and brand group |
| Classification | Selected product classes and glass properties |
| Features | Effective product features whose value is not explicitly `false` |
| Parameters | Camera count/shape/calibration, sensor shape, connector type, moulding type, mounting type, and other feature parameters |
| Appearance | Glass colour, sun-strip names, and glass-change description |
| Applicability | Vehicle models, active individual bodies, regions, years, and analogue groups reached by the effective binding; inactive analogue groups remain visible in text even though they do not receive offers |
| Applicability notes | Condition, distinguishing-feature, and equipment notes saved for the applicable vehicle-group variants |
| Numbers | Primary OEM number, OEM cross-numbers, original spelling variants, Eurocode, product article, and manufacturer articles |

Vehicle applicability is prepared before rendering. Duplicate entries are merged, compatible year ranges are combined per restyling phase, non-world regions remain separate, and the current vehicle group is ordered before analogue groups.

## 3. Execute the Avito template

`cardgen.Engine.Render` sorts blocks by `sort_order`, then by ID. It skips inactive blocks. The current Avito layout is:

| Order | Block | Destination | State | Separator before block |
| ---: | --- | --- | --- | --- |
| 10 | `marketplace_title_avito` | `title` | Inactive | none |
| 100 | `base_description` | `description` | Active | none |
| 200 | `technical_characteristics` | `description` | Active | two newlines |
| 300 | `catalogue_numbers` | `description` | Active | two newlines |
| 400 | `applicability` | `description` | Active | two newlines |
| 500 | `options` | `description` | Active | two newlines |
| 600–1300 | Package, payment, delivery, warranty, ARG, original glass, advertisement, and schedule blocks | `description` | Inactive | two newlines |

Inside each active block, lines are sorted by `sort_order`, then `priority`, then ID. Every non-empty rendered line is joined to the next one with one newline.

A line is skipped when:

- it is inactive;
- its condition does not match the input;
- another non-empty line from the same `selection_group` has already been selected; or
- its renderer returns an empty string.

Conditions support `all`, `any`, and the atomic operators `eq`, `in`, and `contains`. A missing renderer is an error; it does not silently omit the line.

A line can also define `params.separator_before`. Migration `000143` uses a one-newline line separator before `characteristics_match_photos`, `fittings_heading`, and `certification_heading`; combined with the normal line join, this preserves the blank numbered rows shown in the workbook. `params.separator_before_condition` can make that extra separator conditional. The dethermal brand explanation uses it to preserve workbook line 10 only for acoustic + solar-control glass.

## 4. Base-description lines

The `base_description` block is rendered first. The following table shows its configured order. An optional row disappears completely when its condition or data is absent, so physical line numbers in the final description can shift.

| Order | Line code | Generated text and rule |
| ---: | --- | --- |
| 100 | `product_intro` | Produces `<glass type> стекло [оригинального производителя] <brand> [(country)] <options>;`. “Original manufacturer” is added for brand groups 1 or 2. When there are no recognised options, the line ends with `без опций;`. |
| 200 | `glass_properties` | Adds glass colour and sun-strip colour. Clear glass (`CL`) uses `и свойствами:`; another colour uses `и уникальными свойствами:`. The line is omitted when both values are empty. |
| 300 | `vehicle_applicability` | Produces `для авто: <vehicle entries>.` and appends `(руль слева)` or `(руль справа)` when known. Entries are separated with ` / `. The line is omitted when applicability is empty. |
| 500 | `characteristics_match_photos` | Always adds the fixed statement that the actual characteristics match the description and photographs. |
| 600 | `acoustic_price_warning` | Adds the fixed warning about cheaper non-acoustic alternatives when the product has property `acoustic` and the brand belongs to group 1 or 2. |
| 700 | `acoustic_marking` | Under the same acoustic/brand-group condition, describes the acoustic marking on the glass. |
| 800 | `acoustic_film` | Under the same condition, explains the sound-absorbing film between the glass layers. |
| 900 | `acoustic_noise_warning` | Under the same condition, adds the warning about a perceptible 10 dB loss of sound insulation. |
| 1100 | `athermal_*_explanation` | Selects at most one brand-specific determal/solar-control explanation for AGC, MGC, NordGlass (`NG`), or БОР. Despite the legacy `athermal_*` line codes, migration `000142` correctly checks the `solar_control` property; the separate `athermal` property is not used here. |
| 1200 | `*_benefit` | Selects at most one AGC/MGC comfort statement. Combined acoustic + solar-control text has the highest priority, followed by acoustic-only text, then solar-control-only text. |

### Options used in `product_intro`

Recognised options are appended in this exact order:

1. Rain/light/fogging sensors.
2. One assistant camera or multiple assistant cameras.
3. ERA-GLONASS.
4. Wiper-zone heating.
5. Full-glass heating.
6. Head-up-display glass (`hud`).
7. Hydrophobic glass.

The sensor wording is selected from the available rain, light, and humidity feature flags. Camera wording uses `camera_count`; a value of exactly 1 produces the singular form.

### Mutually exclusive marketing text

The explanation lines share the `athermal_brand_explanation` selection group, and the benefit lines share `comfort_benefit`. A selection group is claimed only after a line has produced non-empty text. This guarantees that no more than one explanation and one comfort statement appear in the description.

For example, an AGC glass with both `acoustic` and `solar_control` receives:

- the four acoustic-information lines;
- the workbook's conditional blank line;
- the AGC solar-control explanation; and
- the combined AGC acoustic + solar-control benefit.

It does not additionally receive the lower-priority acoustic-only or solar-control-only AGC benefits.

## 5. Technical-characteristic lines

The `technical_characteristics` block starts after a blank line. Its non-empty rows are emitted in this order:

| Order | Line code | Generated text and omission rule |
| ---: | --- | --- |
| 100 | `technical_heading` | Always emits `Технические характеристики:`. |
| 200 | `glass_type` | Emits `тип автостекла: <type>;`. Omitted for an unknown Eurocode glass-type code. |
| 300 | `installation_side` | Emits `сторона установки: спереди/сзади/слева/справа;`. Omitted when the glass-type code cannot be mapped. |
| 400 | `technical_data` | Emits `Технические данные:`, construction (`триплекс` or `сталинит` wording when recognised), optional mounting type, and `качество товара - новое;`. |
| 500 | `dimensions_weight` | Emits dimensions when both width and height exist, then net weight when present. Omitted when there is neither a complete width/height pair nor a weight. |
| 600 | `brand` | Emits `бренд: <brand>;`. Omitted when the brand name is empty. |
| 700 | `manufacturer` | Emits a configured brand-specific manufacturer text when available; otherwise uses production company and then brand name. Omitted when all are empty. |
| 900 | `fittings_heading` | Always emits the heading for additional equipment and fittings. |
| 1000 | `silkscreen` | Emits the perimeter-silkscreen line only for bonded glass. |
| 1100 | `sun_strip` | Emits `sun_strip.marketplace_name`, normalised as a list row beginning with `- `. Omitted when the marketplace name is empty. |
| 1200 | `sensor_window` | Describes the rain/light sensor window, separation, or sensor-window shape. Omitted when neither the rain nor light sensor feature is selected. |
| 1300 | `camera_window` | Describes assistant-camera count, calibration family, and window shape. A missing count represents the workbook's `???` value and uses generic `камеру`; known counts remain positive integers. Omitted without `adas_camera`. |
| 1400 | `humidity_sensor` | Describes a window, place, or explicitly installed fogging/humidity sensor. Omitted without `humidity_sensor` or without a recognized mounting value. |
| 1500 | `option_mount` | Describes the configured mirror/sensor/camera mounting combination and optional camera heating. Explicit `none` and `unknown` values emit `без крепежа`; a missing or unrecognized mount value is omitted. |
| 1600 | `mounting_accessories` | Emits universal bracket, additional mount, or their combined form. Omitted when both features are absent. |
| 1700 | `heating` | Combines wiper heating, full wire heating, full film heating, and original connectors. Omitted when none apply. |
| 1800 | `antennas` | Combines ERA-GLONASS, radio, GPS, and TV antenna information. Omitted when none apply. |
| 1900 | `vin_window` | Emits `окно под VIN-код;` only when `vin_window` is selected. |
| 2000 | `encapsulation` | Describes the configured moulding type. Explicit `unknown` emits the workbook's generic `оригинальные молдинги` phrase; a missing/unrecognized value is omitted, as is a product without `encapsulation`. |
| 2100 | `glass_change` | Emits the selected glass-change description and adds terminal punctuation when necessary. Omitted when empty. |
| 2300 | `certification_heading` | Always emits `Сертификация:`. |
| 2400 | `certification_marking` | Always describes safety-glass type, construction, and brand marking. OEM/ARG product classes change the prefix to `Стекло безопасное`. |
| 2500 | `certification_compliance` | Adds the GOST 32565-2013 and TR CU 018/2011 compliance statement only for OEM or ARG product classes. |

The headings at orders 900 and 2300 are unconditional. Therefore they remain visible even when all optional rows beneath a heading are absent.

## 6. Catalogue-number lines

After another blank line, the `catalogue_numbers` block emits:

| Order | Line code | Generated text and omission rule |
| ---: | --- | --- |
| 100 | `catalogue_heading` | Always emits `Каталожные номера:`. |
| 200 | `primary_oem_number` | Emits `Оригинальный OEM номер <vehicle brand>: <formatted number>`. Omitted when there is no primary number. |
| 300 | `oem_cross_numbers` | Emits unique formatted non-primary numbers separated by ` / `. Omitted when none exist. |
| 400 | `oem_number_variants` | Emits unique raw spellings of all original numbers, including the primary number, separated by ` / `. Omitted when none exist. |
| 500 | `manufacturer_articles` | Emits Eurocode, the product article, and manufacturer articles separated by ` / `. Manufacturer articles are ordered AGC, FYG, Pilkington, Sekurit, Glavista, then other brands. Duplicate values are removed case-insensitively. |

## 7. Detailed applicability block

Migration `000143_texts_workbook_applicability_options` completes the black-text rules in the workbook's `Применяемость` section. After another blank line, the block emits these lines in order:

| Order | Line code | Generated text and omission rule |
| ---: | --- | --- |
| 100 | `applicability_heading` | Always emits `Применяемость:`. |
| 200 | `applicability_intro` | Introduces the expanded list with the glass type, optional `оригинального` qualifier for OEM/ARG products, and brand display name. |
| 300 | `applicability_vehicles` | Emits one semicolon-terminated line per applicable body. Each line can include Latin/Russian vehicle names, generation, restyling, production years, market, body codes/indexes, and body type. Empty and duplicate lines are removed. |
| 400 | `applicability_note_heading` | Always emits `Примечание:`. |
| 600 | `applicability_steering` | Emits a left- or right-hand-drive restriction when the product steering-position code is known. |
| 700 | `applicability_annotations` | Emits each annotation belonging to an applicable subgroup. A condition receives the prefix `подходит только`; an existing `подходит ...` prefix is normalized accordingly. Differences are enclosed in parentheses and equipment/features follow a dash. An annotation without a condition is omitted. Column codes are provenance and ordering metadata, not positive-value filters, so valid `без ...` distinctions are preserved. |
| 800 | `applicability_calibration` | Emits an `Важно:` camera-calibration warning from the selected calibration code, or from its configured description when the code has no built-in mapping. Omitted when neither is available. |

The compact vehicle list in `base_description.vehicle_applicability` remains in the earlier section. The detailed block deliberately uses body-level rows rather than repeating that compact merged representation.

There is no order-500 line. The workbook's intervening OTK/OEM narrative depends on red cells `E195`, `G195`, `E197`, and `G197`, so migration `000143` does not configure it.

## 8. Options block

The `options` block is now active. It always starts with the workbook heading, even when the product has none of the optional feature/property rows below it.

| Order | Line code | Included when |
| ---: | --- | --- |
| 100 | `options_heading` | Always; emits the factory-options introduction. |
| 200 | `option_light_sensor` | `rain_sensor` or `light_sensor` is enabled. |
| 300 | `option_rain_sensor` | `rain_sensor` is enabled. |
| 400 | `option_humidity_sensor` | `humidity_sensor` is enabled. |
| 500 | `option_era_glonass` | `era_glonass_antenna` is enabled. |
| 600 | `option_adas_camera` | `adas_camera` is enabled. |
| 700 | `option_camera_heat` | `camera_heat` is enabled. |
| 800 | `option_wiper_heat` | `wiper_heat` is enabled. |
| 900 | `option_full_heat_wire` | `full_heat_wire` is enabled. |
| 1000 | `option_full_heat_film` | `full_heat_film` is enabled. |
| 1100 | `option_antenna` | Any of `antenna`, `gps_antenna`, or `tv_antenna` is enabled. |
| 1200 | `option_solar_control` | Glass property `solar_control` is selected. |
| 1300 | `option_athermal` | Glass property `athermal` is selected. |
| 1400 | `option_acoustic` | Glass property `acoustic` is selected. |
| 1500 | `option_hud` | Glass property `hud` is selected. |
| 1600 | `option_sun_strip` | A sun-strip catalogue name or marketplace name is assigned. |
| 1700 | `option_left_hand_drive` | Steering-position code is `L` or `LHD`. |
| 1800 | `option_right_hand_drive` | Steering-position code is `R` or `RHD`. |
| 1900 | `option_vin_window` | `vin_window` is enabled. |

Most option rows are static workbook paragraphs selected through template conditions. `option_sun_strip` uses a renderer because its presence comes from catalogue data rather than a feature flag.

Migration `000143` also adds the workbook's explicit `unknown`/no-mount catalogue values for sensor shape, option mounting, moulding type, and camera shape. This makes the corresponding `???` and `-` branches selectable instead of leaving them as unreachable renderer fallbacks. Camera count remains an integer; an absent value now represents its `???` branch, so it is no longer a required ADAS parameter.

### Workbook color boundary

Migration `000143` adds only populated black-text rules. Red/deferred Avito and Drom titles, the applicability OTK/OEM narrative, package contents, payment, delivery, and warranty/quality are not added. The black ARG, original-glass, advertisement, and work-schedule headings have no accompanying content rules, so their placeholder blocks also remain inactive.

There is one retained legacy discrepancy: migration `000142` had already activated the base-description and technical sun-strip fragments that are red in the updated workbook. Migration `000143` leaves that existing behavior unchanged. This is separate from the black options-section sun-strip paragraph at rows 272–275, which `000143` does implement.

## 9. Resulting Avito draft shape

The current output has the following structure. Bracketed rows are optional:

```text
title: ""

description:
<product intro>
[glass properties]
[vehicle applicability]
<characteristics match photographs>
[acoustic warning]
[acoustic marking]
[acoustic film]
[acoustic noise warning]
[brand-specific solar-control explanation]
[one comfort benefit]

Технические характеристики:
[glass type]
[installation side]
<technical data and new condition>
[dimensions and weight]
[brand]
[manufacturer]
Дополнительное оснащение и оборудование (фурнитура) на данной модели стекла:
[silkscreen]
[sun strip]
[sensor window]
[camera window]
[humidity sensor]
[option mounts]
[mounting accessories]
[heating and connectors]
[antennas]
[VIN window]
[encapsulation]
[glass change]
Сертификация:
<certification marking>
[OEM/ARG compliance]

Каталожные номера:
[primary OEM number]
[OEM cross-numbers]
[OEM spelling variants]
[Eurocode and manufacturer articles]

Применяемость:
<applicability introduction>
[one line per applicable body]
Примечание:
[steering restriction]
[subgroup condition/difference/feature notes]
[camera-calibration warning]

Стекло предназначено для комплектаций автомобилей, оборудованных с завода следующими опциями:
[light sensor]
[rain sensor]
[humidity sensor]
[ERA-GLONASS]
[assistant camera]
[camera heating]
[wiper heating]
[full wire heating]
[full film heating]
[interior antenna]
[solar-control glazing]
[athermal glazing]
[acoustic package]
[head-up display]
[sun strip]
[left- or right-hand-drive restriction]
[VIN window]
```

This is a shape example rather than a concrete product card: rows in square brackets appear only when their data and conditions match.

## 10. Store the generated revision

After rendering, generation upserts one row in `product_offer_marketplace_drafts` using this key:

```text
(product_offer_id, card_template_id, card_template_revision)
```

The row stores:

- `marketplace_code = 'avito'`;
- the generated `title` and `description`;
- the exact template revision used for rendering; and
- `is_current = true`.

Previous revisions are retained with `is_current = false`. Editing a template or any mapped block/line increments the template revision and captures a new immutable snapshot. Manual regeneration therefore creates or refreshes the draft for the new revision without rewriting the historical text.

If rendering or persistence fails inside distribution, the surrounding transaction is rolled back. The application does not retain a partially generated set of bindings, offers, or marketplace drafts.

## 11. Source files

| Responsibility | File |
| --- | --- |
| Automatic and manual draft generation | `internal/services/productOfferGeneration.go` |
| Offer synchronization and manual API methods | `internal/services/productOffer.go` |
| Template/block/line ordering and condition evaluation | `internal/cardgen/render.go` |
| Dynamic Russian line renderers | `internal/cardgen/renderers.go` |
| Renderer input and immutable snapshot types | `internal/cardgen/types.go` |
| Black-text applicability/options activation | `migrations/000143_texts_workbook_applicability_options.up.sql` |
| Initial templates and base marketing rules | `migrations/000140_card_configuration_seed.up.sql` |
| Immutable template revisions and draft tables | `migrations/000141_product_offer_generation.up.sql` |
| Updated `texts.xlsx` technical/catalogue rules | `migrations/000142_texts_workbook_rules.up.sql` |
