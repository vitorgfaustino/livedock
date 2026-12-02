# LiveDock visual assets

> **Distribution note:** generated illustration files are intentionally absent from this distribution tree pending provider-rights confirmation. References below document private provenance and do not grant rights to the omitted files.


This directory holds the commercial illustrations and product screenshots used by
the root READMEs. Brand sources and the official logo stay in
[`assets/branding/`](../../assets/branding/README.md) and are not duplicated. The
logo, wordmark and colour tokens were reused as-is; no generated image redraws or
replaces the official mark.

```text
docs/assets/
├── illustrations/   generated artwork and labelled technical diagrams
│   └── source/      editable SVG sources for the labelled diagrams
└── screenshots/     real product captures of a local demonstration instance
```

## Illustrations

The product illustrations were generated with the Magnific MCP in the
maintainer's account under the direction recorded here. The two labelled
technical diagrams were supplied by the maintainer as SVG and localised in this
repository. No stock images, competitor material or improvised placeholder was
substituted. Local processing was limited to text localisation, rasterising,
cropping, resizing, format conversion and the composition of the README banner
(which places the official lockup over the generated hero).

| File | Purpose | Origin | Output |
|---|---|---|---|
| `illustrations/livedock-readme-banner.webp` | README header: official lockup over the hero artwork | composition of `livedock-hero.webp` and the official logo | 2400×990 WebP |
| `illustrations/livedock-hero.webp` | Product hero: sources, server and viewing devices | Seedream 5.5 | 2400×800 WebP |
| `illustrations/distribution-conventional.webp` | Direct camera-to-viewer topology (12 connections) | Google Nano Banana 2.1 | 1800×1005 WebP |
| `illustrations/distribution-livedock.webp` | Same topology through one LiveDock server (3 origin connections) | Google Nano Banana 2.1, generated with the previous image as reference | 1800×1005 WebP |
| `illustrations/livedock-architecture.webp` | Labelled architecture diagram, English | maintainer SVG, rasterised | 1440×1032 WebP |
| `illustrations/livedock-architecture.pt-BR.webp` | Labelled architecture diagram, Portuguese | maintainer SVG, localised, rasterised | 1440×1032 WebP |
| `illustrations/livedock-ecosystem.webp` | Product in use: tablet, phone, laptop, server, monitor | Seedream 5.5 | 1800×1012 WebP |
| `illustrations/signed-update-lifecycle.webp` | Signed release, verification, checkpoint, deployment, healthcheck and protected recovery, English | maintainer SVG, rasterised | 1440×698 WebP |
| `illustrations/signed-update-lifecycle.pt-BR.webp` | Same lifecycle, Portuguese | maintainer SVG, localised, rasterised | 1440×698 WebP |

Model selection followed the delegated guidance: Seedream 5.5 for photographic
and conceptual product scenes, Nano Banana 2.1 for diagrams and compositions
where spatial precision matters. No premium alternative was used because no
image showed a benefit that justified the extra cost. No vector model was used:
the generated diagrams are raster illustrations with no in-image text, and the
labels live in the Markdown captions.

### Labelled diagrams

The architecture and update-lifecycle diagrams carry readable labels, so they
exist twice: English in the base file, Portuguese with the `.pt-BR` suffix. The
editable sources are in `illustrations/source/`; each is a plain SVG with no
script, no external reference and no embedded raster. The raster copies are
rendered at 1440 px wide and stored lossless so the labels stay sharp at 2×
display density.

To re-render after an edit, open the SVG in a Chromium browser sized to
1440 × 1032 (architecture) or 1440 × 698 (lifecycle) and capture the viewport,
or scale the SVG in any renderer that honours its viewBox. Keep the graphite
background; the diagrams are designed for the LiveDock dark surfaces.

The first draft of both diagrams was generated as text-free artwork. The
maintainer replaced them with these labelled versions so the README explains
the topology without relying on the caption. The generated drafts are no longer
committed; their prompts remain below for traceability.

### Generation prompts

The prompts are reproduced here for traceability. Every prompt forbade text,
letters, numbers, logos, watermarks, neon, cyberpunk and robots so that no image
would invent product copy or redraw the brand.

**`livedock-hero`**

> Ultra-wide product hero illustration for a self-hosted live video distribution
> platform, 3:1 composition on a near-black graphite background. Left third:
> three generic modern IP bullet cameras and one small rack-style NVR drawn as
> clean flat vector icons in cool grey. Center: one compact server appliance, a
> small dark rectangular box with a subtle green status light and a minimal 2x2
> grid glyph on its front; thin muted green lines converge into it from the left.
> Right third: four viewing devices - a wall tablet, a smartphone, a laptop and a
> desktop monitor - each showing an abstract dark four-pane video grid, connected
> by thin green lines fanning out from the server. Restrained palette of graphite
> grey, cool slate and a single muted green accent. Subtle depth, calm and
> organized. No text, no letters, no numbers, no logos, no watermarks, no neon,
> no cyberpunk, no holograms, no robots, no brains. Professional infrastructure
> product documentation aesthetic, flat geometric vector-like rendering, matte
> surfaces, precise thin lines, generous negative space.

**`distribution-conventional`**

> Clean technical topology diagram on a near-black graphite background, 16:9.
> Top row: exactly three identical flat-vector security camera icons in cool
> grey, evenly spaced. Bottom row: exactly four viewing devices evenly spaced - a
> tablet, a smartphone, a laptop and a desktop monitor - in cool grey. Between
> the rows: exactly twelve thin straight connector lines in muted warm red at low
> opacity, a dense crossing fan in which each of the three cameras connects
> directly to each of the four devices. Nothing in the middle: no server, no hub,
> no switch, no cloud. Precise geometry, equal spacing, 2px lines, flat vector.
> No text, no letters, no numbers, no logos, no watermarks, no neon, no
> cyberpunk.

**`distribution-livedock`** (generated with `distribution-conventional` as an
image reference for visual consistency)

> Keep the exact same visual language, palette, icon style, scale and positions
> as the reference image, and add a central distribution server. Top row: the
> same three grey security camera icons. Bottom row: the same four viewing
> devices - tablet, smartphone, laptop, desktop monitor. Middle center: one
> compact graphite server appliance with a small green status LED and a simple
> 2x2 grid glyph on its front. Exactly three thin green connector lines run from
> each camera down to the server, and exactly four thin green connector lines run
> from the server to each device, in a clean symmetrical fan. Flat vector,
> near-black graphite background, precise geometry, generous spacing, 2px lines.
> No text, no letters, no numbers, no logos, no watermarks, no neon, no
> cyberpunk, no cloud.

**`livedock-architecture`**

> Clean layered architecture diagram on a near-black graphite background, 16:9.
> Three horizontal bands separated by thin slate dividers. Top band: five source
> icons in cool grey - an IP camera, a rack NVR, and three small service tiles -
> connected by short thin lines down to the middle band. Middle band: one large
> rounded rectangle containing four distinct sub-blocks in a row: a control block
> with a gear glyph, a video distribution block with a play glyph, a small
> cylinder representing a local database, and a supervision block with a shield
> glyph. Bottom band: three client icons - an Android phone, a browser window and
> a generic media player. Thin green lines flow from the video distribution block
> to the clients; thin slate lines connect the control block to the sources. No
> cloud, no external internet, no recording icon, no AI. No text, no letters, no
> numbers, no logos, no watermarks, no neon, no cyberpunk. Professional
> infrastructure documentation aesthetic, flat vector, precise geometry,
> generous spacing.

**`livedock-ecosystem`**

> Wide product scene for a self-hosted camera monitoring platform, 16:9,
> photorealistic but calm and uncluttered. A compact home-office desk in soft
> daylight: a wall-mounted tablet and a smartphone on a stand each showing an
> abstract dark four-pane video grid with no interface chrome, a closed laptop, a
> small fanless server appliance with a single green status LED, and a desk
> monitor at the edge of frame. Neutral graphite and warm grey materials, tidy
> cable routing, shallow depth of field, no people, no brand marks, no readable
> interface text, no camera brand names. Screens show only abstract dark
> rectangles suggesting live video. No text, no letters, no numbers, no logos, no
> watermarks, no neon, no cyberpunk, no holograms, no robots, no brains.
> Professional infrastructure product documentation aesthetic, flat geometric
> vector-like rendering, matte surfaces, precise thin lines, generous negative
> space.

**`signed-update-lifecycle`**

> A clean horizontal five-step lifecycle diagram on a near-black graphite
> background, 16:9, flat vector. Five evenly spaced circular nodes connected by a
> thin horizontal line, left to right: 1) a document with a wax-seal style check,
> representing a signed release package; 2) a shield combined with a key,
> representing signature and checksum verification; 3) a database cylinder with a
> clock, representing a safety checkpoint; 4) a server rack with an upward arrow,
> representing activation of the new version; 5) a heartbeat pulse line inside a
> circle, representing a healthcheck. A thin curved return arrow runs from the
> fifth node back to the third node, drawn in muted amber, representing rollback
> recovery. Muted green accent on the main path, cool grey icons, thin 2px
> strokes, generous negative space, symmetrical alignment. No text, no letters,
> no numbers, no logos, no watermarks, no neon, no cyberpunk, no robots.

### Cost and review

Seven generations were made: one per illustration plus one 2×2 sheet of
synthetic camera scenes used to produce the screenshots (documented below and not
committed). The MCP reported 25 credits for the custom-size hero and 65 credits
for each 2k Nano Banana render, 40 credits for each 2k Seedream render: 365
credits in total. The generated topology images were verified numerically and
needed no correction. Two generated drafts — architecture and lifecycle — were
superseded by the maintainer's labelled SVG versions and are not committed.

Review before acceptance:

- `distribution-conventional.webp` was checked with a scanline count: every
  horizontal sample across the fan crosses exactly 12 distinct line runs, and no
  server, hub or cloud is present.
- `distribution-livedock.webp` keeps three camera icons, four viewer icons, one
  central server, three inbound and four outbound connectors.
- `livedock-architecture*.webp` shows the database and the watchdog inside the
  server group; neither sits between the video block and the clients, and the
  control lines are dashed and separate from the video flow.
- `signed-update-lifecycle*.webp` shows five sequential steps, a single rollback
  path returning to the checkpoint and a separate completed path. It does not
  claim automatic rollback.
- The English and Portuguese versions keep the same geometry, icons and
  ordering; only the labels change.
- No image contains watermarks, invented product UI or an attempt to redraw the
  LiveDock mark.
- The hero artwork includes a generic 2×2 grid glyph on the server face. It is
  decorative geometry, not the official mark; the README banner places the
  official lockup above it.

## Screenshots

| File | Screen | Viewport |
|---|---|---|
| `screenshots/web-monitoring-desktop.webp` | Monitoring, four-camera grid | 1600×900 at 2× |
| `screenshots/web-monitoring-mobile.webp` | Monitoring, responsive layout | 390×844 at 3× |
| `screenshots/web-camera-selection.png` | Camera selection and layout picker | 390×844 at 3× |
| `screenshots/web-maximized.webp` | Maximised MAIN stream | 1600×900 at 2× |
| `screenshots/web-administration.png` | Camera administration and gateway summary | 1600×1000 at 2× |
| `screenshots/web-gateway.png` | Gateway panel with managed paths | 1600×1000 at 2× |

The captures were produced from a **local, isolated demonstration instance**, not
from the shared development or production environment:

- the LiveDock Server binary was built from this commit and run in a throwaway
  container with its own database, master key and setup token;
- MediaMTX 1.21.4 ran beside it with a synthetic origin RTSP server;
- the camera scenes are synthetic fixtures generated with Seedream 5.5 from a
  single 2×2 contact sheet, published as local H.264 loops. They are not real
  installations and depict no people;
- cameras were registered as "Entrada", "Garagem", "Recepção" and
  "Estacionamento" with loopback origins, and the administrator password and
  session existed only inside the container;
- the browser was headless Chromium 158 driven over CDP with explicit viewport
  and device-scale settings.

No product code, configuration, camera, NVR, gateway or deployment was modified.
The demonstration stack was destroyed after the captures.

The Android screenshot is **pending**: it requires a physical device or an
emulator with a compatible system image, and the activity was not authorised to
install APKs or run hardware benchmarks. No synthetic Android screen was
fabricated. See the
[presentation review](../audits/PRODUCT-PRESENTATION-REVIEW.md).

## Privacy review

Every committed asset was checked for:

- no IP addresses, hostnames, domains, account names or e-mail addresses;
- no RTSP credentials, tokens, QR codes or session identifiers;
- no real camera, NVR or site identifiers; the camera names describe rooms, not
  locations, and belong to a synthetic demonstration;
- no people, licence plates or private property — the generated scenes show
  fictional buildings and generic vehicles, and no plate is legible;
- no EXIF, GPS, XMP, ICC or software metadata: the images were re-encoded from
  raw pixels, which also drops the generator's metadata;
- no creation identifiers, account URLs or absolute paths.

The banner, the illustrations and the screenshots are new material. A full
history audit of previously committed assets is a separate activity.

## Usage conditions

The illustrations were generated by Magnific on a paid subscription that was
active at generation time; the platform assigns the subscriber the rights it may
hold in the output, without guaranteeing exclusivity or copyright protection in
every jurisdiction. The detailed analysis, the sources consulted and the approved terms are in
[`LICENSE.md`](LICENSE.md).

In short: the generated images are **not** relicensed under Apache-2.0 by
inclusion in this repository, no stock licence applies to them, and they may be
copied together with the project documentation. The third-party model providers'
terms were not independently reviewed and remain a pending item before public
distribution.

The official LiveDock mark, wordmark and colour tokens remain project assets
under the conditions in [`assets/branding/README.md`](../../assets/branding/README.md).
The Inter font is referenced as a design source and is not redistributed.

The labelled architecture and lifecycle diagrams were supplied by the maintainer
as project artwork; their SVG sources are versioned under
`illustrations/source/`. They contain no third-party artwork, fonts, icons or
external references and are proposed for distribution under the project licence.

## Reproducing a capture

The illustrations cannot be reproduced deterministically: they are generative
outputs. The screenshots can be reproduced in any isolated environment with:

1. a signed or locally built Server and MediaMTX on the same host;
2. synthetic RTSP sources instead of real cameras;
3. an HTTPS reverse proxy or a loopback-only browser session;
4. the viewport sizes listed above and a clean browser profile.

Do not use production cameras, real credentials or a shared deployment to refresh
these images.
