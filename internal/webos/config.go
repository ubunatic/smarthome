package webos

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// TvConfig defines configuration parameters for an LG webOS TV.
type TvConfig struct {
	Host string `json:"host"`
	MAC  string `json:"mac"`
	Name string `json:"name,omitempty"`
	// WifiMAC and WiredMAC are discovered from the TV (SSAP getinfo) by `tv discover`.
	WifiMAC  string `json:"wifiMac,omitempty"`
	WiredMAC string `json:"wiredMac,omitempty"`
}

// DeviceConfig defines configuration parameters for a network device (e.g. PC, tablet, console).
type DeviceConfig struct {
	Name string `json:"name,omitempty"`
	Host string `json:"host,omitempty"`
	IP   string `json:"ip,omitempty"`
	MAC  string `json:"mac,omitempty"`
}

// FullConfig represents the application configuration storing TV and optional Fritzbox/device settings.
type FullConfig struct {
	TV      *TvConfig                `json:"tv,omitempty"`
	Devices map[string]*DeviceConfig `json:"devices,omitempty"`
}

// DefaultConfigPath returns ~/.config/smarthome/config.json (honoring XDG_CONFIG_HOME).
func DefaultConfigPath() (string, error) {
	if custom := os.Getenv("XDG_CONFIG_HOME"); custom != "" {
		return filepath.Join(custom, "smarthome", "config.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "smarthome", "config.json"), nil
}

// LoadTvConfig loads TV configuration from the given path or default location.
func LoadTvConfig(customPath string) (*TvConfig, error) {
	path := customPath
	if path == "" {
		var err error
		path, err = DefaultConfigPath()
		if err != nil {
			return nil, err
		}
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading config from %s: %w", path, err)
	}

	// Try loading as FullConfig
	var full FullConfig
	if err := json.Unmarshal(data, &full); err == nil && full.TV != nil && (full.TV.Host != "" || full.TV.MAC != "") {
		return full.TV, nil
	}

	// Try loading directly as TvConfig
	var direct TvConfig
	if err := json.Unmarshal(data, &direct); err == nil && (direct.Host != "" || direct.MAC != "") {
		return &direct, nil
	}

	return nil, nil
}

// SaveTvConfig persists TV configuration into the given path or default location.
func SaveTvConfig(customPath string, cfg *TvConfig) error {
	path := customPath
	if path == "" {
		var err error
		path, err = DefaultConfigPath()
		if err != nil {
			return err
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	var raw map[string]json.RawMessage
	data, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(data, &raw)
	}
	if raw == nil {
		raw = make(map[string]json.RawMessage)
	}

	tvBytes, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("serializing tv config: %w", err)
	}
	raw["tv"] = tvBytes

	outBytes, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return fmt.Errorf("serializing config: %w", err)
	}

	return os.WriteFile(path, outBytes, 0o600)
}

// DefaultDevices returns the built-in device definitions. None are hardcoded:
// devices such as example-pc must be saved to config.json before they can be used.
func DefaultDevices() map[string]*DeviceConfig {
	return map[string]*DeviceConfig{}
}

// LoadDevicesConfig loads the configured devices from config.json merged with DefaultDevices.
func LoadDevicesConfig(customPath string) (map[string]*DeviceConfig, error) {
	devices := DefaultDevices()

	path := customPath
	if path == "" {
		var err error
		path, err = DefaultConfigPath()
		if err != nil {
			return devices, err
		}
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return devices, nil
	}
	if err != nil {
		return devices, fmt.Errorf("reading config from %s: %w", path, err)
	}

	var full FullConfig
	if err := json.Unmarshal(data, &full); err == nil && full.Devices != nil {
		for k, v := range full.Devices {
			if v != nil {
				key := strings.ToLower(k)
				if v.Name == "" {
					v.Name = k
				}
				devices[key] = v
			}
		}
	}

	return devices, nil
}

// SaveDeviceConfig saves or updates a named device configuration in config.json.
func SaveDeviceConfig(customPath string, name string, cfg *DeviceConfig) error {
	path := customPath
	if path == "" {
		var err error
		path, err = DefaultConfigPath()
		if err != nil {
			return err
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}

	var raw map[string]json.RawMessage
	data, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(data, &raw)
	}
	if raw == nil {
		raw = make(map[string]json.RawMessage)
	}

	var devices map[string]*DeviceConfig
	if devBytes, ok := raw["devices"]; ok {
		_ = json.Unmarshal(devBytes, &devices)
	}
	if devices == nil {
		devices = make(map[string]*DeviceConfig)
	}
	devices[name] = cfg

	devBytes, err := json.Marshal(devices)
	if err != nil {
		return fmt.Errorf("serializing devices config: %w", err)
	}
	raw["devices"] = devBytes

	outBytes, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return fmt.Errorf("serializing config: %w", err)
	}

	return os.WriteFile(path, outBytes, 0o600)
}

// CanonicalMAC formats any standard 6-byte MAC into uppercase colon-delimited format (XX:XX:XX:XX:XX:XX).
func CanonicalMAC(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	hw, err := net.ParseMAC(raw)
	if err != nil || len(hw) != 6 {
		cleaned := strings.ToUpper(regexp.MustCompile(`[^a-fA-F0-9]`).ReplaceAllString(raw, ""))
		if len(cleaned) == 12 {
			return fmt.Sprintf("%s:%s:%s:%s:%s:%s",
				cleaned[0:2], cleaned[2:4], cleaned[4:6], cleaned[6:8], cleaned[8:10], cleaned[10:12])
		}
		return raw
	}
	return strings.ToUpper(hw.String())
}

// RawCompactMAC returns 12-char uppercase hex with no delimiters.
func RawCompactMAC(raw string) string {
	return strings.ToUpper(regexp.MustCompile(`[^a-fA-F0-9]`).ReplaceAllString(raw, ""))
}

// EncodeTvConfig encodes a TvConfig into the ultra-compact `tv1:` format (tv1:host/mac[/name] or tv1:host+mac[+name]).
// We use '/' as delimiter to avoid colliding with dots in IP/hostname or MAC.
func EncodeTvConfig(cfg *TvConfig) string {
	if cfg == nil {
		return ""
	}
	host := strings.TrimSpace(cfg.Host)
	mac := RawCompactMAC(cfg.MAC)
	name := strings.TrimSpace(cfg.Name)

	if name != "" {
		return fmt.Sprintf("tv1:%s/%s/%s", host, mac, name)
	}
	return fmt.Sprintf("tv1:%s/%s", host, mac)
}

// EncodeTvConfigURI encodes a TvConfig into a `smarthome://tv` deep link.
func EncodeTvConfigURI(cfg *TvConfig) string {
	if cfg == nil {
		return ""
	}
	v := url.Values{}
	if cfg.Host != "" {
		v.Set("h", cfg.Host)
	}
	if cfg.MAC != "" {
		v.Set("m", CanonicalMAC(cfg.MAC))
	}
	if cfg.WifiMAC != "" {
		v.Set("w", CanonicalMAC(cfg.WifiMAC))
	}
	if cfg.WiredMAC != "" {
		v.Set("r", CanonicalMAC(cfg.WiredMAC))
	}
	if cfg.Name != "" {
		v.Set("n", cfg.Name)
	}
	return fmt.Sprintf("smarthome://tv?%s", v.Encode())
}

// EncodeTvConfigJSON encodes a TvConfig into the standard JSON envelope.
func EncodeTvConfigJSON(cfg *TvConfig) (string, error) {
	if cfg == nil {
		return "", errors.New("nil tv config")
	}
	envelope := map[string]any{
		"type":    "smarthome_tv_config",
		"version": 1,
		"host":    strings.TrimSpace(cfg.Host),
		"mac":     CanonicalMAC(cfg.MAC),
	}
	if cfg.WifiMAC != "" {
		envelope["wifiMac"] = CanonicalMAC(cfg.WifiMAC)
	}
	if cfg.WiredMAC != "" {
		envelope["wiredMac"] = CanonicalMAC(cfg.WiredMAC)
	}
	if cfg.Name != "" {
		envelope["name"] = cfg.Name
	}
	bytes, err := json.Marshal(envelope)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// DecodeTvConfig parses a TV config payload from `tv1:...`, deep link `smarthome://tv?...`, or JSON.
func DecodeTvConfig(payload string) (*TvConfig, error) {
	clean := strings.TrimSpace(payload)
	if clean == "" {
		return nil, errors.New("empty tv config payload")
	}

	if strings.HasPrefix(clean, "tv1:") {
		rest := clean[4:]
		var host, mac, name string
		if strings.Contains(rest, "/") {
			parts := strings.SplitN(rest, "/", 3)
			host = parts[0]
			if len(parts) >= 2 {
				mac = CanonicalMAC(parts[1])
			}
			if len(parts) >= 3 {
				name = parts[2]
			}
		} else if strings.Contains(rest, "+") {
			parts := strings.SplitN(rest, "+", 3)
			host = parts[0]
			if len(parts) >= 2 {
				mac = CanonicalMAC(parts[1])
			}
			if len(parts) >= 3 {
				name = parts[2]
			}
		} else if strings.Contains(rest, ";") {
			parts := strings.SplitN(rest, ";", 3)
			host = parts[0]
			if len(parts) >= 2 {
				mac = CanonicalMAC(parts[1])
			}
			if len(parts) >= 3 {
				name = parts[2]
			}
		} else if strings.Contains(rest, ".") {
			// Dot delimited: e.g. 192.0.2.120.020000000001[.Name]
			// The MAC is a 12-hex string (or 6 octets with colons/dashes)
			parts := strings.Split(rest, ".")
			// Look for part with 12 hex chars or MAC format
			macIdx := -1
			for i, p := range parts {
				cleaned := RawCompactMAC(p)
				if len(cleaned) == 12 && len(p) == 12 {
					macIdx = i
					break
				}
			}
			if macIdx > 0 {
				host = strings.Join(parts[:macIdx], ".")
				mac = CanonicalMAC(parts[macIdx])
				if macIdx+1 < len(parts) {
					name = strings.Join(parts[macIdx+1:], ".")
				}
			} else if len(parts) == 2 {
				host = parts[0]
				mac = CanonicalMAC(parts[1])
			} else {
				return nil, errors.New("invalid tv1 dot format: cannot distinguish host and mac")
			}
		} else {
			return nil, errors.New("invalid tv1 format: missing delimiter")
		}

		if host == "" && mac == "" {
			return nil, errors.New("tv1 payload has empty host and mac")
		}
		return &TvConfig{Host: host, MAC: mac, Name: name}, nil
	}

	if strings.HasPrefix(clean, "smarthome://tv") {
		u, err := url.Parse(clean)
		if err != nil {
			return nil, fmt.Errorf("parsing tv deep link: %w", err)
		}
		q := u.Query()
		host := q.Get("h")
		if host == "" {
			host = q.Get("host")
		}
		mac := CanonicalMAC(q.Get("m"))
		if mac == "" {
			mac = CanonicalMAC(q.Get("mac"))
		}
		name := q.Get("n")
		if name == "" {
			name = q.Get("name")
		}
		if host == "" && mac == "" {
			return nil, errors.New("deep link has empty host and mac")
		}
		return &TvConfig{
			Host:     host,
			MAC:      mac,
			Name:     name,
			WifiMAC:  CanonicalMAC(q.Get("w")),
			WiredMAC: CanonicalMAC(q.Get("r")),
		}, nil
	}

	// Try JSON parsing
	var env struct {
		Type     string `json:"type"`
		Version  int    `json:"version"`
		Host     string `json:"host"`
		MAC      string `json:"mac"`
		Name     string `json:"name"`
		WifiMAC  string `json:"wifiMac"`
		WiredMAC string `json:"wiredMac"`
	}
	if err := json.Unmarshal([]byte(clean), &env); err == nil && (env.Host != "" || env.MAC != "") {
		return &TvConfig{
			Host:     env.Host,
			MAC:      CanonicalMAC(env.MAC),
			Name:     env.Name,
			WifiMAC:  CanonicalMAC(env.WifiMAC),
			WiredMAC: CanonicalMAC(env.WiredMAC),
		}, nil
	}

	return nil, errors.New("unrecognized tv config payload format")
}
