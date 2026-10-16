# Vehicle-group body analogues

The **Кузова** tab calculates an analogue summary for every vehicle-group subgroup. The values are display projections: they are derived from subgroup twins and active body data and are not stored as mutable text caches.

## Source relations

The calculation uses:

- `vehicle_group_variants` for subgroup years, region, restyling, and vehicle-group ownership;
- `vehicle_group_variant_twins` for analogue relationships;
- `vehicle_groups`, `vehicle_models`, and `vehicle_brands` for generation and vehicle names;
- `vehicle_group_bodies` for series, indexes, body years, body name, and body type;
- `vehicle_body_types`, joined by `vehicle_body_type_id`, for the current body-type label and expanded description;
- `vehicle_regions` for market names and descriptions.

Twin relationships are treated as an undirected connected graph. Therefore, when A is linked to B and B is linked to C, every subgroup in that component receives A, B, and C in its analogue calculation.

## API

```http
GET /api/vehicle-groups/{vehicleGroupID}/bodies/analogues
```

Permission:

```text
vehicleGroupBody.list
```

Response:

```json
[
	{
		"vehicle_group_variant_id": 101,
		"analogue": "Toyota Camry (XV70/71) VIII (2017-2021 г.) / Daihatsu Altis (XV70) V (2017-2021 г.)",
		"vehicles": [
			"Toyota Camry / Тойота Камри 8 поколение (2017, 2018, 2019, 2020, 2021 годы выпуска) в кузове XV70 (ASV70, AXVH70, GSV70, AXVH71, AXVH75) 4D Sed / Sedan (четырёхдверный седан)"
		]
	}
]
```

The frontend indexes this array by `vehicle_group_variant_id`.

## Compact `аналоги` value

The subgroup footer uses this structure:

```text
<brand> <model> (<series or generation code>) <generation Roman numeral> <restyling> (<years> г.) <market>
```

Rules reproduced from the vehicle workbook:

1. Between generation code and body series, use the value containing the largest slash-separated alternative set. Example: `XV70/71` instead of `XV70`.
2. The first restyling is written as `рестайлинг`; later ones keep their number.
3. An open end year is written as `н.в.`.
4. World/global region is omitted.
5. A non-world region is omitted when that vehicle group has only one non-world region.
6. If a twin has another brand or model, it is included as a separate `/`-separated analogue part.
7. The target subgroup is listed first. Other connected analogue subgroups follow in deterministic brand/model/year order.

## Expanded `список`

Every active body of every connected subgroup produces one expanded description:

```text
<brand/model Latin> / <brand/model Russian> <generation> поколение <restyling> (<year list> годы выпуска) <market phrase> в кузове <body> <body type>
```

Rules reproduced from the workbook comments:

1. Use the non-alternating/minimum slash-code variant for the body description.
2. `рестайлинг 1` becomes `рестайлинг`; `2` becomes `второй рестайлинг`, and so on.
3. World/global region is omitted.
4. A region is omitted when it is the only non-world region in its source vehicle group.
5. If indexes exist, render `series (index1, index2, ...)`.
6. If indexes do not exist, put the selected series/generation code in parentheses.
7. A body name such as `GR Sport` precedes the series/index expression.
8. Body type `description` values stored as `(Russian) Latin` are rendered as `Latin (Russian)`. An absent description falls back to `name`, then `title`.
9. Duplicate final descriptions are removed case-insensitively.

## Frontend behavior

Each subgroup footer contains:

- the `аналоги` label;
- the calculated compact string;
- a `список ↓` / `список ↑` toggle.

Expanding the list displays the server-calculated vehicle descriptions. The list is refreshed after body create/update/delete and after analogue merge/unlink operations.

## Ownership

The calculated values are deliberately not written to `descr_cache` or another table. Changes to body codes, years, vehicle names, regions, or twin relationships are reflected on the next request without cache invalidation logic.
