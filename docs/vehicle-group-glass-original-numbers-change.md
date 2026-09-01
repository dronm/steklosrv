# Vehicle Group Glasses: original-number editor

## Scope

The Vehicle Group edit form, **Стёкла** tab, shows **«все варианты оригинальных номеров»** below the compact feature panels. Every OEM number is displayed as one two-row pair; all pairs stay in one horizontal, non-wrapping strip with horizontal overflow.

```text
[ 51117165445      × ]  [ 4G0845099A      × ]  [+]
[ 51 11 7 165 445    ]  [ 4G0 845 099 A     ]
```

The first row is **«в упрощенном варианте»** and the second is **«в оригинальном варианте»**. `+` creates a new simplified value inline. The formatted row is read-only. There is no bulk/modal editor.

## Persistence

`product_original_numbers` is the authoritative storage:

```text
id
product_id
vehicle_brand_id
article_num
article_num_formatted
format_rule_id
is_primary
sort_order
created_at
updated_at
```

The old product columns `primary_original_num`, `normalized_original_nums`, and `source_original_nums` are removed. `products_list.primary_original_num` is retained only as a derived view field for existing list/search presentation.

When a number is added from Vehicle Group → Стёкла, `vehicle_brand_id` comes from `vehicle_group -> vehicle_model -> vehicle_brand`. The backend normalizes the typed number by uppercasing it and removing whitespace, `-`, and `.` presentation separators, then formats it and persists both forms.

## Formatting rules

`vehicle_brand_original_number_format_rules` is an administrative catalogue with in-grid editing:

```text
id
vehicle_brand_id
match_pattern
replacement
priority
description
manual_only
is_active
```

Automatic rules are evaluated by priority and regular-expression match. `manual_only` is used for brands whose supplied rule is “визуальный анализ!”. If no automatic rule matches, the simplified article is still accepted and persisted as its formatted representation instead of being discarded.

The persisted formatted representation is intentionally not recomputed on every read. This makes it stable input for marketplace/card generation. Editing a formatting rule affects newly created or explicitly re-saved/recalculated numbers, not historical rows implicitly.
