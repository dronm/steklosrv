# Vehicle-group photo rendering

Vehicle photos use [predefined photo-bank templates](vehicle-group-predefined-photo-templates.md) resolved on the server. Processing creates the image before saving it. Multipart requests send the logo checkbox instead of a template reference.

| Section | Renderer | Template |
| --- | --- | --- |
| ГЛАВНОЕ ФОТО | Glass masking and the existing five text fields | `main_template`, required 1200 × 1600 image using the tested main layout |
| ФОТО АВТО (справочник) | Photograph fitted into a frame/logo canvas | `logo_template` when Логотип is enabled |
| ФОТО АВТО (клиенты) | Same frame/logo renderer | `logo_template` when Логотип is enabled |

Rendered results are WebP. Disabling Логотип in either car-photo section still applies the configured output canvas and source framing. Rendering uses Python's standard library and ImageMagick; it does not call AI. See [photo framing](vehicle-group-photo-framing.md) for dimensions, upload/AGC defaults, clipboard input and deployment.

## Main photo

Upload the previously supplied `assets/template.png` to an active photo-bank entry with code `main_template`. The server always uses that entry for **ГЛАВНОЕ ФОТО**. The fixed artwork, including «ОРИГИНАЛЬНЫЕ АВТОСТЁКЛА», belongs to the template image. The renderer supplies the glass and variable text.

The main renderer preserves the standalone script's tested layout, white-border background masking, alpha handling and bundled DejaVu fonts. Its five inputs remain glass type, car, years, Russian name and options. Text is fitted to the configured boxes; text that cannot fit produces an error rather than being silently cut. The template must be exactly 1200 × 1600 pixels. A custom main layout can change the boxes while retaining that canvas.

## Car-photo frame/logo convention

The selected bank image defines the output canvas size. By default the source photo is centered and fitted with `contain` onto a white canvas, then the template is placed above it. The source photograph's background is retained. Use a PNG or WebP template with a transparent or partly transparent photo area. A completely opaque foreground template is rejected because it would hide the photograph.

The default photo rectangle covers the whole canvas. Opaque template artwork can cover parts of the photo. For a frame with a border, set the rectangle to its opening so all of the photograph sits inside the border. `contain` preserves the full photo; `cover` deliberately crops to fill the rectangle. No attempt is made to guess the opening in arbitrary artwork.

`scripts/vehicle_group_photos/car-layout.json` controls this convention:

```json
{
	"version": 1,
	"fit": "contain",
	"photo_rect": { "x": 0, "y": 0, "width": 1, "height": 1 },
	"template_layer": "foreground",
	"background": "white"
}
```

Rectangle coordinates are fractions of the template canvas. For example, an opening inset by 8% on every side uses `{"x": 0.08, "y": 0.08, "width": 0.84, "height": 0.84}`. `template_layer: "background"` draws the template first and the photo over it, allowing opaque artwork with a configured opening. Background values are `white`, `black` or a six-digit hexadecimal color. This shared layout applies to both car-photo sections, packaging, and the [group-level common photos](vehicle-group-common-photos.md).

## Deployment

Deploy the entire `scripts/vehicle_group_photos` directory, including both layout files, Python modules, fonts and font license. Install Python 3.10 or newer and ImageMagick with WebP support. No pip packages are needed.

The renderer directory replaces `scripts/subgroup_photos`, and this document replaces `vehicle-group-subgroup-rendering.md`. Remove those old paths after merging the new files. Update any explicit `scripts_dir`, `main_layout_path`, and `car_layout_path` values to the new directory before removing the old scripts.

The configuration key is now `product_images.vehicle_group_photos.photo_rendering`. Existing `subgroup_rendering` configuration is still read, preserving custom executable, layout and timeout settings. When both keys are present, explicit `photo_rendering` fields take priority; other legacy overrides remain. Explicit filesystem paths are preserved exactly and must be updated as described above. Newly written configuration uses only `photo_rendering`.

Optional configuration fragment to merge into the existing configuration:

```json
{
	"product_images": {
		"vehicle_group_photos": {
			"photo_rendering": {
				"python_path": "/usr/bin/python3",
				"scripts_dir": "/opt/steklo/scripts/vehicle_group_photos",
				"magick_path": "/usr/bin/convert",
				"timeout": "120s",
				"main_layout_path": "/opt/steklo/scripts/vehicle_group_photos/main-layout.json",
				"car_layout_path": "/opt/steklo/scripts/vehicle_group_photos/car-layout.json"
			}
		}
	}
}
```

Without overrides, Python is `python3`, scripts are `scripts/vehicle_group_photos` relative to the backend's working directory and the rendering limit is 120 seconds. Layout paths default to the bundled files. ImageMagick uses the explicit rendering setting, the existing preview executable setting, or script discovery of `magick`/`convert`. Prefer absolute paths when running the backend as a service. The executable for ImageMagick 7 is `magick`; ImageMagick 6 uses `convert`.

The processing endpoint has a 400-second route timeout, while the current frontend allows 300 seconds. Keep the rendering timeout below these limits and allow time for storing the result and generating its thumbnail. `http.write_timeout` and the reverse proxy timeout must also allow the operation; a short server write timeout can close the response even when rendering succeeds.

## Standalone calls

Run from the backend project directory:

```bash
python3 scripts/vehicle_group_photos/render.py --mode main --source glass.webp --template template.png --texts texts.json --output ready.webp
python3 scripts/vehicle_group_photos/render.py --mode frame --source car.jpg --template frame.png --output car-ready.webp
```

`texts.json` accepts the existing five-string array or the standalone renderer's named text object. `--layout` selects a custom layout and `--magick` selects an executable. PNG, JPEG, WebP and GIF raster inputs are accepted; animated inputs use their first frame. The output is a new WebP file. Original source and template files are not overwritten. Failures print `STEKLO_RENDER_ERROR` followed by a JSON error code and English diagnostic; the backend maps those codes to Russian GUI messages.

## Service behavior

The backend resolves the selected bank entry to its local media asset rather than fetching its public URL. It validates and snapshots the source/template before rendering and records rendering provenance on the generated asset. The selected entry must remain active and refer to the same asset/version when the result is saved. A failed rendering or stale template leaves the previously saved photo intact.

The source preview on the right remains available after processing. Replacing or deleting a generated vehicle photo releases its generated asset; source bank assets and AGC carousel originals are retained. Apply migrations through 168 for the current variant and glass-kind workflow. See [vehicle identity and migration](vehicle-group-vehicle-photos-migration.md).
