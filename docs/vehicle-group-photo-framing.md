# Vehicle-group photo framing

Newly processed photos use a fixed canvas from `config.json`:

```json
{
	"product_images": {
		"vehicle_group_photos": {
			"output": {
				"width": 1200,
				"height": 1600,
				"background": "#FFFFFF"
			}
		}
	}
```

The same defaults apply when older configuration files omit `output`. The frontend reads them through `GET /api/vehicle-groups/{vehicleGroupID}/photos/format`; dimensions are never accepted from a processing request. The response also includes `main_frame: {width, height}` derived from the configured main layout's `subject` rectangle. The main-photo editor and source preparation use this photo-area size, while the completed main photo uses the configured final output canvas. This avoids shrinking the glass by putting a full portrait canvas inside the template's landscape opening. A missing/invalid main layout omits `main_frame` and prevents main-photo processing without blocking other photos. This configuration affects subsequent explicit processing only. Reading the page, deploying this change, or changing configuration does not rewrite saved photos or AGC carousel originals.

File upload, drag/drop and Ctrl+V use **Обрезать** by default. AGC and photo-bank sources use **Разместить целиком**. The shared dialog supports changing this mode, moving the source, zooming, resetting, confirmation and cancellation. Ctrl+V is handled only in the focused photo input/dialog and does not intercept ordinary text fields. Clipboard image data follows the same validation and framing path as an uploaded file.

Single-photo multipart processing accepts an optional `framing` JSON object:

```json
{
	"mode": "crop",
	"zoom": 1,
	"offset_x": 0,
	"offset_y": 0
}
```

`crop` uses cover scaling; `contain` fits the full source. `zoom` multiplies that base scale and must be between 0.1 and 5. Offsets are displacement from the centered placement, measured in output-width/output-height units; each is between -2 and 2. Unsupported keys and invalid values are rejected. Collage processing accepts a `framings` array aligned with `sources`; a `null` entry uses the source-specific default.

The server uses ImageMagick to auto-orient and frame the original before text/logo composition. All newly saved final images, including no-logo paths and comparison/packaging/certificates, have the configured dimensions. If an existing composition uses a different canvas, its complete result is fitted onto the configured canvas without cropping its lettering or logo. The main renderer receives `--preserve-framing`, retaining normal white-background masking while preserving the framed source's transparent margins; deploy the updated `scripts/vehicle_group_photos` directory with this change.

Custom uploads are retained separately as original media assets. Existing photo settings JSON records their IDs/URLs, framing recipe, output format and existing option/vehicle dependencies. Sources referenced by a saved result cannot be deleted or replaced. AGC/photo-bank originals remain separate from generated output. No schema migration is required.

Install ImageMagick with WebP support. The executable comes from `photo_rendering.magick_path`, falling back to `preview.magick_path` or local executable discovery. Framing is bounded by image bytes, decoded pixels, memory/disk/output limits and the existing rendering timeout. Failures leave the previous saved result intact.
