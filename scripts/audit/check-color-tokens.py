#!/usr/bin/env python3
"""Check LiveDock tokens, Web/Android synchronization and text contrast."""

import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
TOKENS = ROOT / "assets/branding/color-tokens.json"
CSS = ROOT / "server/internal/web/static/app.css"
ANDROID = ROOT / "android/app/src/main/res/values/colors.xml"

MAPPING = {
    "background.base": ("--bg", "hp_bg"),
    "background.deep": ("--bg-deep", "hp_bg_dark"),
    "surface.panel": ("--panel", "hp_panel"),
    "surface.raised": ("--panel-2", "hp_field"),
    "surface.elevated": ("--panel-3", "hp_elevated"),
    "surface.field": ("--field", "hp_input"),
    "border.default": ("--border", "hp_line"),
    "border.strong": ("--border-strong", "hp_line_strong"),
    "text.primary": ("--text", "hp_text"),
    "text.muted": ("--muted", "hp_muted"),
    "accent.green": ("--accent", "hp_accent"),
    "accent.hover": ("--accent-hover", "hp_accent_hover"),
    "accent.ink": ("--accent-ink", "hp_accent_ink"),
    "accent.focus": ("--focus", "hp_focus"),
    "secondary.teal": ("--teal", "hp_teal"),
    "status.danger": ("--danger", "hp_error"),
    "status.warning": ("--warn", "hp_warn"),
    "status.ok": ("--ok", "hp_accent"),
}

CONTRAST_PAIRS = [
    ("text.primary", "background.base"),
    ("text.primary", "surface.panel"),
    ("text.primary", "surface.raised"),
    ("text.primary", "surface.elevated"),
    ("text.muted", "background.base"),
    ("text.muted", "surface.panel"),
    ("text.muted", "surface.raised"),
    ("text.muted", "surface.elevated"),
    ("text.muted", "surface.field"),
    ("accent.green", "background.base"),
    ("accent.green", "surface.panel"),
    ("accent.hover", "background.base"),
    ("accent.focus", "background.base"),
    ("accent.ink", "accent.green"),
    ("secondary.teal", "background.base"),
    ("secondary.teal", "surface.panel"),
    ("status.danger", "background.base"),
    ("status.danger", "surface.panel"),
    ("status.warning", "background.base"),
    ("status.warning", "surface.panel"),
]


def load_tokens():
    data = json.loads(TOKENS.read_text())
    values = {}
    for group, entries in data.items():
        if group in {"name", "version"} or not isinstance(entries, dict):
            continue
        for key, value in entries.items():
            values[f"{group}.{key}"] = value.lower()
    return values


def load_css():
    text = CSS.read_text()
    return {name: value.lower() for name, value in re.findall(r"(--[a-z0-9-]+):\s*(#[0-9a-fA-F]{6});", text)}


def load_android():
    text = ANDROID.read_text()
    return {name: value.lower() for name, value in re.findall(r'<color name="([^"]+)">(#[0-9a-fA-F]{6})</color>', text)}


def luminance(value):
    channels = [int(value[index:index + 2], 16) / 255 for index in (1, 3, 5)]
    linear = [channel / 12.92 if channel <= 0.04045 else ((channel + 0.055) / 1.055) ** 2.4 for channel in channels]
    return 0.2126 * linear[0] + 0.7152 * linear[1] + 0.0722 * linear[2]


def contrast(foreground, background):
    high, low = sorted((luminance(foreground), luminance(background)), reverse=True)
    return (high + 0.05) / (low + 0.05)


def main():
    tokens = load_tokens()
    css = load_css()
    android = load_android()
    errors = []
    for token, (css_name, android_name) in MAPPING.items():
        expected = tokens.get(token)
        if expected is None:
            errors.append(f"missing JSON token {token}")
            continue
        if css.get(css_name) != expected:
            errors.append(f"{token}: CSS {css_name}={css.get(css_name)} expected {expected}")
        if android.get(android_name) != expected:
            errors.append(f"{token}: Android {android_name}={android.get(android_name)} expected {expected}")
    for foreground, background in CONTRAST_PAIRS:
        if foreground not in tokens or background not in tokens:
            continue
        ratio = contrast(tokens[foreground], tokens[background])
        if ratio < 4.5:
            errors.append(f"contrast {foreground} on {background}: {ratio:.2f} below 4.5")
    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1
    print(f"color tokens synchronized: {len(MAPPING)} mappings")
    print(f"contrast checks passed: {len(CONTRAST_PAIRS)} pairs at WCAG AA")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
