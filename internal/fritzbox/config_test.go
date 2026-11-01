package fritzbox

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveConfig(t *testing.T) {
	imported := &Config{User: "new", Pass: "newpass", Host: "https://fritz.box:49443"}

	writeFile := func(t *testing.T, content string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "fritzbox.json")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	wantPass := func(t *testing.T, path, role, want string) {
		t.Helper()
		cfg, err := LoadConfig(path, role)
		if err != nil {
			t.Fatalf("LoadConfig(%q): %v", role, err)
		}
		if cfg.Pass != want {
			t.Errorf("role %q pass = %q, want %q", role, cfg.Pass, want)
		}
	}

	t.Run("keeps other roles and tightens mode", func(t *testing.T) {
		path := writeFile(t, `{"admin":{"user":"a","pass":"adminpass"}}`)
		if _, err := SaveConfig(path, "smarthome", imported, false); err != nil {
			t.Fatal(err)
		}
		wantPass(t, path, "admin", "adminpass")
		wantPass(t, path, "smarthome", "newpass")
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("mode = %o, want 600", info.Mode().Perm())
		}
	})

	t.Run("converts flat file when adding a role", func(t *testing.T) {
		path := writeFile(t, `{"user":"a","pass":"flatpass"}`)
		if _, err := SaveConfig(path, "smarthome", imported, false); err != nil {
			t.Fatal(err)
		}
		wantPass(t, path, DefaultRole, "flatpass")
		wantPass(t, path, "smarthome", "newpass")
	})

	t.Run("flat file counts as default role", func(t *testing.T) {
		path := writeFile(t, `{"user":"a","pass":"flatpass"}`)
		if _, err := SaveConfig(path, DefaultRole, imported, false); !errors.Is(err, ErrCredentialsExist) {
			t.Fatalf("err = %v, want ErrCredentialsExist", err)
		}
		wantPass(t, path, DefaultRole, "flatpass")
		if _, err := SaveConfig(path, DefaultRole, imported, true); err != nil {
			t.Fatal(err)
		}
		wantPass(t, path, DefaultRole, "newpass")
	})

	t.Run("leaves unparsable file alone", func(t *testing.T) {
		path := writeFile(t, `not json`)
		if _, err := SaveConfig(path, DefaultRole, imported, true); err == nil {
			t.Fatal("expected parse error")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "not json" {
			t.Errorf("file changed to %q", data)
		}
	})

	t.Run("writes through symlink", func(t *testing.T) {
		target := writeFile(t, `{"admin":{"user":"a","pass":"adminpass"}}`)
		link := filepath.Join(t.TempDir(), "link.json")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		if _, err := SaveConfig(link, "smarthome", imported, false); err != nil {
			t.Fatal(err)
		}
		info, err := os.Lstat(link)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Error("symlink was replaced")
		}
		wantPass(t, target, "smarthome", "newpass")
	})
}
