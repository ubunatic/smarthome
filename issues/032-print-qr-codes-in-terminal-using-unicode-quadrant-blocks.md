# 032 — Print QR codes in terminal using unicode quadrant blocks

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md](023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md), [016-extract-fritz-box-secret-management-into-app-entered-credentials-with-biometric-unlock.md](016-extract-fritz-box-secret-management-into-app-entered-credentials-with-biometric-unlock.md)

---

## 1. Problem & Motivation

In issue 023, QR code generation was added to the Android app for sharing FRITZ!Box configuration and credentials directly to other app instances.

For host-side workflows (e.g. `cmd/fritzbox share`, `scripts/qr`, or onboarding from a dev machine to a physical phone), generating and displaying a compact, scannable QR code directly inside the terminal CLI eliminates the need to open external image viewers or browser windows.

Standard terminal half-block rendering (`▀` / `▄`) encodes 1x2 modules per character. By utilizing **Unicode Quadrant Blocks** (`▖`, `▗`, `▘`, `▝`, `▞`, `▚`, `▛`, `▜`, `▙`, `▟`, etc. from Unicode block `U+2596` to `U+259F`), each terminal character cell represents a 2x2 grid of QR modules. This achieves 4x density, allowing large QR payloads (such as JSON credentials) to fit comfortably within standard terminal heights (e.g., 24-30 lines).

---

## 2. Technical Specification & Quadrant Mapping

### 2.1 2x2 Quadrant Bitmask Mapping
Each terminal cell maps a 2x2 block of QR modules:
- Top-Left (TL): bit 3 (`0b1000`)
- Top-Right (TR): bit 2 (`0b0100`)
- Bottom-Left (BL): bit 1 (`0b0010`)
- Bottom-Right (BR): bit 0 (`0b0001`)

The 16 possible combinations map to Unicode characters:
| Value | Bits (TL, TR, BL, BR) | Glyph | Unicode | Description |
|:---:|:---:|:---:|:---:|:---|
| 0 | `0000` | ` ` | `U+0020` | Empty / Space |
| 1 | `0001` | `▗` | `U+2597` | Lower Right Quadrant |
| 2 | `0010` | `▖` | `U+2596` | Lower Left Quadrant |
| 3 | `0011` | `▄` | `U+2584` | Lower Half Block |
| 4 | `0100` | `▝` | `U+259D` | Upper Right Quadrant |
| 5 | `0101` | `▐` | `U+2590` | Right Half Block |
| 6 | `0110` | `▞` | `U+259E` | Upper Right & Lower Left |
| 7 | `0111` | `▟` | `U+259F` | Upper Right & Lower Left & Lower Right |
| 8 | `1000` | `▘` | `U+2598` | Upper Left Quadrant |
| 9 | `1001` | `▚` | `U+259A` | Upper Left & Lower Right |
| 10 | `1010` | `▌` | `U+258C` | Left Half Block |
| 11 | `1011` | `▙` | `U+2599` | Upper Left & Lower Left & Lower Right |
| 12 | `1100` | `▀` | `U+2580` | Upper Half Block |
| 13 | `1101` | `▜` | `U+259C` | Upper Left & Upper Right & Lower Right |
| 14 | `1110` | `▛` | `U+259B` | Upper Left & Upper Right & Lower Left |
| 15 | `1111` | `█` | `U+2588` | Full Block |

*Note: Inverted color rendering (white-on-black vs black-on-white) and quiet zone padding (at least 2 module boundary) must be respected so standard smartphone phone cameras and QR scanner libraries easily scan it.*

### 2.3 QR Generation in Go
- Use lightweight QR generation (`github.com/skip2/go-qrcode`).
- Expose a reusable package `internal/termqr` that renders any string / URL / JSON payload to string / stdout using quadrant blocks.
- Add CLI commands:
  - `cmd/qr` or `go run ./cmd/qr "<text>"`
  - `cmd/fritzbox share` to export/display the FRITZ!Box QR credential payload directly in the terminal for instant phone camera scanning.

---

## 3. Implementation & Verification Plan

- [x] Implement `termqr` package in Go with 2x2 module quadrant matrix encoder and quiet zone padding.
- [x] Support color inversion / high-contrast styling (black on white / white on dark terminal).
- [x] Add standalone CLI tool `cmd/qr` (reads from argument or stdin).
- [x] Integrate into `cmd/fritzbox share` (and `cmd/fritzbox qr`) to print account pairing QR codes.
- [x] Unit tests for quadrant bitmask calculations and grid dimension edge cases (odd row/column counts).
- [x] Cross-compatibility encryption/decryption tests with Android app's PBKDF2/AES-GCM pairing protocol.
- [x] Run `make check` and update issue index.

---

## 4. Implementation Notes

- Created `internal/termqr` with `Render`, `Encode`, `Print`, `Fprint`, and functional options (`WithInvert`, `WithQuietZone`, `WithRecoveryLevel`).
- Implemented full 16-element quadrant block table (`U+2596`–`U+259F`, `U+2580`, `U+2584`, `U+2588`, `U+258C`, `U+2590`) matching the 2x2 bitmask (`TL:8, TR:4, BL:2, BR:1`).
- Created `cmd/qr/main.go` supporting arguments, stdin pipes, inversion flag (`-i`, `--invert`), quiet zone adjustment (`-q`, `--quiet-zone`), and error correction recovery levels (`-l`, `--level`).
- Implemented `internal/fritzbox/qr.go` with PBKDF2-HMAC-SHA256 (210,000 iterations) + AES-256-GCM pairing codec compatible with Android's `FritzCredentialsQrCodec`.
- Added `share` / `qr` command to `cmd/fritzbox/main.go` with automatic 6-digit PIN generation and terminal QR printing.
- Verified test suite with `go test -v ./...` and full compliance with `make check`.
