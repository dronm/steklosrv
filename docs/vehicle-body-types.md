# Vehicle body types

Migration `000165_vehicle_body_types_id_references.up.sql` makes
`vehicle_body_types` the catalogue used by body type selections and references.
Apply it after migration 164, then deploy the matching backend and frontend.

If an earlier version of migration 165 failed because a legacy table or
constraint was missing, its transaction rolled back the schema and data changes.
Replace the migration files with the corrected version. If the migration tool
reports dirty version 165, run `make migfix 164`, then `make migup` to apply the
corrected file.

| Field | Meaning |
| --- | --- |
| `id` | Stable reference key |
| `name` | Short list/search label, such as `4D Sed` |
| `article_code` | Nullable, unique article fragment, such as `4DSED` |
| `title` | Nullable heading text, such as `4D седан` |
| `description` | Nullable expanded body type description |

The generic `code` column is removed. Article fragments do not serve as foreign
keys. Names remain unique without regard to case; titles and descriptions can
repeat. Empty article fragments are normalized to NULL, and multiple rows can
have NULL fragments.

## Existing data

The migration seeds the 40 definitions from `vehicle_body_types.xlsx`, retaining
existing IDs and activity flags for matched rows. It recognizes the old coupe,
truck and pickup aliases. Generic or custom body types retain their own records
and descriptions; they are not assigned an assumed door count. Referenced types
that existed only in the old `catalogue_items` body type group are materialized
in `vehicle_body_types` before references are converted.

Group bodies use nullable `vehicle_body_type_id` with a foreign key to
`vehicle_body_types.id`. Existing legacy `vehicle_bodies` ID references remain
valid. The old catalogue items are retained, but body type consumers use the
direct catalogue.

The legacy `public.vehicles` table is optional. The migration converts its JSON
references only when the table exists; it does not create an obsolete table.
Group body references are converted regardless of whether this table exists.
The migration also accepts absent or renamed legacy constraints and indexes;
the obsolete columns remove their attached constraints automatically. Required
code references still have to resolve, and new ID foreign keys are enforced.

Legacy `vehicles.body` JSON uses `body_type: {id, name}`. The ID identifies the
type, and the API resolves the name from the current catalogue on save, detail
and list. Client-supplied names are not authoritative. Vehicle saves validate
the ID and hold a parent-row lock through the write; catalogue deletion checks
these JSON references when the legacy table exists and returns a conflict when
the type is in use. SQL
foreign keys protect relational references.

Nonempty legacy references must map unambiguously. Invalid or ambiguous
references abort the migration with a diagnostic instead of being cleared.

## Display and article generation

Autocomplete searches `name`, displays `name`, and stores the ID. Reference
`descr` values come from the current name. Expanded analogue and offer text
uses `description`, falling back to `name` and then `title`.

`article_code` is available for product article composition. This catalogue
change does not introduce a new article composition rule or rewrite existing
product articles.

Raw AGC body type text and Eurocode side-glass body type codes are external
source values and retain their existing meaning.

## Import and rollback

The body type CSV import columns are now:

```text
id,name,article_code,title,description
```

The import updates rows by ID and validates duplicate names/article fragments.
It preserves existing activity flags and creation timestamps.

The down migration restores code-based references and the original names for
unchanged existing records. It retains newly created catalogue records needed
by existing references. Migration-owned rollback metadata records the original
codes and names; do not edit that metadata manually.
