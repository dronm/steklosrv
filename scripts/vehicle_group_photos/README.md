# Vehicle-group photo transformations

Python 3.10+ and ImageMagick 6 (`convert`) or 7 (`magick`) with PNG, JPEG,
WebP, and GIF support are required. No Python packages or AI calls are used.
Deploy this entire directory, including the fonts and their license.

Run from any working directory. Source and template names do not need image
extensions: the raster header selects the decoder. Animated inputs use their
first frame. Sources are never overwritten. Output is an opaque WebP image at
quality 95, stripped of source metadata, and is replaced atomically on success.

## Main glass image

```sh
python3 scripts/vehicle_group_photos/render.py \
	--mode main \
	--source /path/to/glass.webp \
	--template /path/to/photo-bank-template.png \
	--texts /path/to/texts.json \
	--output /path/to/ready.webp
```

The template must be exactly **1200 × 1600** pixels and use the composition
areas in `main-layout.json`. It includes the fixed “ОРИГИНАЛЬНЫЕ АВТОСТЁКЛА”
artwork. Texts are either a five-string JSON array in the UI order or an object:

```json
{
	"glass_type": "Лобовое стекло",
	"car": "Mercedes-Benz W211",
	"years": "2002–2009",
	"russian_name": "Мерседес-Бенц",
	"options": "Датчик дождя\nОбогрев"
}
```

The renderer preserves the checked standalone script's glass extraction:
opaque sources have only white background pixels connected to the outer
border removed. Existing source transparency is retained. The pane and cable
are preserved, the glass is contained in its subject area, and text wraps and
scales within its configured boxes. `--keep-background` skips this extraction.
ImageMagick 6 alpha checks do not depend on the version-sensitive `mean.a`.

The backend adds `--preserve-framing` for a source already framed by the editor.
This keeps the prepared source canvas, including its transparent margins, so
panning and zooming survive main-photo composition. White pixels connected to
the border are still removed and existing alpha is retained; the source
background does not cover the template artwork. Without the flag, the original
subject-trimming behavior remains unchanged. The flag is valid only for `main`.
Deploy the updated **entire script directory**, including fonts and layout files,
with the backend update; an older renderer does not recognize this flag.

## Catalog photograph with vehicle text

The `catalog` mode prints three editable fields in their supplied order:
vehicle make/model/generation, short production years, and Russian name.
It retains the complete photograph and adds a readable text panel. A logo
template is optional; its artwork is applied before the panel so it cannot
hide these fields.

```sh
python3 scripts/vehicle_group_photos/render.py \
	--mode catalog \
	--source /path/to/car.jpg \
	--texts /path/to/catalog-texts.json \
	--output /path/to/ready.webp
```

`catalog-texts.json` contains exactly three strings:

```json
["Toyota Camry XV70", "2017-24", "(Тойота Камри)"]
```

Add `--template /path/to/logo.png` to apply the logo. With no template, the
complete source is resized proportionally to a bounded canvas. Letter case
and Cyrillic characters are retained. Each field wraps and scales to fit its
own row; empty fields keep their row.

## Editable option and equipment captions

The `options` mode accepts a JSON array of editable caption lines through
`--texts`. It uses the same photo and text-panel pipeline, with an optional
`--template` logo. Blank lines are omitted and remaining rows shift upward.
An empty array saves the complete photo without a caption panel.

```json
["ОКНА В ШЁЛКЕ ПОД ОПЦИИ", "ДАТЧИК ДОЖДЯ", "КАМЕРА"]
```

`equipment` accepts one to four `--source` arguments. With no labels, its
existing 1200 × 1200 collage remains unchanged. Editable labels are added
after the complete equipment composition and optional logo. Individual
equipment photos use one source and their own caption.

## Customer photograph inside a frame

Customer and logo-only sections use the frame transformation:

```sh
python3 scripts/vehicle_group_photos/render.py \
	--mode frame \
	--source /path/to/car.jpg \
	--template /path/to/photo-bank-frame.webp \
	--output /path/to/ready.webp
```

The full photograph, including its background, is centered and contained in
the template's native canvas. The default template is a **foreground PNG/WebP
with a transparent photo opening**: it is composed over the source photo and
white letterboxing. A fully opaque foreground template is rejected because
it would conceal the photo. Prepare logo artwork on the intended final canvas;
the template dimensions determine the generated image dimensions.

`car-layout.json` can be changed without replacing the renderer. Its defaults:

```json
{
	"version": 1,
	"fit": "contain",
	"photo_rect": { "x": 0, "y": 0, "width": 1, "height": 1 },
	"template_layer": "foreground",
	"background": "white"
}
```

`photo_rect` coordinates and dimensions are normalized to the canvas (0–1).
Use a smaller rectangle to leave room for artwork. `fit: "cover"` fills that
rectangle by cropping; `contain` keeps the complete photograph. A white,
black, or `#RRGGBB` background fills unused photo space.

For an opaque background composition, set `template_layer: "background"` and
configure `photo_rect` for the photo opening. The template is drawn first and
the fitted photo is drawn over it. This allows later layout changes without a
new processing approach. Car photos never have their white background removed.

## Options and limits

Pass `--layout /path/to/layout.json` to override the mode's default layout or
`--magick /path/to/magick` to select an executable. Main layout font paths are
relative to that layout file, so a copied custom layout needs access to its
fonts.

Each input is limited to 32 MiB and 64 megapixels; output to 24 MiB. Main and
catalog fields are limited to 4000 characters each. Option/equipment captions
accept up to forty lines of 4000 characters each. Text that cannot fit its
photo area returns `TEXT_OVERFLOW` and keeps the previous output. Rendering has a
120-second overall deadline and a 20-second deadline per ImageMagick operation.
Success prints the absolute output path. Validation/rendering failure returns
a nonzero status and `STEKLO_RENDER_ERROR ` followed by JSON with a stable
`code` and an actionable English `message` on stderr. The backend maps known
codes to Russian UI messages without exposing diagnostic paths. Failed
rendering leaves an existing destination unchanged and removes intermediate
files.

Run the native composition checks with:

```sh
PYTHONDONTWRITEBYTECODE=1 python3 scripts/vehicle_group_photos/test_render.py
```

The checks render actual WebP images and verify decoded text/logo pixels,
including Cyrillic captions and catalog text with the logo disabled. Set
`STEKLO_RENDER_BASELINE` to a previous renderer directory to additionally
compare the existing main/frame output pixel for pixel.
