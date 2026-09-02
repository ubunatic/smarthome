package fritzbox

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config represents the credentials stored in ~/.config/smarthome/fritzbox.json
type Config struct {
	User string `json:"user"`
	Pass string `json:"pass"`
	Host string `json:"host,omitempty"`
}

// LoadConfig loads the FRITZ!Box configuration from the given path or the default location (~/.config/smarthome/fritzbox.json).
func LoadConfig(customPath string) (*Config, error) {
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

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing credentials from %s: %w", path, err)
	}

	if cfg.Pass == "" {
		return nil, fmt.Errorf("empty password in credentials file %s", path)
	}

	return &cfg, nil
}
