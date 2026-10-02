# Vehicle group photos

For the subgroup sections **ГЛАВНОЕ ФОТО**, **ФОТО АВТО (справочник)** and **ФОТО АВТО (клиенты)**, see [subgroup photo rendering](vehicle-group-subgroup-rendering.md). Those sections use their own photo-bank template references and Python renderers.

Migration `000145_vehicle_group_photos` adds three saved photo slots to each vehicle group. The **comparison** and **packaging** slots belong to the group. The **certificate** slot belongs to each individual row in `product_vehicle_groups`, so a group with multiple articles keeps a separate result for each article. The `logo` checkbox is stored as a group setting only; it does not currently modify images.

The photo bank must contain active entries with active image assets before processing:

| Purpose | Default code/category |
| --- | --- |
| Fixed comparison image | code `comparison_manufacturers` |
| Random packaging image | category `packed_glass` (one or more entries) |
| Background behind an AGC PDF | code `certificate_vertical` |
| Certificate fallback when the selected article has no AGC certificate | code `certificate_horizontal` |

All four values can be overridden under `product_images.vehicle_group_photos` using `comparison_code`, `packaging_category`, `certificate_vertical_code`, and `certificate_horizontal_code`. Missing or inactive required entries cause a clear process error; no placeholder entry is created automatically.

Processing comparison selects the fixed bank image. Packaging randomly selects an active entry in the configured category, preferring a different code from the currently saved one if another exists. These slots reference their bank asset directly. They do not switch randomly while viewing the page. When an AGC certificate link exists for the chosen binding, processing requires its previously downloaded, usable PDF. It renders page one and composes it on the vertical bank image, creating a new PNG `media_assets` row. An existing AGC link whose local PDF is absent or invalid is an error; it does not trigger the fallback. If no AGC certificate link exists, processing saves the horizontal bank asset as the certificate slot. PDF files remain separate from media assets. The certificate row records bank code and certificate number/source at generation time; composed asset metadata records the same provenance.

The API uses the existing `vehicleGroup.detail` and `vehicleGroup.update` permissions:

- `GET /api/vehicle-groups/{vehicleGroupID}/photos` returns `{vehicle_group_id, logo, comparison, packaging, certificate_bindings}`. Each binding contains `{binding_id, product_id, article, agc_code, has_certificate, photo}`; the array is empty when there are no bindings. Each saved photo has `{media_asset_id, image_url, preview_url, source_code, source_kind, generated_at}`. `image_url` is the original full resolution image; `preview_url` is the thumbnail if available, or the original otherwise.
- `PATCH /api/vehicle-groups/{vehicleGroupID}/photos/settings` with `{ "logo": true }` saves the checkbox.
- `POST /api/vehicle-groups/{vehicleGroupID}/photos/{comparison|packaging|certificate}/process` takes `{ "binding_id": 123 }` for the certificate slot; the other slots take `{}`.
- `DELETE /api/vehicle-groups/{vehicleGroupID}/photos/{comparison|packaging|certificate}` clears the slot, with `?binding_id=123` for the certificate slot. The bank image and AGC PDF remain untouched. Each mutation returns the full state as the GET route does.

All result assets are restricted from deletion while they are referenced by a slot. Replacing or clearing a composed certificate attempts to remove the now unused generated asset; if another feature references it, that asset remains. Deleting a product binding or vehicle group cascades its slot rows, but it does not yet garbage collect generated assets formerly referenced by those rows.

Install Poppler (`pdftoppm` executable on `PATH`) and ImageMagick. Composition uses `product_images.preview.magick_path` and has a 45 second processing limit. Ensure `http.request_timeout` exceeds that limit and `http.write_timeout` allows the response. Example settings are `120s` and `180s` respectively; the bundled config currently uses a longer write timeout. Set `agc.certificateDir` or rely on its parser default (`agc-certificates` next to `agc.imageDir`) and keep downloaded PDFs at that location. ImageMagick never receives an arbitrary PDF path from the API request.
