# LiveDock color tokens

The canonical source is
[`assets/branding/color-tokens.json`](../../assets/branding/color-tokens.json).
Web and Android consume the same values. The theme is dark by design because
LiveDock is used for continuous video monitoring; there is no light theme in
this phase.

## Palette

| Token JSON | Web CSS | Android | Value | Use |
|---|---|---|---|---|
| `background.base` | `--bg` | `hp_bg` | `#0A0E11` | Page background |
| `background.deep` | `--bg-deep` | `hp_bg_dark` | `#06090C` | Splash and video stage |
| `surface.panel` | `--panel` | `hp_panel` | `#10161B` | Cards, bars and panels |
| `surface.raised` | `--panel-2` | `hp_field` | `#151D23` | Neutral buttons and raised groups |
| `surface.elevated` | `--panel-3` | `hp_elevated` | `#1B252D` | Menus, dialogs and hover |
| `surface.field` | `--field` | `hp_input` | `#0C1216` | Inputs |
| `border.default` | `--border` | `hp_line` | `#2A3640` | Dividers and control borders |
| `border.strong` | `--border-strong` | `hp_line_strong` | `#3B4A56` | Hover and structural focus |
| `text.primary` | `--text` | `hp_text` | `#F3F6F8` | Primary text |
| `text.muted` | `--muted` | `hp_muted` | `#A8B4BE` | Secondary text |
| `accent.green` | `--accent` | `hp_accent` | `#00CC66` | Brand, primary action, live |
| `accent.hover` | `--accent-hover` | `hp_accent_hover` | `#00B85C` | Primary action hover |
| `accent.ink` | `--accent-ink` | `hp_accent_ink` | `#04251A` | Text on the green accent |
| `accent.focus` | `--focus` | `hp_focus` | `#7FE3B0` | Visible keyboard focus |
| `secondary.teal` | `--teal` | `hp_teal` | `#22B8CF` | Rare data accent |
| `status.danger` | `--danger` | `hp_error` | `#FF7B72` | Errors and destructive actions |
| `status.warning` | `--warn` | `hp_warn` | `#F2C14E` | Attention |
| `status.ok` | `--ok` | `hp_accent` | `#00CC66` | Active and healthy |

Android keeps the `hp_*` resource names because they are referenced by existing
layouts and because renaming them adds no user-visible value. The names are
legacy; the values are the LiveDock palette. `hp_field` is the raised neutral
surface and `hp_input` is the field surface.

## Web mapping

File: `server/internal/web/static/app.css`.

```css
:root {
  color-scheme: dark;
  --bg: #0a0e11;
  --bg-deep: #06090c;
  --panel: #10161b;
  --panel-2: #151d23;
  --panel-3: #1b252d;
  --field: #0c1216;
  --border: #2a3640;
  --border-strong: #3b4a56;
  --text: #f3f6f8;
  --muted: #a8b4be;
  --accent: #00cc66;
  --accent-hover: #00b85c;
  --accent-ink: #04251a;
  --focus: #7fe3b0;
  --teal: #22b8cf;
  --danger: #ff7b72;
  --warn: #f2c14e;
  --ok: #00cc66;
}
```

`app.css` and `monitor.css` consume the tokens instead of repeating hex values.
Exceptions: pure black for video and translucent black overlays on video.

## Android mapping

File: `android/app/src/main/res/values/colors.xml`.

```xml
<color name="hp_bg">#0A0E11</color>
<color name="hp_bg_dark">#06090C</color>
<color name="hp_panel">#10161B</color>
<color name="hp_field">#151D23</color>
<color name="hp_elevated">#1B252D</color>
<color name="hp_input">#0C1216</color>
<color name="hp_line">#2A3640</color>
<color name="hp_line_strong">#3B4A56</color>
<color name="hp_text">#F3F6F8</color>
<color name="hp_muted">#A8B4BE</color>
<color name="hp_accent">#00CC66</color>
<color name="hp_accent_hover">#00B85C</color>
<color name="hp_accent_ink">#04251A</color>
<color name="hp_focus">#7FE3B0</color>
<color name="hp_teal">#22B8CF</color>
```

`ic_launcher_background` uses `#0A0E11`, matching the light tiles and the dark
launcher surface.

## Rules

- The accent is green, not the background. Large green areas and green-tinted
  page backgrounds are outside the system.
- Keep surface hierarchy dark to light in this order: `background.base`,
  `surface.panel`, `surface.raised`, `surface.elevated`. Inputs use the darker
  `surface.field`.
- Status is never communicated by color alone. Pair color with a label, icon or
  text.
- Text uses `text.primary` or `text.muted`. Do not use the accent color for long
  paragraphs.
- Teal is an optional data accent. It is not a background and does not replace
  the green action color.
- When a value changes, update the JSON, the Web CSS and the Android XML in the
  same commit.

## Validation

```bash
python3 scripts/audit/check-color-tokens.py
```

The script checks all 18 mappings and 20 WCAG AA contrast pairs. All pairs pass
at 4.5:1 or better. The contrast pairs include primary and muted text on all
main surfaces, accent text, accent ink on green, teal and status colors.
