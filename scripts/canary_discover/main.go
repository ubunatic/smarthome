package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/ubunatic/smarthome/internal/webos"
)

const ssdpMulticastAddr = "239.255.255.250:1900"

type DiscoveredDevice struct {
	Location     string
	Server       string
	USN          string
	ST           string
	FriendlyName string
	ModelName    string
	ModelNumber  string
	Manufacturer string
	UDN          string
	IP           string
	RawHeaders   map[string]string
}

type DeviceXML struct {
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

func main() {
	fmt.Println("=== 1. Starting SSDP M-SEARCH Canary Probe ===")

	targets := []string{
		"urn:schemas-upnp-org:device:MediaRenderer:1",
		"urn:lge-com:service:webos-second-screen:1",
		"ssdp:all",
	}

	discovered := make(map[string]*DiscoveredDevice)

	for _, target := range targets {
		fmt.Printf("\n--- Probing target: %s ---\n", target)
		devices, err := probeSSDP(target, 2*time.Second)
		if err != nil {
			fmt.Printf("Error probing %s: %v\n", target, err)
			continue
		}
		for loc, dev := range devices {
			if _, exists := discovered[loc]; !exists {
				discovered[loc] = dev
			}
		}
	}

	fmt.Printf("\n=== Discovered %d unique SSDP endpoints ===\n", len(discovered))
	for loc, dev := range discovered {
		fmt.Printf("\nDevice at %s (from IP %s):\n", loc, dev.IP)
		fmt.Printf("  Server:       %s\n", dev.Server)
		fmt.Printf("  USN:          %s\n", dev.USN)
		fmt.Printf("  ST:           %s\n", dev.ST)
		for k, v := range dev.RawHeaders {
			if strings.HasPrefix(strings.ToLower(k), "lge") || strings.HasPrefix(strings.ToLower(k), "dlna") {
				fmt.Printf("  Header %s: %s\n", k, v)
			}
		}

		if dev.Location != "" {
			fmt.Printf("  Fetching XML description from %s...\n", dev.Location)
			xmlDesc, err := fetchDeviceDescription(dev.Location)
			if err != nil {
				fmt.Printf("  Failed to fetch XML: %v\n", err)
			} else {
				dev.FriendlyName = xmlDesc.Device.FriendlyName
				dev.ModelName = xmlDesc.Device.ModelName
				dev.ModelNumber = xmlDesc.Device.ModelNumber
				dev.Manufacturer = xmlDesc.Device.Manufacturer
				dev.UDN = xmlDesc.Device.UDN

				fmt.Printf("  Friendly Name: %s\n", dev.FriendlyName)
				fmt.Printf("  Model Name:    %s\n", dev.ModelName)
				fmt.Printf("  Model Number:  %s\n", dev.ModelNumber)
				fmt.Printf("  Manufacturer:  %s\n", dev.Manufacturer)
				fmt.Printf("  UDN:           %s\n", dev.UDN)
			}
		}
	}

	// === 2. SSAP Network & MAC probe ===
	fmt.Println("\n=== 2. Probing SSAP Network / System Info for MAC address ===")
	probeHosts := []string{"tv.local"}
	for _, dev := range discovered {
		if dev.IP != "" {
			probeHosts = append(probeHosts, dev.IP)
		}
	}

	keyStorePath, err := webos.DefaultKeyStorePath()
	if err == nil {
		fmt.Printf("Using keystore: %s\n", keyStorePath)
	}
	keyStore := webos.FileKeyStore{Path: keyStorePath}

	tested := make(map[string]bool)
	for _, host := range probeHosts {
		if tested[host] {
			continue
		}
		tested[host] = true
		fmt.Printf("\nConnecting to SSAP host %s...\n", host)
		client := webos.NewClient(host, keyStore)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		probeSSAPInfo(ctx, client, host)
		cancel()
	}
}

func probeSSDP(st string, timeout time.Duration) (map[string]*DiscoveredDevice, error) {
	conn, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		return nil, fmt.Errorf("listen UDP: %w", err)
	}
	defer conn.Close()

	raddr, err := net.ResolveUDPAddr("udp4", ssdpMulticastAddr)
	if err != nil {
		return nil, fmt.Errorf("resolve multicast addr: %w", err)
	}

	msg := fmt.Sprintf("M-SEARCH * HTTP/1.1\r\nHOST: %s\r\nMAN: \"ssdp:discover\"\r\nMX: 2\r\nST: %s\r\n\r\n", ssdpMulticastAddr, st)

	if _, err := conn.WriteTo([]byte(msg), raddr); err != nil {
		return nil, fmt.Errorf("send M-SEARCH: %w", err)
	}

	devices := make(map[string]*DiscoveredDevice)
	buf := make([]byte, 4096)
	deadline := time.Now().Add(timeout)

	for {
		_ = conn.SetReadDeadline(deadline)
		n, src, err := conn.ReadFrom(buf)
		if err != nil {
			break
		}

		headers, err := parseHTTPResponseHeaders(buf[:n])
		if err != nil {
			continue
		}

		loc := headers["location"]
		if loc == "" {
			loc = src.String()
		}

		ip := ""
		if udpSrc, ok := src.(*net.UDPAddr); ok {
			ip = udpSrc.IP.String()
		}

		dev := &DiscoveredDevice{
			Location:   headers["location"],
			Server:     headers["server"],
			USN:        headers["usn"],
			ST:         headers["st"],
			IP:         ip,
			RawHeaders: headers,
		}
		devices[loc] = dev
		fmt.Printf("Received response from %s (ST: %s, Location: %s)\n", src.String(), dev.ST, dev.Location)
	}

	return devices, nil
}

func parseHTTPResponseHeaders(data []byte) (map[string]string, error) {
	fmt.Printf("\n--- RAW SSDP PACKET ---\n%s\n------------------------\n", string(data))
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
	return res, nil
}

func fetchDeviceDescription(url string) (*DeviceXML, error) {
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var doc DeviceXML
	if err := xml.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

func probeSSAPInfo(ctx context.Context, client *webos.Client, host string) {
	endpoints := []struct {
		name string
		uri  string
	}{
		{"connectionmanager/getinfo", webos.URIGetConnectionInfo},
		{"system/getSystemInfo", webos.URIGetSystemInfo},
		{"update/getCurrentSWInformation", webos.URIGetCurrentSWInformation},
		{"tv.system/getSystemInfo", "ssap://com.webos.service.tv.system/getSystemInfo"},
		{"network/getState", "ssap://com.webos.service.network/getState"},
	}

	for _, ep := range endpoints {
		resp, err := client.SendRequestWithPayload(ctx, "probe_0", ep.uri, nil)
		if err != nil {
			fmt.Printf("  %s failed on %s: %v\n", ep.name, host, err)
		} else {
			fmt.Printf("  %s response: %s\n", ep.name, string(resp))
		}
	}
}
