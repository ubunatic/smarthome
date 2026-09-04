# 038 — Make QR exchange data ultra-compact

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Feature
**Related**: [035-compact-qr-payload-and-sextant-rendering.md](035-compact-qr-payload-and-sextant-rendering.md), [033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md](033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md)

---

## 1. Problem & Motivation

The smaller the QR code payload (fewer characters / bytes), the lower the QR matrix version required (e.g. Version 1-3 vs Version 4-6). Smaller matrices render significantly larger modules in terminals and sextant grids, drastically improving camera scan recognition and autofocus tolerance.

## 2. Technical Specification / Findings

1. **Payload Size Drivers**:
   - Salt & IV size: 16-byte salt + 12-byte IV + 16-byte GCM tag + ciphertext overhead $\approx 100\text{--}130$ base64 characters.
   - Credentials plaintext: JSON serialization `{"host":"...","port":49443,"username":"...","password":"..."}` contains redundant field names.
2. **Optimization Options**:
   - **Binary/TLV encoding of plaintext**: Encode credentials as compact delimited binary/TLV format (e.g. `host\0port\0user\0pass` or CBOR/protobuf/packed binary) rather than verbose JSON strings.
   - **Compact Salt & IV**: Reduce salt (e.g. 8 bytes) and IV (8-12 bytes) or use deterministic derivation if cryptographic safety margins remain strong.
   - **Alphanumeric QR Encoding Mode**: Format the base payload to leverage QR's high-efficiency 45-character alphanumeric mode (5.5 bits/char vs 8 bits/char in binary/byte mode) using Base32/Base45/Hex if it reduces overall matrix size.
   - **TV Config Compact Payload**: Also compact TV IP + MAC sharing format (Issue 033).

## 3. Implementation & Verification Plan

- [ ] Design and implement ultra-compact serialization for credentials payload in Go and Kotlin.
- [ ] Maintain backwards-compatible decryption for existing formats (`sh1:` and legacy JSON).
- [ ] Verify that QR matrix dimensions are minimized across both FRITZ!Box and TV credentials.
- [ ] Verify with tests in Go (`make check`) and Kotlin (`./gradlew test`).
