# 068 — Editable SVG sources for release and debug app icons with a generator target

**Status**: Closed — Done in 4516348..dc63362: art/icon/ic_launcher.svg + dev_badge.svg, Go converter internal/iconsvg, make icons. Second make icons run: 'icons up to date', git status clean. VectorDrawable pathData unchanged (attribute order only). Debug app on MUN5T19509000138 shows DEV badge (/tmp/068-debug-appinfo.png); colour spot check red dot then reverted. make test exit 0, no --- FAIL. Legacy PNGs flat (minSdk 26, unused).
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: UI / Tooling
**Related**: [031-add-an-app-icon.md](031-add-an-app-icon.md), [067-add-debug-badge-to-the-debug-app-launcher-icon.md](067-add-debug-badge-to-the-debug-app-launcher-icon.md)

---

## 1. Problem & Motivation

The launcher icons exist only as derived artifacts: hand-written Android vector drawables
(`app/src/main/res/drawable/ic_launcher_foreground.xml`, `ic_launcher_background.xml`), the debug copy
with the DEV badge from 067 (`app/src/debug/res/drawable/ic_launcher_debug_foreground.xml`), and legacy
PNGs in `app/src/main/res/mipmap-*dpi`. The owner wants to edit the icon in a normal SVG editor
(e.g. Inkscape) and regenerate everything, instead of hand-editing path data in two places.

## 2. Specification

- Two editable source SVGs checked in (e.g. `art/icon/ic_launcher.svg` and
  `art/icon/ic_launcher_debug.svg`), plain SVG that Inkscape opens and saves cleanly. Must reproduce
  the current icons (background, house foreground, DEV badge) so regeneration is visually a no-op.
  Consider whether the debug SVG should reuse the release artwork (e.g. badge as an overlay layer) to
  avoid two copies drifting; record the choice under `## Decision`.
- A `make icons` target (self-documented, per docs/Make.md) generates from the SVGs:
  - adaptive-icon foreground/background vector drawables for main and debug source sets;
  - legacy `mipmap-*dpi` PNGs (`ic_launcher`, `ic_launcher_round`) for main (debug only if needed;
    minSdk is 26).
- Tooling: prefer tools already on the machine (`rsvg-convert`, `inkscape`, `magick` are installed);
  SVG→VectorDrawable conversion may need a small script — keep it dependency-light (Go per docs/Go.md,
  or documented tool) and checked in. Generated files stay committed so builds need no extra tools.
- Short note in docs (where icons are documented, or a README next to the SVGs): how to edit and regenerate.

## 3. Acceptance

- `make icons` regenerates all icon resources; running it twice yields no git diff (deterministic).
- Regenerated icons look the same as today on the device (debug with DEV badge, release without).
- Editing a color in the SVG and running `make icons` changes the installed app icon accordingly
  (spot-check, then revert).

/goal Check in two editable SVG icon sources and a deterministic `make icons` generator for all
release and debug icon resources, verified on the device, or stop and report when blocked on a user
decision or denied permission.

## Decision

- Debug icon = release `art/icon/ic_launcher.svg` + overlay `art/icon/dev_badge.svg`, composed by the generator, so artwork cannot drift (instead of a second full debug SVG).
- Converter in Go (`internal/iconsvg`, thin `cmd/icons`), strict SVG subset; translate/uniform scale baked, rotate/skew rejected with file:line.
- Keep regenerating existing legacy PNGs (rsvg-convert, re-encoded by Go to strip metadata).
- How-to lives in `art/icon/README.md`.
- Legacy mipmap PNGs now use the flat SVG colour instead of the old hand-made gradient; accepted because minSdk is 26 and they are never shown on supported devices.
