package webos

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// KeyStore persists per-host SSAP client keys across runs so repeat calls
// skip the on-screen pairing prompt.
type KeyStore interface {
	LoadKey(host string) (string, error) // returns "" (no error) if absent
	SaveKey(host, key string) error
	ClearKey(host string) error
}

// FileKeyStore persists client keys as JSON at a single path, keyed by TV
// host. Default location: ~/.config/smarthome/example-tv-client-key.json.
type FileKeyStore struct {
	Path string
}

// DefaultKeyStorePath returns the default persistence path, honoring
// $HOME the way the ticket specifies.
func DefaultKeyStorePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "smarthome", "example-tv-client-key.json"), nil
}

func (f FileKeyStore) load() (map[string]string, error) {
	data, err := os.ReadFile(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var keys map[string]string
	if err := json.Unmarshal(data, &keys); err != nil {
		return nil, err
	}
	return keys, nil
}

// LoadKey returns the stored client key for host, or "" if none is stored
// yet (not an error — that's the expected first-run state).
func (f FileKeyStore) LoadKey(host string) (string, error) {
	keys, err := f.load()
	if err != nil {
		return "", err
	}
	return keys[host], nil
}

// SaveKey persists the client key for host, creating the containing
// directory and file if needed.
func (f FileKeyStore) SaveKey(host, key string) error {
	keys, err := f.load()
	if err != nil {
		return err
	}
	keys[host] = key
	data, err := json.MarshalIndent(keys, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.Path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(f.Path, data, 0o600)
}

// ClearKey removes the persisted client key for host.
func (f FileKeyStore) ClearKey(host string) error {
	keys, err := f.load()
	if err != nil {
		return err
	}
	delete(keys, host)
	data, err := json.MarshalIndent(keys, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(f.Path, data, 0o600)
}
