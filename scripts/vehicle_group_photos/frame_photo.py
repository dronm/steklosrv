"""Place a complete car photograph inside a reusable photo-bank frame."""

from __future__ import annotations

import math
from pathlib import Path
import re
import tempfile
from typing import Any

from common import ImageMagick, RenderError, finish_output, output_path, prepare_image, read_json, validate_source

ROOT = Path(__file__).resolve().parent


def validate_layout(value: Any) -> dict[str, Any]:
	if not isinstance(value, dict) or value.get("version") != 1:
		raise RenderError("Unsupported car layout version; expected version 1.")
	if set(value) - {"version", "fit", "photo_rect", "template_layer", "background"}:
		raise RenderError("Car layout contains an unsupported setting.")
	if value.get("fit") not in {"contain", "cover"}:
		raise RenderError("Car layout fit must be 'contain' or 'cover'.")
	if value.get("template_layer") not in {"foreground", "background"}:
		raise RenderError("Car layout template_layer must be 'foreground' or 'background'.")
	color = value.get("background")
	if not isinstance(color, str) or not (color in {"white", "black"} or re.fullmatch(r"#[0-9a-fA-F]{6}", color)):
		raise RenderError("Car layout background must be white, black, or a #RRGGBB color.")
	box = value.get("photo_rect")
	if not isinstance(box, dict) or set(box) != {"x", "y", "width", "height"}:
		raise RenderError("Car layout photo_rect requires normalized x, y, width, and height.")
	x, y, width, height = (box[key] for key in ("x", "y", "width", "height"))
	if any(type(number) not in {int, float} or not math.isfinite(number) for number in (x, y, width, height)):
		raise RenderError("Car layout photo_rect values must be finite numbers.")
	if x < 0 or y < 0 or width <= 0 or height <= 0 or x + width > 1 or y + height > 1:
		raise RenderError("Car layout photo_rect must fit inside the normalized 0–1 canvas.")
	return value


def render(
	source: str | Path,
	output: str | Path,
	*,
	template: str | Path,
	layout: str | Path | None = None,
	magick: str | None = None,
) -> Path:
	source_path = validate_source(Path(source), "Car source")
	template_path = validate_source(Path(template), "Template")
	layout_path = (Path(layout) if layout else ROOT / "car-layout.json").expanduser().resolve()
	settings = validate_layout(read_json(layout_path))
	destination = output_path(output, {source_path, template_path, layout_path})
	im = ImageMagick(magick)
	with tempfile.TemporaryDirectory(prefix=".steklo-render-", dir=destination.parent) as temporary:
		work = Path(temporary)
		im.workdir = work
		photo = prepare_image(im, source_path, work, "source", "Car source")
		frame = prepare_image(im, template_path, work, "template", "Template")
		width, height = im.dimensions(frame)
		if not im.has_visible_pixels(photo):
			raise RenderError("The car source is fully transparent. Use a source with visible pixels.", "SOURCE_TRANSPARENT")
		if settings["template_layer"] == "foreground" and im.is_opaque(frame):
			raise RenderError("A foreground car template must have a transparent photo opening. Use a transparent PNG/WebP frame, or configure template_layer='background' and photo_rect.", "TEMPLATE_OPAQUE")
		box = settings["photo_rect"]
		x, y = round(box["x"] * width), round(box["y"] * height)
		right, bottom = round((box["x"] + box["width"]) * width), round((box["y"] + box["height"]) * height)
		photo_width, photo_height = right - x, bottom - y
		if photo_width < 1 or photo_height < 1:
			raise RenderError("Car layout photo_rect is smaller than one pixel on this template.")
		resize = f"{photo_width}x{photo_height}" + ("^" if settings["fit"] == "cover" else "")
		fitted = work / "fitted.png"
		im.call(str(photo), "-resize", resize, "-gravity", "center", "-background", settings["background"], "-extent", f"{photo_width}x{photo_height}", "+repage", str(fitted))
		canvas = work / "canvas.png"
		im.call("-size", f"{width}x{height}", "xc:" + settings["background"], str(canvas))
		composite = work / "composite.png"
		if settings["template_layer"] == "foreground":
			im.call(str(canvas), str(fitted), "-gravity", "northwest", "-geometry", f"+{x}+{y}", "-compose", "over", "-composite", str(composite))
			im.call(str(composite), str(frame), "-gravity", "northwest", "-geometry", "+0+0", "-compose", "over", "-composite", str(composite))
		else:
			im.call(str(canvas), str(frame), "-gravity", "northwest", "-geometry", "+0+0", "-compose", "over", "-composite", str(composite))
			im.call(str(composite), str(fitted), "-gravity", "northwest", "-geometry", f"+{x}+{y}", "-compose", "over", "-composite", str(composite))
		finish_output(im, composite, destination, work, (width, height))
	return destination
