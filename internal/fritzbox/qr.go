package fritzbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/pbkdf2"
)

// DefaultAppSecret matches the shared secret compiled into the Smarthome Android app.
const DefaultAppSecret = "5bf87ba754224692a9f53bd1de90cc90d7c15db18e0b4224a68c943e73778fc1"

const (
	qrType           = "com.ubunatic.smarthome.fritz-credentials"
	qrVersion        = 1
	pbkdf2Iterations = 210_000
	keyBits          = 256
	keyBytes         = keyBits / 8
	saltBytes        = 16
	ivBytes          = 12
)

var pairingCodePattern = regexp.MustCompile(`^[0-9]{6}$`)

// ShareEnvelope defines the JSON payload encoded into the FRITZ!Box configuration QR code.
type ShareEnvelope struct {
	Type       string `json:"type"`
	Version    int    `json:"version"`
	Day        string `json:"day"`
	Salt       string `json:"salt"`
	IV         string `json:"iv"`
	Ciphertext string `json:"ciphertext"`
}

// ShareCredentials defines the serialized credentials inside the encrypted envelope.
type ShareCredentials struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// GeneratePairingCode generates a secure random 6-digit numeric PIN (000000–999999).
func GeneratePairingCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("generating random pairing code: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// ParseHostAndPort extracts host name and port from a host URL or host:port string.
// Default host is "fritz.box" and default port is 49443.
func ParseHostAndPort(rawHost string) (string, int, error) {
	rawHost = strings.TrimSpace(rawHost)
	if rawHost == "" {
		return "fritz.box", 49443, nil
	}

	if strings.Contains(rawHost, "://") {
		u, err := url.Parse(rawHost)
		if err != nil {
			return "", 0, fmt.Errorf("parsing host URL %q: %w", rawHost, err)
		}
		host := u.Hostname()
		if host == "" {
			host = "fritz.box"
		}
		portStr := u.Port()
		if portStr == "" {
			if u.Scheme == "https" {
				return host, 49443, nil
			} else if u.Scheme == "http" {
				return host, 49000, nil
			}
			return host, 49443, nil
		}
		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			return "", 0, fmt.Errorf("invalid port %q in host URL", portStr)
		}
		return host, port, nil
	}

	if strings.Contains(rawHost, ":") {
		host, portStr, err := net.SplitHostPort(rawHost)
		if err != nil {
			return "", 0, fmt.Errorf("parsing host:port %q: %w", rawHost, err)
		}
		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			return "", 0, fmt.Errorf("invalid port %q", portStr)
		}
		if host == "" {
			host = "fritz.box"
		}
		return host, port, nil
	}

	return rawHost, 49443, nil
}

// EncryptSharePayload encrypts FRITZ!Box credentials into a secure short-lived QR envelope.
func EncryptSharePayload(cfg *Config, pairingCode, appSecret string, day time.Time) (string, error) {
	if !pairingCodePattern.MatchString(pairingCode) {
		return "", errors.New("pairing code must contain exactly six digits")
	}
	if appSecret == "" {
		return "", errors.New("app secret must not be empty")
	}
	if cfg == nil {
		return "", errors.New("config is nil")
	}

	host, port, err := ParseHostAndPort(cfg.Host)
	if err != nil {
		return "", err
	}

	dayStr := day.Format("2006-01-02")

	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generating salt: %w", err)
	}

	iv := make([]byte, ivBytes)
	if _, err := rand.Read(iv); err != nil {
		return "", fmt.Errorf("generating iv: %w", err)
	}

	keyMaterial := fmt.Sprintf("%s:%s:%s", pairingCode, appSecret, dayStr)
	key := pbkdf2.Key([]byte(keyMaterial), salt, pbkdf2Iterations, keyBytes, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("creating aes cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("creating gcm cipher: %w", err)
	}

	aad := []byte(fmt.Sprintf("%s|%d|%s", qrType, qrVersion, dayStr))

	creds := ShareCredentials{
		Host:     host,
		Port:     port,
		Username: cfg.User,
		Password: cfg.Pass,
	}

	plaintext, err := json.Marshal(creds)
	if err != nil {
		return "", fmt.Errorf("serializing credentials: %w", err)
	}

	ciphertext := gcm.Seal(nil, iv, plaintext, aad)

	dayCompact := day.Format("20060102")
	return fmt.Sprintf("sh1:%s.%s.%s.%s",
		dayCompact,
		base64.RawURLEncoding.EncodeToString(salt),
		base64.RawURLEncoding.EncodeToString(iv),
		base64.RawURLEncoding.EncodeToString(ciphertext),
	), nil
}

// DecryptSharePayload decrypts and parses a FRITZ!Box QR envelope payload (supporting both sh1: and legacy JSON formats).
func DecryptSharePayload(payload, pairingCode, appSecret string, today time.Time) (*Config, error) {
	if !pairingCodePattern.MatchString(pairingCode) {
		return nil, errors.New("pairing code must contain exactly six digits")
	}
	if appSecret == "" {
		return nil, errors.New("app secret must not be empty")
	}

	cleanPayload := payload
	if strings.HasPrefix(payload, "smarthome://pair?p=") {
		cleanPayload = strings.TrimPrefix(payload, "smarthome://pair?p=")
	} else if strings.HasPrefix(payload, "smarthome://import?p=") {
		cleanPayload = strings.TrimPrefix(payload, "smarthome://import?p=")
	} else if strings.HasPrefix(payload, "smarthome://pair?payload=") {
		cleanPayload = strings.TrimPrefix(payload, "smarthome://pair?payload=")
	} else if strings.HasPrefix(payload, "smarthome://import?payload=") {
		cleanPayload = strings.TrimPrefix(payload, "smarthome://import?payload=")
	} else if strings.HasPrefix(payload, "smarthome://") {
		u, err := url.Parse(payload)
		if err == nil {
			q := u.Query()
			if p := q.Get("p"); p != "" {
				cleanPayload = p
			} else if pl := q.Get("payload"); pl != "" {
				cleanPayload = pl
			}
		}
	}

	var dayStr, saltB64, ivB64, ciphertextB64 string

	if strings.HasPrefix(cleanPayload, "sh1:") {
		parts := strings.Split(cleanPayload[4:], ".")
		if len(parts) != 4 {
			return nil, errors.New("invalid sh1 payload format")
		}
		t, err := time.Parse("20060102", parts[0])
		if err != nil {
			return nil, errors.New("invalid date in sh1 payload")
		}
		dayStr = t.Format("2006-01-02")
		saltB64 = parts[1]
		ivB64 = parts[2]
		ciphertextB64 = parts[3]
	} else {
		var envelope ShareEnvelope
		if err := json.Unmarshal([]byte(cleanPayload), &envelope); err != nil {
			return nil, fmt.Errorf("parsing QR envelope: %w", err)
		}

		if envelope.Type != qrType {
			return nil, errors.New("not a Smarthome account QR code")
		}
		if envelope.Version != qrVersion {
			return nil, errors.New("unsupported account QR version")
		}
		dayStr = envelope.Day
		saltB64 = envelope.Salt
		ivB64 = envelope.IV
		ciphertextB64 = envelope.Ciphertext
	}

	expectedDay := today.Format("2006-01-02")
	if dayStr != expectedDay {
		return nil, errors.New("this account QR code has expired")
	}

	salt, err := base64.RawURLEncoding.DecodeString(saltB64)
	if err != nil || len(salt) != saltBytes {
		return nil, errors.New("invalid salt in QR code")
	}

	iv, err := base64.RawURLEncoding.DecodeString(ivB64)
	if err != nil || len(iv) != ivBytes {
		return nil, errors.New("invalid iv in QR code")
	}

	ciphertext, err := base64.RawURLEncoding.DecodeString(ciphertextB64)
	if err != nil {
		return nil, errors.New("invalid ciphertext encoding in QR code")
	}

	keyMaterial := fmt.Sprintf("%s:%s:%s", pairingCode, appSecret, dayStr)
	key := pbkdf2.Key([]byte(keyMaterial), salt, pbkdf2Iterations, keyBytes, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("creating aes cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating gcm cipher: %w", err)
	}

	aad := []byte(fmt.Sprintf("%s|%d|%s", qrType, qrVersion, dayStr))

	plaintext, err := gcm.Open(nil, iv, ciphertext, aad)
	if err != nil {
		return nil, errors.New("the pairing code or account QR code is invalid")
	}

	var creds ShareCredentials
	if err := json.Unmarshal(plaintext, &creds); err != nil {
		return nil, fmt.Errorf("parsing decrypted credentials: %w", err)
	}

	if creds.Port < 1 || creds.Port > 65535 {
		return nil, errors.New("invalid port in credentials")
	}
	if creds.Host == "" || creds.Username == "" || creds.Password == "" {
		return nil, errors.New("incomplete credentials in QR code")
	}

	var hostURL string
	if creds.Port == 49443 || creds.Port == 443 {
		hostURL = fmt.Sprintf("https://%s:%d", creds.Host, creds.Port)
	} else {
		hostURL = fmt.Sprintf("http://%s:%d", creds.Host, creds.Port)
	}

	return &Config{
		Host: hostURL,
		User: creds.Username,
		Pass: creds.Password,
	}, nil
}
