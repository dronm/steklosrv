# Vehicle photo variants (migrations 166–169)

Photos are now owned by stable generated variants in
`vehicle_group_photo_variants`, rather than individual source bodies. A saved
vehicle slot is keyed by `(vehicle_group_id, photo_variant_id, slot)`; removing
or editing a body no longer deletes its photo associations.

## Grouping and glass kinds

First select the current group's live distributed products of the requested
glass kind and their effective subgroup/body targets. Covered bodies come from
`product_vehicle_group_bodies`; explicit subgroup selections come from
`product_vehicle_group_variants`. An active selected subgroup produces a photo
variant even when it has no covered bodies. Only active applicable sources and
the active owner group form variants. Group by vehicle generation and glass kind:

- `windshield`: body types share a photo variant;
- `rear_glass`, `side_glass`, `other`: each body type has its own variants.

With no matching product bindings or live subgroup/body targets, there are zero
active vehicle subtabs. An unselected sibling, a later-created body, an unrelated
kind or a catalogue analogue link cannot extend a distribution. Immutable
`vehicle_group_product_distribution_*` snapshots are audit history, not a fallback
for removed effective targets. Analogue distribution propagation already creates
separate owner-local bindings; Photos uses the current owner's bindings only.
A bound inactive product remains distributed until its targets/binding are
removed, matching the existing photo-option semantics.

Within each covered bucket, WD absorbs all covered regional records. Without WD, each region
keeps a separate variant. Different source vehicles remain separate: worldwide
Toyota Camry does not suppress Japanese Daihatsu Altis. Restylings are combined
as an exact sorted set, such as `R0+R1` or `R0+R2`. Sources with covered bodies
use their body years. A selected subgroup without covered body targets uses its
own subgroup years instead; it contributes no fictitious body ID. If body
targets later become available, their years replace that subgroup fallback.
Across these covered sources, years use the minimum `year_from` and maximum
`year_to`; any open end keeps the result open. An unspecified body type forms
its own bucket for non-windshield glasses. Body series/index codes and body
names do not create additional variants.

The stable key excludes years, restyling numbers and display text. Those values
can change without replacing the persisted variant ID. Source body/variant IDs
are stored as provenance without source deletion cascades.

## Automatic recalculation and retained photos

Database source-mutation triggers invalidate the cached calculation before
Bodies, subgroup, analogue, group, vehicle-name or body-type writes. Migration
167 also invalidates binding/effective-target changes, distribution deletion,
product changes and product-kind changes. Photos
reads and publication automatically reconcile the requested glass kind in a
transaction. A manual recalculation action can force the same refresh.

Disappearing variants become inactive. Their photos and text remain available
in `archived_vehicles` and `archived_photos`; archives do not count as current
vehicle subtabs. Reappearing logical variants restore their previous IDs and
photos. Adding or removing WD may merge or split current buckets: prior
regional/worldwide results are retained in the archive rather than overwritten.
An explicit reuse action copies a saved archived slot to an active variant of
the same owner and kind while keeping the source slot intact.

Main and catalogue photo settings record `vehicle_signature` alongside their option
snapshot. Changed applicability or reused vehicle text sets `needs_review`;
the saved pixels remain intact until the user processes the photo again.
Processing snapshots and rechecks the variant signature before publication.
The optional multipart `vehicle_signature` also rejects obsolete defaults from
an already-open frontend. Failed or stale processing preserves the prior photo.

## Scope and API

The selected kind is saved in `vehicle_group_photo_settings.selected_glass_kind`
(default `windshield`). A GET without `glass_kind` uses that selection. Mutations
require an explicit kind, so changing the selection during rendering cannot
redirect a result. Kind values are `windshield`, `rear_glass`, `side_glass`,
`other`.

| Method | Path below `/api/vehicle-groups/{vehicleGroupID}/photos` | Input |
| --- | --- | --- |
| GET | `/vehicles` | Optional `?glass_kind=...` |
| POST | `/vehicles/settings` | JSON `{ "glass_kind": "rear_glass" }` |
| POST | `/vehicles/recalculate` | JSON `{ "glass_kind": "rear_glass" }` |
| POST | `/vehicles/{vehicleID}/{slot}/process` | Existing multipart fields plus `glass_kind`; optional `vehicle_signature` |
| DELETE | `/vehicles/{vehicleID}/{slot}` | Required `?glass_kind=...` |
| POST | `/vehicles/{vehicleID}/{slot}/reuse` | JSON `{ "glass_kind": "rear_glass", "source_vehicle_id": 123 }` |
| GET | `/common` | Optional `?glass_kind=...` |
| POST | `/common/{slot}/process` | Existing multipart fields plus `glass_kind` |
| DELETE | `/common/{slot}` | Required `?glass_kind=...` |

Vehicle state returns `glass_kind`, the four `glass_kinds`, `vehicles`, `photos`,
`archived_vehicles`, `archived_photos` and `all_source_item_ids`, alongside the
existing group/article/brand fields. Vehicles include `region_code`,
`restyling_nums`, `body_type_id`, `body_type_name` and `signature`; `id` is the
stable generated variant ID. `all_source_item_ids` includes saved vehicle and
common sources across every kind and retained archive, deduplicated for the
shared AGC usage count.

Common editable sections are stored by `(vehicle_group_id, glass_kind, slot)`
and shared by every vehicle variant of the same kind. Their option context
uses only distributed products of that kind. Comparison, packaging,
certificates and the AGC carousel remain group-level. Existing permissions
`vehicleGroup.detail` and `vehicleGroup.update` are retained.

## Migration and deployment

Apply migrations through `000169_vehicle_group_photo_section_captions` with
this backend and frontend. Migration 168 invalidates existing cached calculations
so live bodyless subgroup targets are included. It preserves all saved variant
identities and photos and makes no schema or API type change. Migration 167 retains existing variant identities and
photos and forces their cached calculations to reconcile with live distributions.
Previously generated, uncovered variants move to the archive. Migration
`000166_vehicle_group_photo_variants` introduced the variant storage. The existing vehicle/common photo associations are explicitly
approved test data and are cleared by this migration. Media assets, original
AGC sources, the photo bank, packaging and certificates are retained. Fresh
processing fills the new scopes. The down migration also clears the new
editable associations and restores the old body-owned schema; it cannot
recover those test bindings.

## Editable section captions (migration 169)

Apply `000169_vehicle_group_photo_section_captions` with the updated frontend
and renderer. `product_kinds.photo_caption` is an editable catalogue field,
separate from its plural `name`. The seeded photo captions are `лобовое стекло`,
`заднее стекло`, `боковое стекло` and `автомобильное стекло`. The vehicle-photo
state returns the selected stored caption as `glass_caption`. Existing supported
Photos filter codes and Eurocode-to-kind mappings are unchanged.
Main-photo settings store the catalogue's caption independently from the editable
visible text. Caption changes mark the saved main photo for review, and a change
during rendering rejects publication while retaining the preceding photo.

The main editor has five strings: glass caption, vehicle make/model/generation,
short years, parenthesized Russian make/model, and the option list shown at the
top of the Photos tab. Catalogue photos submit three strings in `texts`:
vehicle, short years, Russian name. Their renderer uses `catalog` mode with an
optional logo. The stored five-string shape is retained by adding two empty
strings. Legacy five-string requests are read in the previous main-field order;
migration 169 also moves saved catalogue vehicle/year/Russian values into the new
order while preserving photo assets and settings. Such previously generated
catalogue photos are marked for processing again to add their text. New processed
catalogue settings include `catalog_captions_rendered: true`.

`options_external` and `options_inside` submit ordered editable strings in
`labels`, including explicitly empty arrays when every line is removed. These
are rendered in `options` mode even with the logo disabled. Captions are saved
as `settings.labels`; repeated or edited text is allowed. A request may contain
up to 40 lines with at most 4,000 Unicode characters each. Customer and inside
glass photos keep their logo-only processing.

Individual equipment sections now support slots `equipment_1` through
`equipment_10`. Their editable captions also use `labels` and the existing
equipment renderer. UI defaults follow available eligible AGC photos in order:
antenna, camera heat, wiper heat, full heat 1/2, moulding 1/2/3, then remaining
fittings 1/2 when no moulding photo is available. Missing inputs are compacted.
The two collage slots are unchanged. Edited caption wording is stored independently
from catalogue option identity: new individual equipment settings have
`editable_captions: true` and a full option snapshot. Option changes mark these
photos for review without treating custom wording as an absent catalogue option.
Existing legacy equipment photos retain their previous selected-option review.

The migration adds the caption field, the two equipment slots, and catalogue
text normalization. It retains generated photos. Rolling back removes bindings
for unsupported equipment slots 9/10 while retaining their media assets and all
remaining photo bindings.

The shipped `scripts/vehicle_group_photos` renderer supplies the `catalog` and
`options` modes. Deploy this directory with the backend. If image settings point
`scripts_dir` at a separate existing renderer directory, update that copy or point
it at the shipped directory; the older renderer cannot process the new modes.
Its README describes runtime requirements and layout overrides.

## Regression validation

The ordinary Go suite covers grouping and API scope validation. The development
API regression test uses the existing integration fixture helpers and checks
subgroup-only and body-only distributions, unrelated kind/analogue exclusion,
new-body snapshot boundaries, empty scopes, archive/restore identity and kind
changes. A second regression verifies bodyless subgroup-year fallback and its
replacement by covered body years while preserving the variant ID. With a migrated development API and the normal integration credentials:

```bash
go test -tags=integration ./internal/apitest -run '^TestVehiclePhotoVariants(UseDistributedBodyScopes|IncludeSelectedBodylessSubgroup)$' -count=1
```
