# App icon sources

The launcher icon is drawn once in SVG and generated into Android resources.
Do not edit the generated files by hand.

| Source | Role |
| --- | --- |
| `ic_launcher.svg` | Release icon: `background` and `foreground` layer groups, 108×108 viewBox |
| `dev_badge.svg` | Debug badge: `badge` layer group, composed onto the release foreground |

## Regenerate

```sh
make icons
```

The target runs `go run ./cmd/icons`. It writes only the files whose content
changed and prints `updated <path>` for each, or `icons up to date`. Running it
twice in a row must leave `git status` clean.

Generated files:

- `app/src/main/res/drawable/ic_launcher_background.xml`
- `app/src/main/res/drawable/ic_launcher_foreground.xml`
- `app/src/debug/res/drawable/ic_launcher_debug_foreground.xml`: release
  foreground plus the dev badge, so debug and release cannot drift apart
- `app/src/main/res/mipmap-*/ic_launcher.png` and `ic_launcher_round.png`:
  legacy icons for API below 26

The legacy PNGs need `rsvg-convert` on `PATH`. The target fails with a clear
message if it is missing. The XML outputs need only Go.

## Supported SVG subset

The converter is strict. Anything it cannot reproduce exactly fails with
`file:line` and a reason, so nothing is silently dropped.

- Root `<svg>` with `viewBox="0 0 108 108"`.
- Every layer is a top-level `<g id="...">`. Ungrouped top-level shapes are rejected.
- Elements: `g`, `path`, `circle`, `ellipse`, `rect` (without `rx`/`ry`).
  `defs`, `metadata`, `title`, `desc`, and Inkscape `namedview` are ignored.
  Other elements, such as `text`, are rejected.
- Paint: flat colours written as `#rgb` or `#rrggbb`, or `none`. Named colours,
  gradients, and patterns are rejected.
- Styling: presentation attributes and the `style` attribute. Only fill, stroke,
  their opacity, `stroke-width`, `stroke-linecap`, `stroke-linejoin`, and
  `display`/`visibility`/`opacity` at their defaults are accepted. Other
  properties such as `filter` are rejected.
- Transforms: `translate` and uniform positive `scale` (or a `matrix` with
  those components) are baked into the path data. `rotate`, `skewX`, `skewY`,
  and non-uniform scale are rejected.
- Paths: all SVG path commands. They are normalised to absolute M, L, C, Q, A,
  and Z. Arcs keep their radius and are scaled with the transform.

The `id` of each layer group and path is copied into the output as a comment.
Other attributes, such as `inkscape:label`, are ignored.

## Editing

1. Edit the SVG in Inkscape or a text editor, keeping to the subset above.
2. Run `make icons`.
3. Check the diff: colours and geometry should change only where you edited.
4. Build and install the debug app to see the result on a device.

## Safe zone

Launchers mask adaptive icons with their own shape and show only about the
middle 72 of the 108 units. Only the circle of radius 33 around (54,54) is
always visible. Keep every shape, including half its stroke width, inside it.
The original top wave reached y≈16 and was clipped on the Huawei launcher; it
was fixed by scaling the foreground to 0.934 and moving it down 4 units
(4de7db1). The enlarged DEV badge reaches about 34-35 from the centre. Ticket
073 adds a `make icons` warning for this.

## Legacy mask

The legacy PNGs are the composed icon clipped to a rounded square, and a circle
for the round variant. The mask was fitted to the shipped 192 px PNGs: square
inset 5.8 px with corner radius 40 px at 192 px, circle inset 5.8 px. The values
are expressed in the 108-unit viewBox, so they scale to every density.
