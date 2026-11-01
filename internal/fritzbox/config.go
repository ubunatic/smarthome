package fritzbox

import (
	"encoding/json"
	"errors"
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
	path, err := resolveConfigPath(s.Path)
	if err != nil {
		return nil, err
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

// ErrCredentialsExist reports that SaveConfig would replace stored credentials
// and the caller did not allow that.
var ErrCredentialsExist = errors.New("credentials already exist")

// SaveConfig stores cfg under role in the credentials file and returns the path
// written. Other roles in the file are kept. A flat single-account file is first
// converted to the multi-role schema, with its account moved to DefaultRole,
// because Load would otherwise ignore role and keep returning the flat account.
// Existing credentials for role are replaced only if overwrite is true; otherwise
// the error wraps ErrCredentialsExist. A file that cannot be parsed is left alone.
func SaveConfig(customPath, role string, cfg *Config, overwrite bool) (string, error) {
	if cfg == nil {
		return "", errors.New("config is nil")
	}
	if role == "" {
		role = DefaultRole
	}
	path, err := resolveConfigPath(customPath)
	if err != nil {
		return "", err
	}
	// Write through a symlink (e.g. a dotfiles link) instead of replacing it.
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}

	roles := map[string]json.RawMessage{}
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		var flat Config
		if err := json.Unmarshal(data, &flat); err != nil {
			return "", fmt.Errorf("parsing credentials from %s: %w", path, err)
		}
		if flat.Pass != "" {
			roles[DefaultRole] = json.RawMessage(data)
		} else if err := json.Unmarshal(data, &roles); err != nil {
			return "", fmt.Errorf("parsing credentials from %s: %w", path, err)
		}
	case !errors.Is(err, os.ErrNotExist):
		return "", fmt.Errorf("reading credentials from %s: %w", path, err)
	}

	if _, exists := roles[role]; exists && !overwrite {
		return "", fmt.Errorf("%w: role %q in %s", ErrCredentialsExist, role, path)
	}
	entry, err := json.Marshal(cfg)
	if err != nil {
		return "", fmt.Errorf("serializing credentials: %w", err)
	}
	roles[role] = entry

	out, err := json.MarshalIndent(roles, "", "  ")
	if err != nil {
		return "", fmt.Errorf("serializing credentials: %w", err)
	}
	if err := writeFileAtomic(path, append(out, '\n')); err != nil {
		return "", fmt.Errorf("writing credentials to %s: %w", path, err)
	}
	return path, nil
}

// resolveConfigPath returns customPath or, if empty, the default credentials file.
func resolveConfigPath(customPath string) (string, error) {
	if customPath != "" {
		return customPath, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolving home directory: %w", err)
	}
	return filepath.Join(home, ".config", "smarthome", "fritzbox.json"), nil
}

// writeFileAtomic replaces path with an owner-only file (mode 0600), so a failed
// write cannot leave truncated credentials behind.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".fritzbox-*.tmp") // CreateTemp uses mode 0600.
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
