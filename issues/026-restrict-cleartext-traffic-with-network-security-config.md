# 026 — Restrict cleartext traffic with network security config

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Security
**Related**: [Release.md](../docs/Release.md), [024-sanitize-repository-history-before-public-release.md](024-sanitize-repository-history-before-public-release.md)

---

## 1. Problem & Motivation

The Android app currently enables `android:usesCleartextTraffic="true"` globally in `AndroidManifest.xml` to accommodate plaintext local SSAP WebSocket (`ws://` on port 3000) and HTTP TR-064 fallback (`http://` on port 49000).

Leaving cleartext traffic globally enabled allows arbitrary unencrypted HTTP traffic anywhere. Before public distribution, we should restrict cleartext traffic specifically to private home LAN subnets and local domain names via an Android `network-security-config`.

## 2. Technical Specification

- Create `app/src/main/res/xml/network_security_config.xml`.
- Configure domain-config blocks allowing cleartext traffic only for local networks:
  - `203.0.113.0/16`, `198.19.0.0/8`, `172.16.0.0/12`
  - `*.local`, `localhost`, `*.fritz.box`
- Remove global `android:usesCleartextTraffic="true"` from `app/src/main/AndroidManifest.xml` and reference `android:networkSecurityConfig="@xml/network_security_config"`.

## 3. Exit Criteria

- [x] Cleartext traffic is disallowed globally by default.
- [x] Local LAN IPs and `.local` / `.fritz.box` hostnames are permitted in `network_security_config.xml`.
- [x] All Android and JVM tests compile and pass cleanly.
