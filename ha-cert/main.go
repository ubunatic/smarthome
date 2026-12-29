// Command ha-cert gets or renews a Let's Encrypt certificate using the
// IP-Projects ACME DNS API and installs it, once or daily.
package main

import (
	"bytes"
	"context"
	"crypto"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // the image has no time zone database

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/lego"
	"github.com/go-acme/lego/v5/registration"
	"github.com/spf13/cobra"
	"golang.org/x/net/idna"
)

const ipProjectsAPI = "https://api.ip-projects.de/v1/dns/acme/"

type config struct {
	Email              string `json:"email"`
	Domain             string `json:"domain"`
	APIKey             string `json:"acme_api_key"`
	PropagationSeconds int    `json:"propagation_seconds"`
	Staging            bool   `json:"staging"`
}

// client does not follow redirects, which would forward the API key and turn
// the POST into a GET.
func client() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

// provider creates and removes the challenge TXT record.
type provider struct{ url, key string }

func (p provider) Present(ctx context.Context, domain, _, keyAuth string) error {
	return p.send(ctx, "add", domain, keyAuth)
}

func (p provider) CleanUp(ctx context.Context, domain, _, keyAuth string) error {
	return p.send(ctx, "remove", domain, keyAuth)
}

func (p provider) send(ctx context.Context, action, domain, keyAuth string) error {
	info := dns01.GetChallengeInfo(ctx, domain, keyAuth)
	body, err := json.Marshal(map[string]string{
		"domain": domain,
		"key":    strings.TrimSuffix(info.FQDN, "."),
		"value":  info.Value,
	})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url+action, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", p.key)
	res, err := client().Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusForbidden:
		return errors.New("IP-Projects API: invalid API key, or no access to domain")
	case res.StatusCode < 200 || res.StatusCode > 299:
		return fmt.Errorf("IP-Projects API %s: %s", action, res.Status)
	}
	return nil
}

type user struct {
	email   string
	key     crypto.Signer
	account *acme.ExtendedAccount
}

func (u *user) GetEmail() string                       { return u.email }
func (u *user) GetPrivateKey() crypto.Signer           { return u.key }
func (u *user) GetRegistration() *acme.ExtendedAccount { return u.account }

func accountKey(path string) (crypto.Signer, error) {
	data, err := os.ReadFile(path)
	if err == nil {
		return certcrypto.ParsePEMPrivateKey(data)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	key, err := certcrypto.GeneratePrivateKey(certcrypto.EC256)
	if err != nil {
		return nil, err
	}
	return key, replace(path, certcrypto.PEMEncode(key))
}

// current reports whether the stored certificate covers domain and has more
// than a third of its lifetime left.
func current(path, domain string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	cert, err := certcrypto.ParsePEMCertificate(data)
	if err != nil {
		return false
	}
	return slices.Contains(cert.DNSNames, domain) &&
		time.Until(cert.NotAfter) > cert.NotAfter.Sub(cert.NotBefore)/3
}

// replace writes a file through a temporary one, so readers never see half of it.
func replace(path string, data []byte) error {
	f, err := os.OpenFile(path+".new", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	// Sync before the rename, so a power cut cannot leave an empty file.
	if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// endpoints are the services ha-cert talks to; tests point them elsewhere.
type endpoints struct{ ca, dns string }

func obtain(ctx context.Context, cfg config, ep endpoints, dir string) error {
	key, err := accountKey(filepath.Join(dir, "account.key"))
	if err != nil {
		return fmt.Errorf("account key: %w", err)
	}
	u := &user{email: cfg.Email, key: key}
	legoCfg := lego.NewConfig(u)
	legoCfg.CADirURL = ep.ca
	client, err := lego.NewClient(legoCfg)
	if err != nil {
		return err
	}
	// Returns the existing account if the key is already registered.
	u.account, err = client.Registration.Register(ctx, registration.RegisterOptions{TermsOfServiceAgreed: true})
	if err != nil {
		return fmt.Errorf("register: %w", err)
	}
	// Wait a fixed time instead of querying DNS, which split DNS can confuse.
	wait := time.Duration(cfg.PropagationSeconds) * time.Second
	if err := client.Challenge.SetDNS01Provider(provider{url: ep.dns, key: cfg.APIKey}, dns01.PropagationWait(wait, true)); err != nil {
		return err
	}
	res, err := client.Certificate.Obtain(ctx, certificate.ObtainRequest{
		Domains: []string{cfg.Domain},
		KeyType: certcrypto.EC256,
		Bundle:  true,
	})
	if err != nil {
		return fmt.Errorf("obtain: %w", err)
	}
	// One file for both, so key and certificate cannot get out of step.
	return replace(filepath.Join(dir, "bundle.pem"), append(append([]byte{}, res.Certificate...), res.PrivateKey...))
}

// install copies the certificate chain and key from the bundle to out.
func install(bundle, out string) error {
	data, err := os.ReadFile(bundle)
	if err != nil {
		return err
	}
	var chain, key []byte
	for block, rest := pem.Decode(data); block != nil; block, rest = pem.Decode(rest) {
		if block.Type == "CERTIFICATE" {
			chain = append(chain, pem.EncodeToMemory(block)...)
		} else {
			key = pem.EncodeToMemory(block)
		}
	}
	if chain == nil || key == nil {
		return fmt.Errorf("incomplete bundle %s", bundle)
	}
	keyPath, chainPath := filepath.Join(out, "privkey.pem"), filepath.Join(out, "fullchain.pem")
	if holds(keyPath, key) && holds(chainPath, chain) {
		return nil
	}
	if err := replace(keyPath, key); err != nil {
		return err
	}
	return replace(chainPath, chain)
}

// holds reports whether the file has exactly this content.
func holds(path string, data []byte) bool {
	old, err := os.ReadFile(path)
	return err == nil && bytes.Equal(old, data)
}

func run(ctx context.Context, cfg config, ep endpoints, state, out string) error {
	if cfg.Email == "" || cfg.Domain == "" || cfg.APIKey == "" {
		return errors.New("set email, domain and acme_api_key in the configuration")
	}
	// Separate state, so a staging certificate is never kept as the real one.
	env := "production"
	if cfg.Staging {
		env = "staging"
	}
	dir := filepath.Join(state, env)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	bundle := filepath.Join(dir, "bundle.pem")
	if current(bundle, cfg.Domain) {
		log.Print("Certificate is not due for renewal.")
	} else if err := obtain(ctx, cfg, ep, dir); err != nil {
		return err
	}
	if cfg.Staging {
		log.Printf("Staging test succeeded. %s was not changed. Set staging to false.", out)
		return nil
	}
	if err := install(bundle, out); err != nil {
		return err
	}
	log.Printf("Certificate installed in %s.", out)
	return nil
}

// load reads the configuration; staging stays on unless it is set to false.
func load(path string) (config, error) {
	cfg := config{PropagationSeconds: 120, Staging: true}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("%s: %w", path, err)
	}
	// Certificates name hosts in lowercase ASCII; match that form.
	if cfg.Domain, err = idna.Lookup.ToASCII(strings.TrimSpace(cfg.Domain)); err != nil {
		return cfg, fmt.Errorf("%s: domain: %w", path, err)
	}
	return cfg, nil
}

func command() *cobra.Command {
	var path, state, out, at string
	cmd := &cobra.Command{
		Use:          "ha-cert",
		Short:        "Get or renew a certificate using the IP-Projects ACME DNS API",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			once := func() error {
				cfg, err := load(path)
				if err != nil {
					return err
				}
				ep := endpoints{ca: lego.DirectoryURLLetsEncrypt, dns: ipProjectsAPI}
				if cfg.Staging {
					ep.ca = lego.DirectoryURLLetsEncryptStaging
				}
				ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Minute)
				defer cancel()
				return run(ctx, cfg, ep, state, out)
			}
			if at == "" {
				return once()
			}
			clock, err := time.Parse("15:04", at)
			if err != nil {
				return fmt.Errorf("--daily: %w", err)
			}
			ha := homeAssistant{url: supervisorServices, token: os.Getenv("SUPERVISOR_TOKEN")}
			daily(cmd.Context(), clock, func() {
				ha.report(cmd.Context(), once(), filepath.Join(out, "fullchain.pem"), filepath.Join(state, "loaded.pem"))
			})
			return nil
		},
	}
	cmd.Flags().StringVar(&path, "config", "/data/options.json", "JSON configuration file")
	cmd.Flags().StringVar(&state, "state", "/data", "directory for the account key and certificates")
	cmd.Flags().StringVar(&out, "out", "/ssl", "directory for fullchain.pem and privkey.pem")
	cmd.Flags().StringVar(&at, "daily", "", "keep running and check every day at this time (HH:MM)")
	return cmd
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := command().ExecuteContext(ctx); err != nil {
		stop()
		os.Exit(1)
	}
}
