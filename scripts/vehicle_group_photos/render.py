#!/usr/bin/env python3
"""Render a main glass image or a framed car photograph without AI."""

from __future__ import annotations

import argparse
import json
from pathlib import Path
import sys

from common import RenderError, read_json
import frame_photo
import main_photo
import equipment_photo


def main() -> int:
	parser = argparse.ArgumentParser(description=__doc__)
	parser.add_argument("--mode", required=True, choices=("main", "frame", "equipment"))
	parser.add_argument("--source", required=True, action="append", type=Path, help="Original PNG, JPEG, WebP, or GIF image; first frame only")
	parser.add_argument("--template", type=Path, help="Selected photo-bank raster template")
	parser.add_argument("--output", required=True, type=Path, help="New output with a .webp extension")
	parser.add_argument("--texts", type=Path, help="Required for main: five strings or named fields as JSON")
	parser.add_argument("--layout", type=Path, help="Optional main or car layout JSON; defaults are beside this script")
	parser.add_argument("--keep-background", action="store_true", help="Main only: retain the source background")
	parser.add_argument("--magick", help="ImageMagick 7 magick or ImageMagick 6 convert executable")
	arguments = parser.parse_args()
	if arguments.mode == "main" and arguments.texts is None:
		parser.error("--texts is required for --mode main")
	if arguments.mode == "frame" and arguments.keep_background:
		parser.error("--keep-background applies only to --mode main; frame always retains the background")
	if arguments.mode != "equipment" and (arguments.template is None or len(arguments.source) != 1):
		parser.error("main/frame require one source and a template")
	try:
		if arguments.mode == "equipment":
			result = equipment_photo.render(arguments.source, arguments.output, template=arguments.template, labels=read_json(arguments.texts) if arguments.texts else [], magick=arguments.magick)
		elif arguments.mode == "main":
			result = main_photo.render(
				arguments.source[0], arguments.output, read_json(arguments.texts),
				template=arguments.template, layout=arguments.layout,
				keep_background=arguments.keep_background, magick=arguments.magick,
			)
		else:
			result = frame_photo.render(
				arguments.source[0], arguments.output, template=arguments.template,
				layout=arguments.layout, magick=arguments.magick,
			)
		print(result)
		return 0
	except (RenderError, OSError, ValueError, OverflowError) as error:
		payload = {"code": error.code if isinstance(error, RenderError) else "RENDER_FAILED", "message": str(error)[:4096]}
		diagnostic = json.dumps(payload, ensure_ascii=False)
		while len(diagnostic.encode("utf-8")) > 3072:
			payload["message"] = payload["message"][:len(payload["message"]) // 2]
			diagnostic = json.dumps(payload, ensure_ascii=False)
		print("STEKLO_RENDER_ERROR " + diagnostic, file=sys.stderr)
		return 1


if __name__ == "__main__":
	sys.exit(main())
