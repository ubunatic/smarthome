# 027 — Create project website for direct APK distribution

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Feature
**Related**: [Release.md](../docs/Release.md), [PrivacyPolicy.md](../docs/PrivacyPolicy.md), [024-sanitize-repository-history-before-public-release.md](024-sanitize-repository-history-before-public-release.md)

---

## 1. Problem & Motivation

For direct APK self-distribution on `ubunatic.com/smarthome/`, we need a static `./website` directory in the repository that provides:
- App overview and key features (TV power, media playback, quick launch apps, FRITZ!Box bonus time).
- Direct download links for the latest signed APK.
- Cryptographic verification instructions (`SHA256SUMS` and Minisign public key verification).
- Sideloading / Play Protect installation guidance for users.
- Privacy policy and Impressum links.

The directory will be synced via `uman` to `ubunatic.com`.

## 2. Technical Specification

- Create `./website` with static assets (`index.html`, `index.css`, `index.js`, screenshots/mockups, and metadata).
- Include download button pointing to released APK artifacts.
- Include Minisign checksum verification commands.
- Include explanation of required permissions (LAN network, Camera for encrypted QR account transfer).

## 3. Exit Criteria

- [x] `./website/index.html` created with responsive layout, download links, and compliance info.
- [x] Sideloading verification instructions (Minisign / SHA256) documented.
- [x] REUSE compliance intact for new website assets.
