package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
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

func TestCurrent(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const day = 24 * time.Hour
	path := filepath.Join(t.TempDir(), "bundle.pem")
	for _, c := range []struct {
		name, domain string
		left         time.Duration // of a 90 day lifetime
		want         bool
	}{
		{"fresh", "ha.example.com", 80 * day, true},
		{"above a third", "ha.example.com", 31 * day, true},
		{"below a third", "ha.example.com", 29 * day, false},
		{"expired", "ha.example.com", -day, false},
		{"other domain", "new.example.com", 80 * day, false},
	} {
		end := time.Now().Add(c.left)
		tmpl := &x509.Certificate{
			SerialNumber: big.NewInt(1),
			DNSNames:     []string{"ha.example.com"},
			NotBefore:    end.Add(-90 * day),
			NotAfter:     end,
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
		if err != nil {
			t.Fatal(err)
		}
		if err := replace(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})); err != nil {
			t.Fatal(err)
		}
		if got := current(path, c.domain); got != c.want {
			t.Errorf("%s: current = %v, want %v", c.name, got, c.want)
		}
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

func TestReport(t *testing.T) {
	var calls []string
	var status int // answer to a restart call
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		if r.Header.Get("Authorization") != "Bearer t" {
			t.Errorf("Authorization %q", r.Header.Get("Authorization"))
		}
		if status != 0 && r.URL.Path == "/homeassistant/restart" {
			w.WriteHeader(status)
		}
	}))
	defer api.Close()
	ha := homeAssistant{url: api.URL + "/", token: "t"}
	dir := t.TempDir()
	installed, loaded := filepath.Join(dir, "fullchain.pem"), filepath.Join(dir, "loaded.pem")
	const restart, create, dismiss = "/homeassistant/restart", "/persistent_notification/create", "/persistent_notification/dismiss"
	step := func(name string, failure error, want ...string) {
		calls = nil
		ha.report(context.Background(), failure, installed, loaded)
		if !slices.Equal(calls, want) {
			t.Errorf("%s: calls %q, want %q", name, calls, want)
		}
	}
	step("nothing installed", nil, dismiss)
	if err := os.WriteFile(installed, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	step("renewal failed", errors.New("boom"), create)
	status = http.StatusInternalServerError
	step("restart fails", nil, restart, create)
	status = 0
	step("restart is retried", nil, restart)
	step("already loaded", nil, dismiss)
	if err := os.WriteFile(installed, []byte("newer"), 0o600); err != nil {
		t.Fatal(err)
	}
	status = http.StatusBadGateway // Home Assistant stopped before answering
	step("restart under way", nil, restart)
	step("not restarted again", nil, dismiss)
}

func TestNext(t *testing.T) {
	at := time.Date(0, 1, 1, 3, 0, 0, 0, time.UTC)
	day := func(d, h int) time.Time { return time.Date(2027, 1, d, h, 0, 0, 0, time.UTC) }
	for now, want := range map[time.Time]time.Time{day(1, 1): day(1, 3), day(1, 3): day(2, 3), day(1, 9): day(2, 3)} {
		if got := next(now, at); !got.Equal(want) {
			t.Errorf("next(%v) = %v, want %v", now, got, want)
		}
	}
}
