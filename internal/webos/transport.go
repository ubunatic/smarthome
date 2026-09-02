package webos

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"time"

	"nhooyr.io/websocket"
)

// Conn is the minimal WebSocket surface the SSAP client needs. It exists so
// tests can substitute a fake in-memory implementation instead of a real
// network socket — mirroring the TvSocket seam on the Kotlin side.
type Conn interface {
	WriteText(ctx context.Context, data string) error
	ReadText(ctx context.Context) (string, error)
	Close() error
}

// nhooyrConn adapts *websocket.Conn to Conn.
type nhooyrConn struct{ c *websocket.Conn }

func (n nhooyrConn) WriteText(ctx context.Context, data string) error {
	return n.c.Write(ctx, websocket.MessageText, []byte(data))
}

func (n nhooyrConn) ReadText(ctx context.Context) (string, error) {
	_, data, err := n.c.Read(ctx)
	return string(data), err
}

func (n nhooyrConn) Close() error {
	return n.c.Close(websocket.StatusNormalClosure, "")
}

// Dialer opens a Conn to the given ws:// or wss:// URL. Implementations must
// respect ctx's deadline so a stuck handshake fails instead of hanging
// indefinitely — see DialTimeout below and issues/002 §2's still-unresolved
// Android-side hang, which this Go client must not repeat.
type Dialer func(ctx context.Context, url string) (Conn, error)

// DialTimeout is the connect/handshake timeout applied to each candidate
// URL (plaintext, then TLS fallback). A few seconds is enough for a LAN
// device; anything longer risks the indefinite-hang failure mode this tool
// exists to avoid.
const DialTimeout = 5 * time.Second

// DefaultDialer dials a real WebSocket connection. For a wss:// URL it uses
// a TLS config with InsecureSkipVerify — scoped to this one connection, not
// a general TLS bypass: LG webOS TVs on the 3001 TLS-only fallback port
// present a self-signed certificate that will never validate against a
// public trust store (same justification as the Kotlin side's trust-all
// X509TrustManager, see WebOsTvClient.kt / issues/002 §2). This is a
// LAN-only, user-approved pairing to one physically owned device, not an
// arbitrary HTTPS client.
func DefaultDialer(ctx context.Context, url string) (Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, DialTimeout)
	defer cancel()

	httpClient := &http.Client{Timeout: DialTimeout}
	if len(url) >= 6 && url[:6] == "wss://" {
		httpClient.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // LAN-only, self-signed webOS TLS port; see doc comment above.
			},
		}
	}

	c, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPClient: httpClient})
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", url, err)
	}
	return nhooyrConn{c}, nil
}
