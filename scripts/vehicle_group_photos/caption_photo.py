"""Keep a complete photograph and add editable, independently fitted text rows."""

from __future__ import annotations

from pathlib import Path
import shutil
import tempfile
from typing import Any

from common import ImageMagick, RenderError, finish_output, output_path, prepare_image, validate_source
import frame_photo
from main_photo import make_text_layer

ROOT = Path(__file__).resolve().parent


def normalize_lines(value: Any, *, catalog: bool = False) -> list[str]:
	if not isinstance(value, list) or (len(value) != 3 if catalog else len(value) > 40):
		raise RenderError("Catalog requires three text fields." if catalog else "Select at most forty caption lines.")
	result: list[str] = []
	for line in value:
		if not isinstance(line, str):
			raise RenderError("Every caption must be a string.")
		line = line.replace("\r\n", "\n").replace("\r", "\n").replace("\t", " ").strip()
		if len(line) > 4000 or any(ord(character) < 32 and character != "\n" for character in line):
			raise RenderError("A caption is too long or contains unsupported control characters.")
		if catalog or line:
			result.append(line)
	return result


def render(
	source: str | Path,
	output: str | Path,
	lines: list[str],
	*,
	template: str | Path | None = None,
	layout: str | Path | None = None,
	catalog: bool = False,
	magick: str | None = None,
) -> Path:
	"""Append readable rows after optional logo framing, without covering the photo."""
	source_path = validate_source(Path(source), "Photo source")
	template_path = validate_source(Path(template), "Template") if template is not None else None
	values = normalize_lines(lines, catalog=catalog)
	originals = {source_path}
	if template_path is not None:
		originals.add(template_path)
	if layout is not None:
		originals.add(Path(layout).expanduser().resolve())
	destination = output_path(output, originals)
	im = ImageMagick(magick)
	with tempfile.TemporaryDirectory(prefix=".steklo-caption-", dir=destination.parent) as temporary:
		work = Path(temporary)
		im.workdir = work
		if template_path is not None:
			framed = work / "framed.webp"
			frame_photo.render(source_path, framed, template=template_path, layout=layout, magick=magick)
			photo = prepare_image(im, framed, work, "photo", "Framed photo")
		else:
			photo = prepare_image(im, source_path, work, "photo", "Photo source")
			if not im.has_visible_pixels(photo):
				raise RenderError("The photo source is fully transparent.", "SOURCE_TRANSPARENT")
			width, height = im.dimensions(photo)
			# Text stays legible for small source files, while large images are bounded.
			resize_width = min(1200, max(600, width))
			resize_height = max(1, round(height * resize_width / width))
			if resize_height > 1600:
				resize_width = max(1, round(resize_width * 1600 / resize_height))
				resize_height = 1600
			im.call(str(photo), "-resize", f"{resize_width}x{resize_height}", str(photo))
		width, photo_height = im.dimensions(photo)
		font = work / "caption-font.ttf"
		shutil.copyfile(ROOT / "fonts" / "DejaVuSans-Bold.ttf", font)
		margin = min(40, max(8, width // 20))
		max_font = min(44, max(18, width // 18))
		box = {
			"width": max(1, width - margin * 2), "height": max_font * 5,
			"min_font": 16, "max_font": max_font, "max_lines": 4,
			"font_path": font, "align": "center", "color": "#111827",
		}
		layers: list[tuple[Path | None, int, int]] = []
		for index, line in enumerate(values):
			if not line:
				layers.append((None, 0, max_font + 16))
				continue
			layer = work / f"caption-{index}.png"
			make_text_layer(im, line, box, f"caption {index + 1}", layer)
			line_width, line_height = im.dimensions(layer)
			layers.append((layer, line_width, max(max_font + 16, line_height + 20)))
		footer_height = sum(row_height for _, _, row_height in layers) + (24 if layers else 0)
		canvas = work / "canvas.png"
		im.call(str(photo), "-gravity", "north", "-background", "#f3f4f6", "-extent", f"{width}x{photo_height + footer_height}", str(canvas))
		y = photo_height + (12 if layers else 0)
		for layer, line_width, row_height in layers:
			if layer is not None:
				_, line_height = im.dimensions(layer)
				x = (width - line_width) // 2
				line_y = y + (row_height - line_height) // 2
				im.call(str(canvas), str(layer), "-gravity", "northwest", "-geometry", f"+{x}+{line_y}", "-compose", "over", "-composite", str(canvas))
			y += row_height
		finish_output(im, canvas, destination, work, (width, photo_height + footer_height))
	return destination
