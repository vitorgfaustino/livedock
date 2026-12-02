# LiveDock brand identity

## Direction

LiveDock is a live-stream control surface for people who operate cameras and
servers, not a consumer security-camera app. The identity is built around a
dock of live views: a grid that is active, organized and ready to play.

Design read: monitoring dashboard for technical operators, neutral graphite
dark with a green action accent, dial ENERGY 1 / RHYTHM 2 / MOTION 1.

- **Energy 1**: calm, dense, readable. The product is used for long sessions.
- **Rhythm 2**: consistent page structure with deliberate breaks for status,
  forms and video.
- **Motion 1**: hover, focus and state transitions only. No decorative loops.

## Logo concept

The symbol is a two-by-two dock grid. Three panels are light neutral; the
fourth panel is a green play tile. The arrangement reads as a camera wall or a
dashboard, and the play tile makes the live-stream purpose explicit without
using a security-camera glyph.

The mark is flat, geometric and drawn as vector-like shapes. It does not depend
on photography, glow, gradients or a font. The wordmark uses Inter Bold, with
"Live" in the primary text color and "Dock" in the action green.

| Element | Use |
|---|---|
| Symbol | Launcher, favicon, header, small spaces |
| Wordmark | Places where the symbol is already present or the name must stand alone |
| Horizontal lockup | Login, brand documentation and release material |
| Signature | `RTSP • HLS • WebRTC` below the lockup; the Web footer uses project attribution, GitHub link and license |

## Clear space and minimum sizes

- Keep at least 25% of the symbol height clear on every side.
- Do not place the lockup inside a container with less than 16px padding.
- Minimum symbol size: 16px. Use the supplied 16px favicon rendering for
  browser tabs rather than scaling a larger file down in HTML.
- Minimum horizontal lockup width: 160px. At smaller widths, use the symbol and
  set the name in interface text.

## Backgrounds

The primary logo is designed for the LiveDock graphite surfaces
(`#0A0E11`, `#10161B`, `#151D23`). The play tile is transparent inside the
triangle, so the tile inherits the background color.

- On dark surfaces, use the supplied full-color assets.
- On light or photographic surfaces, use the dark monochrome symbol
  (`livedock-mark-dark.png`) and set the name in the primary ink color. Do not
  place the white "Live" wordmark on white.
- Do not add outlines, drop shadows, glows or gradients to the mark.
- Do not recolor individual panels outside the approved green accent.

## Palette

The canonical values live in
[`assets/branding/color-tokens.json`](../../assets/branding/color-tokens.json).
The mapping and contrast evidence live in
[`docs/design/COLOR-TOKENS.md`](COLOR-TOKENS.md).

| Role | Value | Use |
|---|---|---|
| Background | `#0A0E11` | Page, app window |
| Deep background | `#06090C` | Video stage and splash |
| Panel | `#10161B` | Cards, bars, side panel |
| Raised surface | `#151D23` | Neutral buttons and grouped content |
| Elevated surface | `#1B252D` | Menus, dialogs and hover surfaces |
| Field | `#0C1216` | Inputs |
| Border | `#2A3640` | Dividers and controls |
| Text | `#F3F6F8` | Primary content |
| Muted text | `#A8B4BE` | Secondary content |
| Accent | `#00CC66` | Primary action, live state, focus of attention |
| Accent hover | `#00B85C` | Primary action hover |
| Accent ink | `#04251A` | Text on the green accent |
| Focus | `#7FE3B0` | Visible keyboard focus |
| Teal | `#22B8CF` | Rare secondary data accent, never a background |
| Danger | `#FF7B72` | Errors and destructive actions |
| Warning | `#F2C14E` | Attention states |

Green is an accent, not a background. Large green fields, green gradients and
green-tinted page surfaces are outside the system. The neutral graphite base
keeps video and status colors dominant.

## Typography

The wordmark is set in Inter Bold. The product interface uses the native system
sans stack:

```css
ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto,
"Helvetica Neue", Arial, sans-serif
```

This keeps the app fast and removes a runtime font dependency. Headings use
weights 700 to 750 and slightly negative tracking. Body text stays at 400 to
600. Monospace is reserved for paths, endpoints, identifiers and logs.

Do not use all-caps display headings or wide-tracked marketing labels. Small
uppercase labels are limited to table headers and form status metadata.

## Interface rules

- One primary action per view. Green marks it. Neutral buttons use the raised
  surface.
- Status colors appear in badges, text and borders, not in full card
  backgrounds.
- Cards use one border, one radius family and a shadow only when they need to
  sit above the page.
- Video surfaces stay black. The interface does not tint the video stage green.
- Focus is always visible. Hover and focus states are not communicated by color
  alone.
- Loading, empty and error states must name what is happening and what the user
  can do next.
- Motion is limited to hover, focus, panel open/close and loading. Reduced
  motion is respected.

## Voice

Portuguese interface copy is direct and technical. The product states what it
does and what it does not do. Avoid superlatives, security claims without
evidence and marketing filler. English documentation follows the same rule.

The lockup signature is `RTSP • HLS • WebRTC`, not a list of unverified
capabilities. The Web footer identifies the project author, GitHub repository and
Apache-2.0 license instead of repeating the protocol signature. It also states
`Operação local · sem telemetria externa` (equivalent: local operation, no
external telemetry) so local device telemetry is not denied.

## File map

| Need | File |
|---|---|
| Horizontal lockup | `assets/branding/optimized/livedock-logo-full-2000.webp` |
| Symbol | `assets/branding/optimized/livedock-mark-256.webp` |
| Monochrome symbol for dark surfaces | `assets/branding/original/livedock-mark-mono.png` |
| Monochrome symbol for light surfaces | `assets/branding/original/livedock-mark-dark.png` |
| Wordmark | `assets/branding/optimized/livedock-wordmark-1000.webp` |
| Web header | `server/internal/web/static/branding/livedock-mark.webp` |
| Web login | `server/internal/web/static/branding/livedock-logo-full.webp` |
| Favicon and Apple touch | `server/internal/web/static/branding/` |
| Android header and splash | `android/app/src/main/res/drawable-nodpi/` |
| Android launcher | `android/app/src/main/res/mipmap-*/` |
| Source geometry | `assets/branding/source/` |
| Brand sheet | `assets/branding/preview/livedock-brand-sheet.png` |

Regenerate the raster assets with:

```bash
python3 scripts/branding/generate-assets.py
```

Set `LIVEDOCK_LOGO_FONT` to an Inter TTF if the automatic font discovery does not
find one. The generated assets are committed; the font is not required at
runtime.
