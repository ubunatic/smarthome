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

// CredentialSource is the seam between "how a Config is obtained" and "what does
// with it" (the TR-064 client). The CLI backs this with a JSON file on disk
// (FileCredentialSource, below); a future Android app can back it with a
// Keystore-backed, BiometricPrompt-unlocked store without touching callers that
// only depend on this interface. See issue 016 for the motivating research.
type CredentialSource interface {
	// Load returns the Config for the given role. An empty role means the
	// implementation's default role (for file-based sources, DefaultRole).
	Load(role string) (*Config, error)
}

// FileCredentialSource loads credentials from a JSON file, either the flat
// single-account schema ({"user":..., "pass":...}), in which case role is
// ignored, or the multi-role schema ({"admin": {...}, "smarthome": {...}, ...})
// used to hold several accounts side by side (e.g. a full-admin account and a
// least-privilege one, see issue 014) — role then selects which one to load.
type FileCredentialSource struct {
	// Path is the JSON file to read. If empty, Load resolves it to
	// ~/.config/smarthome/fritzbox.json.
	Path string
}

// Load implements CredentialSource by reading and parsing FileCredentialSource.Path
// (or the default location, see FileCredentialSource.Path).
func (s FileCredentialSource) Load(role string) (*Config, error) {
	path := s.Path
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

// LoadConfig loads the FRITZ!Box configuration for the given role from the given path
// or the default location (~/.config/smarthome/fritzbox.json). It is a thin
// backward-compatible wrapper around FileCredentialSource; see CredentialSource
// for the abstraction that lets non-file-based sources (e.g. a future Android
// biometric-unlocked store) share the same Config shape and callers.
func LoadConfig(customPath, role string) (*Config, error) {
	src := FileCredentialSource{Path: customPath}
	return src.Load(role)
}
