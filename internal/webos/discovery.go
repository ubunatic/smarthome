package webos

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	// SsdpMulticastAddress is the standard SSDP multicast group and port.
	SsdpMulticastAddress = "239.255.255.250:1900"

	// SsdpTargetMediaRenderer is the UPnP MediaRenderer device search target.
	SsdpTargetMediaRenderer = "urn:schemas-upnp-org:device:MediaRenderer:1"

	// SsdpTargetWebosSecondScreen is the LG webOS specific second screen search target.
	SsdpTargetWebosSecondScreen = "urn:lge-com:service:webos-second-screen:1"
)

// DiscoveredTv holds information discovered for a TV on the local network.
type DiscoveredTv struct {
	Host         string `json:"host"`
	Name         string `json:"name"`
	ModelName    string `json:"modelName,omitempty"`
	ModelNumber  string `json:"modelNumber,omitempty"`
	Manufacturer string `json:"manufacturer,omitempty"`
	Location     string `json:"location,omitempty"`
	UDN          string `json:"udn,omitempty"`
	MAC          string `json:"mac,omitempty"`
	WifiMAC      string `json:"wifiMac,omitempty"`
	WiredMAC     string `json:"wiredMac,omitempty"`
}

type upnpDeviceXML struct {
	XMLName xml.Name `xml:"root"`
	Device  struct {
		DeviceType   string `xml:"deviceType"`
		FriendlyName string `xml:"friendlyName"`
		Manufacturer string `xml:"manufacturer"`
		ModelName    string `xml:"modelName"`
		ModelNumber  string `xml:"modelNumber"`
		UDN          string `xml:"UDN"`
	} `xml:"device"`
}

// DiscoverTVs searches the local network for webOS TVs using SSDP and UPnP.
func DiscoverTVs(ctx context.Context, timeout time.Duration) ([]DiscoveredTv, error) {
	targets := []string{
		SsdpTargetWebosSecondScreen,
		SsdpTargetMediaRenderer,
	}

	rawDevices := make(map[string]*DiscoveredTv)

	for _, target := range targets {
		if ctx.Err() != nil {
			break
		}
		found, err := sendSsdpSearch(ctx, target, timeout)
		if err != nil {
			continue
		}
		for _, dev := range found {
			if _, exists := rawDevices[dev.Host]; !exists {
				rawDevices[dev.Host] = dev
			}
		}
	}

	var results []DiscoveredTv
	httpClient := &http.Client{Timeout: 3 * time.Second}

	for _, dev := range rawDevices {
		if dev.Location != "" {
			if desc, err := fetchUpnpDescriptor(ctx, httpClient, dev.Location); err == nil {
				if desc.Device.FriendlyName != "" {
					dev.Name = desc.Device.FriendlyName
				}
				dev.ModelName = desc.Device.ModelName
				dev.ModelNumber = desc.Device.ModelNumber
				dev.Manufacturer = desc.Device.Manufacturer
				dev.UDN = desc.Device.UDN
			}
		}

		if dev.Name == "" {
			dev.Name = fmt.Sprintf("webOS TV (%s)", dev.Host)
		}

		results = append(results, *dev)
	}

	return results, nil
}

func sendSsdpSearch(ctx context.Context, target string, timeout time.Duration) ([]*DiscoveredTv, error) {
	conn, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		return nil, fmt.Errorf("listen udp: %w", err)
	}
	defer conn.Close()

	raddr, err := net.ResolveUDPAddr("udp4", SsdpMulticastAddress)
	if err != nil {
		return nil, fmt.Errorf("resolve multicast: %w", err)
	}

	msg := fmt.Sprintf("M-SEARCH * HTTP/1.1\r\nHOST: %s\r\nMAN: \"ssdp:discover\"\r\nMX: 2\r\nST: %s\r\n\r\n", SsdpMulticastAddress, target)
	if _, err := conn.WriteTo([]byte(msg), raddr); err != nil {
		return nil, fmt.Errorf("send ssdp: %w", err)
	}

	deadline := time.Now().Add(timeout)
	_ = conn.SetReadDeadline(deadline)

	var list []*DiscoveredTv
	seen := make(map[string]bool)
	buf := make([]byte, 4096)

	for {
		if ctx.Err() != nil {
			break
		}
		n, src, err := conn.ReadFrom(buf)
		if err != nil {
			break
		}

		headers := ParseSsdpPacket(buf[:n])
		udpAddr, ok := src.(*net.UDPAddr)
		if !ok {
			continue
		}

		host := udpAddr.IP.String()
		if seen[host] {
			continue
		}
		seen[host] = true

		location := headers["location"]
		name := headers["dlnadevicename.lge.com"]
		if name != "" {
			name = strings.ReplaceAll(name, "%20", " ")
		}

		list = append(list, &DiscoveredTv{
			Host:     host,
			Name:     name,
			Location: location,
		})
	}

	return list, nil
}

// ParseSsdpPacket extracts headers from a raw SSDP UDP response packet.
func ParseSsdpPacket(data []byte) map[string]string {
	lines := strings.Split(string(data), "\r\n")
	if len(lines) <= 1 {
		lines = strings.Split(string(data), "\n")
	}

	res := make(map[string]string)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			res[strings.ToLower(strings.TrimSpace(parts[0]))] = strings.TrimSpace(parts[1])
		}
	}
	return res
}

func fetchUpnpDescriptor(ctx context.Context, client *http.Client, locationURL string) (*upnpDeviceXML, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, locationURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status: %d", resp.StatusCode)
	}

	var doc upnpDeviceXML
	if err := xml.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

// ResolveMacAddress attempts to resolve the MAC address of the TV via SSAP connectionmanager/getinfo.
func (c *Client) ResolveMacAddress(ctx context.Context) (wifiMAC, wiredMAC string, err error) {
	payload, err := c.GetConnectionInfo(ctx)
	if err != nil {
		return "", "", err
	}

	var info struct {
		WifiInfo struct {
			MacAddress string `json:"macAddress"`
		} `json:"wifiInfo"`
		WiredInfo struct {
			MacAddress string `json:"macAddress"`
		} `json:"wiredInfo"`
		P2pInfo struct {
			MacAddress string `json:"macAddress"`
		} `json:"p2pInfo"`
	}

	if err := json.Unmarshal(payload, &info); err != nil {
		return "", "", err
	}

	return info.WifiInfo.MacAddress, info.WiredInfo.MacAddress, nil
}
