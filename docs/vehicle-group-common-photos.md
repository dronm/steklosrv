# Vehicle-group common photos

Migration 155 adds three group-level photo slots. The Photo tab displays them once in **ОБЩИЕ ФОТО ДЛЯ ВСЕХ АВТОМОБИЛЕЙ**, independently of the per-vehicle blocks. Vehicle blocks start folded when the tab opens or reopens.

| Slot | GUI section | Default source |
| --- | --- | --- |
| `options_external` | ФОТО ОПЦИЙ (снаружи) | Local file |
| `glass_inside` | ФОТО СТЕКЛА ИЗНУТРИ | Selected AGC carousel item with meaning `R` (Фото AGC 2) |
| `options_inside` | ФОТО ОПЦИЙ (изнутри) | Selected AGC carousel item with meaning `O` (Фото AGC 3) |

Automatic sources use the item's meaning, rather than its carousel position or original download index. Their previews follow successful carousel selection, meaning edits and image replacements. A local file overrides the automatic source until **ВЗЯТЬ ИЗ AGC R/O** is clicked. If the selected carousel has no matching item, choose a local file or assign the meaning in the AGC bank.

**ЗАГРУЗИТЬ** opens the file picker for the right-hand source preview. Dragging one JPEG, PNG, WebP or GIF into that preview also selects a file. Selection remains local until **ОБРАБОТАТЬ И ДОБАВИТЬ** is clicked; the result is then saved on the left. Processing and deleting the saved result leave the right-hand source available. Local file selections are not persisted across closing the form.

## Photo-bank templates and rendering

Each slot has a **Логотип** checkbox. With the checkbox enabled the server resolves bank code `logo_template` and applies the same deterministic frame renderer used by **ФОТО АВТО (справочник)** and **ФОТО АВТО (клиенты)**. With it disabled, the source is saved unchanged. The checkbox is saved with the processed photo and restored when the group is loaded. See [predefined templates](vehicle-group-predefined-photo-templates.md) and [photo rendering](vehicle-group-photo-rendering.md) for transparency, layout and deployment requirements.

Artwork and logos, including «100% японское качество», belong to the predefined template. The description from the workbook is shown to the operator; the handler does not add brand-specific artwork separately.

## API and persistence

- `GET /api/vehicle-groups/{vehicleGroupID}/photos/common` reads saved slots and logo flags with `vehicleGroup.detail` permission.
- `POST /api/vehicle-groups/{vehicleGroupID}/photos/common/{slot}/process` accepts multipart `file` or positive `source_item_id`, plus `logo=true|false`, with `vehicleGroup.update` permission.
- `DELETE /api/vehicle-groups/{vehicleGroupID}/photos/common/{slot}` removes the saved result with `vehicleGroup.update` permission.

Requests have no vehicle ID or text fields. AGC source IDs must belong to the requested group and have the slot's expected `R` or `O` meaning. The service validates template/source availability, renders through the shared photo pipeline, and replaces the saved slot only after success. Existing main-photo sources continue to require `F`.

`vehicle_group_common_photos` has one row per group and slot, with the generated media asset, optional template code and generation timestamp. Group deletion cascades to these rows. Referenced assets and templates cannot be deleted while in use. Reprocessing or deleting a result cleans up its generated asset while retaining the source bank and AGC images.

Migration 156 also records the AGC source item on each result for the [Photo-tab usage summary](vehicle-group-photo-agc-usage.md).

Apply migrations through 158 before deploying these handlers.
