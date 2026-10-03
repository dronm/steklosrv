# AGC photo usage in the Photo tab

The bottom of the vehicle-group Photo tab shows **ИСПОЛЬЗОВАНО: used из available** for the selected AGC carousel.

- `available` is the number of imported photo items in the selected carousel, matching the AGC bank displayed in the tab.
- `used` is the number of distinct items referenced as sources by currently saved prefix or common photos in this group. Reusing one source for multiple prefixes counts once. A right-hand temporary preview does not count until processing succeeds.
- The background is green only when `used > 0` and `used === available`. Partial usage, no usage, and an empty carousel are red.

The summary updates after initial loading, carousel selection/import/shift, successful processing, replacement and deletion. Reopening the form reloads the saved source references. Switching carousels counts only sources belonging to the newly selected carousel.

## Persistence

Migration **156** adds nullable `source_item_id` foreign keys to `vehicle_group_subgroup_photos` and `vehicle_group_common_photos`. A successfully processed AGC source saves its item ID in the same transaction as the resulting photo, whether or not a bank template is selected. A local file replacement writes `NULL`, and deleting a result removes its usage. The existing source ownership and image freshness checks still run before saving.

The read APIs return `source_item_id` with each saved photo. The GUI derives its count from these persisted references and the selected carousel, rather than storing a separate counter that could become stale. Deleting an AGC item sets its references to `NULL` while retaining generated photos.

The migration backfills earlier photos using explicit `source_item_id` metadata on their generated media asset, restricted to an existing item in the same group. Missing, malformed, removed or foreign-group sources remain untracked. Earlier AGC photos saved without a template did not record source metadata; process those photos again to establish their usage. Uploaded files are not inferred to be AGC sources by filename or image similarity.

Apply migration 156 after migration 155 and before deploying the new handlers. The renderer and request payloads are unchanged.
