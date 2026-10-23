"""The proven 1200 × 1600 main-photo mask and text compositor."""

from __future__ import annotations

from pathlib import Path
import re
import shutil
import tempfile
from typing import Any

from common import ImageMagick, RenderError, escape_label, finish_output, output_path, prepare_image, read_json, validate_source

ROOT = Path(__file__).resolve().parent
FIELDS = ("glass_type", "car", "years", "russian_name", "options")


def normalize_texts(value: Any) -> dict[str, str]:
	if isinstance(value, list):
		if len(value) != len(FIELDS):
			raise RenderError("The text array must contain exactly five strings.")
		value = dict(zip(FIELDS, value))
	if not isinstance(value, dict):
		raise RenderError("Texts must be an object or an array of five strings.")
	unknown = set(value) - set(FIELDS)
	if unknown:
		raise RenderError("Unknown text fields: " + ", ".join(sorted(unknown)))
	result: dict[str, str] = {}
	for field in FIELDS:
		text = value.get(field, "")
		if not isinstance(text, str):
			raise RenderError(f"'{field}' must be a string.")
		text = text.replace("\r\n", "\n").replace("\r", "\n").replace("\t", " ").strip()
		if len(text) > 4000 or any(ord(character) < 32 and character != "\n" for character in text):
			raise RenderError(f"'{field}' is too long or contains unsupported control characters.")
		result[field] = text
	if sum(map(len, result.values())) > 20000:
		raise RenderError("The total text length must not exceed 20000 characters.")
	return result



def validate_layout(layout: Any, base: Path) -> dict[str, Any]:
	if not isinstance(layout, dict) or layout.get("version") != 1:
		raise RenderError("Unsupported layout version; expected version 1.")
	canvas = layout.get("canvas", {})
	if canvas != {"width": 1200, "height": 1600}:
		raise RenderError("This template requires a 1200 × 1600 canvas.", "MAIN_TEMPLATE_SIZE")
	for key in ("subject", "title", "vehicle", "russian", "options"):
		box = layout.get(key, {})
		try:
			x, y, width, height = (box[name] for name in ("x", "y", "width", "height"))
			if any(type(number) is not int for number in (x, y, width, height)):
				raise ValueError()
			if x < 0 or y < 0 or width < 1 or height < 1 or x + width > 1200 or y + height > 1600:
				raise ValueError()
			if key != "subject":
				if any(type(box[name]) is not int for name in ("min_font", "max_font", "max_lines")):
					raise ValueError()
				if not 8 <= box["min_font"] <= box["max_font"] <= 250 or not 1 <= box["max_lines"] <= 12:
					raise ValueError()
				color = box["color"]
				if not isinstance(color, str) or len(color) > 128 or not re.fullmatch(r"(?:#[0-9a-fA-F]{3,8}|[a-zA-Z]+|rgba?\([0-9.,% ]+\))", color):
					raise ValueError()
				if type(box.get("line_spacing", 0)) is not int or not -60 <= box.get("line_spacing", 0) <= 60:
					raise ValueError()
				font = (base / box["font"]).resolve()
				if not font.is_file():
					raise RenderError(f"Missing bundled font: {box['font']}")
				box["font_path"] = font
				if box.get("align", "center") not in {"center", "east", "west"}:
					raise ValueError()
			layout[key] = box
		except (KeyError, TypeError, ValueError) as error:
			raise RenderError(f"Invalid layout box: {key}") from error
	return layout


def wrap_text(im: ImageMagick, text: str, font: Path, size: int, width: int) -> str:
	lines: list[str] = []
	for paragraph in text.split("\n"):
		words = paragraph.split()
		if not words:
			lines.append("")
			continue
		line = words[0]
		for word in words[1:]:
			candidate = line + " " + word
			if im.measure(candidate, font, size)[0] <= width:
				line = candidate
			else:
				lines.append(line)
				line = word
		lines.append(line)
	return "\n".join(lines)


def fit_text(im: ImageMagick, text: str, box: dict[str, Any], name: str) -> tuple[str, int]:
	padding = 40 if box.get("outline") else 4
	width, height = box["width"] - padding, box["height"] - padding
	def candidate(size: int) -> tuple[str, bool]:
		try:
			wrapped = wrap_text(im, text, box["font_path"], size, width)
			spacing = round(box.get("line_spacing", 0) * size / box["max_font"])
			actual_width, actual_height = im.measure(wrapped, box["font_path"], size, spacing)
		except RenderError as error:
			# A very long word can exceed ImageMagick's measurement-canvas policy.
			# That size cannot fit; font, decoder, timeout, and other errors remain errors.
			if re.search(r"(?:convert|magick)(?:\.exe)?: (?:width or height exceeds limit|image dimensions exceed limit)", str(error), re.IGNORECASE):
				return text, False
			raise
		line_count = wrapped.count("\n") + 1
		return wrapped, actual_width <= width and actual_height <= height and line_count <= box["max_lines"]
	best, fits = candidate(box["min_font"])
	if not fits:
		raise RenderError(f"'{name}' does not fit its template area. Shorten the text or edit layout.json.", "TEXT_OVERFLOW")
	wrapped, fits = candidate(box["max_font"])
	if fits:
		return wrapped, box["max_font"]
	best_size = box["min_font"]
	low, high = best_size + 1, box["max_font"] - 1
	while low <= high:
		size = (low + high) // 2
		wrapped, fits = candidate(size)
		if fits:
			best, best_size = wrapped, size
			low = size + 1
		else:
			high = size - 1
	return best, best_size


def make_text_layer(im: ImageMagick, text: str, box: dict[str, Any], name: str, path: Path) -> None:
	wrapped, size = fit_text(im, text, box, name)
	arguments = [
		"-background", "none", "-font", str(box["font_path"]),
		"-pointsize", str(size), "-gravity", box.get("align", "center"),
		"-interline-spacing", str(round(box.get("line_spacing", 0) * size / box["max_font"])),
		"-fill", box["color"],
	]
	if box.get("outline"):
		arguments.extend(["-stroke", "white", "-strokewidth", "3"])
	arguments.append("label:" + escape_label(wrapped))
	arguments.extend(["-trim", "+repage"])
	if box.get("outline"):
		arguments.extend([
			"-bordercolor", "none", "-border", "16",
			"(", "+clone", "-blur", "0x6", "-channel", "A", "-evaluate", "multiply", "1.8", "+channel", ")",
			"+swap", "-compose", "over", "-composite",
		])
	arguments.append(str(path))
	im.call(*arguments)



def render(
	glass: str | Path,
	output: str | Path,
	texts: dict[str, str] | list[str],
	*,
	template: str | Path,
	layout: str | Path | None = None,
	keep_background: bool = False,
	preserve_framing: bool = False,
	magick: str | None = None,
) -> Path:
	"""Render atomically from the original source; return the absolute output path."""
	glass_path = validate_source(Path(glass), "Glass source")
	template_path = validate_source(Path(template), "Template")
	layout_path = (Path(layout) if layout else ROOT / "main-layout.json").expanduser().resolve()
	settings = validate_layout(read_json(layout_path), layout_path.parent)
	values = normalize_texts(texts)
	destination = output_path(output, {glass_path, template_path, layout_path})
	im = ImageMagick(magick)
	with tempfile.TemporaryDirectory(prefix=".steklo-render-", dir=destination.parent) as temporary:
		work = Path(temporary)
		im.workdir = work
		for key in ("title", "vehicle", "russian", "options"):
			font = work / ("font-" + key + ".ttf")
			shutil.copyfile(settings[key]["font_path"], font)
			settings[key]["font_path"] = font
		source = prepare_image(im, glass_path, work, "source", "Glass source")
		base = prepare_image(im, template_path, work, "base", "Template")
		if im.dimensions(base) != (1200, 1600):
			raise RenderError("The template image must be exactly 1200 × 1600 pixels.", "MAIN_TEMPLATE_SIZE")
		prepared = work / "glass.png"
		if not im.has_visible_pixels(source):
			raise RenderError("The glass source is fully transparent. Use a source with visible pixels.", "SOURCE_TRANSPARENT")
		if keep_background or not im.is_opaque(source):
			im.call(str(source), "-auto-orient", "+repage", str(prepared))
		else:
			# Only white pixels connected to the outside border are made transparent.
			# The pane inside the black frame, cable, and dark hardware remain intact.
			im.call(
				str(source), "-auto-orient", "-alpha", "set", "-bordercolor", "white", "-border", "1",
				"-fuzz", "8%", "-fill", "none", "-draw", im.alpha_draw + " 0,0 floodfill",
				"-shave", "1x1", "+repage", str(prepared),
			)
		if not im.has_visible_pixels(prepared):
			raise RenderError("No visible glass subject was found. Use another source or --keep-background.", "SUBJECT_NOT_FOUND")
		# A prepared canvas carries the editor's position and scale. Trimming its
		# transparent margins would recenter the subject and discard that framing.
		if not keep_background and not preserve_framing:
			im.trim_transparent_margin(prepared)
		subject = settings["subject"]
		im.call(str(prepared), "-resize", f"{subject['width']}x{subject['height']}", str(prepared))
		width, height = im.dimensions(prepared)
		x = subject["x"] + (subject["width"] - width) // 2
		y = subject["y"] + (subject["height"] - height) // 2
		composite = work / "composite.png"
		im.call(str(base), str(prepared), "-gravity", "northwest", "-geometry", f"+{x}+{y}", "-compose", "over", "-composite", str(composite))
		vehicle = " ".join(part for part in (values["car"].upper(), values["years"]) if part)
		russian = values["russian_name"].upper()
		if russian and not (russian.startswith("(") and russian.endswith(")")):
			russian = "(" + russian + ")"
		blocks = [
			("title", values["glass_type"].upper(), "glass_type"),
			("vehicle", vehicle, "car / years"),
			("russian", russian, "russian_name"),
			("options", values["options"], "options"),
		]
		for key, text, name in blocks:
			if not text:
				continue
			box = settings[key]
			layer = work / (key + ".png")
			make_text_layer(im, text, box, name, layer)
			width, height = im.dimensions(layer)
			align = box.get("align", "center")
			x = box["x"] + (box["width"] - width if align == "east" else 0 if align == "west" else (box["width"] - width) // 2)
			y = box["y"] + (box["height"] - height) // 2
			im.call(str(composite), str(layer), "-gravity", "northwest", "-geometry", f"+{x}+{y}", "-compose", "over", "-composite", str(composite))
		finish_output(im, composite, destination, work, (1200, 1600))
	return destination
