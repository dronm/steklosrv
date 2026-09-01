# Product storage

This document explains where product data is stored, which relation owns each value, and which tables are catalogues, history, effective state, or manual decisions.

## 1. The three product representations

A single source item can appear in three forms.

```mermaid
flowchart LR
    S[Raw source row\nproducts_agc] --> R[Resolver candidate]
    R --> A[Immutable parse attempt\nproduct_parse_results]
    R --> O[Apply manual overrides]
    O --> P[Effective product\nproducts]
    A --> I[Structured issues\nproduct_parse_issues]
```

### Raw source

For AGC, raw source data is stored in `public.products_agc`.

Important values:

- `agc_code` — source identity;
- `attrs` — raw source JSON;
- `processed` — whether the current source version has been processed;
- `is_new`, `active`, images, and source-specific metadata.

This row is not the canonical product. It is input to the resolver.

### Parser candidate

The resolver produces `productresolver.Candidate`. It contains normalized, typed values such as:

- product and source identity;
- Eurocode facts;
- product kind and exact Eurocode glass type;
- brand, supplier, class, dimensions, colors, steering position;
- features;
- typed feature-parameter values.

The parser-only candidate is saved as JSON in:

```text
product_parse_results.candidate_snapshot
```

This snapshot is immutable audit data. It is the baseline used when rebuilding an effective product after a manual override changes.

### Effective product

`public.products` contains the current effective product:

```text
parser candidate + manual field overrides + manual feature overrides
+ manual feature-parameter overrides
```

Application queries and normal product detail pages read this effective row.

## 2. Core `products` relation

The unique source key is:

```text
(product_source, product_source_code)
```

This allows one canonical product per source item.

### Source-controlled fields

These fields identify the source row and must not be changed through ordinary Product update:

| Field | Meaning |
|---|---|
| `product_source` | Source discriminator, currently `agc_catalogue` |
| `product_source_code` | Stable source-side identity, AGC code for AGC products |
| `article_num` | Source article number |
| `created_at`, `updated_at` | Audit timestamps |

`eurocode` is also excluded from ordinary Product update. It has a dedicated operation because changing it must archive the previous value and reparse Eurocode-derived fields.

The effective value remains in `products.eurocode`. Manual ownership is stored separately in `product_eurocode_overrides`; source parsing checks that table before invoking the resolver. Consequently, later AGC imports may refresh descriptions, dimensions, and other source data without reclaiming the Eurocode from the user.

### Parser-owned, overrideable fields

These fields are resolved by parsing but can be changed manually. A manual change creates or updates a row in `product_field_overrides`.

| Field | Meaning |
|---|---|
| `product_class` | JSON array of available classes and selected class |
| `product_brand_id` | Resolved product manufacturer |
| `original_product_brand_id` | Original glass manufacturer for this fitment |
| `supplier_id` | Supplier |
| `description` | Effective product description |
| `product_kind_id` | Windshield, rear, side, fitting, etc. |
| `eurocode_glass_type_code` | Exact fifth-character Eurocode glass type, for example `A` |
| `glass_manufacturing_type_code` | Laminated, tempered, etc. |
| `glass_mount_type_code` | Bonded or other mount type |
| `product_width`, `product_height`, `product_weight` | Dimensions and weight |
| `vehicle_steering_position_code` | Left/right steering position |
| `glass_property` | PostgreSQL enum array: athermal, solar_control (детермальное), acoustic, HUD, hydrophobic |
| `glass_color_id` | Glass color catalogue row (`glass_colors.id`) |
| `sun_strip_color_id` | FK to the scoped sun-strip color catalogue row |
| `source_tech_data` | Source technical data text |
| `source_features` | Source options text |
| `eurocode_features` | Parsed Eurocode option letters/text |
| `glass_change_code` | Glass change catalogue code |
| `sens_camera_window` | Sensor/camera window flag |

### Feature presence

`products.features` is a JSON array:

```json
[
    {
        "glass_feature_code": "rain_sensor",
        "value": true,
        "eurocode_option_codes": ["M"]
    },
    {
        "glass_feature_code": "adas_camera",
        "value": true,
        "eurocode_option_codes": ["P", "C"]
    }
]
```

It answers:

> Which high-level features are present, what is the feature's base value, and which actual Eurocode option characters produced the parsed feature?

`eurocode_option_codes` is provenance for this product. It is preserved in source order and can contain more than one character. A manually added feature uses an empty array because the application must not invent Eurocode evidence.

It does not carry the full typed detail for camera shape, calibration, sensor shape, and similar parameters. Those values are normalized in `product_feature_parameter_values`.

### User-maintained fields and original numbers

The ordinary effective-product fields that do not create parser overrides include:

| Field | Meaning |
|---|---|
| `processing_comment` | User processing note |
| `is_active` | Product availability in normal selection |

Original OEM article numbers are no longer stored as parallel arrays on `products`. They are normalized into `product_original_numbers`. Each row persists both the simplified user-entered article and the vehicle-brand-formatted representation used by downstream marketplace/card generation. The formatted value is server-calculated and read-only to clients. `products_list.primary_original_num` remains a derived list/view field selected from this relation; it is not a `products` column.

## 3. Product-related tables by responsibility

### Current effective data

| Relation | Responsibility |
|---|---|
| `products` | Current effective product |
| `product_images` | Product images and previews |
| `product_feature_parameter_values` | Current effective typed feature-parameter values |
| `product_brand_articles` | Manufacturer-specific article numbers and placeholders |
| `product_original_numbers` | Simplified and persisted formatted OEM article numbers for products |
| `vehicle_brand_original_number_format_rules` | Vehicle-brand regex/replacement rules used when formatting OEM article numbers |

### Source and parsing audit

| Relation | Responsibility |
|---|---|
| `products_agc` | Raw AGC source row |
| `product_parse_results` | Immutable parse attempts and source/candidate snapshots |
| `product_parse_issues` | Structured issues belonging to one parse attempt |
| `product_parse_current_summary` | Current attempt counters by source row |
| `product_parse_current_issues` | Open issues from current attempts |
| `product_eurocode_history` | Chronological previous effective Eurocodes after explicit user replacement |
| `product_eurocode_overrides` | Active manual Eurocode input applied before parsing |

### Manual decisions

| Relation | Responsibility |
|---|---|
| `product_eurocode_overrides` | Pre-parse ownership of the effective Eurocode |
| `product_field_overrides` | One post-parse manual value per scalar/structured product field |
| `product_feature_overrides` | Add, replace, or suppress a high-level feature |
| `product_feature_parameter_overrides` | Set or suppress a typed feature parameter |

### Feature definitions

| Relation | Responsibility |
|---|---|
| `glass_features` | High-level feature catalogue and summary ordering |
| `glass_feature_parameters` | Typed subordinate parameter definitions |
| `glass_feature_parameter_features` | Which feature makes a parameter applicable |
| `glass_feature_parameter_values` | Editable catalogue values for catalogue parameters |
| `glass_feature_panels` | Ordered headers for the compact **Стёкла** option panels |
| `glass_feature_panel_items` | Fixed feature/parameter/static rows inside those panels, including the Excel display code in `eurocode_option_code` |
| `glass_feature_panel_items_list` | Read-only panel layout projection used by the frontend |

### Product and reference catalogues

| Relation | Responsibility |
|---|---|
| `product_brands` | Glass manufacturers/brands and their product brand group |
| `product_brand_groups` | Brand groups used to select group-specific glass-color descriptions |
| `product_classes` | Product quality/class codes and `summary_sort_order` for subgroup summary rows |
| `suppliers` | Suppliers |
| `product_kinds` | Windshield, rear, side, fitting, etc. |
| `eurocode_glass_types` | Exact Eurocode fifth-character definitions and product-kind mapping |
| `glass_manufacturing_types` | Laminated/tempered manufacturing type |
| `glass_mount_types` | Mount type |
| `vehicle_steering_positions` | Steering position |
| `glass_colors` | Glass-color catalogue with technical `id`; unique by `(code, product_group_id, eurocode_glass_type_code)` and scoped by product brand group + Eurocode glass type |
| `sun_strip_colors` | Sun-strip color, including compact `name_short` summary text |
| `glass_changes` | Glass change catalogue |
| `vehicle_group_glass_summary_columns` | Editable summary column codes, labels, order, and condition eligibility |
| `vehicle_group_variant_glass_summary_annotations` | Selected subgroup-summary columns and their saved condition, differences, and features text |
| `product_vehicle_group_variants` | Current effective subgroup applicability per product binding |
| `product_vehicle_group_bodies` | Current effective body applicability per product binding |

### Manufacturer and original-number support

| Relation | Responsibility |
|---|---|
| `original_manufactures` | Lookup from an original article number to original product brand |
| `product_brand_articles` | Article number for a product at a particular glass manufacturer |

`product_brand_articles.source` separates ownership:

- `parsed` — parser-managed and may be rebuilt;
- `manual` — user-managed and must survive reparsing.

A `NULL` article number is an intentional placeholder for later manual entry.

## 4. Features and feature parameters

The model has two levels.

```text
feature: adas_camera
    parameter: camera_count = 2
    parameter: camera_shape = small_trapezoid
    parameter: camera_calibration = static_dynamic
```

### High-level feature catalogue

`glass_features` contains:

- stable `code`;
- short and full names;
- description;
- `summary_section`;
- `summary_sort_order`.

The summary metadata is used to build stable technical summaries. The GUI must not depend on the order of elements inside `products.features`.

Eurocode option-to-feature semantics are version-controlled in `internal/productresolver/feature_rules.go`; see [Eurocode feature parsing](eurocode-feature-parsing.md). The database does not contain editable parser rules.

The spreadsheet-like Vehicle Group → **Стёкла** arrangement is separate presentation metadata in `glass_feature_panels` and `glass_feature_panel_items`; see [Glass feature panels](glass-feature-panels.md).

### Parameter definitions

`glass_feature_parameters` defines how a parameter behaves:

- `value_type`: `catalogue`, `integer`, `boolean`, or `text`;
- `allows_multiple`;
- `is_always_applicable` for parameters such as connector state that do not depend on a selected feature;
- optional integer bounds;
- display order and active state.

Examples:

| Parameter | Type | Multiple |
|---|---|---:|
| `light_sensor_arrangement` | catalogue | no |
| `sensor_shape` | catalogue | no |
| `camera_count` | integer, minimum 1 | no |
| `camera_shape` | catalogue | no |
| `camera_calibration` | catalogue | no |
| `connector_type` | catalogue | no; always applicable |

`camera_calibration.static_dynamic` is one catalogue value, not two selected values.

### Parameter applicability

`glass_feature_parameter_features` links a parameter to the feature or features that make it applicable.

`is_required` has an additional meaning for the Vehicle Group → **Стёкла** workflow. When a selected product feature has a required mapping, the corresponding effective parameter must contain a value before the product can be distributed.

For example:

```text
camera_shape -> adas_camera
sensor_shape -> rain_sensor
sensor_shape -> light_sensor
silkscreen_window_mount -> humidity_sensor
```

A product cannot store or override a feature-owned parameter unless one of its effective features makes that parameter applicable. A parameter with `is_always_applicable = true` can be stored independently of product features.
Both persistence guards—`product_feature_parameter_value_validate()` for effective rows and `product_feature_parameter_override_validate()` for manual overrides—apply the same rule. This prevents the service and database from disagreeing for always-applicable parameters such as `connector_type`.

The function `product_missing_required_feature_parameter_codes(product_id)` returns the required applicable parameter codes whose effective values are missing. Catalogue parameters require at least one selected catalogue value; integer and boolean parameters require a non-NULL scalar; text parameters require non-empty text.

### Catalogue parameter values

`glass_feature_parameter_values` stores values such as:

- sensor shapes;
- option mount types;
- moulding types;
- camera shapes;
- camera calibration types.

Each value contains:

- stable code;
- short name;
- full name;
- full description for product cards;
- sort order;
- active state.

### Effective parameter values

`product_feature_parameter_values` is normalized current state. One row represents one selected catalogue value or one scalar value.

The table stores exactly one value family per row:

- `catalogue_value_id`;
- `integer_value`;
- `boolean_value`;
- `text_value`.

`source` says whether the effective value is `parsed` or `manual`.

Database triggers validate:

- parameter existence and active state;
- feature applicability;
- value type;
- catalogue ownership;
- active catalogue values for parsed data;
- integer bounds;
- single-value versus multi-value cardinality.

## 5. Product read projections

### `products_list`

This is the Product collection projection. It enriches identifiers with reference descriptions and source links. Product detail/create/update continue to use `products`.

Use it for normal product collections, not as a persistence target.

### `products_agc_list`

This is the AGC source collection enriched with current parser status and open issue counters.

It is still a source-row view, not a product view.

### `vehicle_group_glass_products_list`

This is the **Стёкла** candidate projection. It returns only:

- active products;
- whose first four Eurocode characters match the selected vehicle group;
- that are not already bound to that vehicle group.

It also builds `technical_data_summary` using backend-defined feature ordering and exposes `has_missing_required_parameters` for the persistent `?` marker in the collapsed product card.

## 6. Images

`product_images` owns product images. The row stores:

- product ID;
- order;
- original name;
- storage and preview paths;
- content type, size, dimensions;
- metadata and timestamps.

Images are deleted automatically when their product is deleted.

## 7. Quick lookup: where should a change be stored?

| Requirement | Relation or operation |
|---|---|
| Change effective supplier | Product update; creates `product_field_overrides` |
| Remove a parser-detected feature | `product_feature_overrides.is_removed = true` through service |
| Add a manual feature | `product_feature_overrides` through service |
| Change camera calibration | Product feature-parameter endpoint; creates `product_feature_parameter_overrides` |
| Reset camera calibration to parser value | Delete/reset parameter override |
| Add a new camera shape option | `glass_feature_parameter_values` |
| Define a new high-level option | `glass_features` |
| Define which feature uses a parameter | `glass_feature_parameter_features` |
| Change the compact panel row or label | `glass_feature_panels` / `glass_feature_panel_items` through a migration |
| Add or change Eurocode feature semantics | `internal/productresolver/feature_rules.go` plus tests and parser-version update |
| Change Eurocode persistently | Dedicated `/products/{id}/eurocode` operation; writes `product_eurocode_overrides` before reparsing |
| Show alternative Eurocodes | `GET /products/{id}` field `eurocode_alternatives`, derived from `product_eurocode_history` |
| Review a parse attempt | `product_parse_results` and `product_parse_issues` |
| Add an article for another manufacturer | `product_brand_articles`, manual source |
| Bind products to a vehicle group | Vehicle-group `distribute` operation |

## 8. Write safety rules

Do not write parser-owned columns in `products` directly from new services.

Use the existing service paths so that:

1. the manual decision is persisted as an override;
2. the latest parser-only candidate is loaded;
3. all overrides are re-applied;
4. the effective product and effective parameter rows are rebuilt.

Direct SQL updates can appear to work but will be overwritten by the next parse and will leave override state inconsistent.

The view also returns `processing_comment` and `has_missing_required_parameters` so the Vehicle Group Glasses card can render persistent `!` and `?` markers next to its expand/collapse control before product details are loaded. Feature iteration is guarded with `jsonb_typeof(...)='array'`; historical or imported non-array payloads are treated as having no selected features and cannot break the whole candidate collection with an HTTP 500 response.
