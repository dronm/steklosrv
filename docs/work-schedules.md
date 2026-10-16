# Contacts and working hours

Apply migration `000170_work_schedules.up.sql` after migration 169 and restart
the backend so its permission map reloads. Migration 170 creates the catalogue,
imports all ten rows from `WorkSchedule.xlsx`, grants administrator CRUD access,
and adds **Контакты и график работы** under **Справочники** in the administrator
menu. The Vue collection at `/work-schedules` edits rows directly in the grid.

## Data contract

`public.work_schedules` contains these writable fields:

| Field | Format | Required |
| --- | --- | --- |
| `name` | Location/service caption, up to 250 characters | Yes |
| `days` | Display text such as `ежедневно` or `будни`, up to 100 characters | Yes |
| `start_time`, `end_time` | Local 24-hour `HH:MM`, for example `08:00` | Yes |
| `time_zone` | Display text such as `GMT+5`, up to 100 characters | Yes |
| `city` | Up to 250 characters | No |
| `address` | Up to 1024 characters | No |
| `phone_number` | Up to 100 characters | No |
| `contact` | Contact person's name/caption, up to 1024 characters | No |
| `sort_order` | Nonnegative integer; ties ordered by ID | Yes |
| `is_active` | Boolean controlling inclusion on site cards | Yes |

Optional text is stored as an empty string, never `null`. `id`, `created_at`, and
`updated_at` are calculated by the server. The update trigger refreshes
`updated_at`. Duplicate captions are allowed, including the two `склад (AGC)`
entries for different cities. Times are local captions with no timezone
conversion; overnight and equal-time intervals remain editable.

The seed preserves source spelling, blank contacts, and unfinished `???`
addresses/phone numbers. Fill these fields in the catalogue when the details
are available; no replacement contact data is invented.

## API

All endpoints require an authenticated session and the corresponding
`workSchedule.*` permission. The migration grants only the administrator role.

| Method | Path | Permission |
| --- | --- | --- |
| `GET` | `/api/work-schedules` | `workSchedule.list` |
| `GET` | `/api/work-schedules/{id}` | `workSchedule.detail` |
| `POST` | `/api/work-schedules` | `workSchedule.create` |
| `PATCH` | `/api/work-schedules/{id}` | `workSchedule.update` |
| `DELETE` | `/api/work-schedules/{id}` | `workSchedule.delete` |

Create returns HTTP 201 with the generated ID. List uses the normal collection
envelope (`rows`, `agg`) and supports pagination, filters and sorting; default
sorting is `sort_order`, then `id`. `search_column` searches location, hours and
contact text. PATCH validates only supplied fields, preserves omitted fields,
and supports clearing optional strings and setting `is_active` to `false`.
Invalid hours or empty required text return HTTP 400; absent IDs return HTTP 404.

```json
{
	"name": "офис",
	"days": "ежедневно",
	"start_time": "08:00",
	"end_time": "20:00",
	"time_zone": "GMT+5",
	"city": "г. Тюмень",
	"address": "ул. Молодёжная, дом. 57, офис 1",
	"phone_number": "",
	"contact": "Дмитрий",
	"sort_order": 10,
	"is_active": true
}
```

## Card generation

The **КОНТАКТЫ И ГРАФИК РАБОТЫ** section uses every active row, ordered by
`sort_order`, then `id`, on every vehicle-variant site card. It is shared site
content rather than per-product fitment data. Saved catalogue changes are read
on the next preview request. Inactive rows are excluded.

Rollback removes the catalogue and permissions. It preserves customized menu
items, marking the catalogue's registered route inactive.
