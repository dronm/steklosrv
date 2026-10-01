# AGC carousel for vehicle groups

Migrations `000146` and `000147` add carousels for AGC photos to the vehicle group Photos tab. Each imported carousel belongs to `(vehicle_group_id, agc_code)`, regardless of product binding. Each import copies up to ten files from the AGC parser's local image directory to managed `media_assets`. Neither a unified `products` row nor a `product_vehicle_groups` binding is required. The parser's `products_agc.attrs.image` array supplies image order, URL, and downloaded file path. The user can enter an exact `products_agc.agc_code` or an unambiguous AGC `products.article_num`; an exact source code takes precedence.

Migration `000147` moves existing binding-based imports into group/source-keyed rows without changing their item IDs, asset IDs, positions, meaning codes, meaning sources, source URLs, or import timestamps. It preserves the old selected binding column as a rollback shadow; the new selected carousel ID is set only for already imported carousels. An old selection with no imported photos remains available in the shadow column. Rollback refuses to run while a carousel has no surviving original binding, so it cannot silently delete unbound imports.

Endpoints use `vehicleGroup.detail` to read and `vehicleGroup.update` to mutate:

| Method | Path | Body |
| --- | --- | --- |
| GET | `/api/vehicle-groups/{id}/photos/carousel` | — |
| POST | `/api/vehicle-groups/{id}/photos/carousel/import` | `{"article":"..."}` |
| PATCH | `/api/vehicle-groups/{id}/photos/carousel/selection` | `{"carousel_id":123}` |
| PATCH | `/api/vehicle-groups/{id}/photos/carousel/items` | `{"carousel_id":123,"items":[{"id":1,"position":10,"meaning_code":"F"}]}`; `items` must include **every** saved photo in that carousel |
| PATCH | `/api/vehicle-groups/{id}/photos/carousel/items/shift-right` | `{"carousel_id":123,"position":3}`; shift the occupied box at position 3 and every later occupied box right one place |

Every response has `vehicle_group_id`, `selected_carousel_id` (0 if none), and `carousels`. Each carousel has `id`, `product_id` (0 when no processed product exists), `article`, `agc_code`, and `items`. Imported photos remain visible even if the product or binding later disappears. Each item has `id`, `position`, `media_asset_id`, `image_url`, `preview_url`, `meaning_code`, `meaning_source`, `source_index`, and `source_url`. Import selects that carousel. The article displayed is the unified product's `article_num` if available, otherwise its AGC source code.

The first three source photos receive `F`, `R`, `O`. Subsequent meanings consume photos in order: `A` for a known antenna feature, `OK` for camera heating, `OSH` for wiper heating, `PO1/PO2` for full heating, and `M1/M2/M3` when the unified product has a definite effective `moulding_type`. If no unified product exists, only `F/R/O` are assigned automatically. Inapplicable identifiers leave no gaps. Remaining photos have an empty meaning for manual classification. `F1/F2` are available manually because the parsed model cannot reliably identify other fittings. Classification uses source order and product attributes; it does not inspect the image pixels.

On repeated import, matching source URLs retain their manually chosen meanings (including an empty meaning) and exact box positions. When the original image checksum also matches, the item ID, original and cleaned assets, and selected image version are retained. A changed source image starts a new item with its new original and no cleaned result. New photos occupy the first available positions. Images no longer present at the source are removed. Automatically assigned meanings are recalculated. If a manual meaning occupies a code, a colliding automatic meaning is blank. The import processes at most ten images. It checks all source files, stages managed copies, then replaces the carousel and selected ID in one database transaction. A failed import preserves the previous saved items and removes the staged assets. Redundant staged copies and replaced assets are deleted after commit when unreferenced. A deleted group cascades its carousel rows but does not automatically garbage collect its assets.

`PATCH .../items` permits distinct positions from 1 through 10, including sparse layouts after a drag into an empty box. Nonempty meaning codes must be unique per carousel. A drag preserves the existing meaning source; changing a code marks it as manual.

`PATCH .../items/shift-right` requires an occupied starting box. It leaves that box empty, moves each photo at or after that position one box right while preserving its meaning and image versions, and removes the photo formerly in box 10 if present. The shift and removal commit together. After commit, the service attempts to delete all versions of the removed photo if no other reference uses them. Reimporting the AGC article may bring that source photo back.

The AGC parser downloads photos to `agc.imageDir`. If a recorded file is missing when the user imports an article, the import fetches the missing image from the configured AGC host into its own `agc.imageDir`, then copies it to managed `media_assets`. This handles existing rows with stale `file_name` values and API instances without the parser's local cache, provided the instance can reach AGC and its configured credentials work. The parser now records `file_name` only after a successful download or verification of a cached file. The import still needs writable `agc.imageDir`, `product_images` storage, and a preview processor. A SQL query against `attrs.image` can list candidate articles and recorded paths, but cannot confirm that the corresponding files exist on the API host.

## Reversible watermark removal

Migration `000152_vehicle_group_agc_watermark_versions` backfills each existing item with its current asset as the original. Each item retains `original_media_asset_id`, an optional `watermark_removed_media_asset_id`, and its active `media_asset_id`. The active asset must be one of those two versions. Originals and cleaned results remain protected from deletion and file replacement while referenced, including when that version is inactive.

The photo header has a removal button beside the drag handle. Removal immediately saves a new media asset and selects it. The existing image stays visible while processing. Restore selects the original; use-cleaned selects the saved result. Both actions survive reloads and require no AI call. An explicit retry always processes the original and replaces only the latest cleaned result. Other carousel items and existing subgroup photos remain independent.

| Method | Path | Behavior |
| --- | --- | --- |
| POST | `/api/vehicle-groups/{id}/photos/carousel/items/{itemID}/remove-watermarks` | Create and select a new result from the original |
| PATCH | `/api/vehicle-groups/{id}/photos/carousel/items/{itemID}/restore-original` | Select the retained original |
| PATCH | `/api/vehicle-groups/{id}/photos/carousel/items/{itemID}/use-cleaned` | Select the retained result |

These routes take no request body, require `vehicleGroup.update`, validate item ownership, and return the complete carousel state. Items additionally expose `original_media_asset_id`, `original_image_url`, `watermark_removed_media_asset_id`, `watermark_removed_image_url`, `watermarks_removed` (the active version is cleaned), and `has_watermark_removed_image`.

Processing releases its database connection before calling the external processor. Publishing the result rechecks the item's original, active version, cleaned result, checksum, and revision. If another operation changed that state, publishing fails and the unused result is cleaned up. Reordering an unchanged item preserves its identity and versions. Duplicate removals for one item on the same API instance are rejected while processing is running.

The shared `github.com/dronm/steklomarket/pkg/watermark` package accepts a context, local source/output paths, and API or script configuration. Scripts receive a private copy of the input, preserving the original even when the script edits its input file. It has no product, session, database, or HTTP-handler dependency. Services use `newWatermarkProcessor` to adapt `product_images.remove_watermarks`; the old product-image processor delegates to the same package. API input supports PNG, JPEG, and WebP. Output is fully decoded and bounded; use PNG, JPEG, or GIF output. The supplied API configuration already requests PNG. API responses must contain `data[0].b64_json`.

The removal route and browser request allow 400 seconds; the supplied processor timeout is 300 seconds. Keep the processor timeout below the route/browser limits with time left for storage and preview generation. Ensure the HTTP server and reverse proxy allow the complete request; the supplied server write timeout is already 400 seconds.

The AGC section shows the existing `GET /api/proxy-ai/balance` value, refreshes it when opened and after a removal attempt, and includes a manual refresh button. That endpoint retains its `proxyAI.balance` permission. Balance failures have their own message and do not discard a saved photo or the last known balance. The balance request allows 10 seconds.

The subgroup main-photo action copies the currently active `F` carousel image. A later restore or retry does not rewrite an already saved subgroup photo. Use its existing Process action to create a new snapshot. The subgroup editor continues to retain its right-hand temporary preview and display saved photos using `image_url`.
