package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ubunatic/smarthome/internal/fritzbox"
)

const importTestPIN = "123456"

func importTestPayload(t *testing.T) string {
	t.Helper()
	cfg := &fritzbox.Config{User: "phoneuser", Pass: "phonepass", Host: "https://192.0.2.1:49443"}
	payload, err := fritzbox.EncryptSharePayload(cfg, importTestPIN, fritzbox.DefaultAppSecret, time.Now())
	if err != nil {
		t.Fatalf("EncryptSharePayload: %v", err)
	}
	return payload
}

func runImport(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	cmd := NewRootCmd()
	out := new(bytes.Buffer)
	cmd.SetOut(out)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func assertImported(t *testing.T, path, role string) {
	t.Helper()
	cfg, err := fritzbox.LoadConfig(path, role)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.User != "phoneuser" || cfg.Pass != "phonepass" || cfg.Host != "https://192.0.2.1:49443" {
		t.Errorf("stored config = %+v", cfg)
	}
}

func TestFritzboxImport(t *testing.T) {
	payload := importTestPayload(t)

	t.Run("payload argument and PIN flag", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "nested", "fritzbox.json")
		out, err := runImport(t, "", "fritzbox", "--config", path, "import", "--pin", importTestPIN, payload)
		if err != nil {
			t.Fatalf("import: %v", err)
		}
		if strings.Contains(out, "phonepass") {
			t.Errorf("output leaks the password: %s", out)
		}
		assertImported(t, path, fritzbox.DefaultRole)
	})

	t.Run("payload and PIN from stdin, deep link", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "fritzbox.json")
		stdin := "smarthome://pair?p=" + payload + "\n" + importTestPIN
		if _, err := runImport(t, stdin, "fritz", "--config", path, "--role", "smarthome", "import"); err != nil {
			t.Fatalf("import: %v", err)
		}
		assertImported(t, path, "smarthome")
	})

	t.Run("wrong PIN stores nothing", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "fritzbox.json")
		if _, err := runImport(t, "", "fritzbox", "--config", path, "import", "--pin", "000000", payload); err == nil {
			t.Fatal("expected error for wrong PIN")
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("credentials file exists after failed import: %v", err)
		}
	})

	t.Run("existing role needs force", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "fritzbox.json")
		args := []string{"fritzbox", "--config", path, "import", "--pin", importTestPIN, payload}
		if _, err := runImport(t, "", args...); err != nil {
			t.Fatalf("first import: %v", err)
		}
		if _, err := runImport(t, "", args...); !errors.Is(err, fritzbox.ErrCredentialsExist) {
			t.Fatalf("second import err = %v, want ErrCredentialsExist", err)
		}
		if _, err := runImport(t, "", append(args, "--force")...); err != nil {
			t.Fatalf("forced import: %v", err)
		}
	})
}
