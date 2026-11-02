package cli

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	qrcode "github.com/skip2/go-qrcode"
	"github.com/ubunatic/smarthome/internal/webos"
)

func TestParseRecoveryLevel(t *testing.T) {
	tests := []struct {
		input string
		want  qrcode.RecoveryLevel
	}{
		{"l", qrcode.Low},
		{"LOW", qrcode.Low},
		{"m", qrcode.Medium},
		{"MEDIUM", qrcode.Medium},
		{"h", qrcode.High},
		{"HIGH", qrcode.High},
		{"q", qrcode.Highest},
		{"HIGHEST", qrcode.Highest},
		{"unknown", qrcode.Medium},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ParseRecoveryLevel(tt.input)
			if got != tt.want {
				t.Errorf("ParseRecoveryLevel(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestRootCommand(t *testing.T) {
	cmd := NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"--help"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("expected no error for --help, got: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "Smarthome companion CLI") {
		t.Errorf("expected root help to contain description, got: %s", out)
	}
	if !strings.Contains(out, "tv") || !strings.Contains(out, "fritzbox") || !strings.Contains(out, "qr") {
		t.Errorf("expected root help to list subcommands, got: %s", out)
	}
}

func TestVersionCommand(t *testing.T) {
	cmd := NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"version"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("expected no error for version, got: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "smarthome version "+Version) {
		t.Errorf("expected version output %q, got: %q", "smarthome version "+Version, out)
	}
}

func TestQRCommand(t *testing.T) {
	t.Run("with argument", func(t *testing.T) {
		cmd := NewRootCmd()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"qr", "Hello Smarthome"})

		err := cmd.Execute()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if buf.Len() == 0 {
			t.Errorf("expected rendered QR output, got empty buffer")
		}
	})

	t.Run("with stdin", func(t *testing.T) {
		cmd := NewRootCmd()
		inBuf := bytes.NewBufferString("Piped payload")
		outBuf := new(bytes.Buffer)
		cmd.SetIn(inBuf)
		cmd.SetOut(outBuf)
		cmd.SetErr(outBuf)
		cmd.SetArgs([]string{"qr"})

		err := cmd.Execute()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if outBuf.Len() == 0 {
			t.Errorf("expected rendered QR output from stdin, got empty buffer")
		}
	})

	t.Run("formats and options", func(t *testing.T) {
		formats := []string{"half", "sextant", "quad", "full"}
		for _, f := range formats {
			t.Run(f, func(t *testing.T) {
				cmd := NewRootCmd()
				buf := new(bytes.Buffer)
				cmd.SetOut(buf)
				cmd.SetArgs([]string{"qr", "--format", f, "-i", "-q", "1", "-l", "H", "test"})
				if err := cmd.Execute(); err != nil {
					t.Fatalf("failed for format %s: %v", f, err)
				}
				if buf.Len() == 0 {
					t.Errorf("expected output for format %s", f)
				}
			})
		}
	})

	t.Run("both flag", func(t *testing.T) {
		cmd := NewRootCmd()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetArgs([]string{"qr", "--both", "test-both"})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("failed for --both: %v", err)
		}
		out := buf.String()
		if !strings.Contains(out, "Standard (light bg)") || !strings.Contains(out, "Inverted (dark bg)") {
			t.Errorf("expected side-by-side header labels, got: %s", out)
		}
	})
}

func TestTVCommand(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	t.Run("config set and get", func(t *testing.T) {
		cmd := NewRootCmd()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"tv", "--config", cfgPath, "config", "--host", "192.0.2.50", "--mac", "AA:BB:CC:DD:EE:FF", "--name", "Living Room TV"})

		if err := cmd.Execute(); err != nil {
			t.Fatalf("failed to set tv config: %v", err)
		}

		cfg, err := webos.LoadTvConfig(cfgPath)
		if err != nil || cfg == nil {
			t.Fatalf("expected saved config, got err=%v, cfg=%v", err, cfg)
		}
		if cfg.Host != "192.0.2.50" || cfg.MAC != "AA:BB:CC:DD:EE:FF" || cfg.Name != "Living Room TV" {
			t.Errorf("saved config mismatch: %+v", cfg)
		}

		// Test get subcommand
		buf.Reset()
		cmd = NewRootCmd()
		cmd.SetOut(buf)
		cmd.SetArgs([]string{"tv", "--config", cfgPath, "config", "get"})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("failed to get config: %v", err)
		}
		if !strings.Contains(buf.String(), "192.0.2.50") || !strings.Contains(buf.String(), "AA:BB:CC:DD:EE:FF") {
			t.Errorf("unexpected config get output: %s", buf.String())
		}
	})

	t.Run("share subcommand", func(t *testing.T) {
		cmd := NewRootCmd()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetArgs([]string{"tv", "--config", cfgPath, "share", "--uri"})

		if err := cmd.Execute(); err != nil {
			t.Fatalf("failed to run tv share: %v", err)
		}
		out := buf.String()
		if !strings.Contains(out, "smarthome://tv?") {
			t.Errorf("expected URI deep link in share output, got: %s", out)
		}
	})

	t.Run("example-tv alias", func(t *testing.T) {
		cmd := NewRootCmd()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetArgs([]string{"example-tv", "--config", cfgPath, "share", "--raw"})

		if err := cmd.Execute(); err != nil {
			t.Fatalf("failed to run example-tv alias share: %v", err)
		}
		out := buf.String()
		if !strings.Contains(out, `"type":"smarthome_tv_config"`) {
			t.Errorf("expected raw JSON in example-tv share output, got: %s", out)
		}
	})

	t.Run("volume and mute subcommands exist and show help", func(t *testing.T) {
		for _, sub := range []string{"volume-up", "volume-down", "mute"} {
			cmd := NewRootCmd()
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetErr(buf)
			cmd.SetArgs([]string{"tv", sub, "--help"})
			if err := cmd.Execute(); err != nil {
				t.Fatalf("failed to execute tv %s --help: %v", sub, err)
			}
			if buf.Len() == 0 {
				t.Errorf("expected help output for tv %s", sub)
			}
		}
	})
}

func TestFritzboxCommand(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "fritzbox.json")
	creds := `{"user":"testuser","pass":"testpass","host":"https://192.0.2.1:49443"}`
	if err := os.WriteFile(cfgPath, []byte(creds), 0o600); err != nil {
		t.Fatalf("failed to write test creds: %v", err)
	}

	t.Run("share encrypted payload", func(t *testing.T) {
		cmd := NewRootCmd()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetArgs([]string{"fritzbox", "--config", cfgPath, "share", "--pin", "123456", "--uri"})

		if err := cmd.Execute(); err != nil {
			t.Fatalf("failed fritzbox share: %v", err)
		}
		out := buf.String()
		if !strings.Contains(out, "123456") || !strings.Contains(out, "Pairing PIN") {
			t.Errorf("expected pairing PIN in output, got: %s", out)
		}
	})

	t.Run("share raw JSON", func(t *testing.T) {
		cmd := NewRootCmd()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetArgs([]string{"fritz", "--config", cfgPath, "share", "--raw"})

		if err := cmd.Execute(); err != nil {
			t.Fatalf("failed fritz share raw: %v", err)
		}
		out := buf.String()
		if !strings.Contains(out, "Raw JSON") {
			t.Errorf("expected raw JSON header in output, got: %s", out)
		}
	})

	t.Run("status and extend with mock server", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			action := r.Header.Get("SoapAction")
			w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)

			if strings.Contains(action, "Hosts:1#GetSpecificHostEntry") {
				fmt.Fprint(w, `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
<s:Body>
<u:GetSpecificHostEntryResponse xmlns:u="urn:dslforum-org:service:Hosts:1">
<NewIPAddress>198.51.100.99</NewIPAddress>
<NewMACAddress>02:00:00:00:00:02</NewMACAddress>
<NewHostName>example-pc</NewHostName>
<NewInterfaceType>Ethernet</NewInterfaceType>
<NewActive>1</NewActive>
</u:GetSpecificHostEntryResponse>
</s:Body>
</s:Envelope>`)
				return
			}
			if strings.Contains(action, "X_AVM-DE_HostFilter:1#GetHostEntryByIP") {
				fmt.Fprint(w, `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
<s:Body>
<u:GetHostEntryByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
<NewHostName>example-pc</NewHostName>
<NewFilterProfileID>filtprof8471</NewFilterProfileID>
<NewTimeUsed>100</NewTimeUsed>
<NewTimeMax>18000</NewTimeMax>
<NewTicketsInAdvance>0</NewTicketsInAdvance>
<NewTicketValid>0</NewTicketValid>
<NewIsTimeShared>1</NewIsTimeShared>
<NewWANAccess>granted</NewWANAccess>
</u:GetHostEntryByIPResponse>
</s:Body>
</s:Envelope>`)
				return
			}
			if strings.Contains(action, "X_AVM-DE_HostFilter:1#AddTicketTimeToHostEntryByIP") {
				fmt.Fprint(w, `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
<s:Body>
<u:AddTicketTimeToHostEntryByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
<NewTimeUsed>100</NewTimeUsed>
<NewTimeMax>18000</NewTimeMax>
<NewTicketsInAdvance>1</NewTicketsInAdvance>
<NewTicketValid>45</NewTicketValid>
</u:AddTicketTimeToHostEntryByIPResponse>
</s:Body>
</s:Envelope>`)
				return
			}
			t.Errorf("unexpected action: %s", action)
		}))
		defer ts.Close()

		mockCredsPath := filepath.Join(tmpDir, "mock_fritzbox.json")
		mockCreds := fmt.Sprintf(`{"user":"testuser","pass":"testpass","host":%q}`, ts.URL)
		if err := os.WriteFile(mockCredsPath, []byte(mockCreds), 0o600); err != nil {
			t.Fatalf("write mock creds: %v", err)
		}

		// Status with --mac
		cmd := NewRootCmd()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetArgs([]string{"fritzbox", "--config", mockCredsPath, "status", "--mac", "02:00:00:00:00:02"})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("fritzbox status --mac failed: %v", err)
		}
		if !strings.Contains(buf.String(), "Host Status for example-pc") {
			t.Errorf("expected host status in output, got: %s", buf.String())
		}

		// Extend with --mac
		buf.Reset()
		cmd = NewRootCmd()
		cmd.SetOut(buf)
		cmd.SetArgs([]string{"fritzbox", "--config", mockCredsPath, "extend", "--mac", "02:00:00:00:00:02"})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("fritzbox extend --mac failed: %v", err)
		}
		if !strings.Contains(buf.String(), "Bonus time added (+45m)") || !strings.Contains(buf.String(), "Ticket Valid:       45 min") {
			t.Errorf("expected bonus time output, got: %s", buf.String())
		}

		// Status with --device example-pc: the device must be saved first, no built-in default exists
		if err := webos.SaveDeviceConfig(mockCredsPath, "example-pc", &webos.DeviceConfig{Name: "example-pc", MAC: "02:00:00:00:00:03", IP: "192.0.2.10"}); err != nil {
			t.Fatalf("SaveDeviceConfig failed: %v", err)
		}
		buf.Reset()
		cmd = NewRootCmd()
		cmd.SetOut(buf)
		cmd.SetArgs([]string{"fritzbox", "--config", mockCredsPath, "status", "--device", "example-pc"})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("fritzbox status --device example-pc failed: %v", err)
		}
		if !strings.Contains(buf.String(), "Host Status for example-pc") {
			t.Errorf("expected host status in output, got: %s", buf.String())
		}
	})
}
