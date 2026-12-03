#!/usr/bin/env python3
"""Render the LiveDock brand assets from one geometric source.

The mark is drawn as geometry, not traced from a bitmap. The wordmark uses the
open-source Inter typeface when available; the generated PNG/WebP files are the
production assets and do not require the font at runtime.

Usage:
    python3 scripts/branding/generate-assets.py
    LIVEDOCK_LOGO_FONT=/path/to/Inter.ttf python3 scripts/branding/generate-assets.py
"""

from __future__ import annotations

import os
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

from livedock_mark import MARK_CONTENT_RATIO, draw_mark

ROOT = Path(__file__).resolve().parents[2]
BRAND = ROOT / "assets/branding"
WEB = ROOT / "server/internal/web/static/branding"
ANDROID_RES = ROOT / "android/app/src/main/res"

BG = "#0A0E11"
DEEP = "#06090C"
PANEL = "#10161B"
ELEVATED = "#1B252D"
TEXT = "#F3F6F8"
MUTED = "#A8B4BE"
ACCENT = "#00CC66"
ACCENT_INK = "#04251A"
BORDER = "#2A3640"
TEAL = "#22B8CF"

FONT_CANDIDATES = [
    os.environ.get("LIVEDOCK_LOGO_FONT", ""),
    "/Library/Fonts/Inter.ttf",
    str(Path.home() / "Library/Fonts/Inter.ttf"),
    "/usr/local/share/fonts/Inter.ttf",
    "/usr/share/fonts/truetype/inter/Inter-VariableFont_opsz,wght.ttf",
    "/usr/share/fonts/opentype/inter/Inter-VariableFont_opsz,wght.ttf",
]


def hex_rgb(value: str) -> tuple[int, int, int]:
    value = value.lstrip("#")
    return tuple(int(value[index:index + 2], 16) for index in (0, 2, 4))


def font(size: int, weight: int = 700):
    for candidate in FONT_CANDIDATES:
        if candidate and Path(candidate).is_file():
            loaded = ImageFont.truetype(candidate, size)
            try:
                axes = loaded.get_variation_axes()
                if len(axes) == 2:
                    loaded.set_variation_by_axes([32, weight])
                elif len(axes) == 1:
                    loaded.set_variation_by_axes([weight])
            except (AttributeError, OSError):
                pass
            return loaded
    raise SystemExit(
        "Inter was not found. Set LIVEDOCK_LOGO_FONT to an Inter TTF before rendering."
    )


def tracked_width(text: str, face, tracking: int) -> int:
    return round(sum(face.getlength(char) for char in text) + tracking * max(0, len(text) - 1))


def draw_tracked(draw: ImageDraw.ImageDraw, xy: tuple[int, int], text: str, face, fill, tracking: int) -> None:
    x, y = xy
    for char in text:
        draw.text((x, y), char, font=face, fill=fill)
        x += face.getlength(char) + tracking


def draw_wordmark(font_size: int = 300) -> Image.Image:
    scale = 2
    face = font(font_size * scale, 700)
    word = "LiveDock"
    dock = "Dock"
    width = round(face.getlength(word))
    height = round(font_size * scale * 1.3)
    image = Image.new("RGBA", (width + 120, height + 80), (0, 0, 0, 0))
    draw = ImageDraw.Draw(image)
    dock_x = face.getlength("Live") + font_size * scale * 0.018
    draw.text((40, 40), "Live", font=face, fill=hex_rgb(TEXT) + (255,))
    draw.text((40 + dock_x, 40), dock, font=face, fill=hex_rgb(ACCENT) + (255,))
    bbox = image.getbbox()
    image = image.crop(bbox)
    return image.resize(
        (round(image.width / scale), round(image.height / scale)),
        Image.Resampling.LANCZOS,
    )


def draw_tagline(font_size: int = 54) -> Image.Image:
    scale = 2
    face = font(font_size * scale, 500)
    text = "RTSP  •  HLS  •  WebRTC"
    tracking = round(font_size * scale * 0.02)
    width = tracked_width(text, face, tracking)
    image = Image.new("RGBA", (width + 80, round(font_size * scale * 1.6) + 80), (0, 0, 0, 0))
    draw = ImageDraw.Draw(image)
    draw_tracked(draw, (40, 40), text, face, hex_rgb(MUTED) + (255,), tracking)
    bbox = image.getbbox()
    image = image.crop(bbox)
    return image.resize(
        (round(image.width / scale), round(image.height / scale)),
        Image.Resampling.LANCZOS,
    )


def compose_full_logo(mark_size: int = 450, font_size: int = 280) -> Image.Image:
    mark = draw_mark(mark_size)
    wordmark = draw_wordmark(font_size)
    tagline = draw_tagline(round(font_size * 0.18))
    gap = round(mark_size * 0.16)
    tagline_gap = round(font_size * 0.07)

    block_width = max(wordmark.width, tagline.width)
    block_height = wordmark.height + tagline_gap + tagline.height
    height = max(mark.height, block_height)
    width = mark.width + gap + block_width
    image = Image.new("RGBA", (width, height), (0, 0, 0, 0))
    image.alpha_composite(mark, (0, (height - mark.height) // 2))
    block_top = (height - block_height) // 2
    image.alpha_composite(wordmark, (mark.width + gap, block_top))
    image.alpha_composite(
        tagline,
        (mark.width + gap, block_top + wordmark.height + tagline_gap),
    )
    bbox = image.getbbox()
    image = image.crop(bbox)
    padding = round(font_size * 0.16)
    framed = Image.new("RGBA", (image.width + padding * 2, image.height + padding * 2), (0, 0, 0, 0))
    framed.alpha_composite(image, (padding, padding))
    return framed


def save_png(image: Image.Image, path: Path) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    image.save(path, "PNG", optimize=True)


def save_webp(image: Image.Image, path: Path, quality: int = 92) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    image.save(path, "WEBP", quality=quality, method=6, exact=True)


def resize_width(image: Image.Image, width: int) -> Image.Image:
    height = round(image.height * width / image.width)
    return image.resize((width, height), Image.Resampling.LANCZOS)


def rounded_icon(size: int, mark_ratio: float = 0.9, background: str = BG, rounded: bool = True) -> Image.Image:
    image = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    draw = ImageDraw.Draw(image)
    if rounded:
        draw.rounded_rectangle(
            (0, 0, size - 1, size - 1),
            radius=round(size * 0.22),
            fill=hex_rgb(background) + (255,),
        )
    else:
        draw.rectangle((0, 0, size - 1, size - 1), fill=hex_rgb(background) + (255,))
    mark_size = max(1, round(size * mark_ratio))
    mark = draw_mark(mark_size)
    image.alpha_composite(mark, ((size - mark_size) // 2, (size - mark_size) // 2))
    return image


ADAPTIVE_CONTENT_RATIO = 0.48  # 55-58 dp of the 108 dp adaptive canvas.
LEGACY_CONTENT_RATIO = 0.70
ROUND_CONTENT_RATIO = 0.60
SPLASH_CONTENT_RATIO = 0.53


def mark_for_content(
    size: int,
    content_ratio: float,
    monochrome: bool = False,
) -> Image.Image:
    mark_size = max(1, round(size * content_ratio / MARK_CONTENT_RATIO))
    return draw_mark(mark_size, monochrome=monochrome)


def adaptive_foreground(
    size: int,
    content_ratio: float = ADAPTIVE_CONTENT_RATIO,
    monochrome: bool = False,
) -> Image.Image:
    image = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    mark = mark_for_content(size, content_ratio, monochrome=monochrome)
    image.alpha_composite(mark, ((size - mark.width) // 2, (size - mark.height) // 2))
    return image


def android_legacy_icon(
    size: int,
    content_ratio: float,
    background: str = BG,
    shape: str = "rounded",
) -> Image.Image:
    image = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    draw = ImageDraw.Draw(image)
    if shape == "circle":
        draw.ellipse((0, 0, size - 1, size - 1), fill=hex_rgb(background) + (255,))
    elif shape == "rounded":
        draw.rounded_rectangle(
            (0, 0, size - 1, size - 1),
            radius=round(size * 0.22),
            fill=hex_rgb(background) + (255,),
        )
    else:
        draw.rectangle((0, 0, size - 1, size - 1), fill=hex_rgb(background) + (255,))
    mark = mark_for_content(size, content_ratio)
    image.alpha_composite(mark, ((size - mark.width) // 2, (size - mark.height) // 2))
    return image


def splash_icon(size: int) -> Image.Image:
    return adaptive_foreground(size, content_ratio=SPLASH_CONTENT_RATIO)


def write_mark_svg() -> None:
    margin = 128
    tile = 348
    gap = 72
    second = margin + tile + gap
    radius = 84
    play_width = 125
    play_height = 160
    center_x = second + tile / 2 + tile * 0.04
    center_y = second + tile / 2
    left = center_x - play_width / 2
    svg = f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" role="img" aria-labelledby="title desc">
  <title id="title">LiveDock symbol</title>
  <desc id="desc">Three rounded panels and a green playback panel arranged in a two by two dock grid.</desc>
  <defs>
    <mask id="play-cutout">
      <rect width="1024" height="1024" fill="#fff"/>
      <path d="M {left:.1f} {center_y - play_height / 2:.1f} L {left:.1f} {center_y + play_height / 2:.1f} L {left + play_width:.1f} {center_y:.1f} Z" fill="#000"/>
    </mask>
  </defs>
  <rect x="{margin}" y="{margin}" width="{tile}" height="{tile}" rx="{radius}" fill="{TEXT}"/>
  <rect x="{second}" y="{margin}" width="{tile}" height="{tile}" rx="{radius}" fill="{TEXT}"/>
  <rect x="{margin}" y="{second}" width="{tile}" height="{tile}" rx="{radius}" fill="{TEXT}"/>
  <rect x="{second}" y="{second}" width="{tile}" height="{tile}" rx="{radius}" fill="{ACCENT}" mask="url(#play-cutout)"/>
</svg>
"""
    path = BRAND / "source/livedock-mark.svg"
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(svg)


def write_logo_svg() -> None:
    svg = f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1900 620" role="img" aria-labelledby="title desc">
  <title id="title">LiveDock</title>
  <desc id="desc">LiveDock horizontal lockup with the dock mark and the RTSP, HLS and WebRTC signature.</desc>
  <defs>
    <mask id="play-cutout" maskUnits="userSpaceOnUse" x="0" y="0" width="1024" height="1024">
      <rect width="1024" height="1024" fill="#fff"/>
      <path d="M 644 642 L 644 802 L 769 722 Z" fill="#000"/>
    </mask>
  </defs>
  <g transform="translate(20 85) scale(0.43)">
    <rect x="128" y="128" width="348" height="348" rx="84" fill="{TEXT}"/>
    <rect x="548" y="128" width="348" height="348" rx="84" fill="{TEXT}"/>
    <rect x="128" y="548" width="348" height="348" rx="84" fill="{TEXT}"/>
    <rect x="548" y="548" width="348" height="348" rx="84" fill="{ACCENT}" mask="url(#play-cutout)"/>
  </g>
  <text x="470" y="300" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="280" font-weight="700" letter-spacing="-7"><tspan fill="{TEXT}">Live</tspan><tspan fill="{ACCENT}">Dock</tspan></text>
  <text x="474" y="398" font-family="Inter, ui-sans-serif, system-ui, sans-serif" font-size="52" font-weight="500" letter-spacing="2" fill="{MUTED}">RTSP  •  HLS  •  WebRTC</text>
</svg>
"""
    path = BRAND / "source/livedock-logo.svg"
    path.write_text(svg)


def write_brand_sheet() -> None:
    width, height = 1600, 1000
    image = Image.new("RGBA", (width, height), hex_rgb(BG) + (255,))
    draw = ImageDraw.Draw(image)
    heading = font(72, 700)
    sub = font(30, 500)
    small = font(22, 500)
    mono = font(20, 500)
    draw.text((80, 72), "LiveDock", font=heading, fill=hex_rgb(TEXT) + (255,))
    draw_tracked(draw, (82, 162), "RTSP  •  HLS  •  WebRTC", sub, hex_rgb(MUTED) + (255,), 1)
    draw.text((80, 230), "Identity sheet", font=small, fill=hex_rgb(MUTED) + (255,))

    logo = compose_full_logo(mark_size=320, font_size=230)
    logo = resize_width(logo, min(1120, logo.width))
    image.alpha_composite(logo, (80, 286))

    draw.text((80, 610), "Mark at working sizes", font=small, fill=hex_rgb(MUTED) + (255,))
    x = 80
    for size in (128, 64, 32, 16):
        mark = draw_mark(size, background=DEEP, monochrome=False)
        image.alpha_composite(mark, (x, 652))
        draw.text((x, 652 + size + 8), f"{size} px", font=mono, fill=hex_rgb(MUTED) + (255,))
        x += size + 64

    swatches = [
        ("background", BG),
        ("panel", PANEL),
        ("elevated", ELEVATED),
        ("border", BORDER),
        ("text", TEXT),
        ("muted", MUTED),
        ("accent", ACCENT),
        ("teal", TEAL),
    ]
    draw.text((720, 610), "Core tokens", font=small, fill=hex_rgb(MUTED) + (255,))
    sx, sy = 720, 652
    for index, (name, value) in enumerate(swatches):
        column = index % 4
        row = index // 4
        left = sx + column * 200
        top = sy + row * 96
        draw.rounded_rectangle(
            (left, top, left + 44, top + 44),
            radius=10,
            fill=hex_rgb(value) + (255,),
            outline=hex_rgb(BORDER) + (255,),
            width=1,
        )
        draw.text((left + 54, top - 2), name, font=small, fill=hex_rgb(TEXT) + (255,))
        draw.text((left + 54, top + 24), value, font=mono, fill=hex_rgb(MUTED) + (255,))

    footer = "LiveDock is the product name and the technical identity."
    draw.text((80, 918), footer, font=mono, fill=hex_rgb(MUTED) + (255,))
    save_png(image, BRAND / "preview/livedock-brand-sheet.png")


def write_adaptive_icon(path: Path, monochrome: bool) -> None:
    monochrome_layer = (
        '\n    <monochrome android:drawable="@mipmap/ic_launcher_monochrome" />'
        if monochrome
        else ""
    )
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(
        '<?xml version="1.0" encoding="utf-8"?>\n'
        '<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">\n'
        '    <background android:drawable="@color/ic_launcher_background" />\n'
        '    <foreground android:drawable="@mipmap/ic_launcher_foreground" />'
        f"{monochrome_layer}\n"
        "</adaptive-icon>\n"
    )


def generate_android_icons() -> None:
    mark_256 = draw_mark(256)
    save_webp(mark_256, ANDROID_RES / "drawable-nodpi/livedock_mark.webp", quality=95)
    save_webp(splash_icon(320), ANDROID_RES / "drawable-nodpi/livedock_splash.webp", quality=95)

    densities = {
        "mdpi": (48, 108),
        "hdpi": (72, 162),
        "xhdpi": (96, 216),
        "xxhdpi": (144, 324),
        "xxxhdpi": (192, 432),
    }
    for density, (legacy, foreground) in densities.items():
        folder = ANDROID_RES / f"mipmap-{density}"
        folder.mkdir(parents=True, exist_ok=True)
        save_png(
            android_legacy_icon(legacy, LEGACY_CONTENT_RATIO, shape="rounded"),
            folder / "ic_launcher.png",
        )
        save_png(
            android_legacy_icon(legacy, ROUND_CONTENT_RATIO, shape="circle"),
            folder / "ic_launcher_round.png",
        )
        save_png(adaptive_foreground(foreground), folder / "ic_launcher_foreground.png")
        save_png(
            adaptive_foreground(foreground, monochrome=True),
            folder / "ic_launcher_monochrome.png",
        )

    write_adaptive_icon(ANDROID_RES / "mipmap-anydpi-v26/ic_launcher.xml", monochrome=False)
    write_adaptive_icon(ANDROID_RES / "mipmap-anydpi-v26/ic_launcher_round.xml", monochrome=False)
    write_adaptive_icon(ANDROID_RES / "mipmap-anydpi-v33/ic_launcher.xml", monochrome=True)
    write_adaptive_icon(ANDROID_RES / "mipmap-anydpi-v33/ic_launcher_round.xml", monochrome=True)


def sha256(path: Path) -> str:
    import hashlib

    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def main() -> int:
    if "--android-icons-only" in sys.argv[1:]:
        generate_android_icons()
        print("Rendered LiveDock Android icons:")
        for path in sorted(ANDROID_RES.rglob("ic_launcher*")):
            if path.is_file():
                print(f"  {path.relative_to(ROOT)}  {sha256(path)}")
        return 0

    mark = draw_mark(1024)
    wordmark = draw_wordmark(300)
    full = compose_full_logo()
    mono = draw_mark(512, monochrome=True)
    mono_dark = draw_mark(512, monochrome=True, mono_color=BG)

    save_png(mark, BRAND / "original/livedock-mark.png")
    save_png(mono, BRAND / "original/livedock-mark-mono.png")
    save_png(mono_dark, BRAND / "original/livedock-mark-dark.png")
    save_png(wordmark, BRAND / "original/livedock-wordmark.png")
    save_png(full, BRAND / "original/livedock-logo-full.png")

    mark_256 = mark.resize((256, 256), Image.Resampling.LANCZOS)
    save_png(mark_256, BRAND / "optimized/livedock-mark-256.png")
    save_webp(mark_256, BRAND / "optimized/livedock-mark-256.webp", quality=95)
    save_webp(resize_width(full, 2000), BRAND / "optimized/livedock-logo-full-2000.webp")
    save_png(resize_width(wordmark, 1000), BRAND / "optimized/livedock-wordmark-1000.png")
    save_webp(resize_width(wordmark, 1000), BRAND / "optimized/livedock-wordmark-1000.webp")

    web_mark = mark_256
    save_webp(web_mark, WEB / "livedock-mark.webp", quality=95)
    save_webp(resize_width(wordmark, 1000), WEB / "livedock-wordmark.webp")
    save_webp(resize_width(full, 800), WEB / "livedock-logo-full.webp")
    for size in (32, 192):
        save_png(rounded_icon(size, mark_ratio=0.9), WEB / f"favicon-{size}.png")
    save_png(rounded_icon(512), WEB / "pwa-512.png")
    # Keep the entire mark inside the maskable icon's 40%-radius safe zone.
    save_png(rounded_icon(512, mark_ratio=0.55, rounded=False), WEB / "pwa-maskable-512.png")
    save_png(rounded_icon(180, mark_ratio=0.9, rounded=False), WEB / "apple-touch-icon.png")
    rounded_icon(256, mark_ratio=0.9).save(
        WEB / "favicon.ico",
        format="ICO",
        sizes=[(16, 16), (32, 32), (48, 48)],
    )

    generate_android_icons()

    write_mark_svg()
    write_logo_svg()
    write_brand_sheet()

    print("Rendered LiveDock brand assets:")
    for path in sorted(BRAND.rglob("*")):
        if path.is_file() and path.suffix.lower() in {".png", ".webp", ".svg"}:
            print(f"  {path.relative_to(ROOT)}  {sha256(path)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
