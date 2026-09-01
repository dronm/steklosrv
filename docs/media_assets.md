# Media assets and sets

`media_assets` stores one reusable image file and its generated preview. It is intentionally independent of products, vehicle subgroups, and marketplaces.

`media_sets` names an ordered reusable collection. `media_set_items` is the many-to-many link and owns the order inside each set. Deleting a set deletes its links only; deleting an asset is rejected while any set references it.

The existing `product_images` storage configuration is retained for compatibility. New files are written below `assets/<asset-id>/`, and previews use the existing ImageMagick preview settings.

## API

- `POST /api/media-assets` — multipart upload with `file`, `name`, `description`, and `is_active`.
- `GET /api/media-assets` — filtered/paged collection.
- `GET /api/media-assets/{id}` — asset metadata and public URLs.
- `PATCH /api/media-assets/{id}` — update descriptive fields.
- `POST /api/media-assets/{id}/file` — replace the physical file while keeping the asset ID and all set links.
- `DELETE /api/media-assets/{id}` — delete an unreferenced asset and its files.
- CRUD `/api/media-sets` — manage set headers.
- `GET|POST /api/media-sets/{id}/items` — list or add set items.
- `PATCH|DELETE /api/media-sets/{id}/items/{assetID}` — reorder or remove a set item.

Product-level and subgroup-level media bindings belong in separate link tables and are intentionally deferred until the effective-product ownership model is finalized.
