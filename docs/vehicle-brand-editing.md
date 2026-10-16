# Vehicle brand and model editing

## Country ownership

`public.vehicle_brands.country_id` is the canonical country reference for a vehicle brand.

The deprecated `country_catalogue_item_code` field was removed by migration
`000113_vehicle_brands_country_id`. During migration, an empty `country_id` is resolved by matching
the old country catalogue item to `public.countries.name`. The migration stops with an explicit
error when a brand cannot be resolved; it never assigns an arbitrary country.

The backend contracts now expose:

- `VehicleBrand.country_id` for create, detail, and update operations;
- `VehicleBrandList.country_id` for filtering and sorting;
- `VehicleBrandList.countries_ref` for the country description shown in collection grids.

The edit form must bind `country_id` to the `/api/countries` reference service. Generic
`catalogue_items` country codes are no longer part of the VehicleBrand contract.

## VehicleBrand form layout

The `/vehicle-brands` collection opens the standalone brand form for create,
edit, and copy. Editing or double-clicking a saved brand opens
`/vehicle-brands/:id`, where its fields, including `name_short`, are shown above
the embedded vehicle model collection. Saving a newly created or copied brand
opens the saved-brand page so its models can be managed immediately.

`name_short` is an optional editable string of up to 16 characters. Migration
`000161_vehicle_brands_name_short` backfills all 86 supplied mappings by canonical
name or an explicit alias. Unknown brands keep `NULL`; absent seed names are
reported with `NOTICE` rather than inserted with an invented country. The list
projection also exposes the raw `popularity_type_id`, matching the key used by
the full form.

Migration `000162_vehicle_brands_menu` adds the collection link to existing active
role and user menus whose effective role already has `vehicleBrand.list`. It
preserves existing links, including disabled links, and grants no permissions.
Menu additions are retained on rollback because the route already existed and
may have been customized after migration.

Existing cached menus refresh after `main_menu.cache_ttl` (15 minutes by default)
or a normal menu edit invalidates the cache. The `/vehicle-brands` URL can be
opened directly while waiting for the new link to appear.

The form uses proper references for:

- country (`CountryReference`, stored as `country_id`);
- popularity (`PopularityTypeReferenceInput`, stored as `popularity_type_id`).

`is_active`, `created_at`, and `updated_at` are displayed in one status/audit group.

## Nested VehicleModel collection

The VehicleBrand edit page embeds the existing VehicleModel collection control; it does not maintain
a second model editor. The embedded collection filters `/api/vehicle-models` by the saved brand's
`vehicle_brand_id`.

The collection is unavailable while a brand is being created or copied because no persistent brand
ID exists yet. It is rendered only on the saved VehicleBrand edit route.

Create and edit commands use the collection library's inline row editor in both
the embedded and standalone VehicleModel collections. Saving or cancelling a row
keeps the saved VehicleBrand page open. An embedded new row inherits the parent
`vehicle_brand_id`; inline edits do not change this association. Copy continues to
open the standard VehicleModel form with the parent brand and return route
preselected.

`VehicleModel.name_short` is optional unrestricted text, stored as `NULL` when no
value is supplied. Migration `000164_vehicle_models_name_short` adds the column
and appends it to `vehicle_models_list` together with the nullable raw
`popularity_type_id` and `vehicle_type_id` keys. The inline reference editors use
these keys and the existing `vehicle_brand`, `popularity_type`, and `vehicle_type`
descriptions; they do not replace references with numeric inputs. VehicleModel
CRUD preserves the short name when the field is omitted and clears it for JSON
`null`.

The embedded column set omits the redundant brand column and audit columns so the collection fits the
VehicleBrand form width. The standalone VehicleModel collection retains its complete column set.
