package fritzbox

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config represents one set of credentials from ~/.config/smarthome/fritzbox.json
type Config struct {
	User string `json:"user"`
	Pass string `json:"pass"`
	Host string `json:"host,omitempty"`
}

// DefaultRole is the role used when the caller does not request a specific one.
// It matches the flat single-account schema's implicit role for backward compatibility.
const DefaultRole = "admin"

// LoadConfig loads the FRITZ!Box configuration for the given role from the given path
// or the default location (~/.config/smarthome/fritzbox.json). The file may be either
// the flat single-account schema ({"user":..., "pass":...}), in which case role is
// ignored, or a multi-role schema ({"admin": {...}, "smarthome": {...}, ...}) used to
// hold several accounts side by side (e.g. a full-admin account and a least-privilege
// one, see issue 014) — role then selects which one to load.
func LoadConfig(customPath, role string) (*Config, error) {
	path := customPath
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("resolving home directory: %w", err)
		}
		path = filepath.Join(home, ".config", "smarthome", "fritzbox.json")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading credentials from %s: %w", path, err)
	}

	var flat Config
	if err := json.Unmarshal(data, &flat); err != nil {
		return nil, fmt.Errorf("parsing credentials from %s: %w", path, err)
	}
	if flat.Pass != "" {
		return &flat, nil
	}

	var byRole map[string]Config
	if err := json.Unmarshal(data, &byRole); err != nil {
		return nil, fmt.Errorf("parsing credentials from %s: %w", path, err)
	}
	if role == "" {
		role = DefaultRole
	}
	cfg, ok := byRole[role]
	if !ok || cfg.Pass == "" {
		return nil, fmt.Errorf("no credentials for role %q in %s", role, path)
	}

	return &cfg, nil
}
