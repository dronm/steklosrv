# Eurocode feature parsing

This document describes how Eurocode option characters become product features, where the rules live, and how the original option characters are preserved for diagnostics and the **Стёкла** user interface.

## 1. Ownership

Eurocode feature interpretation has one source of truth:

```text
internal/productresolver/feature_rules.go
```

The rules are version-controlled Go code. They are not editable database rows.

This is intentional. A parser rule changes the meaning of source data and therefore must be:

- reviewed together with the implementation;
- covered by unit tests;
- tied to a deployed parser version;
- visible in Git history;
- applied consistently to every source item.

The former `eurocode_feature_rules` table represented only one direct mapping while most real rules remained in Go. Migration `000109_glass_feature_panel_layout` removes that partial rule engine, its CRUD service, permissions, route, and menu entry. The rule-table removal introduced `eurocode-resolver-v3`. Migration `000116_product_eurocode_overrides` advances the active parser identifier to `eurocode-resolver-v4`, because source snapshots can now preserve the raw supplier Eurocode while resolving a persistent manual effective Eurocode. Migrations `000117_glass_property_solar_control` and `000118_normalize_thermal_glass_properties` advance it to `eurocode-resolver-v5`, because атермальное and детермальное source properties are now stored as distinct enum values and existing parser-owned rows are normalized from `source_features`.

## 2. Resolver pipeline

The relevant part of product resolution is:

```text
raw source Eurocode
    ↓ optional product_eurocode_overrides input substitution
effective Eurocode
    ↓ eurocode.Decoder
structural Facts and typed Tokens
    ↓ productresolver.deriveEurocodeFeatures
version-controlled feature rules
    ↓ productresolver.resolveFeatures
Candidate.Features + Decisions
    ↓ productstore
products.features + parse snapshots
```

The decoder is responsible for Eurocode structure: product kind, option tokens, colors, sun-strip code, change code, and other positional facts.

The feature rule layer is responsible for semantic interpretation of option tokens.

## 3. Direct and evidence-based rules

A direct rule needs only an option token and, where required, product kind.

Example:

```text
P + windshield → silkscreen_windows
I              → universal_mount
```

An evidence-based rule also requires matching source text. This prevents an overloaded Eurocode character from being interpreted unconditionally.

Examples:

```text
M or P + rain-sensor wording    → rain_sensor
O      + humidity wording       → humidity_sensor
C or P + camera wording         → adas_camera
H      + wiper-heating wording  → wiper_heat
H      + full-heating wording   → full_heat_wire
K      + film/coating wording   → full_heat_film
```

The current rules are declared in `eurocodeFeatureRules`. Each rule contains:

- target `FeatureCode`;
- accepted `OptionCodes`;
- optional allowed `ProductKinds`;
- optional source-text fragments in `EvidenceAny`;
- a human-readable rule description stored in parser decisions.

## 4. Why rules are not stored in the database

The same option character can have different meanings depending on context. For example, `P` can participate in windows, rain-sensor, and camera interpretation, while `H` can describe different heating features.

A complete database rule engine would need compound conditions, text evidence, negative conditions, ordering, conflicts, and versioning. The removed table did not support those semantics and created two competing sources of truth.

Database catalogues remain appropriate for reference data and presentation metadata. Parser semantics remain in Go.

## 5. Thermal properties from the source properties field

Thermal protection is resolved from the supplier **properties/options** field (`productsource.Product.Options`), not from the description, color name, or technical-data text:

```text
properties contain "атерм"  → glass_property += athermal
properties contain "детерм" → glass_property += solar_control
```

The two values are independent. When both terms are present, both enum values are stored. The database, Go model, API schema, and frontend therefore expose separate **Атермальное** and **Детермальное** values.

The internal code `solar_control` is retained for determal glass because the existing `glass_features` catalogue already uses that stable code for **детермальное остекление**. Migration `000118` applies the same rule to existing rows and skips products with an explicit `glass_property` field override.

## 6. Preserving actual option characters

Every resolved high-level feature can carry the exact option characters that produced it:

```json
{
  "glass_feature_code": "rain_sensor",
  "value": true,
  "eurocode_option_codes": ["M"]
}
```

If several matching characters contributed to the same feature, all unique characters are preserved in source order:

```json
{
  "glass_feature_code": "adas_camera",
  "value": true,
  "eurocode_option_codes": ["P", "C"]
}
```

This array is product-level provenance. It is not a definition of every possible code for the feature.

A manually added feature has an empty array because the application must not invent Eurocode evidence:

```json
{
  "glass_feature_code": "light_sensor",
  "value": true,
  "eurocode_option_codes": []
}
```

The frontend must preserve this field on every read-modify-write cycle. Removing an unrelated feature or changing another value must not erase parser provenance.

### Product provenance versus the Excel panel legend

The compact **Стёкла** panels do not derive their visible code cells from this provenance array. Migration `000110_glass_feature_panel_eurocode_codes` adds `glass_feature_panel_items.eurocode_option_code`, which stores the fixed legend from the reference workbook:

```text
P окна в шёлке
M датчик дождя
V VIN-окно
I крепёж
W доп. обор-ие
Z капсуляция
```

This separation is required because a parser feature can be inferred from contextual or combined evidence, while the panel must retain the stable Excel layout. The fixed panel code is presentation metadata; it must never be read as a parser rule. Actual source codes remain in `products.features[*].eurocode_option_codes` and are available for diagnostics and tooltips.

## 7. Decisions and consistency issues

For every resolved feature, `resolveFeatures()` adds a parser decision containing:

- field path such as `features.rain_sensor`;
- decision source (`eurocode` or `combined_rule`);
- rule description;
- resolved value;
- evidence such as `option:M`;
- confidence.

Feature resolution and consistency validation are related but separate:

- feature rules decide what the candidate contains;
- `validateEurocodeConsistency()` reports mismatches between source wording and Eurocode options.

A non-blocking consistency error can highlight the affected fields while still allowing the effective product to be stored.

## 8. Adding or changing a rule

When a new Eurocode rule is required:

1. confirm the option character and contextual evidence from authoritative catalogue examples;
2. add or modify a rule in `internal/productresolver/feature_rules.go`;
3. preserve all contributing option codes through `matchingOptionCodes()`;
4. add positive and negative unit tests;
5. update the consistency validator when the same relationship must be checked in both directions;
6. update this document;
7. increment the parser version when the change alters stored candidate semantics;
8. reparse affected source products.

Do not add a parser rule to the panel-layout tables. Those tables control only where and how an already resolved feature is displayed.

## 9. Test expectations

At minimum, tests must cover:

- the expected feature is produced;
- the exact `eurocode_option_codes` array is preserved;
- contextual evidence is required where declared;
- product-kind restrictions are enforced;
- multiple matching option characters are deduplicated without losing order;
- overloaded characters do not produce unrelated features.
