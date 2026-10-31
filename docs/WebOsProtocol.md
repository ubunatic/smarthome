---
title: LG webOS TV SSAP & Wake Architecture
weight: 70
---

# LG webOS TV SSAP & Wake Architecture

> **Who this is for** — anyone implementing or debugging LG webOS Smart TV controls, companion CLI commands, or Android dashboard features in `smarthome`.
>
> **Core protocols** — SSAP (Simple Service Access Protocol) over WebSockets (ports 3000 & 3001), Wake-on-LAN (UDP broadcast), and FRITZ!Box TR-064 router-assisted wake.

---

## 1. Protocol Overview & Connection Lifecycle

LG webOS TVs expose a proprietary JSON-over-WebSocket control interface known as **SSAP** (Simple Service Access Protocol).

```
          ┌─────────────────────────────────────────────────────────┐
          │                    smarthome client                     │
          │         (Go Companion CLI / Kotlin Android App)         │
          └───────────────────────────┬─────────────────────────────┘
                                      │
               ┌──────────────────────┴──────────────────────┐
               │                                             │
               ▼ (Port Fallback)                             ▼ (Deep Sleep)
   ┌───────────────────────┐                     ┌───────────────────────┐
   │  SSAP WebSockets      │                     │    Wake-on-LAN        │
   │  ws://tv:3000/        │                     │  UDP :9 / :7 (Dual)   │
   │  wss://tv:3001/ (TLS) │                     │  TR-064 Router WoL    │
   └───────────┬───────────┘                     └───────────┬───────────┘
               │                                             │
               ▼                                             ▼
   ┌─────────────────────────────────────────────────────────────────┐
   │                       LG webOS Smart TV                         │
   │                  (e.g. OLED55C16LA webOS 6/22+)                 │
   └─────────────────────────────────────────────────────────────────┘
```

### Transport & Port Fallback
- **Plaintext WebSocket (`ws://<host>:3000/`)**: Standard on webOS versions up to 6.x.
- **Secure WebSocket (`wss://<host>:3001/`)**: Required on webOS 22+ firmware, which closes port 3000 entirely and enforces TLS (with TV self-signed certificate).
- **Fallback Rule**: Clients attempt `ws://:3000/` first; on transport connection failure (connection refused or timeout), they immediately retry against `wss://:3001/`.

---

## 2. Pairing & Permission Scopes

### Registration Manifest
During the initial pairing handshake, the client sends a `register` request containing an application manifest and requested permissions:

```json
{
  "type": "register",
  "id": "register_0",
  "payload": {
    "forcePairing": false,
    "pairingType": "PROMPT",
    "client-key": "<existing-key-if-stored>",
    "manifest": {
      "manifestVersion": 1,
      "appVersion": "1.0",
      "signed": {
        "appId": "com.ubunatic.smarthome",
        "vendorId": "com.ubunatic",
        "permissions": ["CONTROL_POWER", "CONTROL_AUDIO", "READ_VOLUME_STATUS", "READ_AUDIO_STATUS", "LAUNCH", ...]
      },
      "permissions": ["CONTROL_POWER", "CONTROL_AUDIO", "READ_VOLUME_STATUS", "READ_AUDIO_STATUS", "LAUNCH", ...]
    }
  }
}
```

### Critical Permission Tokens
- `CONTROL_POWER`: Powering off and standby control (`ssap://system/turnOff`).
- `CONTROL_AUDIO`: Volume adjustment and mute commands (`ssap://audio/setVolume`, `ssap://audio/volumeUp`, `ssap://audio/volumeDown`, `ssap://audio/setMute`). **Note**: webOS expects `CONTROL_AUDIO`; using `CONTROL_VOLUME` alone causes `401 insufficient permissions`.
- `READ_VOLUME_STATUS` & `READ_AUDIO_STATUS`: Reading volume levels.
- `READ_INSTALLED_APPS` & `LAUNCH`: Enumerating launch points and starting apps (`ssap://system.launcher/launch`).
- `READ_TV_CHANNEL` & `READ_CURRENT_CHANNEL`: Querying live TV channel and EPG program details.

### Stale Key Invalidation on 401
webOS irrevocably binds granted permissions to the `client-key` issued at the prompt. If permissions in the manifest change or if a key is rejected with `401 insufficient permissions`, clients must **immediately evict the cached pairing key** from keystore so the next request automatically initiates a fresh registration prompt.

---

## 3. Audio & Volume Control Endpoints

| Operation | URI | Payload | Notes |
|---|---|---|---|
| **Volume Up** | `ssap://audio/volumeUp` | *none* | Increments audio level by 1 step |
| **Volume Down** | `ssap://audio/volumeDown` | *none* | Decrements audio level by 1 step |
| **Set Volume** | `ssap://audio/setVolume` | `{"volume": <0..100>}` | Sets absolute volume percentage |
| **Set Mute** | `ssap://audio/setMute` | `{"mute": true/false}` | Toggles mute state |
| **Get Volume** | `ssap://audio/getVolume` | *none* | Queries current volume & mute |

### Response Payload Structure (`getVolume`)
On modern webOS firmware, volume values are nested inside `volumeStatus`:

```json
{
  "returnValue": true,
  "scenario": "mastervolume_tv_speaker",
  "volumeStatus": {
    "volume": 25,
    "mute": false,
    "soundOutput": "tv_speaker",
    "maxVolume": 100
  }
}
```

> [!IMPORTANT]
> Always parse `volume` and `mute` from `payload.volumeStatus` first, with fallback to top-level `payload.volume` / `payload.muted` for compatibility across firmware generations.

---

## 4. Now Playing & Channel Information

To display the current TV context (show title, channel, or active streaming app):

```
┌─────────────────────────────────────────────────────────────┐
│ 1. Query Foreground App                                     │
│    ssap://com.webos.applicationManager/getForegroundAppInfo │
└──────────────────────────────┬──────────────────────────────┘
                               │
            ┌──────────────────┴──────────────────┐
            │ App is 'com.webos.app.livetv' or '' │ App is streaming app
            ▼                                     ▼
┌─────────────────────────────────────┐  ┌────────────────────┐
│ 2. Query Current Channel & EPG      │  │ Display Friendly   │
│    ssap://tv/getCurrentChannel      │  │ App Title          │
│    -> programName, channelName      │  │ (e.g. "Netflix")   │
└─────────────────────────────────────┘  └────────────────────┘
```

1. **`ssap://com.webos.applicationManager/getForegroundAppInfo`**: Returns `{"appId": "..."}`.
2. **`ssap://tv/getCurrentChannel`**: When live TV is active, returns `channelNumber`, `channelName`, and `programName`.
3. **Consolidated Presentation**:
   - If Live TV: `"Tagesschau — Das Erste HD (Ch 1)"`
   - If Streaming App: `"ARD Mediathek"`, `"YouTube"`, `"Prime Video"`, `"HDMI 4"`.

---

## 5. Wake-on-LAN & Power State Architecture

When powered down, webOS closes its WebSocket server, so remote turn-on relies on **Wake-on-LAN (WoL)** and **FRITZ!Box router-assisted wake**.

### Warm Standby vs. Cold Boot
- **Warm Standby (Quick Start+ ON)**: TV enters low-power suspend-to-RAM. The Wi-Fi adapter maintains power and receives Wake-on-WLAN (WoWLAN) packets.
- **Deep Sleep / Cold Off (Quick Start+ OFF or Eco mode)**: The Wi-Fi card powers down completely. However, the **wired Ethernet PHY (`02:00:00:00:00:02`)** maintains standby link power.

### Dual-Target Multi-Interface WoL
To wake the TV reliably regardless of power state:
1. **Broadcast to Multiple MACs**: Transmit Magic Packets targeting both Wi-Fi (`02:00:00:00:00:01`) and Wired (`02:00:00:00:00:02`) hardware addresses. The values are RFC-style examples; use the TV's real addresses in a local config.
2. **Multi-Port Bursts**: Send UDP bursts to ports 9 and 7.
3. **Router-Assisted Fallback**: If paired with a FRITZ!Box, trigger TR-064 `Hosts:1` (`X_AVM-DE_WakeOnLANByMACAddress`) to generate hardware-level L2 frames directly from the router switch.
