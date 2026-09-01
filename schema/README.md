# Active code-generator schemas

Place active `*.yaml` or `*.yml` object specifications directly in this directory.

Steklo uses the standalone generator declared as a Go tool dependency in the backend `go.mod`.

Run from the backend root:

```bash
make codegen
make codegen-check
make codegen-validate
```

The generator does not recurse into schema subdirectories. Keep only active project schemas here; shared examples and the full schema reference belong to the standalone `github.com/dronm/codegen` repository.

Project-specific integration is documented in:

```text
docs/codegen.md
```
