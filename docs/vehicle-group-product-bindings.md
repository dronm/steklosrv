# Vehicle-group product bindings

This document explains how products are selected and bound from the Vehicle Group **Стёкла** tab.

## 1. User workflow

Checkboxes in the page are temporary UI state.

```text
select one or more unbound products
+ select whole group / subgroups / bodies
+ press “Разнести”
= persist one distribution snapshot and product bindings
```

No database row is created when a checkbox is merely selected.

After a successful distribution:

- selected products become bound;
- they disappear from the candidate list;
- product and hierarchy checkboxes are cleared;
- filters remain a frontend concern.

The binding is global. It is not owned by the user who currently opens the page.

## 2. Candidate product selection

The list row also exposes:

- `processing_comment`, for the persistent `!` marker;
- `has_missing_required_parameters`, for the persistent `?` marker.

Both markers are available while the card is collapsed, without issuing one detail request per product.

The view `vehicle_group_glass_products_list` returns only products that satisfy all conditions:

1. `products.is_active = true`;
2. both group and product Eurocodes contain at least four characters;
3. the first four normalized characters match;
4. no row already exists in `product_vehicle_groups` for the current group and product.

Conceptually:

```sql
left(upper(btrim(product.eurocode)), 4)
    = left(upper(btrim(vehicle_group.eurocode)), 4)
```

A product bound to another vehicle group can still appear. “Unbound” means unbound to the current group.

The candidate list never includes a product whose Eurocode does not match. Such a product can remain bound only if it was bound earlier and its Eurocode later changed.

## 3. Distribution aggregate

One press of **Разнести** creates one source aggregate and one effective applicability scope for every new binding. If selected subgroups have twins in other vehicle groups, the same transaction also creates one group-local analogue aggregate per reached group.

```text
immutable command snapshot
vehicle_group_product_distributions
├── vehicle_group_product_distribution_variants
├── vehicle_group_product_distribution_bodies
└── product_vehicle_groups
    ├── product_vehicle_group_variants
    └── product_vehicle_group_bodies
```


### Root snapshot

`vehicle_group_product_distributions` stores:

- `id`;
- `vehicle_group_id`;
- whether the whole-group checkbox was selected;
- the user who executed the command, for audit only;
- `source_distribution_id` for an analogue snapshot created from another distribution;
- creation time.

`created_by` does not make the binding user-specific.

### Variant snapshot

`vehicle_group_product_distribution_variants` stores the selected subgroup IDs.

### Body snapshot

`vehicle_group_product_distribution_bodies` stores the selected body IDs.

### Product bindings and effective scope

`product_vehicle_groups` stores one persistent row per product and vehicle group. It also points to the immutable distribution snapshot that created it.

`product_vehicle_group_variants` and `product_vehicle_group_bodies` store the current subgroup/body scope of that individual binding. Distribution initially copies the normalized command selection into every new binding.

The business key is:

```text
UNIQUE (product_id, vehicle_group_id)
```

A product cannot be bound to the same group twice.

## 4. Why a snapshot exists

A distribution snapshot answers:

> Which group hierarchy was selected when these products were distributed?

Several products selected in one command share the same `distribution_id` because the same hierarchy selection applies to all of them.

Example:

```text
Distribution 42
    vehicle group: Toyota Camry XV70
    selected variants: [101, 102]
    selected bodies: [501, 502, 503]
    products: [35, 36, 91]
```

The snapshot is historical. New bodies created later are not automatically added to an old distribution. Effective applicability can later be narrowed for one product without rewriting the original snapshot.

## 5. Selection normalization

The backend does not trust the frontend to expand parent checkboxes.

### Whole group selected

The backend snapshots every current variant and body.

### Variant selected

The backend stores the variant and every current body under it.

### Individual bodies selected

The backend stores those bodies.

If every current body of a variant is selected individually, the backend also stores the variant as selected.

All IDs are deduplicated and sorted before persistence.

## 6. Distribution transaction

Endpoint:

```http
POST /vehicle-groups/{vehicleGroupID}/glasses/distribute
```

Request:

```json
{
    "product_ids": [35, 36],
    "whole_group_selected": false,
    "vehicle_group_variant_ids": [101],
    "vehicle_group_body_ids": [503]
}
```

The service performs one transaction:

1. validates positive, unique IDs;
2. obtains an advisory transaction lock for the vehicle group;
3. locks/validates the group and its Eurocode;
4. loads the complete hierarchy;
5. validates that variants and bodies belong to the group;
6. canonicalizes hierarchy selection;
7. verifies every selected product is active, unbound, and prefix-matched;
8. rejects products whose selected options have missing required parameter values;
9. creates the snapshot;
10. inserts variant and body snapshot rows;
11. assigns new line numbers;
12. inserts all product bindings;
13. copies normalized variants and bodies into each binding's effective applicability rows;
14. traverses the undirected, transitive subgroup-twin graph;
15. creates group-local analogue snapshots and bindings, using each target variant's own active bodies;
16. creates offers only for active vehicle groups;
17. renders marketplace drafts from immutable template revisions;
18. commits.

Any failure rolls back the complete command. Partial distribution is not allowed.

## 7. Concurrency

Two users can open the same group and see the same unbound product.

Protection exists at two levels:

- vehicle-group advisory transaction lock serializes distribution commands for one group;
- a second advisory-lock namespace serializes analogue target writes in target-group order;
- unique `(product_id, vehicle_group_id)` index is the final database guarantee.

Bindings are inserted with `ON CONFLICT DO NOTHING`, then the service verifies that the number of inserted rows equals the number requested. A mismatch fails and rolls back the whole snapshot.

## 8. Database invariants

Triggers enforce:

- a snapshot variant belongs to the snapshot's vehicle group;
- a snapshot body belongs to a variant of the snapshot's vehicle group;
- a product binding's `distribution_id` belongs to the same `vehicle_group_id`.

Foreign keys use deferred/no-action behavior for snapshot variant/body rows. A referenced body or variant cannot be deleted independently while a snapshot still uses it. Deleting the complete vehicle group cascades through the snapshot root.

## 9. Unbinding

Direct create/update routes for `product_vehicle_groups` are intentionally absent. Bindings must be created through **Разнести** so that a valid hierarchy snapshot exists.

A binding can be deleted through:

```http
DELETE /product-vehicle-groups/{id}
```

The service:

1. locks the distribution;
2. deletes the product binding;
3. deletes the distribution snapshot if no product bindings remain;
4. commits atomically.

When the binding is removed, the product can appear again in the candidate list if its first four Eurocode characters still match the group.

## 10. Subgroup summary and scoped removal

Every subgroup exposes a lazy calculated summary through:

```http
GET /vehicle-groups/{vehicleGroupID}/glasses/variants/{variantID}/summary
```

The summary reads effective per-binding applicability, groups products by selected product class, and formats the workbook columns on the server.

The summary `X` action removes every product of one class from the current subgroup only. It deletes the subgroup and its bodies from the matching bindings' effective applicability. A binding is deleted only when no applicability remains anywhere else. The original distribution snapshot remains unchanged.

Detailed rules are documented in [Vehicle-group subgroup glass summary](vehicle-group-glass-summary.md).

## 11. Read models

### Glass context

```http
GET /vehicle-groups/{vehicleGroupID}/glasses/context
```

Returns:

- group name and Eurocode;
- subgroups, including `article_num`, `has_summary_rows`, and `has_summary_annotations`;
- bodies and display metadata.

`has_summary_rows` reports whether the subgroup's list has any rows before it is
opened. It uses the same effective applicability and selected product classes as
the summary endpoint, including products assigned only to one of the subgroup's
bodies. Products without a selected class from `product_classes` do not set this
flag. `has_summary_annotations` independently reports saved nonempty annotations.

It returns hierarchy structure, not persistent checkbox state. Page checkbox state is transient.

### Candidate products

```http
GET /vehicle-groups/{vehicleGroupID}/glasses/products
```

Reads `vehicle_group_glass_products_list` and supports collection filters, sorting, and search.

The projection calculates `has_missing_required_parameters` through `product_missing_required_feature_parameter_codes(product_id)`. The function treats any legacy or imported non-array `products.features` payload as an empty feature list instead of raising a PostgreSQL `jsonb_array_elements` error. The frontend disables **Разнести** when any selected product has this flag, and the backend repeats the validation inside the distribution transaction so direct API calls cannot bypass it. The transaction query unnests missing parameter codes into scalar rows; this avoids depending on driver-specific PostgreSQL `text[]` scanning.

### Distribution audit

```text
GET /vehicle-group-product-distributions
GET /vehicle-group-product-distributions/{id}
```

`vehicle_group_product_distributions_list` returns arrays of selected variant IDs, body IDs, and product IDs, plus product count and creator information.

### Binding audit

```text
GET /product-vehicle-groups
GET /product-vehicle-groups/{id}
```

`product_vehicle_groups_list` enriches the binding with product and vehicle-group references.

## 12. Technical product summary in the candidate view

`vehicle_group_glass_products_list` constructs `technical_data_summary` in SQL.

Order:

1. feature options/sensors;
2. camera features;
3. heating features;
4. steering position;
5. glass properties;
6. sun-strip color.

The order comes from `glass_features.summary_section` and `summary_sort_order`, not JSON insertion order.

Detailed feature-parameter values are stored separately and can be added to the expanded product projection without changing binding tables.

## 13. Table lookup

| Question | Relation |
|---|---|
| Which products are currently bound to a group? | `product_vehicle_groups` |
| Which command created a binding? | `product_vehicle_groups.distribution_id` |
| Which hierarchy was selected in that command? | distribution root + snapshot variant/body tables |
| Where does one bound product apply now? | `product_vehicle_group_variants` + `product_vehicle_group_bodies` |
| Which unbound products should appear in the tab? | `vehicle_group_glass_products_list` |
| Who executed a distribution? | `vehicle_group_product_distributions.created_by` |
| Which source command created an analogue distribution? | `vehicle_group_product_distributions.source_distribution_id` |
| How do I remove one complete binding? | ProductVehicleGroup delete service |
| How do I remove a class from one subgroup only? | VehicleGroupGlass `RemoveSummaryClass` |
| How do I create bindings? | VehicleGroupGlass `Distribute` only |

The complete analogue/offer/template flow is documented in [Product binding and marketplace text generation](product-binding-marketplace-text-generation.md).

## 14. Extension rules

The distribution snapshot remains immutable audit data. Current per-product applicability belongs below `product_vehicle_groups` in `product_vehicle_group_variants` and `product_vehicle_group_bodies`.

Future operations that narrow or extend one product's scope must update the effective applicability tables and must not rewrite the original distribution snapshot. Transient frontend checkbox state and `products` remain the wrong owners for this data.

## 15. Integration-test fixture isolation

`TestVehicleGroupGlassDistributionWorkflow` tests candidate matching, filtering, hierarchy normalization, persistence, and unbinding. Each distribution test derives its own four-character Eurocode prefix from the test name and process ID, and its products start with no selected glass options. The generated prefix prevents candidate queries from matching unrelated database products left by other integration runs or real catalogue data, while keeping the workflow independent from Eurocode parser rules and required parameter metadata.

`TestVehicleGroupGlassDistributionRequiresOptionParameterValues` owns the completeness scenario. It explicitly selects `humidity_sensor`, verifies the missing `silkscreen_window_mount` value blocks distribution, supplies the value, and then verifies distribution succeeds. The Fittings-panel `option_mount_type` remains optional for `humidity_sensor`, so it must not keep `has_missing_required_parameters` set after `silkscreen_window_mount` is supplied.
