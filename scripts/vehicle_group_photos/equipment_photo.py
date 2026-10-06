"""Compose one to four equipment photographs, optional labels, and a logo frame."""
from __future__ import annotations

from pathlib import Path
import tempfile

from common import ImageMagick, RenderError, escape_label, finish_output, output_path, prepare_image, validate_source
import frame_photo


def render(sources: list[Path], output: Path, *, template: Path | None = None, labels: list[str] | None = None, magick: str | None = None) -> Path:
	if not 1 <= len(sources) <= 4:
		raise RenderError("Select one to four equipment photos.")
	labels = labels or []
	if not isinstance(labels, list) or len(labels) > 6 or any(not isinstance(value, str) or len(value) > 100 for value in labels):
		raise RenderError("Invalid equipment labels.")
	inputs = [validate_source(Path(source), "Equipment source") for source in sources]
	destination = output_path(output, set(inputs))
	im = ImageMagick(magick)
	with tempfile.TemporaryDirectory(prefix=".steklo-equipment-", dir=destination.parent) as temporary:
		work = Path(temporary)
		im.workdir = work
		width, height = 1200, 1200
		footer = 70 * len(labels)
		columns = 1 if len(inputs) < 3 else 2
		rows = (len(inputs) + columns - 1) // columns
		cell_width, cell_height = width // columns, (height - footer) // rows
		canvas = work / "canvas.png"
		im.call("-size", f"{width}x{height}", "xc:white", str(canvas))
		for index, source in enumerate(inputs):
			photo = prepare_image(im, source, work, f"source-{index}", "Equipment source")
			if not im.has_visible_pixels(photo):
				raise RenderError("The equipment source is fully transparent.", "SOURCE_TRANSPARENT")
			fitted = work / f"fitted-{index}.png"
			im.call(str(photo), "-resize", f"{cell_width - 24}x{cell_height - 24}", "-gravity", "center", "-background", "white", "-extent", f"{cell_width}x{cell_height}", str(fitted))
			x, y = (index % columns) * cell_width, (index // columns) * cell_height
			im.call(str(canvas), str(fitted), "-gravity", "northwest", "-geometry", f"+{x}+{y}", "-compose", "over", "-composite", str(canvas))
		for index, label in enumerate(labels):
			text = work / f"label-{index}.png"
			im.call("-background", "#f3f4f6", "-fill", "#111827", "-font", "DejaVu-Sans-Bold", "-pointsize", "36", "label:" + escape_label(label), "-gravity", "center", "-extent", f"{width}x70", str(text))
			im.call(str(canvas), str(text), "-gravity", "northwest", "-geometry", f"+0+{height-footer+index*70}", "-compose", "over", "-composite", str(canvas))
		if template is not None:
			frame_photo.render(canvas, destination, template=template, magick=magick)
		else:
			finish_output(im, canvas, destination, work, (width, height))
	return destination
