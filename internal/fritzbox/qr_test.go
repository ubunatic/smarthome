package fritzbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/pbkdf2"
)

func TestGeneratePairingCode(t *testing.T) {
	for i := 0; i < 10; i++ {
		code, err := GeneratePairingCode()
		if err != nil {
			t.Fatalf("GeneratePairingCode failed: %v", err)
		}
		if len(code) != 6 {
			t.Errorf("GeneratePairingCode() length = %d, want 6", len(code))
		}
		if !pairingCodePattern.MatchString(code) {
			t.Errorf("GeneratePairingCode() = %q does not match 6-digit regex", code)
		}
	}
}

func TestParseHostAndPort(t *testing.T) {
	tests := []struct {
		input    string
		wantHost string
		wantPort int
		wantErr  bool
	}{
		{"", "fritz.box", 49443, false},
		{"https://fritz.box:49443", "fritz.box", 49443, false},
		{"http://192.0.2.1:49000", "192.0.2.1", 49000, false},
		{"https://192.0.2.1", "192.0.2.1", 49443, false},
		{"http://192.0.2.1", "192.0.2.1", 49000, false},
		{"192.0.2.1:49443", "192.0.2.1", 49443, false},
		{"fritz.box", "fritz.box", 49443, false},
		{"fritz.box:99999", "", 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			host, port, err := ParseHostAndPort(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ParseHostAndPort(%q) err = %v, wantErr = %v", tc.input, err, tc.wantErr)
			}
			if !tc.wantErr {
				if host != tc.wantHost {
					t.Errorf("host = %q, want %q", host, tc.wantHost)
				}
				if port != tc.wantPort {
					t.Errorf("port = %d, want %d", port, tc.wantPort)
				}
			}
		})
	}
}

func TestSharePayloadRoundTrip(t *testing.T) {
	cfg := &Config{
		Host: "https://fritz.box:49443",
		User: "household-user",
		Pass: "correct horse battery staple",
	}
	pin := "042731"
	appSecret := "test-only-app-secret"
	day := time.Date(2026, 9, 3, 12, 0, 0, 0, time.UTC)

	payload, err := EncryptSharePayload(cfg, pin, appSecret, day)
	if err != nil {
		t.Fatalf("EncryptSharePayload failed: %v", err)
	}

	if payload == "" {
		t.Fatal("EncryptSharePayload returned empty string")
	}

	if !strings.HasPrefix(payload, "sh1:20260903.") {
		t.Fatalf("EncryptSharePayload returned %q, want prefix sh1:20260903.", payload)
	}

	// Payload must not leak plaintext credentials
	if bytesContains(payload, cfg.User) || bytesContains(payload, cfg.Pass) {
		t.Fatal("Encrypted payload contains plaintext credentials!")
	}

	decrypted, err := DecryptSharePayload(payload, pin, appSecret, day)
	if err != nil {
		t.Fatalf("DecryptSharePayload failed: %v", err)
	}

	if decrypted.User != cfg.User {
		t.Errorf("decrypted user = %q, want %q", decrypted.User, cfg.User)
	}
	if decrypted.Pass != cfg.Pass {
		t.Errorf("decrypted pass = %q, want %q", decrypted.Pass, cfg.Pass)
	}
	if decrypted.Host != cfg.Host {
		t.Errorf("decrypted host = %q, want %q", decrypted.Host, cfg.Host)
	}

	// Deep link URI support (smarthome://pair?p=... and smarthome://import?payload=...)
	deepLinkPair := fmt.Sprintf("smarthome://pair?p=%s", payload)
	decryptedPair, err := DecryptSharePayload(deepLinkPair, pin, appSecret, day)
	if err != nil {
		t.Fatalf("DecryptSharePayload failed for smarthome://pair: %v", err)
	}
	if decryptedPair.User != cfg.User || decryptedPair.Pass != cfg.Pass || decryptedPair.Host != cfg.Host {
		t.Errorf("decrypted deepLinkPair mismatch: %+v", decryptedPair)
	}

	deepLinkImport := fmt.Sprintf("smarthome://import?payload=%s", payload)
	decryptedImport, err := DecryptSharePayload(deepLinkImport, pin, appSecret, day)
	if err != nil {
		t.Fatalf("DecryptSharePayload failed for smarthome://import: %v", err)
	}
	if decryptedImport.User != cfg.User || decryptedImport.Pass != cfg.Pass || decryptedImport.Host != cfg.Host {
		t.Errorf("decrypted deepLinkImport mismatch: %+v", decryptedImport)
	}
}

func TestLegacyJSONCompatibility(t *testing.T) {
	cfg := &Config{
		Host: "https://fritz.box:49443",
		User: "household-user",
		Pass: "correct horse battery staple",
	}
	pin := "042731"
	appSecret := "test-only-app-secret"
	day := time.Date(2026, 9, 3, 12, 0, 0, 0, time.UTC)
	dayStr := day.Format("2006-01-02")

	// Manually construct legacy JSON envelope
	salt := make([]byte, saltBytes)
	iv := make([]byte, ivBytes)
	keyMaterial := fmt.Sprintf("%s:%s:%s", pin, appSecret, dayStr)
	key := pbkdf2.Key([]byte(keyMaterial), salt, pbkdf2Iterations, keyBytes, sha256.New)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatalf("aes cipher error: %v", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatalf("gcm cipher error: %v", err)
	}
	aad := []byte(fmt.Sprintf("%s|%d|%s", qrType, qrVersion, dayStr))
	creds := ShareCredentials{
		Host:     "fritz.box",
		Port:     49443,
		Username: cfg.User,
		Password: cfg.Pass,
	}
	plaintext, _ := json.Marshal(creds)
	ciphertext := gcm.Seal(nil, iv, plaintext, aad)

	legacyEnvelope := ShareEnvelope{
		Type:       qrType,
		Version:    qrVersion,
		Day:        dayStr,
		Salt:       base64.RawURLEncoding.EncodeToString(salt),
		IV:         base64.RawURLEncoding.EncodeToString(iv),
		Ciphertext: base64.RawURLEncoding.EncodeToString(ciphertext),
	}
	legacyJSON, err := json.Marshal(legacyEnvelope)
	if err != nil {
		t.Fatalf("json marshal error: %v", err)
	}

	decrypted, err := DecryptSharePayload(string(legacyJSON), pin, appSecret, day)
	if err != nil {
		t.Fatalf("DecryptSharePayload failed for legacy JSON: %v", err)
	}
	if decrypted.User != cfg.User || decrypted.Pass != cfg.Pass || decrypted.Host != cfg.Host {
		t.Errorf("decrypted credentials mismatch from legacy JSON: %+v", decrypted)
	}
}

func TestSharePayloadRejections(t *testing.T) {
	cfg := &Config{
		Host: "https://fritz.box:49443",
		User: "admin",
		Pass: "secret",
	}
	pin := "123456"
	appSecret := "test-secret"
	day := time.Date(2026, 9, 4, 10, 0, 0, 0, time.UTC)

	payload, err := EncryptSharePayload(cfg, pin, appSecret, day)
	if err != nil {
		t.Fatalf("EncryptSharePayload failed: %v", err)
	}

	// Wrong PIN
	if _, err := DecryptSharePayload(payload, "654321", appSecret, day); err == nil {
		t.Error("expected error for wrong PIN, got nil")
	}

	// Wrong Secret
	if _, err := DecryptSharePayload(payload, pin, "wrong-secret", day); err == nil {
		t.Error("expected error for wrong secret, got nil")
	}

	// Expired Day
	nextDay := day.AddDate(0, 0, 1)
	if _, err := DecryptSharePayload(payload, pin, appSecret, nextDay); err == nil {
		t.Error("expected error for expired day, got nil")
	}

	// Tampered ciphertext in sh1
	parts := strings.Split(payload, ".")
	tamperedCiphertext := parts[0] + "." + parts[1] + "." + parts[2] + ".AAAA" + parts[3][4:]
	if _, err := DecryptSharePayload(tamperedCiphertext, pin, appSecret, day); err == nil {
		t.Error("expected error for tampered ciphertext, got nil")
	}

	// Malformed sh1 payload
	if _, err := DecryptSharePayload("sh1:badformat", pin, appSecret, day); err == nil {
		t.Error("expected error for malformed sh1 payload, got nil")
	}
}

func bytesContains(s, sub string) bool {
	return len(sub) > 0 && len(s) >= len(sub) && (s == sub || stringContains(s, sub))
}

func stringContains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
