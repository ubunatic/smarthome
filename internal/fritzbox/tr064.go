package fritzbox

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "http://fritz.box:49000"
	hostFilterURN  = "urn:dslforum-org:service:X_AVM-DE_HostFilter:1"
	hostFilterPath = "/upnp/control/x_hostfilter"
	hostsURN       = "urn:dslforum-org:service:Hosts:1"
	hostsPath      = "/upnp/control/hosts"
)

// DeviceHostEntry holds host network information from the Hosts:1 service.
type DeviceHostEntry struct {
	IPAddress         string
	MACAddress        string
	HostName          string
	InterfaceType     string
	Active            bool
	LeaseTimeRemaining int
}

// HostEntry holds information about a host's filter profile and time budget.
type HostEntry struct {
	HostName         string
	FilterProfileID  string
	TimeUsed         int
	TimeMax          int
	TicketsInAdvance int
	TicketValid      int
	IsTimeShared     bool
	WANAccess        string
}

// TicketResult holds the updated ticket and time budget status after extending time.
type TicketResult struct {
	TimeUsed         int
	TimeMax          int
	TicketsInAdvance int
	TicketValid      int
}

// TR064Client provides an interface to execute TR-064 SOAP actions on a FRITZ!Box.
type TR064Client struct {
	BaseURL    string
	Username   string
	Password   string
	HTTPClient *http.Client
}

// NewTR064Client creates a new TR064Client.
func NewTR064Client(baseURL, username, password string) *TR064Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // FRITZ!Box uses a self-signed cert on port 49443
	}
	return &TR064Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		Username:   username,
		Password:   password,
		HTTPClient: &http.Client{Transport: tr, Timeout: 10 * time.Second},
	}
}

// SOAP envelope structures for requests and responses.

type soapEnvelope struct {
	XMLName  xml.Name `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Encoding string   `xml:"http://schemas.xmlsoap.org/soap/envelope/ encodingStyle,attr"`
	Body     soapBody `xml:"Body"`
}

type soapBody struct {
	Content any `xml:",any"`
}

type getHostEntryByIPRequest struct {
	XMLName        xml.Name `xml:"urn:dslforum-org:service:X_AVM-DE_HostFilter:1 GetHostEntryByIP"`
	NewIPv4Address string   `xml:"NewIPv4Address"`
}

type getHostEntryByIPResponseBody struct {
	XMLName             xml.Name                  `xml:"Envelope"`
	GetHostEntryByIPRes getHostEntryByIPResponse `xml:"Body>GetHostEntryByIPResponse"`
}

type getHostEntryByIPResponse struct {
	NewHostName         string `xml:"NewHostName"`
	NewFilterProfileID  string `xml:"NewFilterProfileID"`
	NewTimeUsed         int    `xml:"NewTimeUsed"`
	NewTimeMax          int    `xml:"NewTimeMax"`
	NewTicketsInAdvance int    `xml:"NewTicketsInAdvance"`
	NewTicketValid      int    `xml:"NewTicketValid"`
	NewIsTimeShared     int    `xml:"NewIsTimeShared"`
	NewWANAccess        string `xml:"NewWANAccess"`
}

type addTicketTimeToHostEntryByIPRequest struct {
	XMLName        xml.Name `xml:"urn:dslforum-org:service:X_AVM-DE_HostFilter:1 AddTicketTimeToHostEntryByIP"`
	NewIPv4Address string   `xml:"NewIPv4Address"`
}

type addTicketTimeToHostEntryByIPResponseBody struct {
	XMLName                         xml.Name                             `xml:"Envelope"`
	AddTicketTimeToHostEntryByIPRes addTicketTimeToHostEntryByIPResponse `xml:"Body>AddTicketTimeToHostEntryByIPResponse"`
}

type addTicketTimeToHostEntryByIPResponse struct {
	NewTimeUsed         int `xml:"NewTimeUsed"`
	NewTimeMax          int `xml:"NewTimeMax"`
	NewTicketsInAdvance int `xml:"NewTicketsInAdvance"`
	NewTicketValid      int `xml:"NewTicketValid"`
}

type disallowWANAccessByIPRequest struct {
	XMLName        xml.Name `xml:"urn:dslforum-org:service:X_AVM-DE_HostFilter:1 DisallowWANAccessByIP"`
	NewIPv4Address string   `xml:"NewIPv4Address"`
	NewDisallow    int      `xml:"NewDisallow"`
}

type getWANAccessByIPRequest struct {
	XMLName        xml.Name `xml:"urn:dslforum-org:service:X_AVM-DE_HostFilter:1 GetWANAccessByIP"`
	NewIPv4Address string   `xml:"NewIPv4Address"`
}

type getWANAccessByIPResponseBody struct {
	XMLName            xml.Name                 `xml:"Envelope"`
	GetWANAccessByIPRes getWANAccessByIPResponse `xml:"Body>GetWANAccessByIPResponse"`
}

type getWANAccessByIPResponse struct {
	NewDisallow  int    `xml:"NewDisallow"`
	NewWANAccess string `xml:"NewWANAccess"`
}

type getSpecificHostEntryByMACRequest struct {
	XMLName           xml.Name `xml:"urn:dslforum-org:service:Hosts:1 GetSpecificHostEntry"`
	NewMACAddress     string   `xml:"NewMACAddress"`
}

type getSpecificHostEntryByMACResponseBody struct {
	XMLName                      xml.Name                           `xml:"Envelope"`
	GetSpecificHostEntryResponse getSpecificHostEntryByMACResponse `xml:"Body>GetSpecificHostEntryResponse"`
}

type getSpecificHostEntryByMACResponse struct {
	NewIPAddress          string `xml:"NewIPAddress"`
	NewAddressSource      string `xml:"NewAddressSource"`
	NewLeaseTimeRemaining int    `xml:"NewLeaseTimeRemaining"`
	NewMACAddress         string `xml:"NewMACAddress"`
	NewHostName           string `xml:"NewHostName"`
	NewInterfaceType      string `xml:"NewInterfaceType"`
	NewActive             int    `xml:"NewActive"`
}

type wakeOnLANByMACAddressRequest struct {
	XMLName       xml.Name `xml:"urn:dslforum-org:service:Hosts:1 X_AVM-DE_WakeOnLANByMACAddress"`
	NewMACAddress string   `xml:"NewMACAddress"`
}

// DisallowWANAccessByIP blocks (disallow=true) or unblocks (disallow=false) internet access for an IP.
func (c *TR064Client) DisallowWANAccessByIP(ctx context.Context, ip string, disallow bool) error {
	disallowVal := 0
	if disallow {
		disallowVal = 1
	}
	reqBody := disallowWANAccessByIPRequest{
		NewIPv4Address: ip,
		NewDisallow:    disallowVal,
	}
	_, err := c.doSOAP(ctx, hostFilterPath, hostFilterURN, "DisallowWANAccessByIP", reqBody)
	if err != nil {
		return fmt.Errorf("DisallowWANAccessByIP: %w", err)
	}
	return nil
}

// GetWANAccessByIP queries whether WAN access is disallowed and current WAN access state for an IP.
func (c *TR064Client) GetWANAccessByIP(ctx context.Context, ip string) (bool, string, error) {
	reqBody := getWANAccessByIPRequest{NewIPv4Address: ip}
	respData, err := c.doSOAP(ctx, hostFilterPath, hostFilterURN, "GetWANAccessByIP", reqBody)
	if err != nil {
		return false, "", fmt.Errorf("GetWANAccessByIP: %w", err)
	}

	var parsed getWANAccessByIPResponseBody
	if err := xml.Unmarshal(respData, &parsed); err != nil {
		return false, "", fmt.Errorf("parsing GetWANAccessByIPResponse: %w", err)
	}

	r := parsed.GetWANAccessByIPRes
	return r.NewDisallow != 0, r.NewWANAccess, nil
}

// GetHostEntryByIP queries current filter and time budget status for an IP.
func (c *TR064Client) GetHostEntryByIP(ctx context.Context, ip string) (*HostEntry, error) {
	reqBody := getHostEntryByIPRequest{NewIPv4Address: ip}
	respData, err := c.doSOAP(ctx, hostFilterPath, hostFilterURN, "GetHostEntryByIP", reqBody)
	if err != nil {
		return nil, fmt.Errorf("GetHostEntryByIP: %w", err)
	}

	var parsed getHostEntryByIPResponseBody
	if err := xml.Unmarshal(respData, &parsed); err != nil {
		return nil, fmt.Errorf("parsing GetHostEntryByIPResponse: %w", err)
	}

	r := parsed.GetHostEntryByIPRes
	return &HostEntry{
		HostName:         r.NewHostName,
		FilterProfileID:  r.NewFilterProfileID,
		TimeUsed:         r.NewTimeUsed,
		TimeMax:          r.NewTimeMax,
		TicketsInAdvance: r.NewTicketsInAdvance,
		TicketValid:      r.NewTicketValid,
		IsTimeShared:     r.NewIsTimeShared != 0,
		WANAccess:        r.NewWANAccess,
	}, nil
}

// GetSpecificHostEntryByMAC queries host information (IP, hostname, active status) by MAC address.
func (c *TR064Client) GetSpecificHostEntryByMAC(ctx context.Context, mac string) (*DeviceHostEntry, error) {
	reqBody := getSpecificHostEntryByMACRequest{NewMACAddress: mac}
	respData, err := c.doSOAP(ctx, hostsPath, hostsURN, "GetSpecificHostEntry", reqBody)
	if err != nil {
		return nil, fmt.Errorf("GetSpecificHostEntry: %w", err)
	}

	var parsed getSpecificHostEntryByMACResponseBody
	if err := xml.Unmarshal(respData, &parsed); err != nil {
		return nil, fmt.Errorf("parsing GetSpecificHostEntryResponse: %w", err)
	}

	r := parsed.GetSpecificHostEntryResponse
	return &DeviceHostEntry{
		IPAddress:          r.NewIPAddress,
		MACAddress:         r.NewMACAddress,
		HostName:           r.NewHostName,
		InterfaceType:      r.NewInterfaceType,
		Active:             r.NewActive != 0,
		LeaseTimeRemaining: r.NewLeaseTimeRemaining,
	}, nil
}

// WakeOnLANByMACAddress sends a Wake-on-LAN request via FRITZ!Box TR-064 Hosts:1 service.
func (c *TR064Client) WakeOnLANByMACAddress(ctx context.Context, mac string) error {
	reqBody := wakeOnLANByMACAddressRequest{NewMACAddress: mac}
	_, err := c.doSOAP(ctx, hostsPath, hostsURN, "X_AVM-DE_WakeOnLANByMACAddress", reqBody)
	if err != nil {
		return fmt.Errorf("X_AVM-DE_WakeOnLANByMACAddress: %w", err)
	}
	return nil
}

// GetHostEntryByMAC resolves the IP address for the given MAC address via Hosts:1 and then queries its filter profile.
func (c *TR064Client) GetHostEntryByMAC(ctx context.Context, mac string) (*HostEntry, *DeviceHostEntry, error) {
	devHost, err := c.GetSpecificHostEntryByMAC(ctx, mac)
	if err != nil {
		return nil, nil, fmt.Errorf("resolving MAC %s: %w", mac, err)
	}
	if devHost.IPAddress == "" {
		return nil, devHost, fmt.Errorf("no IP address found for MAC %s", mac)
	}

	filterEntry, err := c.GetHostEntryByIP(ctx, devHost.IPAddress)
	if err != nil {
		return nil, devHost, fmt.Errorf("getting filter entry for IP %s (MAC %s): %w", devHost.IPAddress, mac, err)
	}
	return filterEntry, devHost, nil
}

// AddTicketTimeToHostEntryByIP adds a 45-minute bonus ticket to the given IP.
func (c *TR064Client) AddTicketTimeToHostEntryByIP(ctx context.Context, ip string) (*TicketResult, error) {
	reqBody := addTicketTimeToHostEntryByIPRequest{NewIPv4Address: ip}
	respData, err := c.doSOAP(ctx, hostFilterPath, hostFilterURN, "AddTicketTimeToHostEntryByIP", reqBody)
	if err != nil {
		return nil, fmt.Errorf("AddTicketTimeToHostEntryByIP: %w", err)
	}

	var parsed addTicketTimeToHostEntryByIPResponseBody
	if err := xml.Unmarshal(respData, &parsed); err != nil {
		return nil, fmt.Errorf("parsing AddTicketTimeToHostEntryByIPResponse: %w", err)
	}

	r := parsed.AddTicketTimeToHostEntryByIPRes
	return &TicketResult{
		TimeUsed:         r.NewTimeUsed,
		TimeMax:          r.NewTimeMax,
		TicketsInAdvance: r.NewTicketsInAdvance,
		TicketValid:      r.NewTicketValid,
	}, nil
}

// AddTicketTimeToHostEntryByMAC resolves the IP for the given MAC and adds a 45-minute bonus ticket.
func (c *TR064Client) AddTicketTimeToHostEntryByMAC(ctx context.Context, mac string) (*TicketResult, *DeviceHostEntry, error) {
	devHost, err := c.GetSpecificHostEntryByMAC(ctx, mac)
	if err != nil {
		return nil, nil, fmt.Errorf("resolving MAC %s: %w", mac, err)
	}
	if devHost.IPAddress == "" {
		return nil, devHost, fmt.Errorf("no IP address found for MAC %s", mac)
	}

	res, err := c.AddTicketTimeToHostEntryByIP(ctx, devHost.IPAddress)
	if err != nil {
		return nil, devHost, fmt.Errorf("adding bonus time for IP %s (MAC %s): %w", devHost.IPAddress, mac, err)
	}
	return res, devHost, nil
}

// DisallowWANAccessByMAC resolves the IP for the given MAC and blocks (disallow=true) or unblocks (disallow=false) internet access.
func (c *TR064Client) DisallowWANAccessByMAC(ctx context.Context, mac string, disallow bool) (*DeviceHostEntry, error) {
	devHost, err := c.GetSpecificHostEntryByMAC(ctx, mac)
	if err != nil {
		return nil, fmt.Errorf("resolving MAC %s: %w", mac, err)
	}
	if devHost.IPAddress == "" {
		return devHost, fmt.Errorf("no IP address found for MAC %s", mac)
	}

	if err := c.DisallowWANAccessByIP(ctx, devHost.IPAddress, disallow); err != nil {
		return devHost, fmt.Errorf("setting WAN access for IP %s (MAC %s): %w", devHost.IPAddress, mac, err)
	}
	return devHost, nil
}

func (c *TR064Client) doSOAP(ctx context.Context, actionPath, serviceURN, actionName string, actionPayload any) ([]byte, error) {
	envelope := soapEnvelope{
		Encoding: "http://schemas.xmlsoap.org/soap/encoding/",
		Body: soapBody{
			Content: actionPayload,
		},
	}

	xmlBytes, err := xml.Marshal(envelope)
	if err != nil {
		return nil, fmt.Errorf("marshaling SOAP envelope: %w", err)
	}

	soapHeader := `<?xml version="1.0"?>` + "\n"
	fullBody := append([]byte(soapHeader), xmlBytes...)

	targetURL := c.BaseURL + actionPath
	soapAction := fmt.Sprintf(`"%s#%s"`, serviceURN, actionName)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(fullBody))
	if err != nil {
		return nil, fmt.Errorf("creating HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SoapAction", soapAction)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		authHeader := resp.Header.Get("WWW-Authenticate")
		if authHeader == "" {
			return nil, fmt.Errorf("401 Unauthorized but no WWW-Authenticate header returned")
		}

		digestResp, err := buildDigestAuth(authHeader, c.Username, c.Password, http.MethodPost, actionPath)
		if err != nil {
			return nil, fmt.Errorf("building Digest auth: %w", err)
		}

		req2, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(fullBody))
		if err != nil {
			return nil, fmt.Errorf("creating second HTTP request: %w", err)
		}
		req2.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
		req2.Header.Set("SoapAction", soapAction)
		req2.Header.Set("Authorization", digestResp)

		resp2, err := c.HTTPClient.Do(req2)
		if err != nil {
			return nil, fmt.Errorf("HTTP Digest request failed: %w", err)
		}
		defer resp2.Body.Close()

		resp = resp2
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("SOAP request returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return bodyBytes, nil
}

// buildDigestAuth generates an RFC 2617 / RFC 7616 Authorization header value.
func buildDigestAuth(challengeHeader, username, password, method, uri string) (string, error) {
	if !strings.HasPrefix(strings.ToLower(challengeHeader), "digest ") {
		return "", fmt.Errorf("challenge is not Digest: %s", challengeHeader)
	}

	params := parseDigestChallenge(challengeHeader[7:])
	realm := params["realm"]
	nonce := params["nonce"]
	qop := params["qop"]
	opaque := params["opaque"]
	algorithm := strings.ToUpper(params["algorithm"])
	if algorithm == "" {
		algorithm = "MD5"
	}
	if algorithm != "MD5" {
		return "", fmt.Errorf("unsupported digest algorithm: %s", algorithm)
	}

	ha1 := md5Hex(fmt.Sprintf("%s:%s:%s", username, realm, password))
	ha2 := md5Hex(fmt.Sprintf("%s:%s", method, uri))

	var response string
	var cnonce string
	var nc string

	if qop == "auth" || strings.Contains(qop, "auth") {
		cnonceBytes := make([]byte, 8)
		if _, err := rand.Read(cnonceBytes); err != nil {
			return "", fmt.Errorf("generating cnonce: %w", err)
		}
		cnonce = hex.EncodeToString(cnonceBytes)
		nc = "00000001"
		response = md5Hex(fmt.Sprintf("%s:%s:%s:%s:auth:%s", ha1, nonce, nc, cnonce, ha2))
	} else {
		response = md5Hex(fmt.Sprintf("%s:%s:%s", ha1, nonce, ha2))
	}

	parts := []string{
		fmt.Sprintf(`username=%q`, username),
		fmt.Sprintf(`realm=%q`, realm),
		fmt.Sprintf(`nonce=%q`, nonce),
		fmt.Sprintf(`uri=%q`, uri),
		fmt.Sprintf(`response=%q`, response),
		fmt.Sprintf(`algorithm=%s`, algorithm),
	}

	if qop != "" {
		parts = append(parts, `qop="auth"`, fmt.Sprintf(`nc=%s`, nc), fmt.Sprintf(`cnonce=%q`, cnonce))
	}
	if opaque != "" {
		parts = append(parts, fmt.Sprintf(`opaque=%q`, opaque))
	}

	return "Digest " + strings.Join(parts, ", "), nil
}

func md5Hex(data string) string {
	sum := md5.Sum([]byte(data))
	return hex.EncodeToString(sum[:])
}

func parseDigestChallenge(input string) map[string]string {
	result := make(map[string]string)
	pairs := strings.Split(input, ",")
	for _, pair := range pairs {
		parts := strings.SplitN(strings.TrimSpace(pair), "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.Trim(strings.TrimSpace(parts[1]), `"`)
			result[key] = val
		}
	}
	return result
}
