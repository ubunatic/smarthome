package webos_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ubunatic/smarthome/internal/webos"
)

func TestCanonicalAndCompactMAC(t *testing.T) {
	tests := []struct {
		input     string
		canonical string
		compact   string
	}{
		{"02:00:00:00:00:01", "02:00:00:00:00:01", "020000000001"},
		{"02-00-00-00-00-01", "02:00:00:00:00:01", "020000000001"},
		{"020000000001", "02:00:00:00:00:01", "020000000001"},
		{"00:11:22:33:44:55", "00:11:22:33:44:55", "001122334455"},
	}

	for _, tc := range tests {
		can := webos.CanonicalMAC(tc.input)
		if can != tc.canonical {
			t.Errorf("CanonicalMAC(%q) = %q, want %q", tc.input, can, tc.canonical)
		}
		comp := webos.RawCompactMAC(tc.input)
		if comp != tc.compact {
			t.Errorf("RawCompactMAC(%q) = %q, want %q", tc.input, comp, tc.compact)
		}
	}
}

func TestTvConfigCodecs(t *testing.T) {
	cfg := &webos.TvConfig{
		Host: "192.0.2.120",
		MAC:  "02:00:00:00:00:01",
		Name: "Example TV 55",
	}

	// 1. Test slash compact tv1 format
	compact := webos.EncodeTvConfig(cfg)
	if compact != "tv1:192.0.2.120/020000000001/Example TV 55" {
		t.Errorf("EncodeTvConfig() = %q", compact)
	}
	decCompact, err := webos.DecodeTvConfig(compact)
	if err != nil {
		t.Fatalf("DecodeTvConfig(compact) failed: %v", err)
	}
	if decCompact.Host != cfg.Host || decCompact.MAC != cfg.MAC || decCompact.Name != cfg.Name {
		t.Errorf("Decoded compact mismatch: %+v", decCompact)
	}

	// 1b. Test compact tv1 format without name
	cfgNoName := &webos.TvConfig{
		Host: "192.0.2.120",
		MAC:  "02:00:00:00:00:01",
	}
	compactNoName := webos.EncodeTvConfig(cfgNoName)
	if compactNoName != "tv1:192.0.2.120/020000000001" {
		t.Errorf("EncodeTvConfig(noName) = %q", compactNoName)
	}
	decNoName, err := webos.DecodeTvConfig(compactNoName)
	if err != nil {
		t.Fatalf("DecodeTvConfig(compactNoName) failed: %v", err)
	}
	if decNoName.Host != cfgNoName.Host || decNoName.MAC != cfgNoName.MAC {
		t.Errorf("Decoded compactNoName mismatch: %+v", decNoName)
	}

	// 1c. Test dot format compatibility
	dotFormat := "tv1:192.0.2.120.020000000001.Example TV 55"
	decDot, err := webos.DecodeTvConfig(dotFormat)
	if err != nil {
		t.Fatalf("DecodeTvConfig(dotFormat) failed: %v", err)
	}
	if decDot.Host != cfg.Host || decDot.MAC != cfg.MAC || decDot.Name != cfg.Name {
		t.Errorf("Decoded dot mismatch: %+v", decDot)
	}

	// 2. Test URI format
	uri := webos.EncodeTvConfigURI(cfg)
	decURI, err := webos.DecodeTvConfig(uri)
	if err != nil {
		t.Fatalf("DecodeTvConfig(URI) failed: %v", err)
	}
	if decURI.Host != cfg.Host || decURI.MAC != cfg.MAC || decURI.Name != cfg.Name {
		t.Errorf("Decoded URI mismatch: %+v", decURI)
	}

	// 3. Test JSON format
	jsonStr, err := webos.EncodeTvConfigJSON(cfg)
	if err != nil {
		t.Fatalf("EncodeTvConfigJSON failed: %v", err)
	}
	decJSON, err := webos.DecodeTvConfig(jsonStr)
	if err != nil {
		t.Fatalf("DecodeTvConfig(JSON) failed: %v", err)
	}
	if decJSON.Host != cfg.Host || decJSON.MAC != cfg.MAC || decJSON.Name != cfg.Name {
		t.Errorf("Decoded JSON mismatch: %+v", decJSON)
	}

	// 4. Test Hostnames (e.g. tv.local, LGwebOSTV.local, example-tv.fritz.box)
	hostnames := []string{"tv.local", "LGwebOSTV.local", "example-tv.fritz.box"}
	for _, h := range hostnames {
		hCfg := &webos.TvConfig{
			Host: h,
			MAC:  "02:00:00:00:00:01",
			Name: "Living Room TV",
		}
		c := webos.EncodeTvConfig(hCfg)
		decC, err := webos.DecodeTvConfig(c)
		if err != nil {
			t.Fatalf("DecodeTvConfig(%q) failed: %v", c, err)
		}
		if decC.Host != h || decC.MAC != hCfg.MAC || decC.Name != hCfg.Name {
			t.Errorf("Decoded hostname config mismatch: %+v", decC)
		}
	}
}

func TestTvConfigPersistence(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	// Initially nil
	loaded, err := webos.LoadTvConfig(configPath)
	if err != nil {
		t.Fatalf("LoadTvConfig(missing) failed: %v", err)
	}
	if loaded != nil {
		t.Errorf("expected nil config, got %+v", loaded)
	}

	cfg := &webos.TvConfig{
		Host: "192.0.2.120",
		MAC:  "02:00:00:00:00:01",
		Name: "Living Room TV",
	}

	if err := webos.SaveTvConfig(configPath, cfg); err != nil {
		t.Fatalf("SaveTvConfig failed: %v", err)
	}

	// Load back
	loaded, err = webos.LoadTvConfig(configPath)
	if err != nil {
		t.Fatalf("LoadTvConfig failed: %v", err)
	}
	if loaded == nil || loaded.Host != cfg.Host || loaded.MAC != cfg.MAC || loaded.Name != cfg.Name {
		t.Errorf("Loaded config mismatch: %+v", loaded)
	}

	// Direct raw JSON format fallback support
	rawDirectPath := filepath.Join(tmpDir, "direct.json")
	if err := os.WriteFile(rawDirectPath, []byte(`{"host":"198.51.100.99","mac":"AA:BB:CC:DD:EE:FF"}`), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	directLoaded, err := webos.LoadTvConfig(rawDirectPath)
	if err != nil {
		t.Fatalf("LoadTvConfig(direct) failed: %v", err)
	}
	if directLoaded == nil || directLoaded.Host != "198.51.100.99" || directLoaded.MAC != "AA:BB:CC:DD:EE:FF" {
		t.Errorf("Loaded direct mismatch: %+v", directLoaded)
	}
}

func TestWakeTargetsRequireMAC(t *testing.T) {
	if _, err := webos.WakeTargets(); !errors.Is(err, webos.ErrNoMAC) {
		t.Fatalf("WakeTargets() with no MAC: want ErrNoMAC, got %v", err)
	}
	if _, err := webos.WakeTargets("", ""); !errors.Is(err, webos.ErrNoMAC) {
		t.Fatalf("WakeTargets(empty) want ErrNoMAC, got %v", err)
	}
	if err := (&webos.Client{}).TurnOn(""); !errors.Is(err, webos.ErrNoMAC) {
		t.Fatalf("TurnOn(\"\") want ErrNoMAC, got %v", err)
	}

	got, err := webos.WakeTargets("02:00:00:00:00:01", "02-00-00-00-00-01", "02:00:00:00:00:02", "")
	if err != nil {
		t.Fatalf("WakeTargets failed: %v", err)
	}
	want := []string{"02:00:00:00:00:01", "02:00:00:00:00:02"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("WakeTargets() = %v, want %v", got, want)
	}
}

func TestTvConfigMACsRoundTrip(t *testing.T) {
	cfg := &webos.TvConfig{
		Host:     "192.0.2.120",
		MAC:      "02:00:00:00:00:01",
		WifiMAC:  "02:00:00:00:00:02",
		WiredMAC: "02:00:00:00:00:03",
		Name:     "Living Room TV",
	}

	uri := webos.EncodeTvConfigURI(cfg)
	decURI, err := webos.DecodeTvConfig(uri)
	if err != nil {
		t.Fatalf("DecodeTvConfig(URI) failed: %v", err)
	}
	if decURI.WifiMAC != cfg.WifiMAC || decURI.WiredMAC != cfg.WiredMAC {
		t.Errorf("URI round trip lost MACs: %+v", decURI)
	}

	jsonStr, err := webos.EncodeTvConfigJSON(cfg)
	if err != nil {
		t.Fatalf("EncodeTvConfigJSON failed: %v", err)
	}
	decJSON, err := webos.DecodeTvConfig(jsonStr)
	if err != nil {
		t.Fatalf("DecodeTvConfig(JSON) failed: %v", err)
	}
	if decJSON.WifiMAC != cfg.WifiMAC || decJSON.WiredMAC != cfg.WiredMAC {
		t.Errorf("JSON round trip lost MACs: %+v", decJSON)
	}

	tmpPath := filepath.Join(t.TempDir(), "config.json")
	if err := webos.SaveTvConfig(tmpPath, cfg); err != nil {
		t.Fatalf("SaveTvConfig failed: %v", err)
	}
	loaded, err := webos.LoadTvConfig(tmpPath)
	if err != nil || loaded == nil {
		t.Fatalf("LoadTvConfig failed: %v", err)
	}
	if loaded.WifiMAC != cfg.WifiMAC || loaded.WiredMAC != cfg.WiredMAC {
		t.Errorf("persistence lost MACs: %+v", loaded)
	}
}

func TestDeviceConfigPersistence(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	// No device is built in: with no config file the device list is empty
	devices, err := webos.LoadDevicesConfig(configPath)
	if err != nil {
		t.Fatalf("LoadDevicesConfig failed: %v", err)
	}
	if len(devices) != 0 {
		t.Fatalf("Expected no built-in devices, got: %+v", devices)
	}

	// Save custom device
	customDev := &webos.DeviceConfig{
		Name: "testdevice",
		MAC:  "02:00:00:00:00:01",
		IP:   "192.0.2.10",
	}
	if err := webos.SaveDeviceConfig(configPath, "testdevice", customDev); err != nil {
		t.Fatalf("SaveDeviceConfig failed: %v", err)
	}

	// Reload
	devices, err = webos.LoadDevicesConfig(configPath)
	if err != nil {
		t.Fatalf("LoadDevicesConfig after save failed: %v", err)
	}
	if dev, ok := devices["testdevice"]; !ok || dev.MAC != customDev.MAC || dev.IP != customDev.IP {
		t.Errorf("Loaded custom device mismatch: %+v", dev)
	}
}
