# Product presentation review — commercial README and visual assets

**Activity:** Prompt 38A — product presentation and commercial README.
**Date:** 2026-11-30.
**Branch:** `agents/readme-product-presentation`.
**Base:** `develop` at `c66b7d1eddbb92f39e816687e123711772ec9cc2`
(merge of PR #11, Alpha.3E.2).

**Result:** complete for the documentation and asset scope, with one pending
capture. No functional change, no deployment, no release and no push.

## 1. Scope

The activity replaced the technical project overview with a bilingual product
presentation, generated commercial illustrations, captured the real Web interface
and documented provenance and privacy. It did not implement Alpha.3F, did not
touch Server, Android, watchdog, MediaMTX, installer or updater source, and did
not change VersionCode.

## 2. Starting state

| Item | Value |
|---|---|
| Branch at start | detached HEAD at `c66b7d1` |
| `develop` / `origin/develop` | `c66b7d1eddbb92f39e816687e123711772ec9cc2` |
| Working tree | clean, no stashes, no untracked files |
| Android VersionCode | 3 |
| SQLite schema | 9 |
| Expected DEV version | not queried; no access to the shared environment |

`git fetch --prune` reported no new refs. The branch was created from the
expected base.

## 3. Deliverables

| File | Change |
|---|---|
| `README.md` | Rewritten as the English commercial presentation |
| `README.pt-BR.md` | Rewritten as the Brazilian Portuguese presentation |
| `docs/assets/illustrations/` | Four generated illustrations, one composed banner, two labelled diagrams in English and Portuguese, and their SVG sources |
| `docs/assets/screenshots/` | Six real Web captures |
| `docs/assets/README.md` | Asset inventory, prompts, cost, privacy and usage conditions |
| `docs/audits/PRODUCT-PRESENTATION-REVIEW.md` | This record |
| `ROADMAP.md` | README item moved from Planned to Complete; commercial README recorded |
| `AI-START.md` | README description, `docs/assets/` in the layout, status note |
| `docs/README.md` | Link to the visual asset documentation |

`docs/android/CURRENT-STATUS.md` was not changed: the activity made no Android
change and that document tracks APP identity, builds and homologation, not
repository presentation.

## 4. Editorial structure

Both READMEs use the same 16 sections in the same order, with the same numbers,
caveats and images:

1. Title, language switcher, badges and banner.
2. Tagline and commercial description with the Alpha warning.
3. Why LiveDock.
4. Conventional distribution versus LiveDock, with the efficiency table.
5. Product gallery.
6. Main features, grouped by distribution, monitoring, access and operations.
7. Compatibility matrix.
8. Standalone and Managed modes.
9. Architecture.
10. Security and privacy.
11. Quick install.
12. Updates and maintenance.
13. Requirements.
14. Roadmap.
15. Documentation index.
16. License, credits and technologies.

Portuguese is written for Brazilian readers, not translated word by word.
English uses short technical sentences. Both avoid superlatives and absolute
security claims.

## 5. Commercial positioning

Approved positioning applied verbatim:

- Name: LiveDock.
- Portuguese slogan: **Centralize. Distribua. Visualize.**
- English slogan: **Centralize. Distribute. View.**
- Portuguese complement: Suas câmeras. Seus dispositivos. Sua infraestrutura.
- English complement: Your cameras. Your devices. Your infrastructure.

The product is presented as a self-hosted distribution platform, not as a list of
components. The audience named in the brief (HomeLab, Home Assistant, Frigate and
go2rtc users, IP camera owners, RTSP NVRs, small offices, infrastructure
administrators and people reusing Android tablets as monitors) is addressed
indirectly through benefits rather than through a persona section, to keep the
page compact. No certification, enterprise-readiness or critical-environment
suitability is claimed.

## 6. Visual identity

The official assets were reused, not redesigned:

- `assets/branding/optimized/livedock-logo-full-2000.webp` for the banner lockup;
- the graphite palette and the single green accent from
  `assets/branding/color-tokens.json`;
- the existing `RTSP • HLS • WebRTC` signature inside the lockup.

The README banner is a local composition: a graphite band with a hairline
separator and the official lockup, above the generated hero. This keeps the
header legible in both light and dark themes, because the white "Live" wordmark
never sits on a white page background. No image redraws the mark, and no
generated artwork is used as a logo.

Illustrations follow the brand direction in
[`docs/design/BRAND-IDENTITY.md`](../design/BRAND-IDENTITY.md): flat geometry,
matte surfaces, one green accent, calm composition. No neon, cyberpunk,
holograms, fake dashboards or generated product interfaces.

## 7. Magnific generation

The Magnific MCP was available with a paid Premium plan. The connected catalogue
was consulted before generating; the identifiers used exist in that catalogue.

| Asset | Model | Identifier | Rationale |
|---|---|---|---|
| Hero and banner artwork | Seedream 5.5 | `seedream-5-5` | Photographic, conceptual product composition with devices and materials |
| Ecosystem scene | Seedream 5.5 | `seedream-5-5` | Realistic scene with lighting and materials |
| Conventional topology | Google Nano Banana 2.1 | `imagen-nano-banana-2-1` | Precise spatial layout, counting and clean line geometry |
| LiveDock topology | Google Nano Banana 2.1 | `imagen-nano-banana-2-1` | Same layout, generated with the first image as reference for consistency |
| Architecture diagram | Google Nano Banana 2.1 (draft) → maintainer SVG | `imagen-nano-banana-2-1` | Layered structure with distinct blocks; replaced by a labelled diagram |
| Update lifecycle | Google Nano Banana 2.1 (draft) → maintainer SVG | `imagen-nano-banana-2-1` | Ordered nodes, connector lines and a return path; replaced by a labelled diagram |
| Synthetic camera scenes | Seedream 5.5 | `seedream-5-5` | Generic footage for the captures; one 2×2 sheet split locally |

Recraft V4 Pro Vector and the SVG generator were not used: the committed
illustrations are raster artwork with no in-image text, so a vector model would
not improve bilingual reuse and the labels live in Markdown.

The architecture and update-lifecycle diagrams were later **replaced by
maintainer-supplied labelled SVG diagrams**, localised in this repository into
English and Portuguese versions and rasterised to WebP. This removes the
ambiguity of an unlabelled diagram and keeps both READMEs self-explanatory. The
SVG sources are versioned under `docs/assets/illustrations/source/`, contain no
script, external reference or embedded raster, and were rendered at 1440 px wide
with lossless WebP.

Total reported cost: **365 credits** (25 for the custom-size hero, 40 for each 2k
Seedream render, 65 for each 2k Nano Banana render). No image was regenerated for
artistic reasons and no correction pass was needed. Full prompts, dimensions and
review notes are in [`docs/assets/README.md`](../assets/README.md).

## 8. Technical validation of the illustrations

- The conventional topology was verified numerically: every horizontal scanline
  across the connection fan crosses exactly **12** distinct line runs, three
  cameras and four viewers are present, and no server, hub or cloud appears.
- The LiveDock topology keeps the same icons and positions, adds one central
  server and shows **three** inbound and **four** outbound connectors.
- The architecture diagram places Server, MediaMTX, SQLite and Watchdog inside
  the self-hosted group. Video flow is drawn as solid lines from sources to
  MediaMTX and from MediaMTX to viewers; SQLite and Watchdog connect only
  through dashed control lines, so neither appears as a media intermediary.
- The lifecycle diagram shows five ordered steps and a protected-recovery path
  that returns to the checkpoint, plus a separate completed path. It does not
  claim automatic rollback.
- The English and Portuguese versions were rendered from the same geometry; only
  the labels differ, and no label overflows its container.
- The efficiency table is written by hand in both READMEs, not taken from the
  images. The 75 % figure is 12 → 3 connections and 24 → 6 Mbps at the sources,
  with the theoretical-example caveats listed next to it.

## 9. Real captures

The six screenshots come from the real interface of a **local, isolated
demonstration instance** built from this commit:

- the Server ran in a throwaway container with its own database, master key and
  setup token; MediaMTX 1.21.4 ran in the same network namespace;
- camera sources were synthetic H.264 loops served by a permissive RTSP origin
  container; the scenes were generated as a 2×2 sheet and split locally;
- four cameras were registered with room names and loopback origins; a synthetic
  administrator and viewer account were created inside the container only;
- captures used headless Chromium 158 over CDP with explicit viewport and
  device-scale settings.

Captured: monitoring desktop (1600×900), monitoring mobile (390×844), camera
selection (390×844), maximised MAIN view (1600×900), camera administration and
gateway panel (1600×1000).

**Pending:** the Android capture. No emulator image or device was available and
the activity was not authorised to install APKs. No fake Android screen was
produced. The Android interface is therefore represented only by the ecosystem
illustration, whose abstract screens carry no invented UI.

Two observations from the captures are recorded rather than hidden:

- the demonstration stack had no watchdog, so the gateway panel renders
  `Degradado`. Those two captures are kept as evidence in
  `docs/assets/screenshots/` but are not used in the README.
- WebRTC negotiated HLS in the headless browser instead of WHEP. HLS is a
  supported protocol, and the screenshots are labelled as HLS by the product
  itself.

## 10. Privacy review of the new assets

Checked on every committed image:

- no IP addresses, hostnames, private domains or account names — the only URL in
  the captures is the app footer's GitHub link, already public;
- no credentials, tokens, QR codes or session identifiers;
- camera names are room-like labels from a synthetic demonstration and do not
  identify a real site;
- no people, legible licence plates, GPS or EXIF; the raw pixels were re-encoded,
  which removes generator and camera metadata;
- no creation identifiers, signed CDN URLs or absolute paths in the repository;
- no private data was sent to Magnific: prompts described generic devices, rooms
  and diagrams.

This review covers the new commercial material only. The full Git history audit
remains a separate activity, as planned in the roadmap.

## 11. Technical accuracy review

| Claim in the README | Source |
|---|---|
| RTSP with Basic or Digest, no RTSPS, no embedded credentials | `docs/android/RTSP-COMPATIBILITY.md`, `server/internal/security/ssrf.go` |
| MAIN/SUB profile policy and fallback | `docs/android/PLAYBACK-RECOVERY.md`, `docs/web/USAGE.md` |
| Layouts 1/2/4/6/9/12, six active players, pagination | `docs/android/GRID-PREFERENCES.md`, `docs/web/USAGE.md` |
| WebRTC/HLS with fallback and no transcoding | `docs/web/USAGE.md` §12 |
| Privacy defaults and `FLAG_SECURE` | `docs/web/USAGE.md` §10, `docs/android/USAGE.md` |
| Watchdog containment after 30 s, manual resume, restart survival | `docs/administration/MEDIA-WATCHDOG.md`, `docs/audits/ALPHA-03E1-OPERATIONAL-SECURITY.md` |
| Signed manifest, checkpoint, coordinated update, rollback without SQLite restore | `docs/administration/NATIVE-LIFECYCLE.md`, `docs/server/INSTALLATION.md` §7 |
| `livedock-update` and `livedock-backup` | `docs/server/INSTALLATION.md` §6–7 |
| MediaMTX 1.21.4, not forked | `deploy/mediamtx.yml`, `docs/server/ARCHITECTURE.md` |
| Schema 9 and device-scoped credentials | `docs/android/MANAGED-MODE.md`, Alpha.3E.2 record |
| One Android tablet (API 31) homologated; ARM64 built but not physically homologated | `docs/compatibility/DEVICES.md`, Alpha.3E.2 record |
| No public release, no independent audit | `ROADMAP.md`, `SECURITY.md` |

Claims that were deliberately **not** made: universal camera compatibility,
guaranteed revocation delivery in 30 seconds, end-to-end encryption for RTSP,
fixed memory or bandwidth consumption, unlimited cameras or viewers, and
simultaneous 9/12 decoding.

## 12. Gates executed

| Check | Command | Result |
|---|---|---|
| Branch context | `scripts/ci/check-context.sh ci` | pass, branch `agents/readme-product-presentation` |
| Release policy | `scripts/ci/check-release-policy.sh` | pass, APK and certificate pin unchanged |
| Secret scan | `scripts/ci/check-secrets.sh` (gitleaks) | pass, no leaks |
| Whitespace | `git diff --check` | pass |
| Relative links and images | local script over the changed Markdown | pass |
| Section parity EN/PT | local script | 16 sections, same order |
| Image metadata | Pillow re-encode + inspection | no EXIF, XMP, GPS or ICC |
| SVG validation | manual inspection + grep for script, `onload` and external references | pass, four sources, no active content |
| Markdown render | in-app browser | see §13 |

The full Go and Android matrices were not re-run locally: the activity changes no
compiled source, dependency, workflow or pin. The remote CI remains required for
integration.

## 13. Limitations and pending items

1. **Android capture** — needs a device or an emulator with a compatible system
   image under an authorised activity.
2. **Public release links** — the install section names the documented commands
   but no download URL, because no signed release exists. Placeholders must be
   replaced during Alpha.3F/BETA.1.
3. **Asset licence confirmation** — Magnific's current terms for redistribution
   of generated images must be confirmed by the maintainer before public
   publication. The repository does not relicense the images under Apache-2.0.
4. **Interface language** — the product interface is Portuguese; the English
   README states this instead of showing localised screenshots that do not exist.
5. **Badges** — shields.io endpoints are external but static; no dynamic CI badge
   was added because the canonical repository is not public yet.
6. **Full history privacy audit** — not started, as planned.

## 14. Rollback

The activity only adds or rewrites documentation and assets. Reverting it is a
normal revert of the documentation commits on this branch; no service, database,
APK or deployment is affected. The demonstration stack was disposable and has
been removed.

## 15. Final state (Prompt 38A)

The Prompt 38A work produced four local commits, ordered by category:

1. commercial illustrations, the README banner and the localised diagram sources;
2. real Web screenshots;
3. the bilingual READMEs;
4. this review, the asset inventory and the status updates.

No push, pull request, merge, tag, release or image publication was performed.
The working tree is clean and human visual review is required before integration.
The Prompt 38B/38C review adds a separate commit on top; it does not rewrite the
four commits above.

## 16. Review 38B — presentation review and integration readiness

### Git verification

- `git fetch --prune` reported no new refs.
- `develop` and `origin/develop` are both at
  `c66b7d1eddbb92f39e816687e123711772ec9cc2`.
- The branch contains the four expected commits on top of that base, the working
  tree is clean, there are no stashes and no tags.
- The complete diff `c66b7d1..HEAD` changes only `README.md`,
  `README.pt-BR.md`, `docs/**`, `ROADMAP.md` and `AI-START.md`. No functional
  file, workflow, pin or Android/Server source is touched.

### Editorial review

| Check | Result |
|---|---|
| EN/PT section parity | 16 sections, same order |
| Language switcher | present in both files, relative links |
| Approved slogans | "Centralize. Distribute. View." / "Centralize. Distribua. Visualize." |
| Visual identity | official lockup and palette reused |
| Commercial positioning | product benefits first, architecture later |
| Terminology | "viewport/visualizador", "origin/origem", "Managed/Gerenciado" consistent |
| Implemented vs planned | split into explicit lists in the roadmap section |
| Alpha/Beta wording | updated in Prompt 38C; see §17 |

Findings and corrections:

1. The Portuguese gallery omitted the English sentence about the interface being
   in Portuguese. This is intentional: the caveat only exists for English
   readers, and the Portuguese reader sees the interface in their own language.
   No change made.
2. The credits listed Magnific without stating that the images are AI-generated.
   Corrected in both languages for transparency.
3. The license section did not link the asset policy. Corrected.

No feature claim, table value or illustration was changed by the editorial pass.

### Visual review

Every committed asset was reopened and checked against the approved direction:

- banner and hero: official lockup intact, graphite palette, no neon or fake UI;
- conventional topology: 12 connections, 3 cameras, 4 viewers, no server;
- LiveDock topology: same geometry, 3 origin and 4 distribution lines;
- architecture: sources → MediaMTX, Server for management/authorisation, SQLite
  and watchdog outside the media path, video flow solid and control flow dashed;
- ecosystem: synthetic screens with no interface chrome;
- update lifecycle: five steps, protected recovery, no automatic restore claim;
- Web captures: real interface, synthetic scenes, no personal data.

The only observation in 38B was that the dashed control lines crossed the
MediaMTX block. It was corrected in 38D: the Server-to-SQLite dash now runs
through the left channel and enters SQLite from the side, the watchdog link runs
edge to edge below MediaMTX, and no control line overlaps the video block. The
composition, icons, colours and labels are unchanged.

The diagrams are **candidates awaiting explicit visual approval**, not approved.

### Technical verification

| Element | Verified against |
|---|---|
| Sources reach MediaMTX over RTSP | reconciler path sources, `deploy/mediamtx.yml` |
| Server owns management and authorisation | `server/internal/web`, gateway auth callback |
| SQLite and watchdog outside media transport | path configuration; watchdog reads SQLite and the Control API |
| Watchdog contains media on unconfirmed critical revocation | `docs/administration/MEDIA-WATCHDOG.md`, Alpha.3E.1 |
| Android and Web clients | `docs/android/CURRENT-STATUS.md`, `docs/web/USAGE.md` |
| RTSP client shown as compatible | RTSP listener on 8554 with gateway credentials |
| Comparison numbers | 3/4/12/3, 2 Mbps, 24/6 Mbps, 75 % at the sources |
| Origin sharing evidence | Alpha.3D.2: two WHEP readers on one SUB path reported `readers=2`, single path source |
| Update lifecycle | signed release, Ed25519 + SHA-256, checkpoint, coordinated activation, healthcheck, protected recovery |
| No automatic restore | rollback restores binaries and units only; divergent restore requires offline review |

### Licensing analysis

Consulted on 2026-11-30:

- <https://www.magnific.com/legal/ai-products> — Sections 3, 7, 8, 14.3.
- <https://www.magnific.com/legal/terms-of-use> — Sections 4.3 and 6.2, which
  route AI output to the AI Products Terms and exclude AI output from the stock
  indemnification.
- <https://www.magnific.com/ai/docs/ai-content-and-copyright> — commercial use,
  no main-element rule for AI output, unrestricted editing, evolving copyright,
  AI output excluded from standard legal protection.

Key conclusions, without legal absolutes:

- Section 7 assigns subscribers the rights Magnific may hold in the output,
  provided the subscription was active at generation. It does not create rights
  the law does not recognise, and Section 8 explicitly allows that output may not
  be protected in some jurisdictions.
- Section 3 incorporates third-party model terms by reference. The Seedream and
  Google image model terms were **not** independently reviewed for this activity
  and remain a pending item before public publication.
- The READMEs may distribute the illustrations as documentation assets without
  relicensing them under Apache-2.0 and without claiming exclusive ownership.
- Stock-specific rules (main-element rule, merchandise licence, indemnification)
  do not apply, because no stock asset is used.

The policy was approved by the maintainer in Prompt 38D and is consolidated in
[`docs/assets/LICENSE.md`](../assets/LICENSE.md). It does not change the project
licence, grants no new restrictions and revokes no permission already given.

### Privacy review

Reviewed the four commits, all new files and the SVGs:

- no private IPs, hostnames, domains, account names or e-mail addresses;
- no credentials, tokens, authenticated URLs or QR codes;
- camera names are room labels from the synthetic demonstration;
- images carry no EXIF, GPS, XMP, ICC or generator metadata;
- SVGs contain no comments, scripts, external references or embedded raster;
- no Magnific account identifier, signed CDN URL or session identifier is
  versioned;
- the credit count is a project cost record, not an account balance;
- no private data was sent to Magnific.

No sensitive content was found in the local commits. The full history audit was
not started.

### Administrative captures

`web-administration.png` and `web-gateway.png` remain versioned as evidence and
outside the commercial gallery. They show the gateway in `Degradado` because the
demonstration stack had no watchdog; that state is preserved and is not presented
as a healthy operation.

### Gates

| Check | Result |
|---|---|
| `check-context.sh ci` | pass |
| `check-release-policy.sh` | pass, APK and pin unchanged |
| `check-secrets.sh` (gitleaks) | no leaks |
| `git diff --check` | pass |
| Relative links and images | 0 broken |
| EN/PT parity | 16/16 sections |
| Image metadata | clean |
| SVG inspection | 4 sources, no active content |
| Desktop and mobile render | checked at 1000 px and 390 px |

## 17. Prompt 38C — Beta positioning and installer readiness

### Commercial language

The commercial presentation moved from Alpha to Beta, using the approved text:
LiveDock is in active development with focus on performance, stability, privacy
and ease of use, new features and compatibility improvements will arrive in
upcoming versions, and remote access should use a VPN or a secure access setup.

Removed from the commercial highlight: the unsigned Android candidate, the
absence of a signed release, the absence of an independent audit and the generic
warning about internet exposure. Those facts remain in `SECURITY.md`, in the
installation and lifecycle documents and in this review. No release is claimed as
published. The status badge reads Beta.

### Distribution comparison

The comparison now uses the approved framing — *Without LiveDock*: each device
opens its own connections, increasing bandwidth and simultaneous connections at
the sources; *With LiveDock*: LiveDock centralises the connections and shares the
streams with authorised devices. The illustrations and the quantitative example
are unchanged.

A new section explains the camera connection limit with the Reolink reference,
the Alpha.3D.2 origin-sharing evidence and the explicit limits: the camera limit
still applies, MAIN and SUB are distinct profiles, direct clients keep consuming
connections, duplicated paths can create new connections, capacity is finite, and
LiveDock does not modify manufacturer limits.

### Operational data inventory

Verified in the Android sources and the Server:

| Data | Source | Destination |
|---|---|---|
| Camera catalog and credentials | Android local database, Keystore | device only (Standalone); server for Managed |
| Device registration, app version, Android version/SDK, update state | `UpdateApi.report` | the user's own Server |
| Sessions, playback grants, permissions | Server SQLite | the user's own Server |
| Playback statistics and indicators | ExoPlayer analytics, browser | device or browser only |
| Request logs and audit records | Server filesystem and SQLite | the user's own Server |
| Server to media plane | Control API, HLS and WHEP clients | loopback to MediaMTX |
| Video sources | MediaMTX RTSP client | the origins the administrator configures |
| Web clients and managed devices | HTTPS requests served by the Server | devices reach the Server; the Server does not call them |
| DNS resolution | origin hostname validation (`security.Pin`) | the host resolver the administrator configures |
| Telemetry to the developers | none found in dependencies or code | — |

Corrected in Prompt 38D: an earlier version of this table stated that the only
outbound calls from the Server were to the local MediaMTX. That was too narrow.
The verified behaviour is: the Server talks to MediaMTX over loopback; MediaMTX
opens RTSP connections to administrator-defined origins; browsers and managed
devices connect to the Server over HTTPS; the Server resolves origin hostnames
through the host resolver; and any other external contact is the one the
administrator configures (reverse proxy, DNS). There is no telemetry channel to
the developers, but the project does not claim that the Server makes no external
connection at all.

The Android dependency set is AndroidX, Media3 and the Kotlin standard library;
no analytics, crash-reporting or advertising SDK is present. The privacy text was
rewritten from this inventory. No data collection was added or changed.

### Installer diagnostic

Existing pieces: `deploy/install-release.sh` (verified bootstrap wrapper),
`deploy/release-verify.sh` (dispatch, trust, staging), `deploy/native.sh`
(install, update, rollback, restore, checkpoint, APK maintenance),
`deploy/update-release.sh` (the `livedock-update` and `livedock-backup` entry
points), the packaging scripts and the installation/lifecycle runbooks.

Supported commands today:

```text
sudo /trusted/install-release.sh <release-set> --verifier ... --trusted-key ...
     --key-id ... --key-pin ... --revoked-keys-file ...
sudo livedock-update check <release-set>
sudo livedock-update install <release-set>
sudo livedock-update rollback            # prints the eligible previous release
sudo livedock-update rollback <version>
sudo livedock-update recover <version>
sudo livedock-backup create
sudo livedock-backup verify <checkpoint>
sudo livedock-backup restore <checkpoint>
```

Conclusion: a complete copy-and-paste installation for a non-technical user on a
fresh Linux server **does not exist yet**. The current procedure requires the
operator to install dependencies, obtain the release set and trust material from
the distributor, install a root-owned bootstrap, provide the anti-rollback and
revocation inputs, configure a reverse proxy with TLS and create the
administrator. The installer itself already handles accounts, directories, units,
secrets, coordinated startup and verification, so the gap is packaging and
guidance, not core functionality.

The interface is `livedock-install`, a single entry point that must reuse the
existing verified installer instead of introducing a second one. It must:

1. detect Linux AMD64 or ARM64 and reject unsupported systems;
2. check and install the required packages (`openssl`, `logrotate`, `sha256sum`,
   `systemctl`, `getent`, `useradd`, `groupadd`, `flock`, `install`);
3. download the matching release set over HTTPS;
4. verify the Ed25519 signature and the SHA-256 sums against an **independent**
   trust anchor, not a key shipped inside the downloaded package;
5. call `install-release.sh` with the same verifier, key, key ID, pin and
   revocation inputs;
6. install and start Server, MediaMTX and the watchdog through the existing
   systemd units;
7. guide the first administrator creation and print the access address;
8. print the essential maintenance commands (`livedock-update`,
   `livedock-backup`, service status).

Constraints: no Git, compiler, Docker or AI agent required; no public domain
required; a reverse proxy is not mandatory and LAN-only use must work; TLS and
reverse-proxy guidance are separate, optional paths; the bootstrap must have a
verifiable trust chain before privileged execution; no `curl | bash` without a
signature check; tokens must not appear in URLs, logs or command lines. The
private BETA.1 distribution and a future public distribution must both be
supported by the same mechanism.

Homologation matrix for Alpha.3F (not executed in this activity):

| Scenario | Expected |
|---|---|
| Clean Linux AMD64 install | completes and starts the three services |
| Install without Git or compiler | completes from the release set only |
| Install without a public domain | completes on LAN, access by IP |
| Install without a reverse proxy | completes with the documented TLS guidance |
| Invalid or tampered artifact | rejected before extraction |
| Re-run the installer | idempotent, preserves data and containment |
| First administrator, panel access, camera source, authorised playback | works |
| Watchdog, backup and maintenance commands | available and functional |

ARM64 stays compiled but not physically homologated until hardware is available.

This is a mandatory Alpha.3F requirement. Nothing was implemented in this
documentation activity.

### Android capture

Transferred to Alpha.3F: it needs an authorised device or emulator, must preserve
the installed app, VersionCode 3, Privacy Mode and `FLAG_SECURE`, and must use an
authorised demonstration environment. The Web captures remain unchanged and no
APK was installed.

## 18. Prompt 38D — final integration

Authorised corrections, applied without changing the composition or identity:

1. **Architecture wiring.** `M150 98 V163` (Server → SQLite) was re-routed to
   `M150 98 V101 H125 V192 H128`, running down the left channel outside the
   MediaMTX block and entering SQLite from the side. The watchdog link changed
   from `M209 187 V149` (starting inside the watchdog box) to `M209 163 V149`
   (edge to edge). The Server → MediaMTX dash is unchanged. Video flow still
   passes through MediaMTX only; SQLite and the watchdog remain outside the media
   path; management and supervision are separate connectors. EN and PT render
   from the same geometry and were regenerated as lossless WebP. No Magnific
   credit was consumed.
2. **Privacy inventory.** The claim that the Server only calls the local MediaMTX
   was corrected. The verified distinction is in §17: loopback to MediaMTX,
   MediaMTX to administrator-defined RTSP origins, browsers and devices reaching
   the Server over HTTPS, host DNS resolution for origin validation, and any other
   external contact being administrator-configured. The project claims no
   telemetry to the developers, not the absence of any external connection.
3. **Licensing.** The policy is approved and consolidated in
   `docs/assets/LICENSE.md`, including the publication boundary: private Gitea
   integration is not public redistribution, provider terms for Seedream and
   Google remain to be confirmed before external publication, and removing an
   asset later does not remove it from Git history.
4. **Installer requirement.** `livedock-install` and its homologation matrix are
   recorded for Alpha.3F in §17 and in the roadmap.
5. **Android capture.** Transferred to Alpha.3F with the preservation conditions
   for the installed app, VersionCode 3, Privacy Mode and `FLAG_SECURE`.
