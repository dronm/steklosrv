# Active code-generator schemas

Place active `*.yaml` or `*.yml` object specifications directly in this directory.

`cmd/codegen` does not recurse into subdirectories, so `schema/examples/` contains safe reference specifications that are not generated automatically. With no top-level YAML files, the generated route and service registries remain empty.

Start with:

```text
schema/examples/vehicle_brands.yaml
```

The example includes backend CRUD, permissions, application-route and menu metadata, plus an opt-in frontend scaffold using the current Steklo TypeScript, Valibot, PrimeVue, router, and locale conventions.

Full documentation:

```text
docs/codegen.md
```
