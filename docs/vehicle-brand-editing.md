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

Create and copy commands open the standard VehicleModel form with `vehicle_brand_id` preselected and
with a return route to the parent VehicleBrand. Edit uses the same standard VehicleModel form. This
keeps `popularity_type_id` and `vehicle_type_id` bound through their existing reference components
instead of replacing them with numeric grid inputs.

The embedded column set omits the redundant brand column and audit columns so the collection fits the
VehicleBrand form width. The standalone VehicleModel collection retains its complete column set.
