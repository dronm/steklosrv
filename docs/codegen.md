# Code generation in Steklo

Steklo no longer contains its own generator implementation. CRUD generation is provided by the standalone Go module:

```text
github.com/dronm/codegen
```

The Steklo repository owns only:

```text
codegen.yaml
schema/*.yaml
generated .gen.* files
generated migration drafts
project-specific startup hooks and hand-written extensions
```

The shared generator repository owns the CLI, schema parser/validation, collision checks, and built-in Go/SQL/Vue templates.

## Tool dependency

Steklo pins the generator in `go.mod` as a Go tool dependency:

```go
tool github.com/dronm/codegen/cmd/codegen
```

The corresponding module requirement selects the generator version independently of other projects.

After publishing/tagging the standalone repository, update the pinned version with:

```bash
go get -tool github.com/dronm/codegen/cmd/codegen@v0.1.0
```

For simultaneous local development of Steklo and the generator, use a `go.work` file containing both modules rather than committing a local-path `replace` for the generator.

Example workspace layout:

```text
dronm-workspace/
	apps/
		steklo/
	tools/
		codegen/
	go.work
```

Example workspace file:

```go
go 1.25.0

use (
	./apps/steklo
	./tools/codegen
)
```

## Commands

From the backend root:

```bash
make codegen
make codegen-check
make codegen-validate
```

These map to:

```bash
go tool codegen generate
go tool codegen check
go tool codegen validate
```

`codegen-check` is the CI-safe drift check: it does not rewrite generated files.

## Project configuration

Steklo keeps committed generator configuration in [`../codegen.yaml`](../codegen.yaml).

Current behavior:

- active schemas: `./schema`;
- backend root: `.`;
- frontend root: `../front`;
- migrations: `./migrations`;
- backend generation: enabled;
- frontend generation: disabled by default;
- API test generation: enabled when requested by an object schema;
- generated registries: enabled;
- migration generation: enabled;
- templates: embedded in the standalone generator.

Relative paths are resolved from the directory containing `codegen.yaml`.

The historical `CODEGEN_*` environment variables are still supported by the standalone tool and override `codegen.yaml`, but committed project behavior should be expressed in `codegen.yaml`.

## Active schemas

Active object specifications live directly in:

```text
schema/
```

The generator does not recurse into subdirectories.

The complete schema language is documented in the standalone generator repository:

```text
docs/schema-reference.md
```

The Steklo repository should document only project-specific generator integration; shared schema semantics belong to `github.com/dronm/codegen`.

## Generated ownership

Generated source files use `.gen` in their names and are committed. Do not edit them manually.

Current backend integration points are already present:

`internal/httpapi/routes.go` calls:

```go
registerGeneratedRoutes(&api)
```

`cmd/steklo/regservices.go` calls:

```go
services.RegisterGeneratedServices()
```

The standalone generator rewrites the generated registry files but does not own those startup hook calls.

## Manual extensions

Do not create a hand-written file that takes ownership of the same generated base artifact. Use explicit extension filenames such as:

```text
internal/services/vehicleBrand_custom.go
internal/httpapi/vehicleBrand_actions.go
internal/models/vehicleBrand_extra.go
```

The generator also checks symbol, route, permission, and frontend ownership collisions before writing output.

## Migration from the old embedded generator

The old project-local directories have been removed:

```text
cmd/codegen/
templates/
```

The active schemas and already generated code remain in Steklo. Default templates now travel with the pinned generator version, eliminating the former risk of mixing a newer generator executable with stale copied templates.
