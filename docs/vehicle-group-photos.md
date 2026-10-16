# Vehicle group photos

For stable vehicle variants, glass-kind scope, retained archives and migrations 166–168, see [vehicle photo storage](vehicle-group-vehicle-photos-migration.md). Variant subtabs use the current owner and glass kind’s live distributed subgroup/body targets, then combine restylings and covered body years (subgroup years when no body is covered); WD absorbs covered regional records within each vehicle and glass/body scope.

For the vehicle sections **ГЛАВНОЕ ФОТО**, **ФОТО АВТО (справочник)** and **ФОТО АВТО (клиенты)**, see [vehicle photo rendering](vehicle-group-photo-rendering.md). Those sections use server-resolved [predefined templates](vehicle-group-predefined-photo-templates.md) and Python renderers.

Migration `000145_vehicle_group_photos` adds saved photo slots. The **comparison** and **packaging** slots belong to the group. Each row in `product_vehicle_groups` keeps its own **certificate** result. Migration `000154_vehicle_group_packaging_templates` also adds a group-level certificate fallback for groups with no product bindings and persistent packaging template selections. The comparison and certificate actions are labelled **Загрузить**; packaging retains **Скачать и обработать**.

The packaging section has a **Логотип** checkbox, saved immediately per group via the `logo` API setting. With it enabled the server resolves bank code `logo_template`; with it disabled the bank source is saved without an overlay. Migration 157 converts existing selected/remembered decorations into enabled checkboxes for existing groups. Inactive or missing template files prevent processing and leave the current saved image intact. Legacy packaging selection/default columns are retained for rollback and ignored by current handlers.

The photo bank must contain active entries with active image assets before processing:

| Purpose | Default code/category |
| --- | --- |
| Fixed comparison image | code `comparison_manufacturers` |
| Random packaging image | category `packed_glass` (one or more entries) |
| Background behind an AGC PDF | code `certificate_vertical` |
| Certificate fallback when the selected article has no AGC certificate | code `certificate_horizontal` |

All four values can be overridden under `product_images.vehicle_group_photos` using `comparison_code`, `packaging_category`, `certificate_vertical_code`, and `certificate_horizontal_code`. Missing or inactive required entries cause a clear process error; no placeholder entry is created automatically.

Processing comparison selects the fixed bank image. Packaging randomly selects an active entry in the configured category, preferring a different code from the currently saved one if another exists. With Логотип enabled, it uses `logo_template`, the same local `frame` renderer and `photo_rendering.car_layout_path` as **ФОТО АВТО (справочник)** and **ФОТО АВТО (клиенты)**. The result is a new WebP media asset with source/template provenance. The standard foreground layout requires a PNG/WebP template with a transparent photo opening. With Логотип disabled, packaging references the bank source directly. Checkbox changes do not regenerate the saved photo until the process action is pressed. Source/template files and the logo setting are rechecked before publishing a result; failures preserve the previous result. Replacing or deleting a generated packaging image attempts to remove its unused asset.

These slots do not switch randomly while viewing the page. When an AGC certificate link exists for the chosen binding, processing requires its previously downloaded, usable PDF. It renders page one and composes it on the vertical bank image, creating a new PNG `media_assets` row. An existing AGC link whose local PDF is absent or invalid is an error; it does not trigger the fallback. If no AGC certificate link exists, processing saves the horizontal bank asset as the certificate slot. When the group has no product bindings, **Загрузить** saves the horizontal bank asset in the group-level `certificate` slot without requiring `binding_id`. Groups with product bindings still require a selected article and retain their separate article results. PDF files remain separate from media assets. The certificate row records bank code and certificate number/source at generation time; composed asset metadata records the same provenance.

The API uses the existing `vehicleGroup.detail` and `vehicleGroup.update` permissions:

- `GET /api/vehicle-groups/{vehicleGroupID}/photos` returns `{vehicle_group_id, logo, comparison, packaging, certificate, certificate_bindings}`. `logo` is the packaging checkbox. `certificate` is the saved group fallback. Each binding contains `{binding_id, product_id, article, agc_code, has_certificate, photo}`; the array is empty when there are no bindings. Each saved photo has `{media_asset_id, image_url, preview_url, source_code, source_kind, generated_at}`. `image_url` is the original full resolution image; `preview_url` is the thumbnail if available, or the original otherwise.
- `PATCH /api/vehicle-groups/{vehicleGroupID}/photos/settings` with `{ "logo": true|false }` saves the packaging checkbox. Arbitrary template selection is no longer accepted.
- `POST /api/vehicle-groups/{vehicleGroupID}/photos/{comparison|packaging|certificate}/process` takes `{ "binding_id": 123 }` for an article certificate; other slots and the group certificate fallback take `{}`. Packaging returns `source_kind: "framed_photo_bank"` when rendered with a template.
- `DELETE /api/vehicle-groups/{vehicleGroupID}/photos/{comparison|packaging|certificate}` clears the slot, with `?binding_id=123` for an article certificate and no binding parameter for the group fallback. The packaging logo setting remains saved. The bank image and AGC PDF remain untouched. Each mutation returns the full state as the GET route does.

All result assets are restricted from deletion while they are referenced by a slot. Replacing or clearing a composed certificate attempts to remove the now unused generated asset; if another feature references it, that asset remains. Deleting a product binding or vehicle group cascades its slot rows, but it does not yet garbage collect generated assets formerly referenced by those rows.

Install Poppler (`pdftoppm` executable on `PATH`) and ImageMagick. Composition uses `product_images.preview.magick_path` and has a 45 second processing limit. Ensure `http.request_timeout` exceeds that limit and `http.write_timeout` allows the response. Example settings are `120s` and `180s` respectively; the bundled config currently uses a longer write timeout. Set `agc.certificateDir` or rely on its parser default (`agc-certificates` next to `agc.imageDir`) and keep downloaded PDFs at that location. ImageMagick never receives an arbitrary PDF path from the API request.
