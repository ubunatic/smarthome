package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ubunatic/smarthome/internal/webos"
)

// TestTVOnWithoutMACFailsWithHint checks the negative case: with no MAC configured,
// `tv on` returns an error with a discovery hint and sends nothing.
func TestTVOnWithoutMACFailsWithHint(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cmd := NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"tv", "--config", cfgPath, "on"})

	err := cmd.Execute()
	if err == nil {
		t.Fatalf("tv on with no MAC configured: want error, got nil; output: %s", buf.String())
	}
	if !strings.Contains(err.Error(), "tv discover") {
		t.Errorf("error should hint at discovery, got: %v", err)
	}
	if strings.Contains(buf.String(), "magic packet sent") {
		t.Errorf("no packet may be reported as sent, got: %s", buf.String())
	}
}

// TestTVShareCarriesWifiAndWiredMACs checks that the URI share includes both discovered MACs.
func TestTVShareCarriesWifiAndWiredMACs(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := &webos.TvConfig{
		Host:     "192.0.2.120",
		MAC:      "02:00:00:00:00:01",
		WifiMAC:  "02:00:00:00:00:02",
		WiredMAC: "02:00:00:00:00:03",
	}
	if err := webos.SaveTvConfig(cfgPath, cfg); err != nil {
		t.Fatalf("SaveTvConfig failed: %v", err)
	}

	cmd := NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"tv", "--config", cfgPath, "share", "--uri", "--raw"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("tv share failed: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, `"wifiMac":"02:00:00:00:00:02"`) || !strings.Contains(out, `"wiredMac":"02:00:00:00:00:03"`) {
		t.Errorf("share payload missing discovered MACs, got: %s", out)
	}
}
