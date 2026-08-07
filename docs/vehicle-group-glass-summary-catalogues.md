# Vehicle-group glass summary catalogues

This document describes the editable reference data used by the subgroup glass-summary workflow.

## Scope

Migration `000119_vehicle_group_glass_summary_catalogues` introduces or extends three catalogues:

1. `product_classes.summary_sort_order` controls the exact class-row order in a subgroup summary.
2. `vehicle_group_glass_summary_columns` controls the exact summary-column order, visible label, and whether a condition can be attached to the column.
3. `sun_strip_colors.name_short` provides the compact strip-color value used by the summary.

These relations contain configuration and reference data. They do not store generated subgroup-summary rows.

## Product-class summary order

`public.product_classes.summary_sort_order` is a required positive integer. The initial order is:

| Class | Order |
|---|---:|
| `OEM` | 10 |
| `ARG` | 20 |
| `OM` | 30 |
| `ANL` | 40 |

New classes default to `1000` and can be reordered through the existing ProductClass collection and edit form.

The summary query orders class rows by:

```text
product_classes.summary_sort_order
product_classes.code
```

The secondary code order keeps the result deterministic when two custom classes share the same order.

## Summary-column catalogue

`public.vehicle_group_glass_summary_columns` has these fields:

| Field | Meaning |
|---|---|
| `code` | Stable server/API identifier used by summary cells and stored conditions |
| `label` | Compact visible heading from the workbook |
| `sort_order` | Exact left-to-right order; values are unique and positive |
| `is_conditionable` | Whether the user may select this column and attach a condition |

Initial rows:

| Code | Label | Order | Conditionable |
|---|---|---:|---|
| `product_class` | ОТК | 10 | no |
| `eurocode` | еврокод | 20 | no |
| `acoustic` | акустик | 30 | yes |
| `protection` | защита | 40 | yes |
| `projection` | проекция | 50 | yes |
| `sun_strip` | полоса | 60 | yes |
| `steering` | руль | 70 | yes |
| `rain_light_sensor` | ДД | 80 | yes |
| `humidity_sensor` | ДЗ | 90 | yes |
| `camera_count` | камера | 100 | yes |
| `camera_heat` | ОК | 110 | yes |
| `wiper_heat` | ОЩ | 120 | yes |
| `full_heat` | ПО | 130 | yes |
| `antennas` | антенны | 140 | yes |
| `brand` | бренд | 150 | no |
| `article_num` | артикул | 160 | no |

Only the contiguous feature/value range from **акустик** through **антенны** is conditionable in the subgroup workflow. **ОТК**, **еврокод**, **бренд**, and **артикул** are fixed identity columns. Migration `000124_vehicle_group_glass_summary_conditionable_columns` corrects databases that previously received migration `000120`, which temporarily made every column conditionable, and removes obsolete saved conditions for the fixed columns.

The catalogue is exposed through:

```text
POST   /api/vehicle-group-glass-summary-columns
GET    /api/vehicle-group-glass-summary-columns
GET    /api/vehicle-group-glass-summary-columns/{code}
PATCH  /api/vehicle-group-glass-summary-columns/{code}
DELETE /api/vehicle-group-glass-summary-columns/{code}
```

Permissions use the `vehicleGroupGlassSummaryColumn.*` prefix. The admin role receives all five CRUD permissions in migration `000119`.

The frontend exposes a normal collection and page-mode edit form under **Справочники → Колонки сводки распределения стекол**.

## Sun-strip short name

`public.sun_strip_colors.name_short` is a required non-empty text value intended for compact summary output.

Initial values:

| Code | Full name | Short name |
|---|---|---|
| `BL` | голубая солнцезащитная полоса | голубая |
| `GN` | зелёная солнцезащитная полоса | зелёная |
| `GY` | серая солнцезащитная полоса | серая |

The field is exposed in the existing SunStripColor API, collection, type/schema, and edit form.

## Workflow data that is deliberately not a generic catalogue

Migration `000120_vehicle_group_glass_subgroup_summary` adds:

- subgroup/column conditions;
- effective product applicability per subgroup/body.

Conditions belong to a specific VehicleGroup subgroup and are edited inside the expanded subgroup summary. Effective applicability is transactional workflow state. Neither is maintained through an independent generic administration collection.

Generated subgroup-summary rows are not stored. They are calculated from current effective products and applicability each time the **список** panel is loaded.
