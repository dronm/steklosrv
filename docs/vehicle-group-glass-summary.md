# Vehicle-group subgroup glass summary

This document describes the expandable **список** panel in Vehicle Group → **Стёкла**.

## 1. Scope

Every vehicle-group subgroup can load an independent summary of the products currently distributed to that subgroup.

The summary is calculated on demand. It is not stored as a denormalized result table, so reparsing or manually editing a product is reflected the next time the panel is loaded.

Endpoint:

```http
GET /vehicle-groups/{vehicleGroupID}/glasses/variants/{vehicleGroupVariantID}/summary
```

The subgroup must belong to the vehicle group in the path.

## 2. Effective applicability

The original distribution tables remain immutable command snapshots:

```text
vehicle_group_product_distributions
├── vehicle_group_product_distribution_variants
├── vehicle_group_product_distribution_bodies
└── product_vehicle_groups
```

Migration `000120_vehicle_group_glass_subgroup_summary` adds current per-binding applicability:

```text
product_vehicle_group_variants
product_vehicle_group_bodies
```

Each row is owned by one `product_vehicle_groups` binding. A product applies to a subgroup when either:

- the binding has that subgroup in `product_vehicle_group_variants`; or
- the binding has at least one body of that subgroup in `product_vehicle_group_bodies`.

Distribution writes the immutable snapshot and copies the normalized selection into every new binding's effective applicability rows in the same transaction.

The separation is intentional:

```text
distribution snapshot = what the user selected when Разнести was executed
effective applicability = where this individual bound product applies now
```

## 3. Product-class rows

Products are grouped by every selected item in `products.product_class`.

Rows are ordered by:

1. `product_classes.summary_sort_order`;
2. product-class code.

The seeded workbook order is:

```text
OEM
ARG
OM
ANL
```

When several products of the same class apply to the subgroup:

- their unique effective Eurocodes are joined with `, `;
- product and binding IDs are retained for the class-removal operation;
- all remaining cells come from the deterministic representative product: lowest binding `line_num`, then lowest product ID.

## 4. Summary columns

Column definitions are read from `vehicle_group_glass_summary_columns` and returned in `sort_order` order. Conditions are allowed only for the feature/value range from `acoustic` (**акустик**) through `antennas` (**антенны**). Identity columns `product_class`, `eurocode`, `brand`, and `article_num` are display-only.

| Code | Label | Server calculation |
|---|---|---|
| `product_class` | ОТК | Product-class code |
| `eurocode` | еврокод | Unique current effective Eurocodes joined with comma |
| `acoustic` | акустик | `+` when `glass_property` contains `acoustic`, otherwise `-` |
| `protection` | защита | `атерм.` for `athermal`, `детерм.` for `solar_control`, both when both are present, otherwise `-` |
| `projection` | проекция | `+` when `glass_property` contains `hud`, otherwise `-` |
| `sun_strip` | полоса | `sun_strip_colors.name_short`, otherwise `-` |
| `steering` | руль | `LHD`, `RHD`, or `-` |
| `rain_light_sensor` | ДД | `+`, `+ ДС`, `ДС`, or `-` from rain/light sensor features |
| `humidity_sensor` | ДЗ | `+` or `-` |
| `camera_count` | камера | Camera count, `-` when there is no camera, `?` when a camera exists without a count |
| `camera_heat` | ОК | `+` or `-` |
| `wiper_heat` | ОЩ | `+` or `-` |
| `full_heat` | ПО | `покрытие` for film/K, `нити` for wires/H, both when both features exist, otherwise `-` |
| `antennas` | антенны | Ordered names: `антенна`, `ЭРА`, `GPS`, `TV`, or `-` |
| `brand` | бренд | Product-brand name |
| `article_num` | артикул | Product article number |

The endpoint returns display-ready cell text in a `cells` object keyed by these stable column codes. Business formatting therefore has one server-side implementation.

## 5. Selected columns and annotations

A selected summary column is represented by a row in:

```text
vehicle_group_variant_glass_summary_annotations
```

Business key:

```text
(vehicle_group_variant_id, column_code)
```

The row stores optional condition, differences, and features text plus audit users/timestamps. Its existence means the column is selected; all three texts may be empty.

The annotation set is replaced atomically through:

```http
PATCH /vehicle-groups/{vehicleGroupID}/glasses/variants/{vehicleGroupVariantID}/summary-annotations
```

Request:

```json
{
    "items": [
        {
            "column_code": "wiper_heat",
            "condition": "required for this subgroup",
            "differences": "difference from nearby variants",
            "features": "important fitment features"
        }
    ]
}
```

The service validates subgroup ownership and rejects unknown or non-conditionable columns. Items omitted from the replacement request are deleted.

## 6. Removing a class from one subgroup

The `X` action means:

> Remove all distributed products of this class from this subgroup while preserving their applicability to other subgroups.

Endpoint:

```http
DELETE /vehicle-groups/{vehicleGroupID}/glasses/variants/{vehicleGroupVariantID}/summary/classes/{productClassCode}
```

The service runs under the vehicle-group advisory transaction lock and:

1. validates the subgroup and class;
2. locks all matching product bindings;
3. removes the current subgroup from `product_vehicle_group_variants`;
4. removes all current-subgroup bodies from `product_vehicle_group_bodies`;
5. deletes a binding only when no effective subgroup or body applicability remains;
6. preserves the immutable distribution snapshot;
7. returns affected binding/product IDs and fully unbound product IDs.

A product that remains applicable to another subgroup remains bound and does not return to candidate selection. A product whose final applicability is removed is fully unbound and can return to candidate selection when its Eurocode prefix still matches.

## 7. Frontend behavior

Each subgroup row has a **список** button. One subgroup summary can be open at a time, and its panel is rendered below the complete subgroup/body list, matching the workbook. The panel is loaded lazily when expanded.

The frontend:

- renders columns in the order supplied by the server;
- uses a fixed-width compact table that fits the available page width without horizontal scrolling;
- keeps boolean `+/-` columns approximately four characters wide;
- permits selection only for columns from **акустик** through **антенны**;
- shades the complete selected column, including its header and every class row;
- renders condition, differences, and features inputs for every selected column;
- saves the complete selected-column set after selection or annotation changes;
- asks for confirmation before class removal;
- refreshes the summary and candidate products after removal;
- refreshes expanded summaries after a successful **Разнести** operation.

## 8. Permissions

```text
vehicleGroupGlass.summary
vehicleGroupGlass.summaryAnnotations
vehicleGroupGlass.removeSummaryClass
```

The migration grants all three permissions to the admin role.
