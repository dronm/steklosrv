#!/usr/bin/env python3
"""Native photo-composition regressions; run with Python and ImageMagick only.

The tests exercise the public command-line renderer and inspect decoded pixels.
Set STEKLO_RENDER_BASELINE to an older scripts directory to additionally compare
the existing main/frame transformations against that version on this machine.
"""

from __future__ import annotations

import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parent


class NativeRenderTests(unittest.TestCase):
	@classmethod
	def setUpClass(cls) -> None:
		cls.magick = shutil.which("magick") or shutil.which("convert")
		if cls.magick is None:
			raise unittest.SkipTest("ImageMagick is required for native renderer checks.")
		cls.temporary = tempfile.TemporaryDirectory(prefix="steklo-render-checks-")
		cls.work = Path(cls.temporary.name)
		cls.counter = 0
		cls.cache: dict[tuple[str, str, bool], Path] = {}
		cls.source = cls.work / "source.png"
		cls.logo = cls.work / "logo.png"
		cls.main_template = cls.work / "main-template.png"
		cls.glass = cls.work / "glass.png"
		cls.run_native("-size", "960x720", "xc:#7ccdfc", str(cls.source))
		cls.run_native(
			"-size", "960x720", "xc:none", "-fill", "#ff3434",
			"-draw", "rectangle 0,0 120,70", str(cls.logo),
		)
		cls.run_native("-size", "1200x1600", "xc:#16355a", str(cls.main_template))
		cls.run_native(
			"-size", "420x260", "xc:white", "-fill", "#7ccdfc",
			"-draw", "roundrectangle 30,30 390,230 24,24", str(cls.glass),
		)

	@classmethod
	def tearDownClass(cls) -> None:
		cls.temporary.cleanup()

	@classmethod
	def run_native(cls, *arguments: str, binary: bool = False) -> bytes | str:
		result = subprocess.run(
			[cls.magick, "-limit", "thread", "2", *arguments],
			check=True, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=30,
		)
		return result.stdout if binary else result.stdout.decode("utf-8").strip()

	@classmethod
	def dimensions(cls, image: Path) -> tuple[int, int]:
		value = cls.run_native("-ping", str(image), "-format", "%w %h", "info:")
		return tuple(map(int, str(value).split()))

	@classmethod
	def pixels(cls, image: Path, geometry: str | None = None) -> bytes:
		arguments = [str(image)]
		if geometry is not None:
			arguments.extend(["-crop", geometry, "+repage"])
		arguments.extend(["-alpha", "remove", "-colorspace", "sRGB", "-depth", "8", "RGB:-"])
		value = cls.run_native(*arguments, binary=True)
		assert isinstance(value, bytes)
		return value

	@classmethod
	def dark_bands(cls, image: Path) -> list[tuple[int, int]]:
		width, height = cls.dimensions(image)
		value = cls.run_native(str(image), "-colorspace", "Gray", "-depth", "8", "GRAY:-", binary=True)
		assert isinstance(value, bytes)
		if len(value) != width * height:
			raise AssertionError("ImageMagick returned an unexpected grayscale raster size.")
		bands: list[tuple[int, int]] = []
		start: int | None = None
		for y in range(height):
			visible = sum(pixel < 64 for pixel in value[y * width:(y + 1) * width]) >= 6
			if visible and start is None:
				start = y
			elif not visible and start is not None:
				bands.append((start, y))
				start = None
		if start is not None:
			bands.append((start, height))
		return bands

	@classmethod
	def render(cls, mode: str, texts: list[str] | None = None, logo: bool = False, *, fresh: bool = False) -> Path:
		key = (mode, json.dumps(texts, ensure_ascii=False), logo)
		if not fresh and key in cls.cache:
			return cls.cache[key]
		cls.counter += 1
		output = cls.work / f"render-{cls.counter}.webp"
		arguments = [
			sys.executable, str(ROOT / "render.py"), "--mode", mode,
			"--source", str(cls.source), "--output", str(output), "--magick", cls.magick,
		]
		if texts is not None:
			text_file = cls.work / f"texts-{cls.counter}.json"
			text_file.write_text(json.dumps(texts, ensure_ascii=False), encoding="utf-8")
			arguments.extend(["--texts", str(text_file)])
		if logo:
			arguments.extend(["--template", str(cls.logo)])
		result = subprocess.run(arguments, cwd=cls.work, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=125)
		if result.returncode:
			raise AssertionError(result.stderr.decode("utf-8", errors="replace"))
		if not output.is_file() or output.read_bytes()[:4] != b"RIFF":
			raise AssertionError("The renderer did not produce a WebP output.")
		cls.cache[key] = output
		return output

	def assert_pixels_different(self, first: Path, second: Path, minimum: int = 300) -> None:
		if self.dimensions(first) != self.dimensions(second):
			self.assertNotEqual(first.read_bytes(), second.read_bytes())
			return
		changed = sum(a != b for a, b in zip(self.pixels(first), self.pixels(second)))
		self.assertGreater(changed, minimum, "The supplied text did not visibly change the image.")

	def test_catalog_renders_three_independent_fields_without_logo(self) -> None:
		empty = self.render("catalog", ["", "", ""])
		values = ["Toyota Camry XV70", "2017-24", "(Тойота Камри)"]
		for index, value in enumerate(values):
			with self.subTest(field=index):
				fields = ["", "", ""]
				fields[index] = value
				image = self.render("catalog", fields)
				self.assertEqual(self.dimensions(image)[0], self.dimensions(empty)[0])
				self.assert_pixels_different(empty, image)
				self.assertGreaterEqual(len(self.dark_bands(image)), 1)
		image = self.render("catalog", values)
		self.assertGreaterEqual(len(self.dark_bands(image)), 3)
		self.assert_pixels_different(image, self.render("catalog", [*values[:2], "(Камри Тойота)"]))

	def test_catalog_logo_keeps_all_caption_rows_visible(self) -> None:
		values = ["Toyota Camry XV70", "2017-24", "(Тойота Камри)"]
		without_logo = self.render("catalog", values)
		with_logo = self.render("catalog", values, logo=True)
		self.assertGreaterEqual(len(self.dark_bands(with_logo)), 3)
		self.assert_pixels_different(without_logo, with_logo)
		# The transparent-frame logo paints this known red corner; captions live
		# in a separate footer and remain visible even with foreground artwork.
		corner = self.pixels(with_logo, "1x1+30+30")
		self.assertGreater(corner[0], 200)
		self.assertLess(corner[1], 90)
		self.assertLess(corner[2], 90)

	def test_options_add_and_remove_editable_lines(self) -> None:
		empty = self.render("options", [])
		one = self.render("options", ["ОКНА В ШЁЛКЕ ПОД ОПЦИИ"])
		two = self.render("options", ["ОКНА В ШЁЛКЕ ПОД ОПЦИИ", "ДАТЧИК ДОЖДЯ"])
		self.assert_pixels_different(empty, one)
		self.assert_pixels_different(one, two)
		self.assertGreaterEqual(len(self.dark_bands(one)), 1)
		self.assertGreaterEqual(len(self.dark_bands(two)), 2)
		removed = self.render("options", ["ОКНА В ШЁЛКЕ ПОД ОПЦИИ"], fresh=True)
		self.assert_pixels_different(two, removed)
		self.assertEqual(self.pixels(one), self.pixels(removed))

	def test_ten_option_labels_are_visible(self) -> None:
		labels = [f"ОПЦИЯ {index}" for index in range(1, 11)]
		image = self.render("options", labels)
		self.assertGreaterEqual(len(self.dark_bands(image)), 10)

	def test_options_logo_keeps_editable_lines_visible(self) -> None:
		labels = ["ОКНА В ШЁЛКЕ ПОД ОПЦИИ", "ДАТЧИК ДОЖДЯ"]
		without_logo = self.render("options", labels)
		with_logo = self.render("options", labels, logo=True)
		self.assert_pixels_different(without_logo, with_logo)
		self.assertGreaterEqual(len(self.dark_bands(with_logo)), 2)

	def test_options_literal_at_and_percent_are_not_expanded(self) -> None:
		secret_file = self.work / "literal-secret.txt"
		secret_file.write_text("THIS TEXT MUST NOT REPLACE THE LABEL", encoding="utf-8")
		literal = self.render("options", ["@" + str(secret_file), "100% %[fx:1+1] %w"])
		self.assertGreaterEqual(len(self.dark_bands(literal)), 2)
		expanded = self.render("options", [secret_file.read_text(encoding="utf-8"), "100% 2 960"])
		self.assert_pixels_different(literal, expanded)

	def test_one_equipment_caption_is_visible_without_logo(self) -> None:
		empty = self.render("equipment", [])
		caption = self.render("equipment", ["ОБОГРЕВ ЩЁТОК"])
		self.assert_pixels_different(empty, caption)
		self.assertGreaterEqual(len(self.dark_bands(caption)), 1)
		self.assert_pixels_different(caption, self.render("equipment", ["АНТЕННА"]))

	def test_equipment_logo_preserves_caption(self) -> None:
		caption = self.render("equipment", ["АНТЕННА"])
		logo_caption = self.render("equipment", ["АНТЕННА"], logo=True)
		self.assert_pixels_different(caption, logo_caption)
		self.assertGreaterEqual(len(self.dark_bands(logo_caption)), 1)

	def test_frame_keeps_source_background_and_logo(self) -> None:
		frame = self.render("frame", logo=True)
		self.assertEqual(self.dimensions(frame), (960, 720))
		pixel = self.pixels(frame, "1x1+500+400")
		self.assertGreater(pixel[2], 200)
		self.assertGreater(pixel[1], 150)
		self.assertGreater(pixel[0], 90)

	def test_main_preserve_framing_keeps_object_position_and_extracts_white(self) -> None:
		prepared = self.work / "main-framed-source.png"
		self.run_native(
			"-size", "1200x1600", "xc:white", "-fill", "#ee3030",
			"-draw", "rectangle 100,700 300,900", str(prepared),
		)
		texts = self.work / "main-framing-fields.json"
		texts.write_text(json.dumps(["", "", "", "", ""]), encoding="utf-8")
		centers: dict[bool, float] = {}
		for preserve in (False, True):
			output = self.work / f"main-framing-{preserve}.webp"
			arguments = [
				sys.executable, str(ROOT / "render.py"), "--mode", "main",
				"--source", str(prepared), "--template", str(self.main_template),
				"--texts", str(texts), "--output", str(output), "--magick", self.magick,
			]
			if preserve:
				arguments.append("--preserve-framing")
			process = subprocess.run(arguments, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=125)
			self.assertEqual(process.returncode, 0, process.stderr.decode("utf-8", errors="replace"))
			self.assertEqual(self.dimensions(output), (1200, 1600))
			pixels = self.pixels(output)
			xs = [
				(index // 3) % 1200 for index in range(0, len(pixels), 3)
				if pixels[index] > 180 and pixels[index + 1] < 110 and pixels[index + 2] < 110
			]
			self.assertGreater(len(xs), 1000, "The glass subject must remain visible.")
			centers[preserve] = sum(xs) / len(xs)
			if preserve:
				# The white source margin must reveal the navy template, rather
				# than painting the opaque rectangle produced by --keep-background.
				margin = self.pixels(output, "1x1+380+460")
				self.assertLess(margin[0], 50)
				self.assertLess(margin[1], 80)
				self.assertGreater(margin[2], 60)
		self.assertAlmostEqual(centers[False], 600, delta=3, msg="Default main rendering must still trim and center the subject.")
		self.assertLess(centers[True], 500, "Prepared off-center framing was lost.")
		self.assertGreater(centers[False] - centers[True], 100)

	def test_preserve_framing_flag_is_main_only(self) -> None:
		process = subprocess.run([
			sys.executable, str(ROOT / "render.py"), "--mode", "frame",
			"--source", str(self.source), "--template", str(self.logo),
			"--output", str(self.work / "invalid-framing.webp"), "--preserve-framing",
		], stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=30)
		self.assertEqual(process.returncode, 2)
		self.assertIn(b"--preserve-framing applies only to --mode main", process.stderr)

	def test_main_and_frame_match_optional_baseline(self) -> None:
		baseline = os.environ.get("STEKLO_RENDER_BASELINE")
		if not baseline:
			self.skipTest("Set STEKLO_RENDER_BASELINE to compare the existing transformations.")
		baseline_script = Path(baseline).resolve() / "render.py"
		self.assertTrue(baseline_script.is_file(), "The supplied baseline directory lacks render.py.")
		main_texts = self.work / "main-fields.json"
		main_texts.write_text(json.dumps([
			"лобовое стекло", "Toyota Camry XV70", "2017-24", "(Тойота Камри)", "ДАТЧИК ДОЖДЯ\nОБОГРЕВ",
		], ensure_ascii=False), encoding="utf-8")
		for mode in ("main", "frame"):
			with self.subTest(mode=mode):
				outputs: list[Path] = []
				for name, script in (("baseline", baseline_script), ("current", ROOT / "render.py")):
					output = self.work / f"{name}-{mode}.webp"
					arguments = [
						sys.executable, str(script), "--mode", mode,
						"--source", str(self.glass if mode == "main" else self.source),
						"--template", str(self.main_template if mode == "main" else self.logo),
						"--output", str(output), "--magick", self.magick,
					]
					if mode == "main":
						arguments.extend(["--texts", str(main_texts)])
					process = subprocess.run(arguments, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=125)
					self.assertEqual(process.returncode, 0, process.stderr.decode("utf-8", errors="replace"))
					outputs.append(output)
				self.assertEqual(self.dimensions(outputs[0]), self.dimensions(outputs[1]))
				self.assertEqual(self.pixels(outputs[0]), self.pixels(outputs[1]), f"The existing {mode} transformation changed.")


if __name__ == "__main__":
	unittest.main(verbosity=2)
