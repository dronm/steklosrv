# Vehicle Group Glasses: original-number editor change

## Scope

The Vehicle Group edit form, **Стёкла** tab, now follows the workbook layout for the right-hand option panels.

- Cameras, Heating, and Antennas retain their natural compact height.
- A new panel named **«все варианты оригинальных номеров»** is positioned directly below them and spans all three columns.
- The OEM/OES panel remains in the sixth column.

## Persistence

No migration or new database column is introduced. The implementation uses the existing Product fields:

```text
normalized_original_nums text[]
source_original_nums     text[]
```

The fields are already present in the Go Product model and Product update service, and in the frontend Product type and Valibot schema.

## Editing behavior

The two visible rows are:

```text
в упрощенном варианте  -> normalized_original_nums
в оригинальном варианте -> source_original_nums
```

Users enter comma-separated values. The frontend converts them to arrays before calling the Product update endpoint. Whitespace and empty entries are removed; exact duplicates are collapsed while preserving order. The fields remain independent and are never merged.
