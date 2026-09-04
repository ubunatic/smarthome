# 035 — Compact QR payload and Unicode sextant renderer

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md](023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md), [032-print-qr-codes-in-terminal-using-unicode-quadrant-blocks.md](032-print-qr-codes-in-terminal-using-unicode-quadrant-blocks.md), [033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md](033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md)

---

## 1. Problem & Motivation

The FRITZ!Box QR code pairing payload currently uses a verbose JSON wrapper (`{"type":"com.ubunatic.smarthome.fritz-credentials", ...}`), resulting in a ~300-byte string that forces QR generators to use a Version 11 ($61\times61$ modules) matrix. Rendered in the terminal, this creates huge QR codes ($\ge 73$ columns wide) that cause line-wrapping in standard terminal windows.

Additionally, different terminal fonts have varying aspect ratios:
1. **Compact Payload Encoding**: By replacing verbose JSON with a compact delimited format (`sh1:YYYYMMDD.<salt>.<iv>.<ciphertext>`), payload size drops to $\sim 95$ bytes, reducing the QR matrix from $61\times61$ down to $33\times33$ modules (a $50\%$ reduction in size!).
2. **Unicode Sextant Renderer (2x3 modules)**: Unicode 13.0 Block Elements (`U+1FB00`–`U+1FB3B`) encode a $2\times3$ grid per character cell. For fonts with a $1:1.5$ or $1:2$ ratio, sextants produce square sub-pixel modules while achieving $6\times$ density (33 modules $\implies$ only 17 columns wide $\times 11$ lines tall!).
3. **1x1 ANSI True Square Renderer**: For universal terminal compatibility, support 1x1 module rendering (using 2 space characters with ANSI background color or full block characters).

---

## 2. Technical Specification

### 2.1 Compact QR Payload Encoding (`sh1:`)
Format:
```text
sh1:<YYYYMMDD>.<base64url-salt>.<base64url-iv>.<base64url-ciphertext>
```
- Decoders in Kotlin (`FritzCredentialsQrCodec`) and Go (`internal/fritzbox`) support both the legacy JSON envelope and the new compact `sh1:` format.

### 2.2 Terminal Render Formats in `internal/termqr`
- `FormatHalfBlocks` (1x2 half-blocks `▀`, `▄`, `█`, ` `)
- `FormatSextants` (2x3 Unicode sextants `U+1FB00`–`U+1FB3B`)
- `FormatBlocks` (1x1 ANSI double-space / full-block square)
- `FormatQuadrants` (2x2 quadrants)

---

## 3. Implementation & Verification Plan

- [x] Implement `sh1:` compact payload encoding and decoding in Go (`internal/fritzbox/qr.go`) and Kotlin (`core/src/main/kotlin/com/ubunatic/smarthome/core/FritzCredentialsQrCodec.kt`).
- [x] Implement Unicode sextant (2x3) block lookup table and renderer in `internal/termqr/qr.go`.
- [x] Implement 1x1 ANSI square block renderer in `internal/termqr/qr.go`.
- [x] Add CLI flags to `cmd/qr` and `cmd/fritzbox` (`-sextant`, `-half`, `-full`, `-blocks`).
- [x] Unit tests for compact payload codec and sextant bitmask rendering.
- [x] Verify with `go test ./...`, `./gradlew :core:test`, and `make check`.

---

## 4. Resolution

- **Compact Payload (`sh1:`)**: Encrypted credentials are now serialized as `sh1:YYYYMMDD.<salt>.<iv>.<ciphertext>`, reducing payload footprint ~65%. Both Kotlin `FritzCredentialsQrCodec` and Go `internal/fritzbox` decrypt both `sh1:` and legacy JSON.
- **Unicode Sextants & 1x1 Blocks**: Added `FormatSextants` (mapping 6-bit masks to `U+1FB00..U+1FB3B`) and `FormatBlocks` in `internal/termqr/qr.go`.
- **CLI Options**: Added `-sextant`, `-half`, `-full`, and `-blocks` flags to `cmd/qr` and `cmd/fritzbox`.
- **Tests**: Comprehensive unit tests covering round-tripping, legacy backwards compatibility, corruption/tampering, and dimensions across all formats.
