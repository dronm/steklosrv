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

## Photo-bank catalog

`media_bank_entries` gives a stored asset a stable semantic code for reuse. Each entry has a unique `code`, a display `name`, `media_bank_entry_category_id`, optional `subject_year`, `layout_orientation`, and `format_label`, and a `media_asset_id` pointing to the actual file. The same file may serve several catalog entries. A category, such as `production_facilities`, can contain several entries, each with its own code.

For example, `certificate_cups_2026_a3_landscape` and `certificate_cups_2026_a4_portrait` identify different variants, while `packed_glass_crate_warehouse` identifies another asset. The A3/A4 label describes the intended use; pixel dimensions alone do not establish a paper format. Files still use the configured media-asset MIME types and size limit.

- `POST /api/media-bank-entries` creates a catalog entry for an already uploaded asset and returns its `code`.
- `GET /api/media-bank-entries` lists catalog entries with the usual collection filters.
- Categories are maintained separately in `media_bank_entry_categories` (`id`, unique `code`, display `name`). Use `GET/POST /api/media-bank-entry-categories` and `GET/PATCH/DELETE /api/media-bank-entry-categories/{id}`. The list uses the standard collection parameters and notifications. Entry writes require `media_bank_entry_category_id`; read responses also include the derived `category_code` and `category_name`. Categories referenced by entries cannot be deleted.
- `GET /api/media-bank-entries/{code}` returns the entry, including asset metadata and public image URLs, for administrative inspection.
- `GET /api/media-bank-entries/{code}/resolve` returns an entry only when both the entry and its asset are active. This is the lookup intended for future card assembly.
- `PATCH /api/media-bank-entries/{code}` changes the entry's details or asset binding while keeping its semantic code fixed.
- `DELETE /api/media-bank-entries/{code}` removes the catalog entry, not the stored asset. An asset still referenced by an entry cannot be deleted.

The category field accepts an existing suggestion or a new code. Categories are derived from catalog entries, so a code disappears from suggestions when its final entry is deleted; no separate category record is created.

`media_sets` remains the ordered gallery that an offer may select through `product_offers.media_set_id`. The current offer generator writes text drafts; it does not yet populate media sets from photo-bank codes. When implementing automatic photo selection, store the chosen asset IDs for each published card if older cards must retain their original images. Replacing a media asset file in place keeps its ID and changes the bytes seen through that ID.

### Category catalogue migration

Migration `000148_media_bank_entry_categories` preserves all existing category codes, creates one category for each distinct code, and replaces the writable entry `category_code` with a required foreign key. Initial category names equal the codes; set their Russian names in the category catalogue. The down migration restores each entry's category code. Category names and unused categories are discarded by rollback.

The frontend route `/media-bank-entry-categories` is available for administrator menus as «Категории фотобанка». Its edit page follows the existing CardBlock/CardBlockLine master-detail pattern: save the category first, then manage its filtered photo-bank entries. New entries are prefilled with the category, and Back returns to its edit page. Photo-bank forms select an existing category through the standard reference component. Packaging-photo selection resolves the configured category code through the category table.
