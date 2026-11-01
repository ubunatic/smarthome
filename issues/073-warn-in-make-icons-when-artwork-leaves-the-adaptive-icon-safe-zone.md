# 073 — Warn in make icons when artwork leaves the adaptive icon safe zone

**Status**: Open
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Tooling
**Related**: 068 (SVG sources and generator)

## Problem

Launchers mask adaptive icons; only the circle of radius 33 around (54,54) in the 108 viewport is guaranteed visible. The original top wave crossed it and was clipped on the Huawei launcher; the enlarged DEV badge (r≈13.1 at 69,69) reaches ~34-35 now. `make icons` gives no warning.

## Goal

/goal `make icons` warns (file, element id, max distance) when any foreground or badge geometry, including half the stroke width, extends beyond the safe circle; stop and report if exact bounds for arcs/curves need more than a sampled approximation.

## Acceptance

- Warning, not failure, so artwork can still be committed deliberately.
- Unit tests: an inside shape (no warning), a stroke that crosses only by its width (warning), a badge outside (warning).
- Current sources: report the badge result in the ticket and let the owner decide.
