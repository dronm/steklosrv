# Glass feature panels

This document describes the compact option panels in Vehicle Group → **Стёкла** and the presentation metadata introduced by migrations `000109_glass_feature_panel_layout` and `000110_glass_feature_panel_eurocode_codes`.

## 1. Separation of concerns

Three independent layers are involved:

```text
Go parser rules
    decide which features exist and preserve actual Eurocode codes

feature and parameter catalogues
    define valid business values and applicability

panel layout metadata
    decides where and under which compact label a value is shown
```

Do not mix these responsibilities.

- `glass_features` is the semantic feature catalogue.
- `glass_feature_parameters` and related tables define typed values.
- `glass_feature_parameter_features` defines business applicability.
- `glass_feature_panels` and `glass_feature_panel_items` define the spreadsheet-like UI layout.
- `glass_feature_panel_items.eurocode_option_code` stores the fixed code printed in the Excel-style panel.
- `products.features[*].eurocode_option_codes` preserves the actual code or codes that caused the parser to resolve a product feature.

## 2. Relations

### `glass_feature_panels`

One row per visual panel:

| Column | Meaning |
|---|---|
| `code` | Stable panel key |
| `name` | Header shown in the UI |
| `sort_order` | Horizontal order |
| `is_active` | Whether the panel is exposed |

The seeded option panels are:

1. `windows` — окна;
2. `fittings` — фурнитура;
3. `cameras` — камеры;
4. `heating` — обогревы;
5. `antennas` — антенны.

OEM/OES manufacturer articles are product data and are rendered by the frontend as the sixth panel.

### `glass_feature_panel_items`

One row per fixed visual row. Supported `item_type` values are:

| Type | Purpose |
|---|---|
| `feature` | Toggle a high-level feature |
| `parameter` | Show a typed parameter independently of feature placement |
| `feature_parameter` | Toggle a feature and edit its parameter in the same row |
| `static` | Show a fixed descriptive value |

Additional presentation column:

| Column | Meaning |
|---|---|
| `eurocode_option_code` | Fixed AGC option code shown in the narrow code cell, for example `P`, `I`, `W`, `Z`, or `H` |

`eurocode_option_code` is deliberately not a parser rule. It is the compact legend from the reference workbook. The actual code provenance remains in `products.features[*].eurocode_option_codes`.

The read-only projection `glass_feature_panel_items_list` joins panel headers and ordering. It is exposed through:

```http
GET /glass-feature-panel-items
```

Permission:

```text
glassFeaturePanelItem.list
```

## 3. Seeded layout

### Windows

```text
P    окна в шёлке
M    датчик дождя
     датчик света    [carousel]
     форма           [carousel]
O    датчик влажности
     монтаж          [carousel]
V    VIN-окно
```

The code cells are fixed presentation metadata and remain visible whether or not the product currently has the feature. Selection highlighting shows the product state. When the parser resolved a feature from a different or combined source code, the actual product codes remain available as provenance and are shown in the feature tooltip.

Mappings:

| Row | Target |
|---|---|
| окна в шёлке | feature `silkscreen_windows` |
| датчик дождя | feature `rain_sensor` |
| датчик света | feature `light_sensor` + parameter `light_sensor_arrangement` |
| форма | parameter `sensor_shape` |
| датчик влажности | feature `humidity_sensor` |
| монтаж | parameter `silkscreen_window_mount`, applicable and required for `humidity_sensor` |
| VIN-окно | feature `vin_window` |

When `light_sensor` is not selected, the “датчик света” value cell displays `-`; the missing `light_sensor_arrangement` value is not required and does not set the product-level `?` marker. The “монтаж” row is enabled only for `humidity_sensor` (`O`) and otherwise also displays `-`.

### Fittings

| Code | Label | Target/value |
|---|---|---|
| `I` | крепёж | feature `universal_mount` |
| — | монтаж | parameter `option_mount_type` |
| `W` | доп. обор-ие | feature `additional_equipment` |
| — | разъёмы | always-applicable single-value parameter `connector_type` |
| `Z` | капсуляция | feature `encapsulation` |
| — | тип | single-value carousel for parameter `moulding_type` |

`moulding_type` is strictly single-valued: only one moulding configuration can be selected for a product. The UI renders one current value and rotates through the catalogue with the common carousel control; it must not render the catalogue as independent toggles.

### Cameras

| Code | Label | Target |
|---|---|---|
| `C` | камера (-ы) | feature `adas_camera` |
| — | количество | parameter `camera_count` |
| — | формы | parameter `camera_shape` |
| — | калибровка | parameter `camera_calibration` |

### Heating

| Code | Label | Target |
|---|---|---|
| — | камеры | feature `camera_heat` |
| `H` | обогрев щеток | feature `wiper_heat` |
| `H` | полный обогрев | feature `full_heat_wire` |
| `K` | обогрев плёночный | feature `full_heat_film` |

### Antennas

| Code | Label | Target |
|---|---|---|
| `A` | антенна | feature `antenna` |
| `E` | Эра-Глонасс | feature `era_glonass_antenna` |
| `G` | GPS-антенна | feature `gps_antenna` |
| `J` | ТВ-антенна | feature `tv_antenna` |

## 4. Parameter placement versus applicability

A parameter's visual panel is not inferred from the first selected feature.

For example, `option_mount_type` can be applicable to several features, but the layout places it consistently in the fittings panel. The application must not move it between panels depending on selection order.

The backend validates feature-owned applicability through `glass_feature_parameter_features`. If no selected feature makes a parameter applicable, the panel row remains visible but shows `-`, not `???`; it does not contribute to the product-level missing-required-parameter marker. Parameters marked `is_always_applicable` remain editable independently of selected features.

For `humidity_sensor`, `silkscreen_window_mount` is the required Windows-panel value. `option_mount_type` may also be applicable in the Fittings panel, but it is optional for this feature and does not contribute to the common `?` marker.

## 5. Carousel behavior

Single catalogue parameters use `ValueCarousel`:

- click cycles through `???` and every active catalogue value;
- the selected short name is shown in the compact cell;
- `???` writes a removal/reset request according to the existing parameter service behavior.

This applies directly to values such as:

- `connector_type` (`оригинал` → `???` → `-`);
- `light_sensor_arrangement`;
- `sensor_shape`;
- `silkscreen_window_mount`;
- `option_mount_type`;
- `camera_shape`;
- `camera_calibration`.

Multi-value catalogue parameters retain multi-selection semantics and use compact horizontally scrollable controls. `camera_shape` is not multi-valued: one shape description already encodes combinations such as “two trapezoids and a cutout”.

## 6. Frontend layout rules

`VehicleGroupGlassFeatureOptions.vue` renders a fixed six-column, two-row desktop grid:

```text
windows | fittings | cameras  | heating  | antennas | OEM/OES
        |          | all original-number variants    |
```

- Windows occupies column 1 and Fittings occupies column 2.
- Cameras, Heating, and Antennas occupy only the upper row in columns 3–5, so their panels keep their natural compact height instead of stretching to the Windows panel height.
- The panel **«все варианты оригинальных номеров»** occupies the lower row and spans columns 3–5.
- OEM/OES occupies column 6.
- Horizontal scrolling is used when the viewport is narrower than the minimum grid width.
- Headers and rows remain compact, with approximately 28-pixel rows, narrow code cells, and stable value-cell widths.
- A compact fallback strip below the grid contains active option/camera/heating features intentionally not assigned to the spreadsheet layout, so the edit form does not lose access to catalogue features such as `emergency_sensor`; `vin_window` is assigned to the Windows panel as `V VIN-окно`.

### Original-number editor

The panel **«все варианты оригинальных номеров»** uses the normalized `product_original_numbers` relation. The legacy `products.primary_original_num`, `products.normalized_original_nums`, and `products.source_original_nums` columns are removed.

Each displayed item is one horizontal chip-pair with two internal rows:

```text
в упрощенном варианте:  51117165445   ×
в оригинальном варианте: 51 11 7 165 445
```

The upper value is the normalized editable source. Adding is inline with `+`; deletion removes the complete pair. The lower value is persisted but read-only and is always calculated by the backend from the current Vehicle Group vehicle brand and `vehicle_brand_original_number_format_rules`. All pairs stay in one non-wrapping horizontal strip; overflow scrolls horizontally.

A `product_original_numbers` row stores `product_id`, `vehicle_brand_id`, simplified `article_num`, persisted `article_num_formatted`, the applied `format_rule_id`, primary state, and sort order. The first row for a product becomes primary. For a brand marked `manual_only`, or when no automatic pattern matches, the formatted value is persisted unchanged and the rule remains inspectable.

Formatting rules are administrative data. Automatic rules use an ordered regular expression and replacement; `manual_only` brands represent the source instruction “визуальный анализ!”. Marketplace/card generators should read the persisted `article_num_formatted` value rather than re-run formatting rules.

The product model and Valibot schema both include:

```ts
interface ProductFeature {
	glass_feature_code: string;
	value: unknown;
	eurocode_option_codes: string[];
}
```

New manual features use an empty array. Existing arrays are preserved during updates.

## 7. Changing the layout

To move, rename, activate, or reorder a row, change panel presentation metadata through a migration. Do not alter parser rules merely to change the UI.

When adding a panel row:

1. ensure the feature or parameter catalogue entry exists;
2. ensure parameter applicability is correct;
3. add the panel item with a unique target, panel sort position, and fixed `eurocode_option_code` when the reference workbook has one;
4. update this document and frontend expectations;
5. add an API/integration test when a new panel or item type is introduced.

## Manual Eurocode row

The expanded product card places a compact Eurocode correction row after the feature panels and before the warehouse-comment control:

```text
[Добавить] [new Eurocode] [Альтернатива] [read-only comma-separated history]
```

The button calls `PATCH /products/{id}/eurocode`. This is not an ordinary Product patch: the backend archives the previous effective value, stores an active pre-parse override, reparses all Eurocode-derived fields, and returns refreshed Product detail. `eurocode_alternatives` is an array in the API and is rendered as comma-separated read-only text.
