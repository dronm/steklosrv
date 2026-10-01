# Photos of manufacturer brands and glass options

The catalogue **«Фото брендов производителей ветровых стёкол с опциями»** stores one optional photo for each manufacturer brand and glass option combination.

Apply migration `000149_product_brand_glass_photos.up.sql` using the project's normal migration command before starting the updated backend. It creates the `photo_color` PostgreSQL enum, `product_brand_glass_photos` table, list view, admin permissions and application routes. No existing catalogue data is changed.

## Fields

| Field | Behaviour |
| --- | --- |
| `id` | Generated integer key |
| `product_brand_id` | Required reference to `product_brands.id` |
| `photo_color` | Required: `clear`, `blue`, `green`, `athermal`, `gray` or `bronze` |
| `is_acoustic` | Acoustic glass; default `false` |
| `has_hud` | HUD projection; default `false` |
| `has_full_heat_wire` | Full windshield heating using wires; default `false` |
| `bsz_manufactured` | Manufactured at Борский Стекольный Завод; default `false` |
| `media_asset_id` | Optional text reference to an existing image in `media_assets` |
| `is_active` | Availability flag; default `false`, enabled explicitly when the entry is ready |
| `created_at`, `updated_at` | Server timestamps; `updated_at` is maintained by a database trigger |

`athermal` is an ordinary separate photo color. It has no tint precedence or special matching logic.

The unique index contains exactly `product_brand_id`, `photo_color`, `is_acoustic`, `has_hud`, and `has_full_heat_wire`. **`bsz_manufactured` and `is_active` do not distinguish combinations.** An inactive entry still reserves its combination. Attempting a duplicate returns HTTP 409 with a Russian message.

## API

| Method | Endpoint | Purpose |
| --- | --- | --- |
| `POST` | `/api/product-brand-glass-photos` | Create; returns the generated `id` and server timestamps |
| `GET` | `/api/product-brand-glass-photos` | Standard collection with `params` paging, filtering and ordering |
| `GET` | `/api/product-brand-glass-photos/{id}` | Details with brand labels and media URLs |
| `PATCH` | `/api/product-brand-glass-photos/{id}` | Partial update; omitted fields are preserved |
| `DELETE` | `/api/product-brand-glass-photos/{id}` | Delete a catalogue entry, preserving its media asset |

All endpoints require a session and the corresponding `productBrandGlassPhoto.*` permission. Migration 149 grants these permissions to `admin`; other roles can be granted them through the existing permissions system.

List and detail responses include `product_brand_name`, `product_brand_code`, `product_brands_ref`, and media metadata. `stored_url` and `preview_url` use the configured public images URL prefix; internal storage paths are not exposed.

Create requires only a brand and a color. Omitted Boolean columns use the database's `false` defaults. Set `is_active: true` explicitly to activate a completed entry. `media_asset_id: null` is allowed during creation and clears an existing photo during PATCH. Blank asset IDs are also normalized to null. Referenced assets must exist and have an image content type.

Upload photos through the existing `/api/media-assets` endpoint, then use the returned text ID in the catalogue. The media asset cannot be deleted while referenced by a brand glass photo. Removing a catalogue entry or clearing its photo makes the asset eligible for deletion when it has no other references.

## Frontend routes

| Route name | Path |
| --- | --- |
| `productBrandGlassPhotos` | `/product-brand-glass-photos` |
| `productBrandGlassPhotoCreate` | `/product-brand-glass-photos/new` |
| `productBrandGlassPhotoEdit` | `/product-brand-glass-photos/:id` |

The collection route is available to the application route catalogue and menu constructor. Add it to the desired administrator-defined menu, or open `/product-brand-glass-photos` directly. The collection groups rows by brand, with bold full-width collapsible headings. It loads bounded batches and paginates complete brand groups, so a brand is never split across pages. Search, photo-color and active-entry filters are available.

Creation and editing use a standalone form. `MediaAssetUpload.vue` is shared with the existing photo-bank form and supports selecting an existing asset, choosing or dropping one new image, a local preview before upload, upload progress, and the uploaded image preview. Uploading creates a reusable media asset; Save binds it to the catalog entry. A selected file awaiting upload blocks Save until it is uploaded or its selection is discarded. Clearing the media reference removes the catalog binding and does not delete the shared file.

## Verification

Model tests cover all six enum values, invalid and null colors, and the distinction between an omitted asset and explicit null. Service tests cover duplicate conflict conversion and optional media response URLs. `internal/apitest/product_brand_glass_photos_test.go` covers defaults, the exact uniqueness rule including the excluded BSZ flag, partial updates, photo clearing, list filtering and asset deletion protection against a running application with migration 149 applied.

## Initial combinations from brand_photos.xlsx

Migration `000150_product_brand_glass_photos_seed.up.sql`, applied after migration 149, imports the workbook's **327 combinations across 15 brand codes**. Each worksheet data row contains its own brand code; merged display headings such as NordGlass, Fuyao and Xinyi are not used for matching.

Brands are matched by exact `product_brands.code` and `product_class_code_main = 'OEM'`, with one explicitly requested source-code mapping: workbook `Lemson` matches stored code `SL`. When multiple records qualify, one is selected: prefer the manufacturing type named `триплекс`, then the lowest brand ID. This resolves the two OEM AGC entries without duplicating their combinations. No brand-name lookup, alternate classes, case conversion or automatic brand creation are used.

Run `docs/sql/product_brand_glass_photos_seed_preflight.sql` to inspect the actual database matches before applying the migration. It shows all 15 source codes, candidate records, the number of eligible OEM matches and the selected ID. The migration checks every source code before insertion and aborts the entire transaction with the missing codes if any exact OEM match is absent.

The checked-in brand catalogue in migration 126 has no main-class OEM matches for **NG, BGW, BSG, KDM, XYG and SL (workbook Lemson)**. XYG has OEM only as its alternate class, and SL has main class ANL. The live catalogue may have changed; the preflight query reports its actual state. Resolve discrepancies in the catalogue or explicitly revise the import rule before retrying. Migration 150 does not change brand codes or classes.

Color mappings are `чистое → clear`, `голубое → blue`, `зелёное → green`, `атерм. → athermal`, `серое → gray` and `бронзовое → bronze`. The acoustic, HUD and wire-heating flags are true for `акустик`, `проекция` and `ПО` respectively, otherwise false. BSZ `+` is true and `-` is false; the workbook has 62 BSZ combinations.

The workbook contains no photographs. New entries have `media_asset_id = NULL` and `is_active = false`, with database-generated timestamps. Existing combinations are skipped using the exact five-column unique key; their photos, activity, BSZ values, IDs and timestamps remain unchanged. Reapplying the seed does not create duplicates.

The down migration deliberately retains catalogue data, because entries may predate the import or receive photos and manual edits afterward. It does not attempt to delete business records by matching the workbook's option combinations.
