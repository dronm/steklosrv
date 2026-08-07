# Product images

## Storage design

Product images are stored as one row per image in `public.product_images`.

This is intentional. A separate table is better than a JSONB array for this case because:

- image order can be indexed and changed transactionally;
- one image can be deleted without rewriting a whole JSONB array;
- PostgreSQL can enforce `product_id` foreign keys and unique `(product_id, sort_order)`;
- future fields such as watermark status, moderation status, source URL, or file hash can be added without rewriting application logic.

The database stores only relative file paths. The filesystem root is configured in `product_images.root_dir`.

## Multiple servers

Use the same `product_images.root_dir` mount on every application server, for example NFS, GlusterFS, CephFS, or another shared POSIX filesystem. The database should not contain server-local absolute paths.

For larger installations, move the storage backend behind an interface and use S3/MinIO. Keep the same database table and store object keys in `stored_path` and `preview_path`.

## Config

Example:

```json
"product_images": {
	"root_dir": "data/product-images",
	"public_url_prefix": "/media/product-images",
	"serve_static": true,
	"download_timeout": "30s",
	"max_file_size": 20971520,
	"allowed_content_types": [
		"image/jpeg",
		"image/png",
		"image/webp",
		"image/gif"
	],
	"preview": {
		"enabled": true,
		"dir_name": "preview",
		"width": 320,
		"height": 320,
		"quality": 85,
		"format": "jpg",
		"magick_path": "convert"
	},
	"remove_watermarks": {
		"enabled": false,
		"mode": "api",
		"timeout": "180s",
		"prompt": "Remove all repeated translucent watermark letters from the entire image. Preserve the product exactly: shape, edges, glass tint, reflections, shadows, and clean catalog background. Do not change product geometry. Do not add new text or logos. Final result must look like a clean unwatermarked product photo.",
		"api": {
			"url": "https://api.openai.com/v1/images/edits",
			"api_key": "",
			"api_key_env": "OPENAI_API_KEY",
			"model": "gpt-image-2",
			"image_field": "image[]",
			"prompt_field": "prompt",
			"output_format": "png",
			"size": "",
			"quality": ""
		},
		"script": {
			"path": "",
			"args": ["{input}", "{output}", "{prompt}"]
		}
	}
}
```

On Ubuntu 22.04 with the distro package, use:

```json
"magick_path": "convert"
```

With ImageMagick 7 AppImage, use the absolute path, for example:

```json
"magick_path": "/opt/ImageMagick-7.1.2-26-gcc-x86_64.AppImage"
```

The service runs the command in this form:

```bash
{magick_path} source -auto-orient -thumbnail WIDTHxHEIGHT\> -strip -quality QUALITY preview
```

## Watermark removal

`RemoveWatermarks` rewrites the stored product image and regenerates its preview. The original file is backed up during processing and restored if the database update or preview generation fails.

Two processing modes are supported:

- `api`: sends a multipart request directly from Go. No `curl`, shell quoting, or temporary scripts are needed.
- `script`: runs a configured executable. The script must create the output file path passed in `{output}`.

For API mode, keep the key outside the JSON file where possible:

```bash
export OPENAI_API_KEY=...
```

For script mode, configure for example:

```json
"remove_watermarks": {
	"enabled": true,
	"mode": "script",
	"timeout": "180s",
	"prompt": "Remove watermarks...",
	"script": {
		"path": "/opt/scripts/remove-watermarks.sh",
		"args": ["{input}", "{output}", "{prompt}"]
	}
}
```

## Implemented service methods

- `List(ctx, productID)`
- `UploadFile(ctx, ProductImageUploadFileInput)`
- `UploadFromURL(ctx, models.ProductImageURLUploadInput)`
- `Delete(ctx, models.ProductImageDeleteInput)`
- `DeleteByImageID(ctx, imageID)`
- `Move(ctx, models.ProductImageMoveInput)`
- `MoveUpByImageID(ctx, imageID)`
- `MoveDownByImageID(ctx, imageID)`
- `SetOrder(ctx, models.ProductImageSetOrderInput)`
- `ApplyChanges(ctx, models.ProductImageApplyChangesInput)`
- `ApplyChangesStubByImageID(ctx, imageID)`
- `RemoveWatermarks(ctx, models.ProductImageRemoveWatermarkInput)`
- `RemoveWatermarksByImageID(ctx, imageID)`

## Current routes

Routes that fit the existing simple path binder are wired:

- `GET /api/products/{productID}/images`
- `DELETE /api/product-images/{imageID}`
- `PATCH /api/product-images/{imageID}/move-up`
- `PATCH /api/product-images/{imageID}/move-down`
- `PATCH /api/product-images/{imageID}/apply-changes`
- `PATCH /api/product-images/{imageID}/remove-watermarks`

The upload service methods are implemented, but the HTTP binding for multipart upload and JSON body upload-from-URL should be wired with your project’s `webapp` body/multipart binder. The uploaded sandbox did not include the local replaced `github.com/dronm/webapp` source, so I did not invent binder APIs that may not exist in your local package.

Suggested final endpoints:

- `POST /api/products/{productID}/images` with `multipart/form-data`, field `file`.
- `POST /api/products/{productID}/images/from-url` with JSON body `{ "url": "https://...", "name": "optional.jpg" }`.
- `PATCH /api/products/{productID}/images/order` with JSON body `{ "images": [{ "id": "...", "sort_order": 1 }] }`.
