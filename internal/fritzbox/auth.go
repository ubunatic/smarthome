package fritzbox

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"golang.org/x/crypto/pbkdf2"
)

// SessionInfo models the XML structure returned by /login_sid.lua.
type SessionInfo struct {
	XMLName   xml.Name `xml:"SessionInfo"`
	SID       string   `xml:"SID"`
	Challenge string   `xml:"Challenge"`
	BlockTime int      `xml:"BlockTime"`
}

// CalculateResponse computes the challenge-response string for AVM FRITZ!OS.
func CalculateResponse(challenge, password string) (string, error) {
	if strings.HasPrefix(challenge, "2$") {
		// PBKDF2 scheme: 2$iter1$salt1$iter2$salt2
		parts := strings.Split(challenge, "$")
		if len(parts) < 5 {
			return "", fmt.Errorf("malformed PBKDF2 challenge: %q", challenge)
		}
		iter1, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("parsing iter1: %w", err)
		}
		salt1, err := hex.DecodeString(parts[2])
		if err != nil {
			return "", fmt.Errorf("decoding salt1: %w", err)
		}
		iter2, err := strconv.Atoi(parts[3])
		if err != nil {
			return "", fmt.Errorf("parsing iter2: %w", err)
		}
		salt2, err := hex.DecodeString(parts[4])
		if err != nil {
			return "", fmt.Errorf("decoding salt2: %w", err)
		}

		hash1 := pbkdf2.Key([]byte(password), salt1, iter1, 32, sha256.New)
		hash2 := pbkdf2.Key(hash1, salt2, iter2, 32, sha256.New)

		return fmt.Sprintf("%s$%s", parts[4], hex.EncodeToString(hash2)), nil
	}

	// Legacy MD5 scheme: <challenge>-<md5(challenge-password utf16le)>
	combined := fmt.Sprintf("%s-%s", challenge, password)
	utf16Units := utf16.Encode([]rune(combined))
	bytes := make([]byte, len(utf16Units)*2)
	for i, u := range utf16Units {
		bytes[i*2] = byte(u)
		bytes[i*2+1] = byte(u >> 8)
	}
	hash := md5.Sum(bytes)
	return fmt.Sprintf("%s-%s", challenge, hex.EncodeToString(hash[:])), nil
}

// Client interacts with the FRITZ!Box web session API.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	Username   string
	Password   string
	SID        string
}

// NewClient creates a new FRITZ!Box client with default timeout.
func NewClient(baseURL, username, password string) *Client {
	if baseURL == "" {
		baseURL = "http://fritz.box"
	}
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		Username: username,
		Password: password,
	}
}

// Login obtains a valid SID using the challenge-response protocol.
func (c *Client) Login() (string, error) {
	// Step 1: Request Challenge
	reqURL := fmt.Sprintf("%s/login_sid.lua?version=2", strings.TrimRight(c.BaseURL, "/"))
	resp, err := c.HTTPClient.Get(reqURL)
	if err != nil {
		return "", fmt.Errorf("requesting challenge from %s: %w", reqURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading challenge response: %w", err)
	}

	var info SessionInfo
	if err := xml.Unmarshal(body, &info); err != nil {
		return "", fmt.Errorf("parsing challenge XML: %w", err)
	}

	if info.SID != "0000000000000000" && info.SID != "" {
		c.SID = info.SID
		return info.SID, nil
	}

	// Step 2: Compute Response
	solution, err := CalculateResponse(info.Challenge, c.Password)
	if err != nil {
		return "", fmt.Errorf("calculating challenge response: %w", err)
	}

	// Step 3: Post credentials
	data := url.Values{
		"response": {solution},
	}
	if c.Username != "" {
		data.Set("username", c.Username)
	}

	loginResp, err := c.HTTPClient.PostForm(reqURL, data)
	if err != nil {
		return "", fmt.Errorf("posting login response: %w", err)
	}
	defer loginResp.Body.Close()

	loginBody, err := io.ReadAll(loginResp.Body)
	if err != nil {
		return "", fmt.Errorf("reading login response body: %w", err)
	}

	var loginInfo SessionInfo
	if err := xml.Unmarshal(loginBody, &loginInfo); err != nil {
		return "", fmt.Errorf("parsing login XML: %w", err)
	}

	if loginInfo.SID == "0000000000000000" || loginInfo.SID == "" {
		return "", fmt.Errorf("login failed: SID is zero (BlockTime: %d)", loginInfo.BlockTime)
	}

	c.SID = loginInfo.SID
	return c.SID, nil
}
