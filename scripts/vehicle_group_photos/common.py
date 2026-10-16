"""Bounded ImageMagick operations and safe first-frame raster input decoding."""

from __future__ import annotations

import json
import math
import os
from pathlib import Path
import re
import shutil
import subprocess
import threading
import time
from typing import Any

MAX_INPUT_BYTES = 32 * 1024 * 1024
MAX_OUTPUT_BYTES = 24 * 1024 * 1024
MAX_PIXELS = 64_000_000


class RenderError(Exception):
	"""An actionable rendering or validation error."""
	def __init__(self, message: str, code: str = "RENDER_FAILED") -> None:
		super().__init__(message)
		self.code = code


class ImageMagick:
	def __init__(self, executable: str | None = None) -> None:
		self.executable = executable or shutil.which("magick") or shutil.which("convert")
		if not self.executable:
			raise RenderError("ImageMagick was not found. Install it or pass --magick /path/to/magick.", "RENDER_UNAVAILABLE")
		if os.sep in self.executable:
			self.executable = str(Path(self.executable).expanduser().resolve())
		self.workdir: Path | None = None
		self.deadline = time.monotonic() + 120
		self.measurements: dict[tuple[str, int, int, str], tuple[int, int]] = {}
		version = self.call("-version")
		if "ImageMagick" not in version:
			raise RenderError("The selected executable is not ImageMagick.", "RENDER_UNAVAILABLE")
		self.alpha_draw = "alpha" if "ImageMagick 7." in version else "matte"

	def call(self, *arguments: str) -> str:
		remaining = self.deadline - time.monotonic()
		if remaining <= 0:
			raise RenderError("Rendering exceeded the 120-second time limit.")
		# Relative fixed names also protect parents containing %d, %[...], or
		# other ImageMagick filename syntax. cwd is handled by the OS only.
		if self.workdir is not None:
			prefix = str(self.workdir) + os.sep
			def safe_argument(argument: str) -> str:
				if argument.startswith(prefix):
					return argument[len(prefix):]
				for coder in ("PNG", "JPEG", "WEBP", "GIF"):
					if argument.startswith(coder + ":" + prefix):
						return coder + ":" + argument[len(coder) + 1 + len(prefix):]
				return argument
			arguments = tuple(safe_argument(argument) for argument in arguments)
		command = [
			self.executable,
			"-limit", "memory", "128MiB",
			"-limit", "map", "256MiB",
			"-limit", "disk", "256MiB",
			"-limit", "thread", "2",
			*arguments,
		]
		if arguments == ("-version",):
			command = [self.executable, "-version"]
		try:
			process = subprocess.Popen(command, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE, shell=False, cwd=self.workdir)
		except OSError as error:
			raise RenderError(f"Cannot start ImageMagick: {error}", "RENDER_UNAVAILABLE") from error
		stdout, stderr = bytearray(), bytearray()
		def drain(stream: Any, buffer: bytearray, limit: int, tail: bool) -> None:
			try:
				while chunk := stream.read(65536):
					if tail:
						buffer[:] = (buffer + chunk)[-limit:]
					elif len(buffer) < limit:
						buffer.extend(chunk[:limit - len(buffer)])
			finally:
				stream.close()
		readers = [
			threading.Thread(target=drain, args=(process.stdout, stdout, 8192, False), daemon=True),
			threading.Thread(target=drain, args=(process.stderr, stderr, 4096, True), daemon=True),
		]
		for reader in readers:
			reader.start()
		try:
			process.wait(timeout=min(20, remaining))
		except subprocess.TimeoutExpired as error:
			process.kill()
			process.wait()
			for reader in readers:
				reader.join(timeout=1)
			raise RenderError("An ImageMagick operation timed out.") from error
		for reader in readers:
			reader.join(timeout=1)
		if any(reader.is_alive() for reader in readers):
			raise RenderError("ImageMagick diagnostic streams did not close.")
		if process.returncode:
			detail = stderr.decode("utf-8", errors="replace").strip()
			raise RenderError(f"ImageMagick failed: {detail or 'no diagnostic message'}")
		return stdout.decode("utf-8", errors="replace").strip()

	def dimensions(self, image: str | Path) -> tuple[int, int]:
		value = self.call("-ping", str(image), "-format", "%w %h", "info:")
		try:
			width, height = map(int, value.split())
		except ValueError as error:
			raise RenderError("ImageMagick returned invalid image dimensions.") from error
		if width < 1 or height < 1 or width * height > MAX_PIXELS:
			raise RenderError("The image dimensions exceed the 64-megapixel limit.", "INVALID_IMAGE")
		return width, height

	def is_opaque(self, image: Path) -> bool:
		# mean.a has different polarity in some ImageMagick 6 builds. Read the
		# documented opacity property without activating an absent alpha channel.
		value = self.call(str(image), "-format", "%[opaque]", "info:").lower()
		if value not in {"true", "false", "1", "0"}:
			raise RenderError("ImageMagick returned an invalid image opacity value.")
		return value in {"true", "1"}

	def has_visible_pixels(self, image: Path) -> bool:
		# Extract alpha into ordinary grayscale first: white is opaque, black is
		# transparent. The maximum detects any visible pixel without mean.a or
		# an arbitrary minimum subject-area threshold.
		value = self.call(str(image), "-alpha", "extract", "-format", "%[fx:maxima]", "info:")
		try:
			maximum = float(value)
		except ValueError as error:
			raise RenderError("ImageMagick returned invalid visibility statistics.") from error
		if not math.isfinite(maximum) or not 0 <= maximum <= 1:
			raise RenderError("ImageMagick returned invalid visibility statistics.")
		return maximum > 0

	def trim_transparent_margin(self, image: Path) -> None:
		# Find the nonzero-alpha bounds, rather than treating the corner color
		# as background. A black border makes fully visible images safe too.
		value = self.call(
			str(image), "-alpha", "extract", "-threshold", "0",
			"-bordercolor", "black", "-border", "1", "+repage", "-format", "%@", "info:",
		)
		match = re.fullmatch(r"(\d+)x(\d+)\+(\d+)\+(\d+)", value)
		if not match:
			raise RenderError("ImageMagick returned an invalid visible-subject rectangle.")
		width, height, x, y = map(int, match.groups())
		x, y = x - 1, y - 1
		original_width, original_height = self.dimensions(image)
		if width < 1 or height < 1 or x < 0 or y < 0 or x + width > original_width or y + height > original_height:
			raise RenderError("ImageMagick returned an invalid visible-subject rectangle.")
		if (width, height, x, y) != (original_width, original_height, 0, 0):
			self.call(str(image), "-crop", f"{width}x{height}+{x}+{y}", "+repage", str(image))

	def measure(self, text: str, font: Path, pointsize: int, line_spacing: int = 0) -> tuple[int, int]:
		key = (str(font), pointsize, line_spacing, text)
		if key not in self.measurements:
			value = self.call(
				"-background", "none", "-font", str(font),
				"-pointsize", str(pointsize), "-fill", "white",
				"-interline-spacing", str(line_spacing),
				"label:" + escape_label(text), "-trim", "+repage", "-format", "%w %h", "info:",
			)
			try:
				self.measurements[key] = tuple(map(int, value.split()))
			except ValueError as error:
				raise RenderError("ImageMagick returned invalid text dimensions.") from error
		return self.measurements[key]



def escape_label(value: str) -> str:
	"""Prevent ImageMagick property expansion and @file reads in text."""
	value = value.replace("\\", "\\\\").replace("%", "%%")
	if value.startswith("@"):
		value = "\\" + value
	return value


def read_json(path: Path) -> Any:
	try:
		if path.stat().st_size > 1024 * 1024:
			raise RenderError(f"JSON file is too large: {path.name}")
		return json.loads(path.read_text(encoding="utf-8"))
	except (OSError, UnicodeError, json.JSONDecodeError) as error:
		raise RenderError(f"Cannot read JSON file {path.name}: {error}") from error



def validate_source(path: Path, kind: str) -> Path:
	"""Identify an allowed raster from its header, independent of its filename."""
	path = path.expanduser().resolve()
	image_kind(path, kind)
	return path


def image_kind(path: Path, kind: str) -> tuple[str, str]:
	try:
		if not path.is_file() or not 0 < path.stat().st_size <= MAX_INPUT_BYTES:
			raise RenderError(f"{kind} must be a readable image no larger than 32 MiB.", "INVALID_IMAGE")
		with path.open("rb") as image:
			header = image.read(12)
	except OSError as error:
		raise RenderError(f"Cannot read {kind}: {error}", "INVALID_IMAGE") from error
	if header.startswith(b"\x89PNG\r\n\x1a\n"):
		return "PNG", ".png"
	if header.startswith(b"\xff\xd8\xff"):
		return "JPEG", ".jpg"
	if header.startswith(b"RIFF") and header[8:12] == b"WEBP":
		return "WEBP", ".webp"
	if header.startswith((b"GIF87a", b"GIF89a")):
		return "GIF", ".gif"
	raise RenderError(f"{kind} must contain PNG, JPEG, WebP, or GIF raster data.", "INVALID_IMAGE")


def prepare_image(im: ImageMagick, original: Path, work: Path, name: str, kind: str) -> Path:
	"""Copy to a fixed name, pin the decoder, and use only the first frame."""
	coder, suffix = image_kind(original, kind)
	snapshot = work / (name + "-input" + suffix)
	with original.open("rb") as source, snapshot.open("wb") as target:
		total = 0
		while chunk := source.read(65536):
			total += len(chunk)
			if total > MAX_INPUT_BYTES:
				raise RenderError(f"{kind} must be a readable image no larger than 32 MiB.", "INVALID_IMAGE")
			target.write(chunk)
	coder, _ = image_kind(snapshot, kind)
	# Never pass the original name to ImageMagick: names can contain its syntax.
	input_spec = f"{coder}:{snapshot}[0]"
	im.dimensions(input_spec)
	prepared = work / (name + ".png")
	im.call(input_spec, "-auto-orient", "+repage", "-strip", "PNG:" + str(prepared))
	im.dimensions(prepared)
	return prepared


def output_path(output: str | Path, originals: set[Path]) -> Path:
	path = Path(output).expanduser().resolve()
	if path.suffix.lower() != ".webp":
		raise RenderError("Output must have a .webp extension.")
	if path in originals:
		raise RenderError("Output must be different from the original source and template files.")
	path.parent.mkdir(parents=True, exist_ok=True)
	return path


def finish_output(im: ImageMagick, composite: Path, destination: Path, work: Path, dimensions: tuple[int, int]) -> None:
	finished = work / "ready.webp"
	im.call(str(composite), "-background", "white", "-alpha", "remove", "-alpha", "off", "-strip", "-quality", "95", "WEBP:" + str(finished))
	if not finished.is_file() or not 0 < finished.stat().st_size <= MAX_OUTPUT_BYTES or im.dimensions(finished) != dimensions:
		raise RenderError("The generated image failed output validation.")
	image_kind(finished, "Generated image")
	os.replace(finished, destination)
