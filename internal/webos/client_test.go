package webos_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/ubunatic/smarthome/internal/webos"
)

type memoryKeyStore struct {
	keys map[string]string
}

func newMemoryKeyStore() *memoryKeyStore {
	return &memoryKeyStore{keys: make(map[string]string)}
}

func (m *memoryKeyStore) LoadKey(host string) (string, error) {
	return m.keys[host], nil
}

func (m *memoryKeyStore) SaveKey(host, key string) error {
	m.keys[host] = key
	return nil
}

func (m *memoryKeyStore) ClearKey(host string) error {
	delete(m.keys, host)
	return nil
}

type fakeConn struct {
	written []string
	toRead  []string
	closed  bool
}

func (f *fakeConn) WriteText(ctx context.Context, data string) error {
	f.written = append(f.written, data)
	return nil
}

func (f *fakeConn) ReadText(ctx context.Context) (string, error) {
	if len(f.toRead) == 0 {
		return "", errors.New("EOF")
	}
	msg := f.toRead[0]
	f.toRead = f.toRead[1:]
	return msg, nil
}

func (f *fakeConn) Close() error {
	f.closed = true
	return nil
}

func TestRegisterRequestShape(t *testing.T) {
	req := webos.RegisterRequest("")
	data := webos.Marshal(req)

	var parsed struct {
		Type    string `json:"type"`
		ID      string `json:"id"`
		Payload struct {
			ForcePairing bool     `json:"forcePairing"`
			PairingType  string   `json:"pairingType"`
			ClientKey    string   `json:"client-key"`
			Manifest     struct {
				Permissions []string `json:"permissions"`
			} `json:"manifest"`
		} `json:"payload"`
	}
	if err := json.Unmarshal([]byte(data), &parsed); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if parsed.Type != "register" {
		t.Errorf("expected type 'register', got %q", parsed.Type)
	}
	if parsed.Payload.PairingType != "PROMPT" {
		t.Errorf("expected pairingType 'PROMPT', got %q", parsed.Payload.PairingType)
	}
	if parsed.Payload.ClientKey != "" {
		t.Errorf("expected empty client-key on first pairing, got %q", parsed.Payload.ClientKey)
	}
	foundPower := false
	foundAudio := false
	foundVolume := false
	foundVolumeStatus := false
	for _, p := range parsed.Payload.Manifest.Permissions {
		if p == "CONTROL_POWER" {
			foundPower = true
		}
		if p == "CONTROL_AUDIO" {
			foundAudio = true
		}
		if p == "CONTROL_VOLUME" {
			foundVolume = true
		}
		if p == "READ_VOLUME_STATUS" {
			foundVolumeStatus = true
		}
	}
	if !foundPower {
		t.Errorf("expected CONTROL_POWER permission in manifest")
	}
	if !foundAudio {
		t.Errorf("expected CONTROL_AUDIO permission in manifest")
	}
	if !foundVolume {
		t.Errorf("expected CONTROL_VOLUME permission in manifest")
	}
	if !foundVolumeStatus {
		t.Errorf("expected READ_VOLUME_STATUS permission in manifest")
	}
}

func TestPairSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"response","id":"register_0","payload":{"pairingType":"PROMPT"}}`,
			`{"type":"registered","id":"register_0","payload":{"client-key":"key-12345"}}`,
		},
	}
	ks := newMemoryKeyStore()
	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	key, err := client.Pair(context.Background())
	if err != nil {
		t.Fatalf("Pair failed: %v", err)
	}
	if key != "key-12345" {
		t.Errorf("expected key 'key-12345', got %q", key)
	}
	saved, _ := ks.LoadKey("tv.local")
	if saved != "key-12345" {
		t.Errorf("expected saved key 'key-12345', got %q", saved)
	}
	if !fake.closed {
		t.Errorf("expected conn to be closed after Pair")
	}
}

func TestTurnOffSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"turnOff_0","payload":{"returnValue":true}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	err := client.TurnOff(context.Background())
	if err != nil {
		t.Fatalf("TurnOff failed: %v", err)
	}
	if len(fake.written) != 2 {
		t.Fatalf("expected 2 written messages (register, turnOff), got %d", len(fake.written))
	}

	var turnOffMsg struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		URI  string `json:"uri"`
	}
	if err := json.Unmarshal([]byte(fake.written[1]), &turnOffMsg); err != nil {
		t.Fatalf("failed to unmarshal turnOff msg: %v", err)
	}
	if turnOffMsg.URI != webos.URITurnOff {
		t.Errorf("expected URI %q, got %q", webos.URITurnOff, turnOffMsg.URI)
	}
	if !fake.closed {
		t.Errorf("expected conn to be closed after TurnOff")
	}
}

func TestPlaySuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"play_0","payload":{"returnValue":true}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	err := client.Play(context.Background())
	if err != nil {
		t.Fatalf("Play failed: %v", err)
	}
	if len(fake.written) != 2 {
		t.Fatalf("expected 2 written messages (register, play), got %d", len(fake.written))
	}

	var playMsg struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		URI  string `json:"uri"`
	}
	if err := json.Unmarshal([]byte(fake.written[1]), &playMsg); err != nil {
		t.Fatalf("failed to unmarshal play msg: %v", err)
	}
	if playMsg.URI != webos.URIPlay {
		t.Errorf("expected URI %q, got %q", webos.URIPlay, playMsg.URI)
	}
	if !fake.closed {
		t.Errorf("expected conn to be closed after Play")
	}
}

func TestPauseSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"pause_0","payload":{"returnValue":true}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	err := client.Pause(context.Background())
	if err != nil {
		t.Fatalf("Pause failed: %v", err)
	}
	if len(fake.written) != 2 {
		t.Fatalf("expected 2 written messages (register, pause), got %d", len(fake.written))
	}

	var pauseMsg struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		URI  string `json:"uri"`
	}
	if err := json.Unmarshal([]byte(fake.written[1]), &pauseMsg); err != nil {
		t.Fatalf("failed to unmarshal pause msg: %v", err)
	}
	if pauseMsg.URI != webos.URIPause {
		t.Errorf("expected URI %q, got %q", webos.URIPause, pauseMsg.URI)
	}
	if !fake.closed {
		t.Errorf("expected conn to be closed after Pause")
	}
}

func TestVolumeUpSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"volumeUp_0","payload":{"returnValue":true}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	err := client.VolumeUp(context.Background())
	if err != nil {
		t.Fatalf("VolumeUp failed: %v", err)
	}
	if len(fake.written) != 2 {
		t.Fatalf("expected 2 written messages (register, volumeUp), got %d", len(fake.written))
	}

	var volMsg struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		URI  string `json:"uri"`
	}
	if err := json.Unmarshal([]byte(fake.written[1]), &volMsg); err != nil {
		t.Fatalf("failed to unmarshal volumeUp msg: %v", err)
	}
	if volMsg.URI != webos.URIVolumeUp {
		t.Errorf("expected URI %q, got %q", webos.URIVolumeUp, volMsg.URI)
	}
	if !fake.closed {
		t.Errorf("expected conn to be closed after VolumeUp")
	}
}

func TestVolumeDownSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"volumeDown_0","payload":{"returnValue":true}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	err := client.VolumeDown(context.Background())
	if err != nil {
		t.Fatalf("VolumeDown failed: %v", err)
	}
	if len(fake.written) != 2 {
		t.Fatalf("expected 2 written messages (register, volumeDown), got %d", len(fake.written))
	}

	var volMsg struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		URI  string `json:"uri"`
	}
	if err := json.Unmarshal([]byte(fake.written[1]), &volMsg); err != nil {
		t.Fatalf("failed to unmarshal volumeDown msg: %v", err)
	}
	if volMsg.URI != webos.URIVolumeDown {
		t.Errorf("expected URI %q, got %q", webos.URIVolumeDown, volMsg.URI)
	}
	if !fake.closed {
		t.Errorf("expected conn to be closed after VolumeDown")
	}
}

func TestSetMuteSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"setMute_0","payload":{"returnValue":true}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	err := client.SetMute(context.Background(), true)
	if err != nil {
		t.Fatalf("SetMute failed: %v", err)
	}
	if len(fake.written) != 2 {
		t.Fatalf("expected 2 written messages (register, setMute), got %d", len(fake.written))
	}

	var muteMsg struct {
		Type    string         `json:"type"`
		ID      string         `json:"id"`
		URI     string         `json:"uri"`
		Payload map[string]any `json:"payload"`
	}
	if err := json.Unmarshal([]byte(fake.written[1]), &muteMsg); err != nil {
		t.Fatalf("failed to unmarshal setMute msg: %v", err)
	}
	if muteMsg.URI != webos.URISetMute {
		t.Errorf("expected URI %q, got %q", webos.URISetMute, muteMsg.URI)
	}
	if muteMsg.Payload["mute"] != true {
		t.Errorf("expected mute payload true, got %v", muteMsg.Payload["mute"])
	}
	if !fake.closed {
		t.Errorf("expected conn to be closed after SetMute")
	}
}

func TestGetVolumeSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"getVolume_0","payload":{"returnValue":true,"scenario":"mastervolume_tv_speaker","volumeStatus":{"activeStatus":true,"adjustVolume":true,"maxVolume":100,"mute":false,"soundOutput":"tv_speaker","volume":25}}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	status, err := client.GetVolume(context.Background())
	if err != nil {
		t.Fatalf("GetVolume failed: %v", err)
	}
	if status.Volume != 25 {
		t.Errorf("expected volume 25, got %d", status.Volume)
	}
	if status.Muted != false {
		t.Errorf("expected muted false, got %v", status.Muted)
	}

	if len(fake.written) != 2 {
		t.Fatalf("expected 2 written messages (register, getVolume), got %d", len(fake.written))
	}

	var msg struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		URI  string `json:"uri"`
	}
	if err := json.Unmarshal([]byte(fake.written[1]), &msg); err != nil {
		t.Fatalf("failed to unmarshal getVolume msg: %v", err)
	}
	if msg.URI != webos.URIGetVolume {
		t.Errorf("expected URI %q, got %q", webos.URIGetVolume, msg.URI)
	}
}

func TestGetVolumeFallbackTopLevel(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"getVolume_0","payload":{"returnValue":true,"volume":15,"muted":true}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	status, err := client.GetVolume(context.Background())
	if err != nil {
		t.Fatalf("GetVolume failed: %v", err)
	}
	if status.Volume != 15 {
		t.Errorf("expected volume 15, got %d", status.Volume)
	}
	if status.Muted != true {
		t.Errorf("expected muted true, got %v", status.Muted)
	}
}

func TestSetVolumeSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"setVolume_0","payload":{"returnValue":true}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	err := client.SetVolume(context.Background(), 42)
	if err != nil {
		t.Fatalf("SetVolume failed: %v", err)
	}
	if len(fake.written) != 2 {
		t.Fatalf("expected 2 written messages (register, setVolume), got %d", len(fake.written))
	}

	var msg struct {
		Type    string         `json:"type"`
		ID      string         `json:"id"`
		URI     string         `json:"uri"`
		Payload map[string]any `json:"payload"`
	}
	if err := json.Unmarshal([]byte(fake.written[1]), &msg); err != nil {
		t.Fatalf("failed to unmarshal setVolume msg: %v", err)
	}
	if msg.URI != webos.URISetVolume {
		t.Errorf("expected URI %q, got %q", webos.URISetVolume, msg.URI)
	}
	if vol, ok := msg.Payload["volume"].(float64); !ok || int(vol) != 42 {
		t.Errorf("expected volume 42, got %v", msg.Payload["volume"])
	}
}

func TestLaunchAppSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"launch_0","payload":{"returnValue":true,"sessionId":"abc"}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	err := client.LaunchApp(context.Background(), "ard.mediathek")
	if err != nil {
		t.Fatalf("LaunchApp failed: %v", err)
	}

	if len(fake.written) != 2 {
		t.Fatalf("expected 2 written messages, got %d", len(fake.written))
	}

	var launchMsg struct {
		Type    string         `json:"type"`
		ID      string         `json:"id"`
		URI     string         `json:"uri"`
		Payload map[string]any `json:"payload"`
	}
	if err := json.Unmarshal([]byte(fake.written[1]), &launchMsg); err != nil {
		t.Fatalf("failed to unmarshal launch msg: %v", err)
	}
	if launchMsg.URI != webos.URILaunch {
		t.Errorf("expected launch URI %s, got %s", webos.URILaunch, launchMsg.URI)
	}
	if launchMsg.Payload["id"] != "ard.mediathek" {
		t.Errorf("expected app ID ard.mediathek, got %v", launchMsg.Payload["id"])
	}
}

func TestLaunchTagesschauSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"launch_0","payload":{"returnValue":true,"sessionId":"abc"}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	err := client.LaunchTagesschau(context.Background())
	if err != nil {
		t.Fatalf("LaunchTagesschau failed: %v", err)
	}

	var launchMsg struct {
		Payload map[string]any `json:"payload"`
	}
	if err := json.Unmarshal([]byte(fake.written[1]), &launchMsg); err != nil {
		t.Fatalf("failed to unmarshal launch msg: %v", err)
	}
	if launchMsg.Payload["id"] != webos.AppIDTagesschau {
		t.Errorf("expected app ID %s, got %v", webos.AppIDTagesschau, launchMsg.Payload["id"])
	}
}

func TestLaunchArdSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"launch_0","payload":{"returnValue":true,"sessionId":"abc"}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	err := client.LaunchArd(context.Background())
	if err != nil {
		t.Fatalf("LaunchArd failed: %v", err)
	}

	var launchMsg struct {
		Payload map[string]any `json:"payload"`
	}
	if err := json.Unmarshal([]byte(fake.written[1]), &launchMsg); err != nil {
		t.Fatalf("failed to unmarshal launch msg: %v", err)
	}
	if launchMsg.Payload["id"] != webos.AppIDArd {
		t.Errorf("expected app ID %s, got %v", webos.AppIDArd, launchMsg.Payload["id"])
	}
}

func TestListLaunchPointsSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"launchPoints_0","payload":{"launchPoints":[{"id":"ard.mediathek","title":"ARD Mediathek"}]}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	resp, err := client.ListLaunchPoints(context.Background())
	if err != nil {
		t.Fatalf("ListLaunchPoints failed: %v", err)
	}
	if !strings.Contains(string(resp), "ard.mediathek") {
		t.Errorf("expected launch points to contain ard.mediathek, got: %s", string(resp))
	}
}


func TestFallbackToWss(t *testing.T) {
	var dialedURLs []string
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"key-fallback"}}`,
		},
	}
	ks := newMemoryKeyStore()
	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		dialedURLs = append(dialedURLs, url)
		if url == "ws://tv.local:3000/" {
			return nil, errors.New("connection refused")
		}
		return fake, nil
	}

	key, err := client.Pair(context.Background())
	if err != nil {
		t.Fatalf("Pair failed: %v", err)
	}
	if key != "key-fallback" {
		t.Errorf("expected key 'key-fallback', got %q", key)
	}
	if len(dialedURLs) != 2 {
		t.Fatalf("expected 2 dial attempts, got %d: %v", len(dialedURLs), dialedURLs)
	}
	if dialedURLs[0] != "ws://tv.local:3000/" {
		t.Errorf("expected first dial ws, got %s", dialedURLs[0])
	}
	if dialedURLs[1] != "wss://tv.local:3001/" {
		t.Errorf("expected second dial wss, got %s", dialedURLs[1])
	}
}

func TestBuildMagicPacket(t *testing.T) {
	mac := "00:11:22:33:44:55"
	packet, err := webos.BuildMagicPacket(mac)
	if err != nil {
		t.Fatalf("BuildMagicPacket failed: %v", err)
	}

	if len(packet) != 102 {
		t.Fatalf("expected packet length 102, got %d", len(packet))
	}

	for i := 0; i < 6; i++ {
		if packet[i] != 0xFF {
			t.Errorf("expected header byte %d to be 0xFF, got 0x%02X", i, packet[i])
		}
	}

	expectedMacBytes := []byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	for rep := 0; rep < 16; rep++ {
		offset := 6 + rep*6
		for b := 0; b < 6; b++ {
			if packet[offset+b] != expectedMacBytes[b] {
				t.Errorf("rep %d byte %d mismatch: expected 0x%02X, got 0x%02X", rep, b, expectedMacBytes[b], packet[offset+b])
			}
		}
	}
}

func TestBuildMagicPacketInvalidMac(t *testing.T) {
	_, err := webos.BuildMagicPacket("invalid-mac")
	if err == nil {
		t.Errorf("expected error for invalid MAC, got nil")
	}
}

func TestWakeOnLanMulti(t *testing.T) {
	// Test empty list: nothing is sent and the caller is told no MAC is configured
	if err := webos.WakeOnLanMulti(webos.DefaultBroadcast); !errors.Is(err, webos.ErrNoMAC) {
		t.Errorf("expected ErrNoMAC on empty macs, got %v", err)
	}

	// Test with invalid MAC
	if err := webos.WakeOnLanMulti(webos.DefaultBroadcast, "invalid-mac"); err == nil {
		t.Errorf("expected error on invalid MAC, got nil")
	}
}


func TestGetCurrentChannelSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"getChannel_0","payload":{"channelId":"ch1","channelNumber":"1","channelName":"Das Erste HD","programName":"Tagesschau"}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	ch, err := client.GetCurrentChannel(context.Background())
	if err != nil {
		t.Fatalf("GetCurrentChannel failed: %v", err)
	}
	if ch.ChannelNumber != "1" || ch.ChannelName != "Das Erste HD" || ch.ProgramName != "Tagesschau" {
		t.Errorf("unexpected channel info: %+v", ch)
	}
}

func TestGetForegroundAppSuccess(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"getFgApp_0","payload":{"appId":"ard.mediathek","windowId":"win1"}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	app, err := client.GetForegroundApp(context.Background())
	if err != nil {
		t.Fatalf("GetForegroundApp failed: %v", err)
	}
	if app.AppID != "ard.mediathek" || app.WindowID != "win1" {
		t.Errorf("unexpected foreground app info: %+v", app)
	}
}

func TestGetNowPlayingApp(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"getFgApp_0","payload":{"appId":"youtube.leanback.v4"}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	now, err := client.GetNowPlaying(context.Background())
	if err != nil {
		t.Fatalf("GetNowPlaying failed: %v", err)
	}
	if now.AppName != "YouTube" || now.Title != "YouTube" {
		t.Errorf("unexpected now playing: %+v", now)
	}
}

func TestGetNowPlayingLiveTV(t *testing.T) {
	fake := &fakeConn{
		toRead: []string{
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"getFgApp_0","payload":{"appId":"com.webos.app.livetv"}}`,
			`{"type":"registered","id":"register_0","payload":{"client-key":"existing-key"}}`,
			`{"type":"response","id":"getChannel_0","payload":{"channelNumber":"1","channelName":"Das Erste HD","programName":"Tagesschau"}}`,
		},
	}
	ks := newMemoryKeyStore()
	_ = ks.SaveKey("tv.local", "existing-key")

	client := webos.NewClient("tv.local", ks)
	client.Dial = func(ctx context.Context, url string) (webos.Conn, error) {
		return fake, nil
	}

	now, err := client.GetNowPlaying(context.Background())
	if err != nil {
		t.Fatalf("GetNowPlaying failed: %v", err)
	}
	if now.Title != "Tagesschau" || now.Subtitle != "Das Erste HD (Ch 1)" {
		t.Errorf("unexpected now playing: %+v", now)
	}
}


