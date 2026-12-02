# LiveDock brand assets

The LiveDock identity replaces the previous camera mark with a dock grid and a
play tile. The symbol is reconstructed as clean geometry, without external
images, CDNs or network dependencies. The wordmark is rendered with Inter Bold
and committed as a finished asset; the interface does not load a web font.

## Files

| File | Dimensions | SHA-256 |
|---|---|---|
| `original/livedock-logo-full.png` | 1755x433 | `a17ba7f4f82a39d22d1ae033a30ebf6b93dc422d28c8ddce82b3a8e44ac8b2d7` |
| `original/livedock-mark.png` | 1024x1024 | `fc802f5c6c744e08760676d3bc9f955193c706e6a346e07208b77b4b7927c3c7` |
| `original/livedock-mark-mono.png` | 512x512 | `e3fb05c674f51385e858d155b8d449cf4a96777abb91d658902a30dff5a9f6ec` |
| `original/livedock-mark-dark.png` | 512x512 | `d5b4f833329c7c0a4a34f028ef60b9e41c5404ea1bafcdec73aa93254b47a5e3` |
| `original/livedock-wordmark.png` | 1283x224 | `3ab6e40aec64e9b9cc3ed35acba1d37de1c750194fac780b2ebae447c5d26b10` |
| `optimized/livedock-mark-256.png` | 256x256 | `b0ff128154b6b21026a085a508b67156c38d29a59a67d02b19bf5e9ea5243ec7` |
| `optimized/livedock-mark-256.webp` | 256x256 | `b20379e3c09a6d1c01378a029f7359aa7dad37fc1ba3fc290f10cb578b8b9c52` |
| `optimized/livedock-logo-full-2000.webp` | 2000x493 | `086277b3fef68772361c6f7ba78518822d19ba3958d56ec551cf956764c406c2` |
| `optimized/livedock-wordmark-1000.png` | 1000x175 | `cb2d02eb4d488cc1127225e284046646e1d49b8ca1e0d92528d9072f9c96ad55` |
| `optimized/livedock-wordmark-1000.webp` | 1000x175 | `b0239f00f98704e252737f6a884c645157b8ab9f6f41942a92aca781e6382cf3` |

The PNGs and WebPs have transparency. The optimized copies use transparent
canvas cropping, LANCZOS resizing and WebP/PNG without altering the mark
geometry. The app icon uses a graphite `#0A0E11` background. Favicons use the
symbol only, without text.

## Source and preview

| File | Purpose |
|---|---|
| `source/livedock-mark.svg` | Mark geometry with the play cutout as a mask |
| `source/livedock-logo.svg` | Horizontal lockup with editable text |
| `preview/livedock-brand-sheet.png` | Visual reference for mark sizes, palette and lockup |
| `color-tokens.json` | Canonical color values shared by Web and Android |

The SVG lockup uses the Inter font stack and is a design source, not a runtime
asset. The committed PNG and WebP files are the production copies.

## Usage

| Context | File |
|---|---|
| Header, favicon and small symbol | `server/internal/web/static/branding/livedock-mark.webp` |
| Login and setup | `server/internal/web/static/branding/livedock-logo-full.webp` |
| README and release material | `optimized/livedock-logo-full-2000.webp` |
| Wordmark without the symbol | `optimized/livedock-wordmark-1000.webp` |
| APP Android header | `android/app/src/main/res/drawable-nodpi/livedock_mark.webp` |
| Splash Android | `android/app/src/main/res/drawable-nodpi/livedock_splash.webp` |
| Launcher and adaptive icon | `android/app/src/main/res/mipmap-*/` |
| Favicon, PWA and Apple touch | `server/internal/web/static/branding/` |

The Android adaptive foreground keeps the essential symbol at 52–53 dp of the
108 dp canvas. This is inside the 66 × 66 dp safe area and also inside the
72 dp circular mask used by launchers; the mark's rounded outer corners reach
at most 35.4 dp from the center. The splash uses the same 53% scale. Legacy
square launchers use 70% over the graphite background and legacy round
launchers use 60% inside a graphite circle. The adaptive icon includes
per-density monochrome layers for Android 13+ themed icons. This avoids
clipping under circular, squircle and rounded-square masks. The launcher files
are regenerated at mdpi, hdpi, xhdpi, xxhdpi and xxxhdpi with:

```bash
python3 scripts/branding/generate-assets.py --android-icons-only
python3 scripts/audit/check-android-icons.py
```

The primary logo is designed for the LiveDock dark surfaces. On light
backgrounds, use `original/livedock-mark-dark.png` and set the product name in
the primary ink color. Do not place the white "Live" wordmark on white.

## Palette

The canonical tokens are in [`color-tokens.json`](color-tokens.json) and the
mapping is in [`docs/design/COLOR-TOKENS.md`](../../docs/design/COLOR-TOKENS.md).
The short version:

| Token | Value | Use |
|---|---|---|
| `background.base` / `hp_bg` / `--bg` | `#0A0E11` | page and app window |
| `background.deep` / `hp_bg_dark` / `--bg-deep` | `#06090C` | splash and video stage |
| `surface.panel` / `hp_panel` / `--panel` | `#10161B` | cards, bars and panels |
| `surface.raised` / `hp_field` / `--panel-2` | `#151D23` | neutral buttons |
| `surface.elevated` / `hp_elevated` / `--panel-3` | `#1B252D` | menus and dialogs |
| `surface.field` / `hp_input` / `--field` | `#0C1216` | inputs |
| `border.default` / `hp_line` / `--border` | `#2A3640` | borders and dividers |
| `border.strong` / `hp_line_strong` / `--border-strong` | `#3B4A56` | hover and structural focus |
| `text.primary` / `hp_text` / `--text` | `#F3F6F8` | primary text |
| `text.muted` / `hp_muted` / `--muted` | `#A8B4BE` | secondary text |
| `accent.green` / `hp_accent` / `--accent` | `#00CC66` | brand and primary action |
| `accent.hover` / `hp_accent_hover` / `--accent-hover` | `#00B85C` | primary action hover |
| `accent.ink` / `hp_accent_ink` / `--accent-ink` | `#04251A` | text on green |
| `accent.focus` / `hp_focus` / `--focus` | `#7FE3B0` | keyboard focus |
| `secondary.teal` / `hp_teal` / `--teal` | `#22B8CF` | rare data accent |
| `status.danger` / `hp_error` / `--danger` | `#FF7B72` | error |
| `status.warning` / `hp_warn` / `--warn` | `#F2C14E` | attention |
| `status.ok` / `hp_accent` / `--ok` | `#00CC66` | active |

The green is an accent, not the page background. The graphite neutral base is
intentional: it keeps video, status and camera names more prominent than the
interface chrome.

## Generator

```bash
python3 scripts/branding/generate-assets.py
```

The script requires Pillow and an Inter TTF. Set `LIVEDOCK_LOGO_FONT` if the
automatic discovery does not find one. It writes the brand originals, optimized
copies, Web assets, Android assets, SVG sources and the preview sheet. The
generated files are committed, so normal builds and runtime do not need Python
or the font.

Validate the token synchronization and contrast:

```bash
python3 scripts/audit/check-color-tokens.py
```
