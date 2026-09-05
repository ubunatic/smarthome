// Package webos implements the LG webOS SSAP (Simple Service Access Protocol)
// wire format used to pair with and control a webOS TV over a local-network
// WebSocket connection.
//
// This is a Go port of the wire-format knowledge already captured in Kotlin
// at core/src/main/kotlin/com/ubunatic/smarthome/core/SsapProtocol.kt (see
// issues/002 for provenance/history). It is ported faithfully, including the
// one real bug caught there: the manifest fields must be nested under a
// "manifest" key in the register payload, not flattened onto it directly.
package webos

import "encoding/json"

// DefaultPort is the plaintext SSAP WebSocket port most webOS TVs listen on.
const DefaultPort = 3000

// SecurePort is the TLS (self-signed cert) SSAP WebSocket port required by
// webOS 22+ firmware, which closes DefaultPort entirely.
const SecurePort = 3001

// URITurnOff is the SSAP request URI that powers the TV off.
const URITurnOff = "ssap://system/turnOff"

// URIPlay is the SSAP request URI to play media.
const URIPlay = "ssap://media.controls/play"

// URIPause is the SSAP request URI to pause media.
const URIPause = "ssap://media.controls/pause"

// URIVolumeUp is the SSAP request URI to increase volume.
const URIVolumeUp = "ssap://audio/volumeUp"

// URIVolumeDown is the SSAP request URI to decrease volume.
const URIVolumeDown = "ssap://audio/volumeDown"

// URIGetVolume is the SSAP request URI to query current volume and mute state.
const URIGetVolume = "ssap://audio/getVolume"

// URISetVolume is the SSAP request URI to set the volume level.
const URISetVolume = "ssap://audio/setVolume"

// URISetMute is the SSAP request URI to mute or unmute audio.
const URISetMute = "ssap://audio/setMute"

// URILaunch is the SSAP request URI to launch an application.
const URILaunch = "ssap://system.launcher/launch"

// AppIDTagesschau is the application ID for the Tagesschau app on webOS.
const AppIDTagesschau = "tagesschau"

// AppIDArd is the application ID for the ARD Mediathek app on webOS.
const AppIDArd = "ard.mediathek"

// URIGetConnectionInfo is the SSAP request URI to query network interface details.
const URIGetConnectionInfo = "ssap://com.webos.service.connectionmanager/getinfo"

// URIGetSystemInfo is the SSAP request URI to query system info.
const URIGetSystemInfo = "ssap://system/getSystemInfo"

// URIGetCurrentSWInformation is the SSAP request URI to query software information.
const URIGetCurrentSWInformation = "ssap://com.webos.service.update/getCurrentSWInformation"

// URIGetCurrentChannel is the SSAP request URI to query the current TV channel and program.
const URIGetCurrentChannel = "ssap://tv/getCurrentChannel"

// URIGetChannelCurrentProgramInfo is the SSAP request URI to query detailed current program / EPG info.
const URIGetChannelCurrentProgramInfo = "ssap://tv/getChannelCurrentProgramInfo"

// URIGetForegroundAppInfo is the SSAP request URI to query the foreground application info.
const URIGetForegroundAppInfo = "ssap://com.webos.applicationManager/getForegroundAppInfo"

// permissions requested at pairing time — includes power, media playback, audio control, and app launching.
var permissions = []string{
	"CONTROL_POWER",
	"CONTROL_TV_STANBY",
	"CONTROL_TV_SCREEN",
	"READ_POWER_STATE",
	"TEST_SECURE",
	"CONTROL_INPUT_MEDIA_PLAYBACK",
	"CONTROL_AUDIO",
	"CONTROL_VOLUME",
	"READ_VOLUME_STATUS",
	"READ_AUDIO_STATUS",
	"READ_INSTALLED_APPS",
	"READ_RUNNING_APPS",
	"READ_NETWORK_STATE",
	"READ_INPUT_DEVICE_LIST",
	"READ_TV_CHANNEL",
	"READ_CURRENT_CHANNEL",
	"READ_APP_STATUS",
	"LAUNCH",
	"LAUNCH_WEBAPP",
	"APP_TO_APP",
	"CLOSE",
	"CONTROL_INPUT_TEXT",
	"CONTROL_MOUSE_AND_KEYBOARD",
}

func manifest() map[string]any {
	return map[string]any{
		"manifestVersion": 1,
		"appVersion":      "1.0",
		"signed": map[string]any{
			"created":              "20140509",
			"appId":                "com.ubunatic.smarthome",
			"vendorId":             "com.ubunatic",
			"localizedAppNames":    map[string]any{"": "smarthome"},
			"localizedVendorNames": map[string]any{"": "ubunatic"},
			"permissions":          permissions,
			"serial":               "smarthome-core",
		},
		"permissions": permissions,
	}
}

// RegisterRequest builds the initial `register` request. When clientKey is
// non-empty (a previously paired TV), the TV should accept the connection
// silently; when empty, the TV shows an on-screen pairing prompt and the
// response arrives only after the user approves it.
//
// The manifest MUST be nested under a "manifest" key inside payload — a real
// bug on the Kotlin side flattened the manifest fields directly onto the
// payload instead, and was only caught by a headless test asserting on the
// actual message shape. Don't repeat it here.
func RegisterRequest(clientKey string) map[string]any {
	payload := map[string]any{
		"forcePairing": false,
		"pairingType":  "PROMPT",
		"manifest":     manifest(),
	}
	if clientKey != "" {
		payload["client-key"] = clientKey
	}
	return map[string]any{
		"type":    "register",
		"id":      "register_0",
		"payload": payload,
	}
}

// Request builds a `request` message for the given SSAP uri, e.g.
// "ssap://system/turnOff".
func Request(id, uri string) map[string]any {
	return RequestWithPayload(id, uri, nil)
}

// RequestWithPayload builds a `request` message with an optional payload dictionary.
func RequestWithPayload(id, uri string, payload map[string]any) map[string]any {
	msg := map[string]any{
		"type": "request",
		"id":   id,
		"uri":  uri,
	}
	if payload != nil {
		msg["payload"] = payload
	}
	return msg
}

// Marshal is a small helper to JSON-encode a message built above; it panics
// only on a programmer error (a value that can't be JSON-encoded), which
// none of the maps built in this file can produce.
func Marshal(msg map[string]any) string {
	b, err := json.Marshal(msg)
	if err != nil {
		panic("webos: failed to marshal message that should always be encodable: " + err.Error())
	}
	return string(b)
}

// Message is a partial decode of an incoming SSAP message, enough to
// dispatch on Type and pull out the fields each message kind uses.
type Message struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Error   string          `json:"error"`
	Payload json.RawMessage `json:"payload"`
}

// registeredPayload is the payload shape of a `type":"registered"` message.
type registeredPayload struct {
	ClientKey string `json:"client-key"`
}

// ParseMessage decodes a raw incoming text frame into a Message.
func ParseMessage(text string) (Message, error) {
	var m Message
	err := json.Unmarshal([]byte(text), &m)
	return m, err
}

// ClientKey extracts the client-key from a `registered` message's payload.
func (m Message) ClientKey() (string, error) {
	var p registeredPayload
	if err := json.Unmarshal(m.Payload, &p); err != nil {
		return "", err
	}
	return p.ClientKey, nil
}
