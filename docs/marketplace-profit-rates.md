# Marketplace profit rates

Migration `000176_marketplaces_profit_rate_id` adds the nullable foreign key
`marketplaces.profit_rate_id`. Migration
`000177_marketplaces_profit_rate_projection` installs the reference function and
read view. Apply both before deploying the updated backend.

`GET /api/marketplaces` uses `public.marketplaces_list`.
`GET /api/marketplaces/{code}` uses `public.marketplaces_detail` after migration
178. Both include `profit_rate_id` and a nullable `profit_rate` reference;
the detail projection also includes the marketplace settings:

```json
{
	"profit_rate_id": 3,
	"profit_rate": {
		"keys": { "id": 3 },
		"descr": "Стандартная"
	}
}
```

Create and update requests write only `profit_rate_id`. Send `null` to clear the
reference. An omitted field in a PATCH request leaves the current value intact.
Unassigned marketplaces remain in list/detail results with both fields set to
`null`. Inactive rates still appear on existing marketplace references.

The editable SQL definitions are kept in:

- `migrations/sql/profit_rates_ref.sql`
- `migrations/sql/marketplaces_list.sql`
- `migrations/sql/marketplaces_detail.sql`

The migration contains the same definitions so normal migration deployment is
sufficient; no separate SQL script execution is required. Rolling back migration
177 removes the view and function, leaving migration 176's foreign key intact.
Restore the preceding backend version when rolling back the projection.

The frontend marketplace form supports selecting, changing, and clearing the
profit rate. Copying a marketplace preserves its selection. The marketplace
collection displays the reference description and searches by the selected
rate's ID.
