# 074 — Add ha-cert Home Assistant app for Let's Encrypt via IP-Projects DNS

**Status**: In Progress
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**:

---

## 1. Problem & Motivation
A Home Assistant instance with a LAN-only address needs an HTTPS certificate via
the DNS challenge. The official Let's Encrypt app has no IP-Projects provider.

## 2. Technical Specification / Findings
- `repository.yaml` makes this repo a Home Assistant app repository.
- `ha-cert/` is a separate Go module (the app build context), using lego and Cobra.
- DNS records use `POST https://api.ip-projects.de/v1/dns/acme/{add,remove}` with
  `X-API-Key`, as in IP-Projects' certbot-dns-ipp plugin.

## 3. Implementation & Verification Plan
- [x] Issue and reuse test against a local Pebble server and a fake DNS API (`PEBBLE_URL`)
- [x] Image build on amd64, arm64 cross-compile
- [x] Push, add the repository in Home Assistant, staging run on the Pi
- [x] Real certificate installed and served over HTTPS (2026-12-29)
- [x] 0.2.0: nightly check, Home Assistant restart after renewal, failure notification
- [ ] Check that a renewal is picked up (first due about 2027-02-27)
