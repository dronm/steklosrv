# Steklo backend

Go backend for product import, Eurocode resolution, manual overrides, product catalogues, and vehicle-group glass distribution.

Implementation documentation is maintained in [`docs/`](docs/README.md).

CRUD code generation is provided by the standalone `github.com/dronm/codegen` tool pinned in `go.mod`; project configuration is in [`codegen.yaml`](codegen.yaml). See [`docs/codegen.md`](docs/codegen.md).

Key documents:

- [`docs/product-storage.md`](docs/product-storage.md) — canonical product storage and ownership;
- [`docs/product-parsing-overrides.md`](docs/product-parsing-overrides.md) — source processing, persistent pre-parse Eurocode ownership, parse attempts, issues, and post-parse override precedence;
- [`docs/eurocode-feature-parsing.md`](docs/eurocode-feature-parsing.md) — version-controlled Eurocode option-to-feature rules and provenance;
- [`docs/glass-feature-panels.md`](docs/glass-feature-panels.md) — compact **Стёкла** panel layout and presentation metadata;
- [`docs/vehicle-group-product-bindings.md`](docs/vehicle-group-product-bindings.md) — distribution and persistent bindings;
- [`docs/vehicle-group-glass-summary-catalogues.md`](docs/vehicle-group-glass-summary-catalogues.md) — editable class order, summary columns, and compact sun-strip labels.
- [`docs/vehicle-brand-editing.md`](docs/vehicle-brand-editing.md) — VehicleBrand country references and the embedded VehicleModel collection.
- [`docs/vehicle-group-photo-options.md`](docs/vehicle-group-photo-options.md) — Photo-tab options from distributed products, dependency review, and migration 160.

## Applying the corrected archive to an existing checkout

The corrected archive is a replacement tree. Extracting a ZIP over an existing checkout does not delete files that were removed by this change. Before building, remove the obsolete Eurocode-rule implementation:

```bash
rm -rf internal/eurocoderule
rm -f internal/httpapi/eurocodeFeatureRule.go
rm -f internal/models/eurocodeFeatureRule.go
rm -f internal/models/eurocodeFeatureRule_test.go
rm -f internal/services/eurocodeFeatureRule.go
```

The standalone cleanup script supplied with the delivery can clean both backend and frontend checkouts.
