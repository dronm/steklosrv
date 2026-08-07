# Steklo CRUD code generator

`cmd/codegen` generates the repetitive database-backed CRUD layer in the shape currently used by the Steklo backend.

It is intended for ordinary reference tables and administrative entities. It generates a coherent unit:

```text
YAML object specification
	↓
PostgreSQL migration draft
	↓
Go model and key model
	↓
Go CRUD service
	↓
HTTP routes and binders
	↓
permission rows and role grants
	↓
optional application-route and main-menu rows
	↓
optional API integration test
```

The generator is not a domain-logic generator. AGC parsing, Eurocode resolution, product reconciliation, manual overrides, image processing, and other transactional workflows must remain hand-written.

---

## 1. Generated ownership

Generated files use `.gen` in their names and must not be edited manually:

```text
internal/models/<object>.gen.go
internal/services/<object>.gen.go
internal/httpapi/<object>.gen.go
internal/apitest/<object>_test.gen.go
internal/httpapi/routes_gen.go
internal/services/services_gen.go
migrations/<sequence>_<name>.up.sql
migrations/<sequence>_<name>.down.sql
```

Frontend generation is available but disabled by default. It follows the current Steklo Vue 3/TypeScript/Valibot/PrimeVue structure:

```text
<frontend>/src/types/<object>.gen.ts
<frontend>/src/schemas/<object>.gen.ts
<frontend>/src/api/<object>.gen.ts
<frontend>/src/composables/schemas/use<Object>Schemas.gen.ts
<frontend>/src/components/<object>/<Object>Form.gen.vue
<frontend>/src/views/<object>/<Object>List.gen.vue
<frontend>/src/views/<object>/<Object>EditPage.gen.vue
<frontend>/src/router/routeManifest.gen.ts
<frontend>/src/locales/ru.gen.json
```

A separate list projection receives its own modules, matching the hand-written `Product`/`ProductList` convention:

```text
<frontend>/src/types/<list-model>.gen.ts
<frontend>/src/schemas/<list-model>.gen.ts
```

The YAML files in `CODEGEN_SCHEMA_DIR` are the source of truth for generated registration. Removing a YAML file removes its route/service call from the generated registry on the next run, but does not delete stale generated files.

### Manual extensions

Do not create a hand-written file with the same base name as a generated entity:

```text
internal/services/vehicleBrand.go       # reserved by an existing manual entity
internal/services/vehicleBrand.gen.go   # generated entity
```

Use an explicit extension suffix instead:

```text
internal/services/vehicleBrand_custom.go
internal/httpapi/vehicleBrand_actions.go
internal/models/vehicleBrand_extra.go
```

By default, generation refuses to run when any of these manual files already exists:

```text
internal/models/<object>.go
internal/services/<object>.go
internal/httpapi/<object>.go
```

This prevents duplicate model, service, and route declarations. `CODEGEN_ALLOW_MANUAL_COLLISIONS=true` disables the guard and should only be used during a deliberate ownership migration.

The guard is not limited to matching filenames. Before writing backend output, the generator parses hand-written Go files and rejects collisions with:

- model, key, list-projection, and update-request type names;
- service types, constructors, registration functions, and `MustRegisterService` names;
- HTTP helper/route function names;
- HTTP method/path pairs;
- `WithName` route names;
- `WithPermission` permission names.

Generated `.gen.go` files are excluded from this manual-symbol scan.

---

## 2. Integration already present in Steklo

Generated routes are called from `internal/httpapi/routes.go`:

```go
registerGeneratedRoutes(&api)
```

Generated services are called from `cmd/steklo/regservices.go`:

```go
services.RegisterGeneratedServices()
```

The generator rewrites only the two generated registries:

```text
internal/httpapi/routes_gen.go
internal/services/services_gen.go
```

No additional startup edits are required for a new generated object.

---

## 3. Running the generator

The repository defaults are sufficient for a normal backend-only run. The Go module path is read from `go.mod` when `CODEGEN_GO_MODULE` is not set.

Copy the configuration template only when local overrides are needed:

```bash
cp .env.codegen.example .env.codegen
```

Put active specifications directly in `schema/`. Files under `schema/examples/` are documentation and are not processed. An empty active schema directory is valid and produces empty generated route/service registries.

Each file must contain exactly one YAML document. Unknown properties are rejected, including misspelled nested field, permission, menu, and migration properties.

Run from the backend repository root:

```bash
go run ./cmd/codegen
```

Verify committed generated files without rewriting them:

```bash
CODEGEN_CHECK=true go run ./cmd/codegen
```

`CODEGEN_CHECK=true` fails when a target is missing or differs from the current templates/specifications. It also requires the expected migration pair to exist.

---

## 4. Configuration

The generator loads values in this order:

```text
.env
.env.codegen
process environment
```

Later sources override earlier sources. This lets `.env` provide repository defaults, `.env.codegen` provide generator-specific local settings, and the process environment override both in CI.

| Variable | Default | Purpose |
|---|---|---|
| `CODEGEN_SCHEMA_DIR` | `./schema` | Active YAML specifications. |
| `CODEGEN_TEMPLATE_DIR` | `./templates` | Go, SQL, and TypeScript templates. |
| `CODEGEN_SERVER_ROOT` | `.` | Steklo backend root. |
| `CODEGEN_FRONTEND_ROOT` | `../front` | Frontend root when frontend output is enabled. |
| `CODEGEN_MIGRATIONS_DIR` | `./migrations` | Numbered migration directory. |
| `CODEGEN_GO_MODULE` | module from `<server-root>/go.mod` | Backend module path override. |
| `CODEGEN_BACKEND_ENABLED` | `true` | Generate models, services, and HTTP routes. |
| `CODEGEN_FRONTEND_ENABLED` | `false` | Generate Steklo TypeScript, Valibot, CRUD API, and optional page/form scaffolding. |
| `CODEGEN_APITEST_ENABLED` | `true` | Permit API test generation when `test.enabled` is true. |
| `CODEGEN_REGISTRIES_ENABLED` | `true` | Rewrite generated route/service registries. |
| `CODEGEN_MIGRATIONS_ENABLED` | `true` | Generate a migration pair when the object enables it. |
| `CODEGEN_CHECK` | `false` | Compare output with committed files without writing. |
| `CODEGEN_ALLOW_MANUAL_COLLISIONS` | `false` | Allow generated objects to overlap manual base filenames. |
| `CODEGEN_MIGRATIONS_OVERWRITE` | `false` | Rewrite an existing matching migration pair. Use only for an uncommitted draft. |
| `CODEGEN_MIGRATION_CREATE_MODE` | `internal` | `internal` allocates the next sequence; `external` calls `migrate create`. |
| `CODEGEN_MIGRATION_SEQUENCE_WIDTH` | `6` | Width of internally allocated migration numbers. |
| `CODEGEN_MIGRATION_CREATE_EXT` | `sql` | Migration extension. |
| `CODEGEN_MIGRATION_CREATE_BIN` | `migrate` | External migration executable. |
| `CODEGEN_MIGRATION_CREATE_SEQ` | `true` | Pass `-seq` in external mode. |
| `CODEGEN_GO_JSON_TAG` | `json` | JSON model tag name. |
| `CODEGEN_GO_FILTER_TAG` | `f` | Collection filter tag name. |

Invalid Boolean and integer settings are rejected rather than silently ignored.

---

## 5. Current generated backend shape

The templates follow the current hand-written Steklo conventions.

### 5.1 Model

A normal identity-key model is generated as:

```go
const productBrandRelation = "public.product_brands"

type ProductBrand struct {
	ID        int       `json:"id" primaryKey:"true" srvCalc:"true"`
	Code      string    `json:"code" required:"true" maxLen:"50"`
	IsActive bool      `json:"is_active" required:"true"`
	CreatedAt time.Time `json:"created_at" srvCalc:"true"`
	UpdatedAt time.Time `json:"updated_at" srvCalc:"true"`
}

func (m ProductBrand) Relation() string {
	return productBrandRelation
}

func (m ProductBrand) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductBrandKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductBrandKey) Relation() string {
	return productBrandRelation
}
```

Supported current tags are:

| YAML property | Go tag |
|---|---|
| `primaryKey: true` | `primaryKey:"true"` |
| `required: true` | `required:"true"` |
| `serverGenerated`, `autoIncrement`, `srvCalc`, or `readOnly` | `srvCalc:"true"` |
| `enum: <name>` | `enum:"<name>"` |
| `maxLen: <n>` | `maxLen:"<n>"` |
| `filter: <expression>` | `f:"<expression>"` |

Legacy generator tags such as `dbRequired` and `dateType` are accepted in old schemas where relevant to SQL/type mapping but are not emitted as modelbind tags.

### 5.2 Service

Generated services use:

```go
type ProductBrandService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}
```

They register through `webapp.MustRegisterService`, optionally with `webapp.WithCRUDNotifications()`.

Each generated method:

1. checks the session when `sessionRequired` is enabled;
2. checks `ds.Provider` availability;
3. validates path/key values;
4. uses `webapp.InsertModelInput`, `UpdateModelInput`, `DeleteModel`, `FetchModel`, or `FetchCollectionModel`;
5. maps zero affected rows or `ds.ErrNoRows` to `webapp.NotFound`;
6. wraps infrastructure errors with object/action context.

The generated CRUD layer uses `ds/v4` and `webapp` abstractions. It does not introduce direct `pgx` use.

### 5.3 HTTP API

Routes follow the current naming contract:

```text
POST   /objects       <prefix>.create
GET    /objects       <prefix>.list
GET    /objects/{id}  <prefix>.detail
PATCH  /objects/{id}  <prefix>.update
DELETE /objects/{id}  <prefix>.delete
```

Each route receives:

```go
webapp.WithName("productBrand.list")
webapp.WithPermission("productBrand.list")
webapp.WithService("ProductBrand", "List")
```

Single keys use the standard webapp path/update binders. Composite keys receive generated explicit binders that:

- read every path value;
- validate missing strings;
- parse positive `int` and `int64` values;
- build the full key model;
- combine the key with a validated update body.

This fixes the former generator behavior that treated every entity as a single integer-key resource.

### 5.4 Custom collection projection

An object can select list rows from a view or a different table while detail/create/update use the base table:

```yaml
list:
  model: ProductList
  table:
    schema: public
    name: products_list
  fields:
    - name: id
      type: int
      primaryKey: true
    - name: descr
      type: text
      required: true
```

The generator creates the list model and makes `List` return:

```go
wmodels.CollectionResponse[*models.ProductList]
```

---

## 6. Object specification

A complete example is available at:

```text
schema/examples/vehicle_brands.yaml
```

Minimal shape:

```yaml
name: Example
humanName: example
humanNamePlural: examples

table:
  schema: public
  name: examples

route: /examples

keys:
  - name: id
    pathName: id
    type: int

fields:
  - name: id
    type: int
    primaryKey: true
    autoIncrement: true
    serverGenerated: true

  - name: name
    type: string
    required: true
    maxLen: 250

crud:
  create: true
  list: true
  detail: true
  update: true
  delete: true
```

### 6.1 Object properties

| Property | Meaning |
|---|---|
| `name` | Go model name. |
| `comment` | Generated one-line Go model comment. |
| `humanName` | Singular wording used in errors and default permission descriptions. |
| `humanNamePlural` | Plural wording used for collection errors and permissions. |
| `table` | Base PostgreSQL relation, SQL table comment, and table-level checks. |
| `list` | Optional separate collection model/relation. |
| `route` | API collection route. |
| `permissionPrefix` | Permission and route-name prefix; defaults to lower camel model name. |
| `serviceName` | Registered webapp service name; defaults to model name. |
| `sessionRequired` | Require an authenticated session; defaults to true. |
| `crudNotifications` | Enable webapp CRUD notifications; defaults to true. |
| `keys` | Ordered API/database key fields. |
| `fields` | Base model and table columns. |
| `crud` | Enabled operations. |
| `permissions` | Permission creation and role grants. |
| `applicationRoute` | Optional frontend route registry seed used by a menu item. |
| `menu` | Optional role menu item. |
| `migration` | Migration creation, indexes, and update timestamp trigger. |
| `test` | Optional full-CRUD API integration test. |

### 6.2 Keys

Every key must reference a field marked `primaryKey: true`.

Identity key:

```yaml
keys:
  - name: id
    pathName: id
    type: int
```

Composite natural key:

```yaml
keys:
  - name: group_code
    pathName: groupCode
    type: string
  - name: item_code
    pathName: itemCode
    type: string
```

Supported route key Go types are `string`, `int`, and `int64`.

Natural primary keys are included in create input and excluded from update input. Identity/server-generated keys are excluded from both writable field sets.

### 6.3 Fields

Common field properties:

| Property | Meaning |
|---|---|
| `name` | Lowercase database column name and default JSON field name. Go names preserve project initialisms such as `ID`, `URL`, `API`, and `AI`. |
| `type` | Generator type. |
| `sqlType` | Explicit SQL type override. |
| `goType` | Explicit Go type override. |
| `primaryKey` | Include in key and primary-key SQL. |
| `required` | Required API/model value and `NOT NULL`. |
| `dbRequired` | `NOT NULL` for database-only requirements. |
| `nullable` | Pointer/null TypeScript value. Cannot be combined with `required`. |
| `autoIncrement` | PostgreSQL identity; requires a primary key. |
| `serverGenerated` | Read-only API field with `srvCalc`. |
| `srvCalc` | Explicit server-calculated field. |
| `readOnly` | Exclude from create/update input. |
| `default` | Raw SQL default expression. |
| `json`, `jsonName`, `jsonOmitEmpty` | JSON tag behavior. Writable generic-CRUD fields cannot be JSON-hidden. |
| `filter` | `f` tag value for collection filtering. |
| `enum` | modelbind enum name. |
| `maxLen` | String length tag and default varchar size. |
| `unique` | Inline unique constraint. |
| `check` | Inline SQL check expression. |
| `references` | Foreign key definition. |
| `comment` | One-line Go field comment and PostgreSQL `COMMENT ON COLUMN`. |

Supported built-in types:

```text
int
bigint
float
numeric
string
text
enum
password
bool
json
jsonb
date
time
datetime
timestamptz
```

Use `goType`, `tsType`, `tsDtoType`, `valibot`, and `sqlType` for project-specific types not covered by the built-ins.

Backend generation supports a custom `jsonName`. Generated key models and API tests use the effective JSON name rather than assuming it equals the database column. Frontend scaffolding currently requires JSON-visible fields whose JSON names equal their database names; it fails explicitly otherwise.

Foreign key example:

```yaml
- name: country_id
  type: int
  required: true
  references:
    schema: public
    table: countries
    column: id
    onDelete: RESTRICT
    onUpdate: CASCADE
```

Allowed actions are `NO ACTION`, `RESTRICT`, `CASCADE`, `SET NULL`, and `SET DEFAULT`.

Table, schema, column, reference, and index identifiers are intentionally restricted to lowercase ASCII PostgreSQL identifiers (`[a-z_][a-z0-9_]*`). The templates emit them unquoted, so accepting mixed-case identifiers would otherwise create PostgreSQL case-folding bugs.

---

## 7. Permissions

Permissions default to enabled. One row is generated for every enabled CRUD action:

```text
<prefix>.create
<prefix>.list
<prefix>.detail
<prefix>.update
<prefix>.delete
```

Default role grant:

```yaml
permissions:
  enabled: true
  grantRoles:
    - admin
```

When permission generation is enabled and `grantRoles` is omitted, `admin` is used.

Descriptions can be overridden:

```yaml
permissions:
  descriptions:
    list: Просмотр списка производителей
    detail: Просмотр производителя
    create: Создание производителя
    update: Изменение производителя
    delete: Удаление производителя
```

The migration uses idempotent upserts for `permissions` and `ON CONFLICT DO NOTHING` for `role_permissions`.

Setting `permissions.enabled: false` removes `WithPermission(...)` from generated routes and emits no permission SQL. This should be reserved for genuinely public/system endpoints.

---

## 8. Application routes and menu items

The API route generated under `/api` is not the same thing as an `application_routes` row. `application_routes` describes a frontend page used by the menu constructor.

Example:

```yaml
applicationRoute:
  enabled: true
  name: vehicleBrands
  path: /vehicle-brands
  description: Марки автомобилей
  section: Справочники
  icon: pi pi-car
  menuAvailable: true

menu:
  enabled: true
  role: admin
  caption: Марки автомобилей
  icon: pi pi-car
  sortOrder: 10
  parent:
    caption: Автомобили
    sortOrder: 40
    create: true
```

The migration:

1. upserts the `application_routes` record by name;
2. optionally creates or refreshes a top-level role menu parent;
3. updates an existing role/route menu item to the configured parent, caption, icon, order, and active state;
4. inserts the child menu item when it does not already exist.

Important constraints:

- A generated menu requires `applicationRoute.enabled: true`.
- Generated menu ownership is role-based, not user-specific.
- The parent is matched by role, top-level position, and caption.
- The frontend route synchronization service remains authoritative. Generated page routes are emitted into `src/router/routeManifest.gen.ts`, which the supplied frontend now merges into the compiled route manifest.
- The list route uses the `applicationRoute` name, path, description, section, icon, and `menuAvailable` values. Generated create/edit routes are registered under the `Формы` section and are not menu targets.

---

## 9. Migration generation

Default internal allocation scans the migration directory, finds the largest numeric prefix, and creates the next pair:

```text
000108_create_examples.up.sql
000108_create_examples.down.sql
```

The up migration can generate:

- table and columns;
- inline or composite primary key;
- foreign keys;
- unique and check constraints;
- table-level checks;
- indexes, including expressions and partial predicates;
- an `updated_at` trigger;
- permissions and role grants;
- application route and menu metadata.

The generated migration owns the base table and uses `CREATE TABLE` without `IF NOT EXISTS`. This is intentional: applying a create migration over an existing relation must fail instead of later allowing its down migration to drop a table it did not create.

Example:

```yaml
migration:
  enabled: true
  name: create_vehicle_brands
  updatedAtTrigger: updated_at
  indexes:
    - name: vehicle_brands_name_idx
      columns:
        - lower(name)
    - name: vehicle_brands_active_idx
      columns:
        - is_active
      where: is_active
```

Generated migrations are reviewable drafts. Before applying one, verify:

- column type precision;
- foreign-key delete behavior;
- uniqueness semantics;
- indexes required by collection filters and ordering;
- seed/reference data;
- whether a custom view is needed for list output;
- down-migration data-loss implications;
- route names against the actual frontend manifest.

Existing matching migrations are not overwritten unless `CODEGEN_MIGRATIONS_OVERWRITE=true`.

`CODEGEN_CHECK=true` compares both files in an existing migration pair against the current SQL templates and schema. A missing `.up` or `.down` companion is treated as an incomplete migration and stops generation. Internal pair creation removes any partially created companion if file creation fails.

---

## 10. API integration tests

Test generation is opt-in and requires full CRUD:

```yaml
test:
  enabled: true
  createBody:
    code: TEST
    name: Test value
    is_active: true
  updateBody:
    name: Updated test value
  checkUpdatedField: name
  checkUpdatedValue: Updated test value
```

The generated test performs create, list, detail, update, and delete and constructs an escaped path from the returned key fields.

Do not enable a generated test until its values satisfy all foreign keys and database checks in the integration-test database.

---

## 11. Frontend generation

The templates were verified against the supplied Steklo frontend source tree. They now follow the existing frontend contracts rather than the earlier generic Vue scaffold.

### 11.1 Core output

With `CODEGEN_FRONTEND_ENABLED=true`, every active object generates:

```text
src/types/<object>.gen.ts
src/schemas/<object>.gen.ts
src/api/<object>.gen.ts
src/composables/schemas/use<Object>Schemas.gen.ts
```

The API helper uses the real local wrapper:

```ts
createCrudApi({
	basePath,
	serviceName: "ProductBrand",
	getKeyValue,
	fromListDTO,
	fromDetailDTO,
});
```

`serviceName` is mandatory because websocket CRUD notifications and collection refreshes use the backend service name.

The generated Valibot module follows the current `createCommonSchemas(t)` pattern and exports both translated schema factories and default schemas. Date DTO fields are parsed from strings into `Date` model fields.

### 11.2 Separate list projections

A backend list projection is generated as a separate frontend type/schema pair:

```text
src/types/productList.gen.ts
src/schemas/productList.gen.ts
```

The entity API and generated list page import the list model and `fromDTO` function from those modules while retaining the base entity model and key for detail/create/update operations. This matches the existing `Product` and `ProductList` separation.

Use list-specific imports when a view contains reference wrappers, enum values, or other custom types:

```yaml
frontend:
  listTypeImports:
    - from: "@/types/reference"
      names: [Reference]
      typeOnly: true
  listSchemaImports:
    - from: "@/schemas/reference"
      names: [ReferenceSchema]
```

### 11.3 Composite keys

Generated TypeScript types, Valibot key schemas, and CRUD APIs support string, numeric, and mixed composite keys.

For item operations, each key is encoded as its own URL segment:

```ts
const detailPath = (key: VehicleGroupVariantTwinKey): string => {
	return `${basePath}/${encodeURIComponent(String(key.variant_id_a))}/${encodeURIComponent(String(key.variant_id_b))}`;
};
```

The generator overrides `detail`, `update`, and `delete` for composite resources, matching the real `vehicleGroupVariantTwin` API. It does not incorrectly encode the complete `a/b` key as one path value.

Generic `CollectionGrid` page generation remains restricted to a single key because `dataKey` must identify a row unambiguously. Composite-key domain screens remain hand-written, while their types, schemas, and API can still be generated.

### 11.4 Optional forms and pages

Set `frontend.scaffold: true` to generate the ordinary Steklo CRUD UI. The generated edit form requires `create`, `detail`, and `update`; partial-CRUD entities still receive types, schemas, and APIs, but the unsafe form scaffold is left disabled unless a complete edit lifecycle exists:

```text
src/components/<object>/<Object>Form.gen.vue
src/views/<object>/<Object>List.gen.vue
src/views/<object>/<Object>EditPage.gen.vue
src/router/routeManifest.gen.ts
src/locales/ru.gen.json
```

The generated form uses:

- `<script setup lang="ts">`;
- PrimeVue `InputText`, `InputNumber`, `Textarea`, and `Checkbox` controls;
- `FormErrorsView`;
- translated field labels;
- create/edit/copy modes;
- nullable-text normalization;
- a scalar custom-component contract based on `v-model`, `label`, `invalid`, `error`, and `disabled`.

The generated edit page uses `useCollectionFormSubmit`, `useFormErrors`, translated schemas, route keys, copy mode, and the existing page-navigation conventions.

The generated list page uses `CollectionGrid`, `GridColumn`, `GridCommand`, `gridCommand`, page edit mode, collection state keys, and the commands permitted by the configured CRUD operations. Create/edit/copy commands are emitted only when the generated form routes exist; a list-only scaffold never points to missing pages.

Default form fields include only JSON-visible writable create fields. Server-calculated IDs and timestamps are not automatically shown. Explicit fields can add read-only values.

Example:

```yaml
frontend:
  scaffold: true
  title: Марки автомобилей

  form:
    columns: 2
    createTitle: Новая марка автомобиля
    editTitle: Марка автомобиля
    copyTitle: Копия марки автомобиля
    fields:
      - field: name
        label: Наименование
        component: text
        autofocus: true

      - field: name_variants
        label: Варианты наименования
        component: textarea
        columnSpan: 2

      - field: popularity_type_id
        label: Популярность
        component: PopularityTypeReferenceInput
        componentImport: "@/components/references/PopularityTypeReferenceInput.vue"

      - field: is_active
        label: Активна
        component: checkbox
        default: true

  list:
    pageSize: 30
    columns:
      - field: id
        label: ID
        width: 8rem
      - field: name
        label: Наименование
        width: 32rem
      - field: is_active
        label: Активна
        width: 8rem

  routes:
    listName: vehicleBrands
    createName: vehicleBrandCreate
    editName: vehicleBrandEdit
```

Custom components must be imported explicitly and must support the same `modelValue` contract as Steklo reference inputs. JSON fields require an explicit JSON editor. Writable date fields require an explicit date component. The generator refuses to emit a misleading plain text control for either case.

### 11.5 Custom TypeScript and Valibot types

Fields can override their transport/model representation:

```yaml
fields:
  - name: product_source
    type: enum
    tsType: ProductSource
    tsDtoType: ProductSource
    valibotDto: ProductSourceSchema
    valibotModel: ProductSourceSchema
```

Required imports are declared by surface:

```yaml
frontend:
  typeImports:
    - from: "@/types/productEnums"
      names: [ProductSource]
      typeOnly: true

  schemaImports:
    - from: "@/schemas/enums/productSource"
      names: [ProductSourceSchema]
```

`valibotDto` and `valibotModel` are complete expressions. Include `v.nullable`, `v.array`, or other wrappers there when a custom expression needs them.

### 11.6 Route and locale integration

The supplied frontend now contains permanent integration points:

```ts
import { generatedRouteManifest } from "@/router/routeManifest.gen";

export const routeManifest = [
	...generatedRouteManifest,
	// hand-written routes
];
```

`src/i18n/index.ts` deep-merges `src/locales/ru.gen.json` after the hand-written Russian messages. Empty generated route and locale files are committed, so the frontend compiles even when no active schema generates pages.

The generator rejects collisions with hand-written frontend files, route names, route paths, and top-level locale keys unless `CODEGEN_ALLOW_MANUAL_COLLISIONS=true` is deliberately used during an ownership migration.

### 11.7 Boundaries

Generated pages are intended for ordinary administrative CRUD. Keep these hand-written:

- tabs and nested editors;
- domain actions and non-CRUD endpoints;
- multi-column or computed row identity;
- complex reference selection requiring a different component contract;
- product/vehicle-group workflows;
- parser monitoring dashboards;
- bulk operations, imports, exports, and custom dialogs.

Types, schemas, and CRUD APIs can still be generated when page scaffolding is disabled.

---

## 12. Recommended workflow for a new CRUD entity

1. Confirm that the entity is ordinary CRUD. Keep transactional or parser logic hand-written.
2. Verify that no manual model/service/API with the same base name already exists.
3. Copy `schema/examples/vehicle_brands.yaml` into `schema/<entity>.yaml`.
4. Define database keys, fields, constraints, and references first.
5. Select only the CRUD operations that are valid for the entity.
6. Define permissions and explicit descriptions where Russian UI/admin wording matters.
7. Add an application route and menu for a generated list page, or disable `frontend.scaffold` when the UI is domain-specific.
8. Configure frontend field imports, form controls, list columns, and Russian labels when frontend generation is enabled.
9. Run `go run ./cmd/codegen`.
10. Review the SQL migration and generated frontend output manually.
11. Run formatting, Go tests, frontend type checking, and `CODEGEN_CHECK=true` in CI.
12. Add custom behavior in `_custom.go`, `_actions.go`, or another clearly separate file.

---

## 13. What must remain hand-written

Do not force these concerns into the generic templates:

- AGC downloads, authentication, worker scheduling, and source hashing;
- PostgreSQL LISTEN/NOTIFY consumers;
- Eurocode parsing and feature-rule execution;
- product create/update reconciliation;
- manual override precedence;
- multi-table transactions and row locking;
- image storage and transformations;
- cache invalidation with injected dependencies;
- custom authorization logic beyond a normal permission code;
- bulk actions, imports, exports, and asynchronous jobs;
- complex list views whose SQL must be designed explicitly.

A generated CRUD service can coexist with separate custom services, but the registration names and route names must remain unique.

---

## 14. Known boundaries

- Active schema files are processed only from the top level of `CODEGEN_SCHEMA_DIR`; subdirectories are ignored.
- Stale generated object files are not deleted automatically.
- Composite-key types/schemas/APIs and separate list projections are supported; generic `CollectionGrid` and edit-page generation still require one key.
- Migration generation does not infer seed data, views, triggers other than `updated_at`, or domain procedures.
- One object specification generates one base table and at most one separate list projection.
- Application-route migration data and generated frontend manifest entries must still be synchronized by the normal frontend/backend route synchronization flow.
- Generated errors use `humanName`; choose it carefully.
- Custom model methods or fields belong in separate files and must not duplicate generated declarations.

---

## 15. Schema validation and failure policy

Generation stops before writing object files when a schema is structurally unsafe. Validation includes:

- every primary-key field must appear exactly once in `keys`;
- every YAML property must be recognized and each file must contain exactly one document;
- key Go types must match their corresponding model field types;
- duplicate database names, generated Go names, JSON names, and path parameter names are rejected;
- table, column, reference, index, and migration identifiers must be safe unquoted SQL identifiers;
- collection API routes cannot contain placeholders, whitespace, or control characters;
- application route names must be identifiers and application paths must be valid absolute paths;
- primary keys cannot be nullable or JSON-hidden;
- writable create/update fields cannot use `json: false` because generic binders could not populate them;
- update generation requires at least one writable non-key field;
- index methods and foreign-key actions are restricted to supported PostgreSQL values;
- `test.enabled` requires full CRUD;
- a menu requires an enabled application route;
- duplicate generated filenames, model names, service names, routes, permission prefixes, relations, application route names, and migration names are rejected across active schemas;
- generated backend ownership cannot overlap existing hand-written declarations, service registrations, HTTP method/path pairs, route names, permission names, or reserved base files unless `CODEGEN_ALLOW_MANUAL_COLLISIONS=true` is deliberately set;
- generated frontend ownership cannot overlap hand-written type/schema/API/composable/page files, route names, route paths, or locale keys;
- frontend JSON property names must be valid TypeScript identifiers;
- custom frontend components require explicit imports, and unsupported JSON/writable-date default controls are rejected.

Raw SQL expressions in defaults, checks, expression indexes, and partial-index predicates are intentionally not interpreted. YAML schemas are trusted source code and these expressions still require manual review.
