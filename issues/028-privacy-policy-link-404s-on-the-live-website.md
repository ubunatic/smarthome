# 028 — Privacy Policy link 404s on the live website

**Status**: Closed — deployed and verified live 2026-09-04
**Priority**: P1 (High)
**Severity**: Major
**Category**: Bug
**Related**: [027-create-project-website-for-apk-distribution.md](027-create-project-website-for-apk-distribution.md), [PrivacyPolicy.md](../docs/PrivacyPolicy.md), [Release.md](../docs/Release.md)

---

## 1. Problem & Motivation

The published website footer links to `https://ubunatic.com/smarthome/privacy/`, but that
URL returns **HTTP 404** (808 B error page). Verified live on 2026-09-04:

| URL | Status |
|---|---|
| `https://ubunatic.com/smarthome/` | 200 (21,943 B) |
| `https://ubunatic.com/smarthome/dist/smarthome-0.1.0-phase1.apk` | 200 (6,350,782 B) |
| `https://ubunatic.com/smarthome/dist/SHA256SUMS` | 200 |
| `https://ubunatic.com/smarthome/dist/SHA256SUMS.minisig` | 200 |
| `https://ubunatic.com/impressum/` | 200 |
| `https://ubunatic.com/smarthome/privacy/` | **404** |

Root cause: `docs/PrivacyPolicy.md` exists as source text, and `website/index.html:302`
links to the rendered page, but no `website/privacy/` directory was ever created — so
`uman website sync smarthome` had nothing to publish at that path.

`make legal-check` passes because `scripts/check-legal-compliance` asserts the *presence of
the link string*, not that the target resolves. A string-presence check cannot catch a
missing page.

This matters beyond cosmetics: the app is self-distributed from Germany, requests camera
and LAN permissions, and is marketed on privacy ("no cloud, no telemetry"). A dead privacy
policy link is exactly the claim a user or regulator would check first.

## 2. Technical Specification

- Render `docs/PrivacyPolicy.md` to `website/privacy/index.html` using the same layout,
  CSS, and REUSE headers as `website/index.html`. Keep `docs/PrivacyPolicy.md` the single
  source of truth — the HTML is a build output, not a second copy to maintain by hand.
- Extend `scripts/check-legal-compliance` from string presence to **link liveness**:
  for every internal `href` in `website/**/*.html`, assert the corresponding file exists in
  the `website/` tree. Keep it offline (no network) so `make check` stays hermetic.
- Re-run `uman website sync smarthome` and verify the deployed URL returns 200.
- Consider the same treatment for any other footer link that points at a `website/`-relative
  path.

## 3. Exit Criteria

- [x] `website/privacy/index.html` exists, REUSE-compliant, content matching `docs/PrivacyPolicy.md`.
      Rendered by `./scripts/render-privacy-policy.sh` (also `make website-privacy`) from
      `docs/PrivacyPolicy.md`, reusing `website/index.css` and the same header/footer markup
      as `website/index.html`. `docs/PrivacyPolicy.md` remains the single source of truth;
      the HTML is a build artifact, not a hand-maintained copy. `reuse lint` reports
      119/119 files with copyright and license information (covered by the repo-wide
      aggregate annotation in `REUSE.toml`, matching `website/index.html`'s convention of no
      per-file SPDX header).
- [x] `scripts/check-legal-compliance` fails when an internal website link has no target file.
      Added a new check that walks every `href` in `website/**/*.html`, resolves internal and
      `https://ubunatic.com/smarthome/...` links against the local `website/` tree, and fails
      on any that don't resolve to a real file — purely offline (no network calls). Verified
      it is not a no-op by temporarily removing `website/privacy/index.html` and confirming
      the script failed with `Dead internal link 'https://ubunatic.com/smarthome/privacy/' in
      website/index.html`, then restored the file and re-ran green.
- [x] `make check` green with the new assertion. (`make legal-check` and `make check` both
      pass locally; `make install` does not apply to this website-only change.)
- [x] `curl -sI https://ubunatic.com/smarthome/privacy/` returns 200 after sync. Deployed via
      `uman website sync smarthome` + `ubunatic.com` `./scripts/sync.sh` and pushed
      (`ubunatic.com@5be6abc`); confirmed `HTTP/2 200` live on 2026-09-04.
