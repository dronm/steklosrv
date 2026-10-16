# Product parsing and overrides

This document explains how AGC data becomes a canonical product, how parse attempts and issues are stored, and how manual edits survive subsequent parsing.

## 1. End-to-end processing flow

```mermaid
sequenceDiagram
    participant AGC as products_agc
    participant S as ProductAgcService
    participant E as product_eurocode_overrides
    participant R as productresolver
    participant O as productoverride
    participant P as productstore
    participant A as productparse

    AGC->>S: changed source row / Process(agc_code)
    S->>S: find and lock existing product by source key
    opt active manual Eurocode override exists
        S->>E: load effective Eurocode
        E-->>S: manual Eurocode
        S->>S: keep RawEurocode, replace parser input Eurocode
    end
    S->>R: Resolve(effective normalized source)
    R-->>S: parser candidate + decisions + issues
    alt no blocking issues
        S->>O: Apply field, feature, and parameter overrides
        O-->>S: effective candidate
        S->>P: Upsert effective product
        P->>P: replace effective feature-parameter rows
        S->>P: sync parser-owned manufacturer articles
    end
    S->>A: Store immutable parse result and issues
    S->>AGC: processed = true
```

The entire source-item operation runs in one transaction.

## 2. Resolver responsibilities

`internal/productresolver` combines:

- normalized source data;
- Eurocode structural facts;
- database reference catalogues;
- version-controlled Eurocode feature rules from `internal/productresolver/feature_rules.go`;
- manufacturer/original-number rules;
- source description evidence;
- consistency validation.

It returns:

```text
Result
├── Facts
├── Product (parser-only Candidate)
├── Decisions
└── Issues
```

The resolver must not write the canonical product. It only decides what the parser candidate should be.

### Eurocode feature ownership

Option-to-feature interpretation is not runtime-configurable database data. The former `eurocode_feature_rules` table was removed because it represented only a partial rule set while contextual rules remained hardcoded elsewhere.

All feature rules now live in `internal/productresolver/feature_rules.go`. Direct rules use option and product-kind facts; overloaded characters also require source-description evidence. Every parsed feature preserves the contributing characters in `eurocode_option_codes`, which is stored in the candidate snapshot and effective `products.features` value.

See [Eurocode feature parsing](eurocode-feature-parsing.md) for the complete maintenance and testing rules.

## 3. Parse attempts

Each processing attempt creates one immutable `product_parse_results` row.

Important columns:

| Column | Meaning |
|---|---|
| `product_source`, `product_source_code` | Source identity |
| `product_id` | Canonical product if one exists or was stored |
| `status` | `success`, `warning`, `error`, or `skipped` |
| `is_current` | Current attempt for this source identity |
| `parser_version` | Parser implementation version |
| `source_snapshot` | Normalized source input used by this attempt |
| `candidate_snapshot` | Parser-only candidate before manual overrides |
| `created_at` | Attempt time |

Only one attempt per source identity is current. Older attempts remain audit history.

### Why the candidate snapshot matters

The candidate snapshot is the stable baseline used to reconstruct effective values after a manual edit.

Without it, the application could not distinguish:

- what the parser currently believes;
- what the user changed manually.

## 4. Structured parse issues

`product_parse_issues` stores one issue per attempt.

| Column | Meaning |
|---|---|
| `issue_key` | Unique stable key inside one attempt |
| `code` | Machine-readable issue category |
| `severity` | `warning` or `error` |
| `blocking` | Whether product persistence must be prevented |
| `field_code` | Primary GUI field to highlight |
| `related_field_codes` | Other fields participating in the problem |
| `message` | User-facing Russian message |
| `details` | Structured diagnostic JSON |
| `state` | `open`, `resolved`, or `ignored` |

### Status and blocking are different

- Any error issue makes the attempt status `error`.
- A blocking issue prevents the parser candidate from replacing the effective product.
- A non-blocking error still permits product persistence.

This is used for Eurocode/description consistency checks: the GUI can highlight `eurocode_features` or `description` in red, while the product remains available.

### Current issue projections

- `product_parse_current_summary` — current counters per source item;
- `product_parse_current_issues` — current open issues with field metadata.

## 5. Effective value precedence

The authoritative precedence is:

```text
parser-only candidate
    + field overrides
    + feature overrides
    + feature-parameter overrides
    = effective product
```

The override tables are sparse. They store only differences from the parser candidate.

## 6. Field overrides

`product_field_overrides` contains at most one row per:

```text
(product_id, field_name)
```

`value` is typed JSON. JSON `null` is a valid explicit override for nullable fields.

Example:

```text
product_id = 115
field_name = glass_mount_type_code
value = "bonded"
```

On reparse, the parser may produce another mount type, but the stored override wins.

### Product update behavior

`PATCH /products/{id}` uses `applyProductUpdateWithOverrides()`.

For each parser-owned field included in the request, the service:

1. validates and upserts the field override;
2. updates the effective `products` column;
3. marks that parser-owned state changed;
4. reloads the latest parser-only candidate;
5. reapplies all overrides;
6. upserts the complete effective product.

User-owned fields such as `processing_comment` and `original_brand` do not create
overrides. `original_brand` is nullable unrestricted text, independent of
`original_product_brand_id`: labels such as `AGC Automotive`, a vehicle-brand short
name, and other manually supplied text are valid. `PATCH /api/products/{id}` saves
this field when present, clears it for JSON `null`, and preserves it when omitted.
Parser upserts and Eurocode recalculation leave it unchanged. Product detail/list
and the VehicleGroup Glasses list expose the stored value as `original_brand`.

## 7. Feature overrides

`product_feature_overrides` contains at most one row per product and high-level feature.

It supports three operations:

### Replace a parser feature value

```text
is_removed = false
value = <manual JSON value>
```

### Add a feature absent from the parser candidate

The same shape is used. The feature is appended as a manual feature.

### Suppress a parser feature

```text
is_removed = true
value = NULL
```

When the parser detects the feature again, suppression still wins.

### Complete feature-list edits

`ReplaceFeatures()` compares the submitted effective list to the latest parser candidate and rebuilds a minimal override set:

- missing parsed feature → removal override;
- different parsed value → replacement override;
- extra feature → manual addition;
- identical feature → no override.

## 8. Feature-parameter overrides

High-level feature presence and parameter detail are separate.

Example:

```text
feature: adas_camera
parameter: camera_calibration = static_dynamic
```

`product_feature_parameter_overrides` contains at most one row per:

```text
(product_id, parameter_code)
```

### Set a value

`is_removed = false`, with typed JSON determined by the parameter definition:

- single catalogue → JSON string;
- multiple catalogue → JSON array of strings;
- integer → JSON integer;
- boolean → JSON Boolean;
- text → JSON string.

### Suppress a parser value

```text
is_removed = true
value = NULL
```

### Reset to parser value

Delete the override through:

```http
DELETE /products/{productID}/feature-parameters/{parameterCode}
```

The service then rebuilds `product_feature_parameter_values` from the latest parser candidate plus remaining overrides.

### Applicability

A parameter can only be stored if one of the product's effective features is linked through `glass_feature_parameter_features`.

If the owning feature is removed, its effective parameter values disappear. The manual override can remain so it can be restored if the feature becomes applicable again.

## 9. Effective feature-parameter storage

`product_feature_parameter_values` is rebuilt, not edited as an independent business object.

The rebuild process:

1. load current effective product feature codes;
2. load the latest non-blocking parser candidate, if present;
3. take its parsed parameter values;
4. apply parameter overrides;
5. validate definitions, catalogues, bounds, cardinality, and applicability;
6. replace the effective rows.

The table's `source` records whether the final value is parsed or manual.

## 10. Manual Eurocode replacement

Use:

```http
PATCH /products/{id}/eurocode
```

Eurocode is a parser input, so it is not stored in `product_field_overrides`. The active manual value is stored in `product_eurocode_overrides` and is applied before every future resolution.

The operation:

1. locks the product;
2. loads the current source row, preferring `products_agc.attrs` for AGC products;
3. preserves the source value in `RawEurocode` and substitutes only the effective parser input `Eurocode`;
4. resolves through the normal resolver;
5. rejects invalid or blocking results without writing history or an override;
6. stores the previous effective Eurocode in `product_eurocode_history` together with the user;
7. upserts the active row in `product_eurocode_overrides`;
8. applies the ordinary field, feature, and feature-parameter overrides after parsing;
9. updates all Eurocode-derived fields and effective parameter rows;
10. stores a normal parse attempt using parser version `eurocode-resolver-v5`.

`GET /products/{id}` returns `eurocode_alternatives`, an ordered unique array built from `product_eurocode_history`. The current effective Eurocode is excluded.

Ordinary Product update intentionally rejects the `eurocode` field.

## 11. Reparse scenarios

### Source data changes

The source is resolved again. If an active `product_eurocode_overrides` row exists, the source Eurocode remains in `source_snapshot.raw_eurocode`, while the manual value is placed in `source_snapshot.eurocode` and used by the resolver.

If there are no blocking issues:

- a new parser candidate is created from the effective Eurocode input;
- existing field, feature, and parameter overrides are applied;
- the effective product is replaced;
- a new current parse attempt is stored;
- automatic parsing does not append Eurocode history and does not replace the active manual Eurocode.

### Parsing has blocking issues

- a parse attempt and its issues are stored;
- the existing canonical product is not replaced;
- `product_id` may still point to the existing product;
- the failed candidate remains inspectable in the attempt snapshot where available.

### Unsupported glass type

The attempt is stored as `skipped` without candidate or issues, and the source row is marked processed.

## 12. Resetting manual decisions

Removing an override means “return ownership to the parser,” not “set the effective value to empty.”

After reset, the service rebuilds the effective product from the latest parser-only candidate plus all remaining overrides.

This distinction is important:

```text
explicit override to null != no override
```

- override value `null` — user explicitly wants the effective nullable field to be null;
- no override row — parser value should be used.

## 13. API map

### Product

```text
GET    /products
GET    /products/{id}
PATCH  /products/{id}
PATCH  /products/{id}/eurocode
GET    /products/{id}/override-state
```

### Parse history

```text
GET /product-parse-results
GET /product-parse-results/{id}
GET /product-parse-issues
GET /product-parse-issues/{id}
```

### Feature parameters

```text
GET    /products/{productID}/feature-parameters
PATCH  /products/{productID}/feature-parameters/{parameterCode}
DELETE /products/{productID}/feature-parameters/{parameterCode}
```

Administrative collections also expose field, feature, and feature-parameter override rows for inspection.

## 14. Developer rules

When adding a parser-owned product field:

1. add it to `models.Product` and resolver `Candidate`;
2. persist it in `productstore`;
3. add it to `ProductOverrideField`;
4. implement typed decode in `ApplyFieldValue()`;
5. implement direct effective-column assignment in `UpdateFieldColumn()`;
6. handle it in `applyProductUpdateWithOverrides()`;
7. add it to migration constraints for allowed override field names;
8. include it in override-state output and tests;
9. update this documentation.

When adding or changing a Eurocode feature rule:

1. change `internal/productresolver/feature_rules.go`;
2. add positive and negative tests, including exact `eurocode_option_codes`;
3. update the consistency validator when bidirectional source/Eurocode checking is required;
4. increment the parser version when stored candidate semantics change;
5. reparse affected source rows;
6. update [Eurocode feature parsing](eurocode-feature-parsing.md).

Do not store parser semantics in glass panel layout metadata.

When adding a feature parameter:

1. add the parameter definition;
2. map it to applicable features;
3. add catalogue values if required;
4. let the parser emit typed `ProductFeatureParameterResolvedValue` values;
5. do not embed an unvalidated ad hoc structure in `products.features`;
6. test parsed, manual, removed, reset, inactive, and invalid cases.
