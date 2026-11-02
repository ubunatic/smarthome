package webos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Client talks to a single LG webOS TV over the local-network SSAP
// WebSocket protocol. Mirrors WebOsTvClient.kt's shape (pair, turnOff,
// ws->wss fallback), ported to Go against a real network stack instead of
// Android's.
type Client struct {
	Host       string
	Port       int
	SecurePort int
	KeyStore   KeyStore
	Dial       Dialer
}

// NewClient builds a Client with sane defaults (standard ports, the real
// network dialer). Callers only need to override KeyStore/Dial in tests.
func NewClient(host string, keyStore KeyStore) *Client {
	return &Client{
		Host:       host,
		Port:       DefaultPort,
		SecurePort: SecurePort,
		KeyStore:   keyStore,
		Dial:       DefaultDialer,
	}
}

func (c *Client) candidateURLs() []string {
	return []string{
		fmt.Sprintf("ws://%s:%d/", c.Host, c.Port),
		fmt.Sprintf("wss://%s:%d/", c.Host, c.SecurePort),
	}
}

// connect tries the plaintext port first and, only on a connection-level
// failure (the dial itself erroring — refused connection, handshake/TLS
// failure, timeout), falls back once to the TLS port. This mirrors
// WebOsTvClient.kt's attemptSession: a failure here is categorically a
// connection-level one, since Dial only returns successfully once the
// WebSocket handshake has actually completed — an SSAP-level rejection can
// only happen afterward, over an already-open connection, and is handled
// separately in register()/TurnOff() without triggering a fallback retry.
func (c *Client) connect(ctx context.Context) (Conn, error) {
	var errs []error
	for _, url := range c.candidateURLs() {
		conn, err := c.Dial(ctx, url)
		if err == nil {
			return conn, nil
		}
		errs = append(errs, err)
	}
	return nil, fmt.Errorf("could not connect to %s on any candidate port: %w", c.Host, errors.Join(errs...))
}

// register sends the `register` request (with the stored client key, if
// any) over an already-open conn and waits for either `registered` or an
// SSAP-level `error` response. On success the returned client-key is
// persisted via KeyStore.
func (c *Client) register(ctx context.Context, conn Conn) (string, error) {
	storedKey, err := c.KeyStore.LoadKey(c.Host)
	if err != nil {
		return "", fmt.Errorf("loading stored client key: %w", err)
	}
	if err := conn.WriteText(ctx, Marshal(RegisterRequest(storedKey))); err != nil {
		return "", fmt.Errorf("sending register request: %w", err)
	}
	for {
		text, err := conn.ReadText(ctx)
		if err != nil {
			return "", fmt.Errorf("waiting for registration: %w", err)
		}
		msg, err := ParseMessage(text)
		if err != nil {
			continue // ignore anything that isn't a well-formed SSAP message
		}
		switch msg.Type {
		case "registered":
			key, err := msg.ClientKey()
			if err != nil {
				return "", fmt.Errorf("parsing client-key from registered message: %w", err)
			}
			if err := c.KeyStore.SaveKey(c.Host, key); err != nil {
				return "", fmt.Errorf("persisting client key: %w", err)
			}
			return key, nil
		case "error":
			if strings.Contains(msg.Error, "401") || strings.Contains(msg.Error, "insufficient permissions") {
				if c.KeyStore != nil {
					_ = c.KeyStore.ClearKey(c.Host)
				}
			}
			return "", fmt.Errorf("SSAP register error: %s", msg.Error)
		default:
			// e.g. an informational ack before the pairing prompt is approved
			// on the TV — keep waiting.
		}
	}
}

// Pair performs (or reuses) the pairing handshake and returns the resulting
// client-key. For a never-before-paired TV this only completes once the
// user approves the on-screen prompt, so callers should give ctx enough
// budget for a human to react — the per-port connect/handshake step itself
// is still bounded by DialTimeout regardless of ctx's overall deadline.
func (c *Client) Pair(ctx context.Context) (string, error) {
	conn, err := c.connect(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	return c.register(ctx, conn)
}

func (c *Client) sendRequest(ctx context.Context, requestID, uri string) error {
	_, err := c.SendRequestWithPayload(ctx, requestID, uri, nil)
	return err
}

// SendRequestWithPayload sends an arbitrary SSAP request with payload and waits for response.
func (c *Client) SendRequestWithPayload(ctx context.Context, requestID, uri string, payload map[string]any) (json.RawMessage, error) {
	conn, err := c.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if _, err := c.register(ctx, conn); err != nil {
		return nil, err
	}

	if err := conn.WriteText(ctx, Marshal(RequestWithPayload(requestID, uri, payload))); err != nil {
		return nil, fmt.Errorf("sending %s request: %w", uri, err)
	}
	for {
		text, err := conn.ReadText(ctx)
		if err != nil {
			return nil, fmt.Errorf("waiting for %s response: %w", uri, err)
		}
		msg, err := ParseMessage(text)
		if err != nil {
			continue
		}
		switch msg.Type {
		case "response":
			if msg.ID == requestID {
				return msg.Payload, nil
			}
		case "error":
			if strings.Contains(msg.Error, "401") || strings.Contains(msg.Error, "insufficient permissions") {
				if c.KeyStore != nil {
					_ = c.KeyStore.ClearKey(c.Host)
				}
			}
			if msg.ID == requestID || msg.ID == "" {
				return nil, fmt.Errorf("SSAP %s error: %s", uri, msg.Error)
			}
		}
	}
}

// TurnOff pairs (reusing a stored key when available) and sends
// ssap://system/turnOff, returning once the TV acknowledges the request.
func (c *Client) TurnOff(ctx context.Context) error {
	return c.sendRequest(ctx, "turnOff_0", URITurnOff)
}

// TurnOn sends a Wake-on-LAN Magic Packet to wake the TV.
// It returns ErrNoMAC when mac is empty; nothing is sent in that case.
func (c *Client) TurnOn(mac string) error {
	targets, err := WakeTargets(mac)
	if err != nil {
		return err
	}
	return WakeOnLan(targets[0], DefaultBroadcast)
}

// Play pairs (reusing a stored key when available) and sends
// ssap://media.controls/play, returning once the TV acknowledges the request.
func (c *Client) Play(ctx context.Context) error {
	return c.sendRequest(ctx, "play_0", URIPlay)
}

// Pause pairs (reusing a stored key when available) and sends
// ssap://media.controls/pause, returning once the TV acknowledges the request.
func (c *Client) Pause(ctx context.Context) error {
	return c.sendRequest(ctx, "pause_0", URIPause)
}

// VolumeStatus represents the volume and mute state of the TV.
type VolumeStatus struct {
	Volume int  `json:"volume"`
	Muted  bool `json:"muted"`
}

// VolumeUp pairs (reusing a stored key when available) and sends
// ssap://audio/volumeUp, returning once the TV acknowledges the request.
func (c *Client) VolumeUp(ctx context.Context) error {
	return c.sendRequest(ctx, "volumeUp_0", URIVolumeUp)
}

// VolumeDown pairs (reusing a stored key when available) and sends
// ssap://audio/volumeDown, returning once the TV acknowledges the request.
func (c *Client) VolumeDown(ctx context.Context) error {
	return c.sendRequest(ctx, "volumeDown_0", URIVolumeDown)
}

// GetVolume pairs (reusing a stored key when available) and queries
// current volume and mute status via ssap://audio/getVolume.
func (c *Client) GetVolume(ctx context.Context) (*VolumeStatus, error) {
	rawBytes, err := c.SendRequestWithPayload(ctx, "getVolume_0", URIGetVolume, nil)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Volume       int  `json:"volume"`
		Muted        bool `json:"muted"`
		Mute         bool `json:"mute"`
		VolumeStatus *struct {
			Volume int  `json:"volume"`
			Muted  bool `json:"muted"`
			Mute   bool `json:"mute"`
		} `json:"volumeStatus"`
	}
	if err := json.Unmarshal(rawBytes, &raw); err != nil {
		return nil, fmt.Errorf("parsing getVolume response: %w", err)
	}
	vol := raw.Volume
	muted := raw.Mute || raw.Muted
	if raw.VolumeStatus != nil {
		vol = raw.VolumeStatus.Volume
		muted = raw.VolumeStatus.Mute || raw.VolumeStatus.Muted || muted
	}
	return &VolumeStatus{
		Volume: vol,
		Muted:  muted,
	}, nil
}

// SetVolume pairs (reusing a stored key when available) and sets
// the volume level (0-100) via ssap://audio/setVolume.
func (c *Client) SetVolume(ctx context.Context, volume int) error {
	payload := map[string]any{
		"volume": volume,
	}
	_, err := c.SendRequestWithPayload(ctx, "setVolume_0", URISetVolume, payload)
	return err
}

// SetMute pairs (reusing a stored key when available) and sends
// ssap://audio/setMute with {"mute": mute}, returning once the TV acknowledges the request.
func (c *Client) SetMute(ctx context.Context, mute bool) error {
	payload := map[string]any{
		"mute": mute,
	}
	_, err := c.SendRequestWithPayload(ctx, "setMute_0", URISetMute, payload)
	return err
}

// ListLaunchPoints retrieves the launch points (installed apps visible on the launcher).
func (c *Client) ListLaunchPoints(ctx context.Context) (json.RawMessage, error) {
	return c.SendRequestWithPayload(ctx, "launchPoints_0", "ssap://com.webos.applicationManager/listLaunchPoints", nil)
}

// ListApps retrieves the full list of installed apps.
func (c *Client) ListApps(ctx context.Context) (json.RawMessage, error) {
	return c.SendRequestWithPayload(ctx, "listApps_0", "ssap://com.webos.applicationManager/listApps", nil)
}

// LaunchApp launches an application by its ID.
func (c *Client) LaunchApp(ctx context.Context, appID string) error {
	_, err := c.LaunchAppWithParams(ctx, appID, nil)
	return err
}

// LaunchAppWithParams launches an application by its ID with optional params and returns the raw response.
func (c *Client) LaunchAppWithParams(ctx context.Context, appID string, params map[string]any) (json.RawMessage, error) {
	payload := map[string]any{
		"id": appID,
	}
	if len(params) > 0 {
		payload["params"] = params
	}
	return c.SendRequestWithPayload(ctx, "launch_0", URILaunch, payload)
}

// LaunchTagesschau pairs (reusing a stored key when available) and launches the Tagesschau app.
func (c *Client) LaunchTagesschau(ctx context.Context) error {
	return c.LaunchApp(ctx, AppIDTagesschau)
}

// LaunchArd pairs (reusing a stored key when available) and launches the ARD Mediathek app.
func (c *Client) LaunchArd(ctx context.Context) error {
	return c.LaunchApp(ctx, AppIDArd)
}

// Open launches the given URI target (e.g. web or content target).
func (c *Client) Open(ctx context.Context, target string) (json.RawMessage, error) {
	payload := map[string]any{
		"target": target,
	}
	return c.SendRequestWithPayload(ctx, "open_0", "ssap://system.launcher/open", payload)
}

// GetConnectionInfo queries network interface information (wired/wifi MAC, IP, etc.)
func (c *Client) GetConnectionInfo(ctx context.Context) (json.RawMessage, error) {
	return c.SendRequestWithPayload(ctx, "connInfo_0", URIGetConnectionInfo, nil)
}

// GetSystemInfo queries basic system information (model, etc.)
func (c *Client) GetSystemInfo(ctx context.Context) (json.RawMessage, error) {
	return c.SendRequestWithPayload(ctx, "sysInfo_0", URIGetSystemInfo, nil)
}

// ChannelInfo contains channel and current program metadata from webOS TV.
type ChannelInfo struct {
	ChannelID     string `json:"channelId"`
	ChannelNumber string `json:"channelNumber"`
	ChannelName   string `json:"channelName"`
	ProgramName   string `json:"programName"`
}

// ForegroundAppInfo contains information about the currently active foreground app on the TV.
type ForegroundAppInfo struct {
	AppID    string `json:"appId"`
	WindowID string `json:"windowId,omitempty"`
}

// NowPlayingInfo represents a unified summary of what is currently playing / active on the TV.
type NowPlayingInfo struct {
	AppID    string       `json:"appId,omitempty"`
	AppName  string       `json:"appName,omitempty"`
	Title    string       `json:"title"`
	Subtitle string       `json:"subtitle,omitempty"`
	Channel  *ChannelInfo `json:"channel,omitempty"`
}

// FriendlyAppName returns a human-readable title for common webOS app IDs.
func FriendlyAppName(appID string) string {
	switch strings.ToLower(appID) {
	case "com.webos.app.livetv":
		return "Live TV"
	case "ard.mediathek":
		return "ARD Mediathek"
	case "tagesschau":
		return "Tagesschau"
	case "zdf.mediathek", "de.zdf.app.zdfmediathek":
		return "ZDFmediathek"
	case "youtube.leanback.v4", "youtube":
		return "YouTube"
	case "netflix":
		return "Netflix"
	case "amazon", "com.amazon.ignition":
		return "Prime Video"
	case "com.webos.app.hdmi1":
		return "HDMI 1"
	case "com.webos.app.hdmi2":
		return "HDMI 2"
	case "com.webos.app.hdmi3":
		return "HDMI 3"
	case "com.webos.app.hdmi4":
		return "HDMI 4"
	case "com.webos.app.home":
		return "Home Dashboard"
	default:
		if appID == "" {
			return "Unknown App"
		}
		return appID
	}
}

// GetCurrentChannel queries the current tuned channel and program name via ssap://tv/getCurrentChannel.
func (c *Client) GetCurrentChannel(ctx context.Context) (*ChannelInfo, error) {
	raw, err := c.SendRequestWithPayload(ctx, "getChannel_0", URIGetCurrentChannel, nil)
	if err != nil {
		return nil, err
	}
	var info ChannelInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, fmt.Errorf("parsing getCurrentChannel response: %w", err)
	}
	return &info, nil
}

// GetChannelCurrentProgramInfo queries detailed current program / EPG info via ssap://tv/getChannelCurrentProgramInfo.
func (c *Client) GetChannelCurrentProgramInfo(ctx context.Context) (json.RawMessage, error) {
	return c.SendRequestWithPayload(ctx, "getProgramInfo_0", URIGetChannelCurrentProgramInfo, nil)
}

// GetForegroundApp queries the currently active foreground app via ssap://com.webos.applicationManager/getForegroundAppInfo.
func (c *Client) GetForegroundApp(ctx context.Context) (*ForegroundAppInfo, error) {
	raw, err := c.SendRequestWithPayload(ctx, "getFgApp_0", URIGetForegroundAppInfo, nil)
	if err != nil {
		return nil, err
	}
	var info ForegroundAppInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, fmt.Errorf("parsing getForegroundAppInfo response: %w", err)
	}
	return &info, nil
}

// GetNowPlaying combines foreground app and channel/program details into a concise summary.
func (c *Client) GetNowPlaying(ctx context.Context) (*NowPlayingInfo, error) {
	fgApp, fgErr := c.GetForegroundApp(ctx)
	appID := ""
	if fgErr == nil && fgApp != nil {
		appID = fgApp.AppID
	}

	appName := FriendlyAppName(appID)

	if appID == "" || appID == "com.webos.app.livetv" {
		ch, chErr := c.GetCurrentChannel(ctx)
		if chErr == nil && ch != nil && (ch.ChannelName != "" || ch.ProgramName != "" || ch.ChannelNumber != "") {
			title := ch.ProgramName
			if title == "" {
				title = ch.ChannelName
			}
			subtitle := ch.ChannelName
			if ch.ProgramName != "" && ch.ChannelNumber != "" && ch.ChannelName != "" {
				subtitle = fmt.Sprintf("%s (Ch %s)", ch.ChannelName, ch.ChannelNumber)
			} else if ch.ProgramName != "" && ch.ChannelName != "" {
				subtitle = ch.ChannelName
			} else if ch.ProgramName != "" && ch.ChannelNumber != "" {
				subtitle = fmt.Sprintf("Channel %s", ch.ChannelNumber)
			} else if ch.ProgramName == "" {
				if ch.ChannelNumber != "" {
					subtitle = fmt.Sprintf("Channel %s", ch.ChannelNumber)
				} else {
					subtitle = "Live TV"
				}
			}

			return &NowPlayingInfo{
				AppID:    appID,
				AppName:  "Live TV",
				Title:    title,
				Subtitle: subtitle,
				Channel:  ch,
			}, nil
		}
	}

	if fgErr != nil && appID == "" {
		ch, chErr := c.GetCurrentChannel(ctx)
		if chErr == nil && ch != nil && (ch.ChannelName != "" || ch.ProgramName != "") {
			title := ch.ProgramName
			if title == "" {
				title = ch.ChannelName
			}
			subtitle := ch.ChannelName
			return &NowPlayingInfo{
				AppID:    "com.webos.app.livetv",
				AppName:  "Live TV",
				Title:    title,
				Subtitle: subtitle,
				Channel:  ch,
			}, nil
		}
		return nil, fmt.Errorf("retrieving now playing info: %w", fgErr)
	}

	return &NowPlayingInfo{
		AppID:    appID,
		AppName:  appName,
		Title:    appName,
		Subtitle: appID,
	}, nil
}
