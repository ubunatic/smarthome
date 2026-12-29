package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Runs against a local Pebble ACME server (go install
// github.com/letsencrypt/pebble/v2/cmd/pebble@latest, run in the module
// directory with -config test/config/pebble-config.json):
//
//	PEBBLE_VA_ALWAYS_VALID=1 PEBBLE_VA_NOSLEEP=1 on the server, and
//	PEBBLE_URL=https://127.0.0.1:14000/dir
//	LEGO_CA_CERTIFICATES=<pebble module>/test/certs/pebble.minica.pem on the test
func TestIssue(t *testing.T) {
	ca := os.Getenv("PEBBLE_URL")
	if ca == "" {
		t.Skip("PEBBLE_URL not set")
	}
	var mu sync.Mutex
	var calls []string
	api := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		defer mu.Unlock()
		if len(body["value"]) != 43 { // base64url SHA-256
			t.Errorf("TXT value %q", body["value"])
		}
		calls = append(calls, strings.Join([]string{r.URL.Path, r.Header.Get("X-API-Key"), body["domain"], body["key"]}, " "))
	}))
	defer api.Close()
	ep := endpoints{ca: ca, dns: api.URL + "/"}

	cfg := config{Email: "a@example.com", Domain: "ha.example.com", APIKey: "k"}
	state, out := t.TempDir(), t.TempDir()
	issue := func() []byte {
		if err := run(context.Background(), cfg, ep, state, out); err != nil {
			t.Fatal(err)
		}
		bundle, err := os.ReadFile(filepath.Join(state, "production", "bundle.pem"))
		if err != nil {
			t.Fatal(err)
		}
		return bundle
	}
	if !bytes.Equal(issue(), issue()) {
		t.Error("second run did not reuse the certificate")
	}
	want := "/add k ha.example.com _acme-challenge.ha.example.com\n/remove k ha.example.com _acme-challenge.ha.example.com"
	if got := strings.Join(calls, "\n"); got != want {
		t.Errorf("API calls:\n%s\nwant:\n%s", got, want)
	}
	if _, err := tls.LoadX509KeyPair(filepath.Join(out, "fullchain.pem"), filepath.Join(out, "privkey.pem")); err != nil {
		t.Fatal(err)
	}

	cfg.Staging = true
	stagingOut := t.TempDir()
	if err := run(context.Background(), cfg, ep, state, stagingOut); err != nil {
		t.Fatal(err)
	}
	if files, err := os.ReadDir(stagingOut); err != nil || len(files) != 0 {
		t.Errorf("staging wrote %v, %v", files, err)
	}
}

func TestSendRejects(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("redirect was followed")
	}))
	defer target.Close()
	for _, status := range []int{http.StatusFound, http.StatusForbidden, http.StatusInternalServerError} {
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", target.URL)
			w.WriteHeader(status)
		}))
		p := provider{url: api.URL + "/", key: "k"}
		if err := p.Present(context.Background(), "ha.example.com", "", "auth"); err == nil {
			t.Errorf("status %d: no error", status)
		}
		api.Close()
	}
}

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "options.json")
	if err := os.WriteFile(path, []byte(`{"domain":" HA.Bücher.example "}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := config{Domain: "ha.xn--bcher-kva.example", PropagationSeconds: 120, Staging: true}
	if cfg != want {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}
