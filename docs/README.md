# Steklo backend documentation

This directory contains implementation-oriented documentation for the backend.

## Development infrastructure

1. [Code generation](codegen.md) — standalone generator tool dependency, `codegen.yaml`, commands, schema ownership, and generated registry integration.

## Product domain

1. [Product storage](product-storage.md) — the product data model, table ownership, catalogues, features, parameter values, and read projections.
2. [Product parsing and overrides](product-parsing-overrides.md) — AGC processing, Eurocode resolution, parse attempts, issues, manual overrides, and reparse behavior.
3. [Eurocode feature parsing](eurocode-feature-parsing.md) — the version-controlled option-to-feature rules, contextual evidence, and actual option-code provenance.
4. [Glass feature panels](glass-feature-panels.md) — presentation metadata and the compact six-column **Стёкла** layout.
5. [Vehicle-group product bindings](vehicle-group-product-bindings.md) — the **Стёкла** workflow, transient selections, distribution snapshots, and persistent product bindings.
6. [Vehicle-group glass summary catalogues](vehicle-group-glass-summary-catalogues.md) — product-class ordering, editable summary columns, and compact sun-strip names.
7. [Vehicle-group subgroup glass summary](vehicle-group-glass-summary.md) — calculated class rows, selected-column conditions, effective per-product applicability, and subgroup-only removal.
8. [Product binding and marketplace text generation](product-binding-marketplace-text-generation.md) — analogue-group propagation, offer activation rules, immutable template revisions, and workbook-driven applicability/options generation.
9. [Marketplace card generation: Avito example](marketplace-card-generation-avito.md) — exact template execution order, detailed applicability and options rules, draft layout, and the current empty-title limitation.

## Vehicle domain

1. [Vehicle brand and model editing](vehicle-brand-editing.md) — canonical country references, VehicleBrand form bindings, and the embedded VehicleModel collection.
2. [Vehicle-group body analogues](vehicle-group-body-analogues.md) — server-calculated subgroup analogue footers and expanded vehicle descriptions for the **Кузова** tab.
3. [Vehicle-group photo rendering](vehicle-group-photo-rendering.md) — photo-bank templates, main-photo text layout, configurable car-photo frames and Python deployment.
4. [Vehicle-group common photos](vehicle-group-common-photos.md) — shared option/interior slots, automatic AGC R/O sources, local upload previews and migration 155.
5. [Vehicle-group AGC photo usage](vehicle-group-photo-agc-usage.md) — selected-carousel used/available summary, persistent source attribution and migration 156.
6. [Predefined vehicle-group photo templates](vehicle-group-predefined-photo-templates.md) — server-resolved main/logo artwork, logo checkboxes and migration 157.
7. [Vehicle photo storage](vehicle-group-vehicle-photos-migration.md) — expanded Bodies analogue vehicles, group/body slot identity, renamed API and migration 158.
8. [Equipment and manufacturer photos](vehicle-group-equipment-photos.md) — equipment collages, selected captions, exact manufacturer-bank lookup and migration 159.
9. [Photo options from distributed products](vehicle-group-photo-options.md) — canonical option context, supporting product counts, dependency review and migration 160.

## Mental model

The product domain has three data layers:

```text
raw source data
    ↓ apply persistent Eurocode input override, if present
normalize and parse
    ↓ preserve immutable parser attempt
apply field, feature, and parameter overrides
effective canonical product
```

The most important rule is:

> `public.products` stores the current effective product, not a parser-only result.

A parser-only result is preserved in `product_parse_results.candidate_snapshot`. Manual decisions are stored separately in override tables and are re-applied whenever the source product or Eurocode is parsed again.

## Documentation maintenance

Update these documents whenever a migration changes one of the following:

- the `products` relation;
- parsing snapshots or issue semantics;
- override ownership or precedence;
- `glass_features`, feature-parameter catalogues, or glass panel metadata;
- Eurocode option-to-feature parsing semantics;
- product-to-vehicle-group distribution tables;
- marketplace template revisions and generated drafts/cards;
- vehicle-group subgroup/body analogue calculation rules;
- product-domain routes or permissions.

The current documentation reflects the backend through migration `000143_texts_workbook_applicability_options`, including persistent pre-parse Eurocode ownership, separate athermal/determal properties, required glass-parameter validation, the canonical VehicleBrand country reference, editable glass catalogues, effective product applicability, subgroup glass summaries, server-calculated body analogues, analogue offer binding, immutable card-template revisions, detailed applicability, conditional factory-option paragraphs, and marketplace draft generation. Red/deferred workbook rules remain excluded from migration `000143`; the pre-existing base/technical sun-strip behavior from migration `000142` is retained as a documented legacy color discrepancy.
