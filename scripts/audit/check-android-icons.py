#!/usr/bin/env python3
"""Validate LiveDock Android launcher assets and render sanitized mask previews.

Checks the adaptive foreground content against the Android 108 dp canvas and
the 66 dp safe circle, the legacy round icon against its circular background,
and the splash icon scale. Writes mask previews to docs/audits/assets/.
"""

from __future__ import annotations

import math
import sys
from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parents[2]
RES = ROOT / "android/app/src/main/res"
ASSETS = ROOT / "docs/audits/assets"
BG = (10, 14, 17, 255)
PANEL = (21, 29, 35, 255)
DENSITIES = {
    "mdpi": (48, 108),
    "hdpi": (72, 162),
    "xhdpi": (96, 216),
    "xxhdpi": (144, 324),
    "xxxhdpi": (192, 432),
}
ADAPTIVE_CANVAS_DP = 108.0
MASK_DIAMETER_DP = 72.0
MIN_CONTENT_DP = 50.0
MAX_CONTENT_DP = 56.0


ALPHA_THRESHOLD = 16


def alpha_bbox(image: Image.Image) -> tuple[int, int, int, int]:
    alpha = image.getchannel("A").point(lambda value: 255 if value > ALPHA_THRESHOLD else 0)
    bbox = alpha.getbbox()
    if bbox is None:
        raise ValueError("image has no visible content")
    return bbox


def max_radius_dp(image: Image.Image, canvas_dp: float) -> float:
    alpha = image.getchannel("A")
    width, height = image.size
    center_x = (width - 1) / 2
    center_y = (height - 1) / 2
    pixels = alpha.load()
    maximum = 0.0
    for y in range(height):
        for x in range(width):
            if pixels[x, y] <= ALPHA_THRESHOLD:
                continue
            distance = math.hypot(x - center_x, y - center_y)
            maximum = max(maximum, distance)
    return maximum * canvas_dp / width


def check_adaptive(density: str, foreground_px: int) -> tuple[float, float]:
    path = RES / f"mipmap-{density}/ic_launcher_foreground.png"
    monochrome = RES / f"mipmap-{density}/ic_launcher_monochrome.png"
    for candidate in (path, monochrome):
        if not candidate.is_file():
            raise SystemExit(f"missing {candidate.relative_to(ROOT)}")
    image = Image.open(path).convert("RGBA")
    bbox = alpha_bbox(image)
    width_dp = (bbox[2] - bbox[0]) * ADAPTIVE_CANVAS_DP / foreground_px
    height_dp = (bbox[3] - bbox[1]) * ADAPTIVE_CANVAS_DP / foreground_px
    radius_dp = max_radius_dp(image, ADAPTIVE_CANVAS_DP)
    if not (MIN_CONTENT_DP <= width_dp <= MAX_CONTENT_DP):
        raise SystemExit(f"{density}: adaptive content width {width_dp:.1f} dp outside 55-60 dp")
    if not (MIN_CONTENT_DP <= height_dp <= MAX_CONTENT_DP):
        raise SystemExit(f"{density}: adaptive content height {height_dp:.1f} dp outside 55-60 dp")
    if radius_dp > MASK_DIAMETER_DP / 2:
        raise SystemExit(f"{density}: adaptive content radius {radius_dp:.1f} dp exceeds the 36 dp mask radius")
    return width_dp, height_dp


def check_legacy_round(density: str, legacy_px: int) -> None:
    path = RES / f"mipmap-{density}/ic_launcher_round.png"
    if not path.is_file():
        raise SystemExit(f"missing {path.relative_to(ROOT)}")
    image = Image.open(path).convert("RGBA")
    pixels = image.load()
    center_x = (legacy_px - 1) / 2
    center_y = (legacy_px - 1) / 2
    maximum = 0.0
    for y in range(legacy_px):
        for x in range(legacy_px):
            r, g, b, a = pixels[x, y]
            if a == 0:
                continue
            if (r, g, b) == BG[:3]:
                continue
            maximum = max(maximum, math.hypot(x - center_x, y - center_y))
    if maximum > legacy_px * 0.48:
        raise SystemExit(f"{density}: round icon mark extends beyond the circular safe area")


def check_splash() -> None:
    path = RES / "drawable-nodpi/livedock_splash.webp"
    image = Image.open(path).convert("RGBA")
    bbox = alpha_bbox(image)
    size = image.width
    ratio = max(bbox[2] - bbox[0], bbox[3] - bbox[1]) / size
    if not (0.52 <= ratio <= 0.60):
        raise SystemExit(f"splash content ratio {ratio:.3f} outside 0.52-0.60")
    radius = max_radius_dp(image, 100.0)
    if radius > MASK_DIAMETER_DP / 2:
        raise SystemExit(f"splash content radius {radius:.1f} exceeds the 36 dp mask radius")


def rounded_mask(size: int, radius_ratio: float) -> Image.Image:
    mask = Image.new("L", (size, size), 0)
    draw = ImageDraw.Draw(mask)
    draw.rounded_rectangle((0, 0, size - 1, size - 1), radius=round(size * radius_ratio), fill=255)
    return mask


def circle_mask(size: int) -> Image.Image:
    mask = Image.new("L", (size, size), 0)
    draw = ImageDraw.Draw(mask)
    draw.ellipse((0, 0, size - 1, size - 1), fill=255)
    return mask


def squircle_mask(size: int) -> Image.Image:
    mask = Image.new("L", (size, size), 0)
    draw = ImageDraw.Draw(mask)
    draw.rounded_rectangle((0, 0, size - 1, size - 1), radius=round(size * 0.33), fill=255)
    return mask


def preview(name: str, mask_factory) -> None:
    foreground = Image.open(RES / "mipmap-xxxhdpi/ic_launcher_foreground.png").convert("RGBA")
    canvas = Image.new("RGBA", foreground.size, BG)
    canvas.alpha_composite(foreground)
    # The launcher sees the central 72 dp of the 108 dp adaptive canvas.
    visible = round(foreground.width * MASK_DIAMETER_DP / ADAPTIVE_CANVAS_DP)
    inset = (foreground.width - visible) // 2
    cropped = canvas.crop((inset, inset, inset + visible, inset + visible))
    mask = mask_factory(visible)
    masked = Image.new("RGBA", cropped.size, (0, 0, 0, 0))
    masked.paste(cropped, (0, 0), mask)
    display = masked.resize((384, 384), Image.Resampling.LANCZOS)
    frame = Image.new("RGBA", (512, 512), PANEL)
    frame.alpha_composite(display, ((512 - display.width) // 2, (512 - display.height) // 2))
    ASSETS.mkdir(parents=True, exist_ok=True)
    frame.save(ASSETS / f"phase-07f-icon-mask-{name}.png", "PNG", optimize=True)


def main() -> int:
    write_previews = "--write-previews" in sys.argv[1:]
    for density, (legacy_px, foreground_px) in DENSITIES.items():
        width_dp, height_dp = check_adaptive(density, foreground_px)
        check_legacy_round(density, legacy_px)
        print(f"{density}: adaptive {width_dp:.1f} x {height_dp:.1f} dp; round icon inside circle")
    check_splash()
    print("splash: content inside 0.52-0.60 ratio and adaptive safe circle")

    if write_previews:
        preview("circle", circle_mask)
        preview("rounded-square", lambda size: rounded_mask(size, 0.22))
        preview("squircle", squircle_mask)
        preview("square", lambda size: Image.new("L", (size, size), 255))
        print(f"previews: {ASSETS.relative_to(ROOT)}/phase-07f-icon-mask-*.png")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except ValueError as error:
        print(f"ERROR: {error}", file=sys.stderr)
        raise SystemExit(1)
