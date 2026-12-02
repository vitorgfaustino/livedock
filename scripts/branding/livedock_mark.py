"""Shared LiveDock mark geometry used by the brand and Android icon generators.

The mark is drawn on a transparent square canvas. Its essential content occupies
exactly MARK_CONTENT_RATIO of that canvas, which lets callers size the mark for a
specific safe area without guessing at internal padding.
"""

from __future__ import annotations

from PIL import Image, ImageDraw

TEXT = "#F3F6F8"
ACCENT = "#00CC66"
MARK_CONTENT_RATIO = 0.75


def hex_rgb(value: str) -> tuple[int, int, int]:
    value = value.lstrip("#")
    return tuple(int(value[index:index + 2], 16) for index in (0, 2, 4))


def draw_mark(
    size: int,
    background: str | None = None,
    monochrome: bool = False,
    mono_color: str = TEXT,
) -> Image.Image:
    scale = 4
    canvas = size * scale
    image = Image.new("RGBA", (canvas, canvas), (0, 0, 0, 0))
    draw = ImageDraw.Draw(image)

    if background:
        draw.rounded_rectangle(
            (0, 0, canvas - 1, canvas - 1),
            radius=round(canvas * 0.22),
            fill=hex_rgb(background) + (255,),
        )

    margin = round(canvas * 0.125)
    tile = round(canvas * 0.34)
    gap = round(canvas * 0.07)
    radius = round(canvas * 0.082)
    second = margin + tile + gap
    tiles = [
        (margin, margin),
        (second, margin),
        (margin, second),
    ]
    tile_color = TEXT if not monochrome else mono_color
    for x, y in tiles:
        draw.rounded_rectangle(
            (x, y, x + tile, y + tile),
            radius=radius,
            fill=hex_rgb(tile_color) + (255,),
        )

    accent_color = ACCENT if not monochrome else mono_color
    draw.rounded_rectangle(
        (second, second, second + tile, second + tile),
        radius=radius,
        fill=hex_rgb(accent_color) + (255,),
    )

    center_x = second + tile / 2 + tile * 0.04
    center_y = second + tile / 2
    play_width = tile * 0.36
    play_height = tile * 0.46
    left = center_x - play_width / 2
    play = [
        (left, center_y - play_height / 2),
        (left, center_y + play_height / 2),
        (left + play_width, center_y),
    ]
    if background:
        play_fill = hex_rgb(background) + (255,)
    else:
        play_fill = (0, 0, 0, 0)
    draw.polygon(play, fill=play_fill)

    return image.resize((size, size), Image.Resampling.LANCZOS)
