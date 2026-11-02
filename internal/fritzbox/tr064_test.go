package fritzbox_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ubunatic/smarthome/internal/fritzbox"
)

func TestTR064_GetHostEntryByIP(t *testing.T) {
	requestCount := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Digest realm="HTTPS Access",nonce="TESTNONCE123",algorithm=MD5,qop="auth"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		if !strings.Contains(auth, `username="testuser"`) || !strings.Contains(auth, `nonce="TESTNONCE123"`) {
			t.Errorf("Unexpected Authorization header: %s", auth)
			w.WriteHeader(http.StatusForbidden)
			return
		}

		soapAction := r.Header.Get("SoapAction")
		if soapAction != `"urn:dslforum-org:service:X_AVM-DE_HostFilter:1#GetHostEntryByIP"` {
			t.Errorf("Unexpected SoapAction: %s", soapAction)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("reading body: %v", err)
		}
		if !strings.Contains(string(body), "<NewIPv4Address>198.51.100.50</NewIPv4Address>") {
			t.Errorf("Expected IP in body, got: %s", string(body))
		}

		respXML := `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<s:Body>
<u:GetHostEntryByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
<NewHostName>Example TV</NewHostName>
<NewFilterProfileID>filtprof8470</NewFilterProfileID>
<NewTimeUsed>120</NewTimeUsed>
<NewTimeMax>18000</NewTimeMax>
<NewTicketsInAdvance>1</NewTicketsInAdvance>
<NewTicketValid>45</NewTicketValid>
<NewIsTimeShared>1</NewIsTimeShared>
<NewWANAccess>granted</NewWANAccess>
</u:GetHostEntryByIPResponse>
</s:Body>
</s:Envelope>`
		w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, respXML)
	}))
	defer ts.Close()

	client := fritzbox.NewTR064Client(ts.URL, "testuser", "testpass")
	entry, err := client.GetHostEntryByIP(context.Background(), "198.51.100.50")
	if err != nil {
		t.Fatalf("GetHostEntryByIP failed: %v", err)
	}

	if requestCount != 2 {
		t.Errorf("Expected 2 requests (401 challenge + digest retry), got %d", requestCount)
	}

	if entry.HostName != "Example TV" {
		t.Errorf("Expected HostName 'Example TV', got %q", entry.HostName)
	}
	if entry.FilterProfileID != "filtprof8470" {
		t.Errorf("Expected FilterProfileID 'filtprof8470', got %q", entry.FilterProfileID)
	}
	if entry.TimeUsed != 120 {
		t.Errorf("Expected TimeUsed 120, got %d", entry.TimeUsed)
	}
	if entry.TimeMax != 18000 {
		t.Errorf("Expected TimeMax 18000, got %d", entry.TimeMax)
	}
	if entry.TicketsInAdvance != 1 {
		t.Errorf("Expected TicketsInAdvance 1, got %d", entry.TicketsInAdvance)
	}
	if entry.TicketValid != 45 {
		t.Errorf("Expected TicketValid 45, got %d", entry.TicketValid)
	}
	if !entry.IsTimeShared {
		t.Errorf("Expected IsTimeShared true, got false")
	}
	if entry.WANAccess != "granted" {
		t.Errorf("Expected WANAccess 'granted', got %q", entry.WANAccess)
	}
}

func TestTR064_AddTicketTimeToHostEntryByIP(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Digest realm="HTTPS Access",nonce="NONCE456",algorithm=MD5,qop="auth"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		soapAction := r.Header.Get("SoapAction")
		if soapAction != `"urn:dslforum-org:service:X_AVM-DE_HostFilter:1#AddTicketTimeToHostEntryByIP"` {
			t.Errorf("Unexpected SoapAction: %s", soapAction)
		}

		respXML := `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<s:Body>
<u:AddTicketTimeToHostEntryByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
<NewTimeUsed>0</NewTimeUsed>
<NewTimeMax>18000</NewTimeMax>
<NewTicketsInAdvance>1</NewTicketsInAdvance>
<NewTicketValid>45</NewTicketValid>
</u:AddTicketTimeToHostEntryByIPResponse>
</s:Body>
</s:Envelope>`
		w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, respXML)
	}))
	defer ts.Close()

	client := fritzbox.NewTR064Client(ts.URL, "admin", "secret")
	res, err := client.AddTicketTimeToHostEntryByIP(context.Background(), "198.51.100.50")
	if err != nil {
		t.Fatalf("AddTicketTimeToHostEntryByIP failed: %v", err)
	}

	if res.TicketsInAdvance != 1 {
		t.Errorf("Expected TicketsInAdvance 1, got %d", res.TicketsInAdvance)
	}
	if res.TicketValid != 45 {
		t.Errorf("Expected TicketValid 45, got %d", res.TicketValid)
	}
}

func TestTR064_DisallowWANAccessByIP(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Digest realm="HTTPS Access",nonce="NONCE789",algorithm=MD5,qop="auth"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		soapAction := r.Header.Get("SoapAction")
		if soapAction != `"urn:dslforum-org:service:X_AVM-DE_HostFilter:1#DisallowWANAccessByIP"` {
			t.Errorf("Unexpected SoapAction: %s", soapAction)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("reading body: %v", err)
		}
		if !strings.Contains(string(body), "<NewIPv4Address>198.51.100.50</NewIPv4Address>") {
			t.Errorf("Expected IP in body, got: %s", string(body))
		}
		if !strings.Contains(string(body), "<NewDisallow>1</NewDisallow>") {
			t.Errorf("Expected NewDisallow 1 in body, got: %s", string(body))
		}

		respXML := `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<s:Body>
<u:DisallowWANAccessByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
</u:DisallowWANAccessByIPResponse>
</s:Body>
</s:Envelope>`
		w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, respXML)
	}))
	defer ts.Close()

	client := fritzbox.NewTR064Client(ts.URL, "admin", "secret")
	err := client.DisallowWANAccessByIP(context.Background(), "198.51.100.50", true)
	if err != nil {
		t.Fatalf("DisallowWANAccessByIP failed: %v", err)
	}
}

func TestTR064_GetWANAccessByIP(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Digest realm="HTTPS Access",nonce="NONCE789",algorithm=MD5,qop="auth"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		soapAction := r.Header.Get("SoapAction")
		if soapAction != `"urn:dslforum-org:service:X_AVM-DE_HostFilter:1#GetWANAccessByIP"` {
			t.Errorf("Unexpected SoapAction: %s", soapAction)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("reading body: %v", err)
		}
		if !strings.Contains(string(body), "<NewIPv4Address>198.51.100.50</NewIPv4Address>") {
			t.Errorf("Expected IP in body, got: %s", string(body))
		}

		respXML := `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<s:Body>
<u:GetWANAccessByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
<NewDisallow>1</NewDisallow>
<NewWANAccess>denied</NewWANAccess>
</u:GetWANAccessByIPResponse>
</s:Body>
</s:Envelope>`
		w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, respXML)
	}))
	defer ts.Close()

	client := fritzbox.NewTR064Client(ts.URL, "admin", "secret")
	disallowed, wanAccess, err := client.GetWANAccessByIP(context.Background(), "198.51.100.50")
	if err != nil {
		t.Fatalf("GetWANAccessByIP failed: %v", err)
	}

	if !disallowed {
		t.Errorf("Expected disallowed true, got false")
	}
	if wanAccess != "denied" {
		t.Errorf("Expected WANAccess 'denied', got %q", wanAccess)
	}
}

func TestTR064_GetSpecificHostEntryByMAC(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Digest realm="HTTPS Access",nonce="NONCE_MAC_123",algorithm=MD5,qop="auth"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		soapAction := r.Header.Get("SoapAction")
		if soapAction != `"urn:dslforum-org:service:Hosts:1#GetSpecificHostEntry"` {
			t.Errorf("Unexpected SoapAction: %s", soapAction)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("reading body: %v", err)
		}
		if !strings.Contains(string(body), "<NewMACAddress>02:00:00:00:00:01</NewMACAddress>") {
			t.Errorf("Expected MAC in body, got: %s", string(body))
		}

		respXML := `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<s:Body>
<u:GetSpecificHostEntryResponse xmlns:u="urn:dslforum-org:service:Hosts:1">
<NewIPAddress>198.51.100.50</NewIPAddress>
<NewAddressSource>DHCP</NewAddressSource>
<NewLeaseTimeRemaining>86400</NewLeaseTimeRemaining>
<NewMACAddress>02:00:00:00:00:01</NewMACAddress>
<NewHostName>LG-webOS-TV</NewHostName>
<NewInterfaceType>Ethernet</NewInterfaceType>
<NewActive>1</NewActive>
</u:GetSpecificHostEntryResponse>
</s:Body>
</s:Envelope>`
		w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, respXML)
	}))
	defer ts.Close()

	client := fritzbox.NewTR064Client(ts.URL, "admin", "secret")
	hostEntry, err := client.GetSpecificHostEntryByMAC(context.Background(), "02:00:00:00:00:01")
	if err != nil {
		t.Fatalf("GetSpecificHostEntryByMAC failed: %v", err)
	}

	if hostEntry.IPAddress != "198.51.100.50" {
		t.Errorf("Expected IP 198.51.100.50, got %s", hostEntry.IPAddress)
	}
	if hostEntry.MACAddress != "02:00:00:00:00:01" {
		t.Errorf("Expected MAC 02:00:00:00:00:01, got %s", hostEntry.MACAddress)
	}
	if hostEntry.HostName != "LG-webOS-TV" {
		t.Errorf("Expected HostName LG-webOS-TV, got %s", hostEntry.HostName)
	}
	if hostEntry.InterfaceType != "Ethernet" {
		t.Errorf("Expected InterfaceType Ethernet, got %s", hostEntry.InterfaceType)
	}
	if !hostEntry.Active {
		t.Errorf("Expected Active true, got false")
	}
	if hostEntry.LeaseTimeRemaining != 86400 {
		t.Errorf("Expected LeaseTimeRemaining 86400, got %d", hostEntry.LeaseTimeRemaining)
	}
}

func TestTR064_GetHostEntryByMAC(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Digest realm="HTTPS Access",nonce="NONCE_MAC_456",algorithm=MD5,qop="auth"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		soapAction := r.Header.Get("SoapAction")
		if strings.Contains(soapAction, "Hosts:1#GetSpecificHostEntry") {
			respXML := `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<s:Body>
<u:GetSpecificHostEntryResponse xmlns:u="urn:dslforum-org:service:Hosts:1">
<NewIPAddress>198.51.100.77</NewIPAddress>
<NewMACAddress>AA:BB:CC:DD:EE:FF</NewMACAddress>
<NewHostName>SmartTV</NewHostName>
<NewActive>1</NewActive>
</u:GetSpecificHostEntryResponse>
</s:Body>
</s:Envelope>`
			w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, respXML)
			return
		}

		if strings.Contains(soapAction, "X_AVM-DE_HostFilter:1#GetHostEntryByIP") {
			respXML := `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<s:Body>
<u:GetHostEntryByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
<NewHostName>SmartTV</NewHostName>
<NewFilterProfileID>Standard</NewFilterProfileID>
<NewTimeUsed>45</NewTimeUsed>
<NewTimeMax>18000</NewTimeMax>
<NewTicketsInAdvance>0</NewTicketsInAdvance>
<NewTicketValid>0</NewTicketValid>
<NewWANAccess>granted</NewWANAccess>
</u:GetHostEntryByIPResponse>
</s:Body>
</s:Envelope>`
			w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, respXML)
			return
		}

		t.Errorf("Unexpected action: %s", soapAction)
	}))
	defer ts.Close()

	client := fritzbox.NewTR064Client(ts.URL, "admin", "secret")
	filterEntry, devHost, err := client.GetHostEntryByMAC(context.Background(), "AA:BB:CC:DD:EE:FF")
	if err != nil {
		t.Fatalf("GetHostEntryByMAC failed: %v", err)
	}

	if devHost.IPAddress != "198.51.100.77" {
		t.Errorf("Expected IP 198.51.100.77, got %s", devHost.IPAddress)
	}
	if filterEntry.FilterProfileID != "Standard" {
		t.Errorf("Expected FilterProfileID 'Standard', got %s", filterEntry.FilterProfileID)
	}
	if filterEntry.WANAccess != "granted" {
		t.Errorf("Expected WANAccess 'granted', got %s", filterEntry.WANAccess)
	}
}

func TestTR064_AddTicketTimeToHostEntryByMAC(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Digest realm="HTTPS Access",nonce="NONCE_MAC_BONUS",algorithm=MD5,qop="auth"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		soapAction := r.Header.Get("SoapAction")
		if strings.Contains(soapAction, "Hosts:1#GetSpecificHostEntry") {
			respXML := `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<s:Body>
<u:GetSpecificHostEntryResponse xmlns:u="urn:dslforum-org:service:Hosts:1">
<NewIPAddress>198.51.100.88</NewIPAddress>
<NewMACAddress>02:00:00:00:00:02</NewMACAddress>
<NewHostName>example-pc</NewHostName>
<NewInterfaceType>Ethernet</NewInterfaceType>
<NewActive>1</NewActive>
</u:GetSpecificHostEntryResponse>
</s:Body>
</s:Envelope>`
			w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, respXML)
			return
		}

		if strings.Contains(soapAction, "X_AVM-DE_HostFilter:1#AddTicketTimeToHostEntryByIP") {
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), "<NewIPv4Address>198.51.100.88</NewIPv4Address>") {
				t.Errorf("Expected IP 198.51.100.88 in body, got: %s", string(body))
			}
			respXML := `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<s:Body>
<u:AddTicketTimeToHostEntryByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
<NewTimeUsed>10</NewTimeUsed>
<NewTimeMax>18000</NewTimeMax>
<NewTicketsInAdvance>1</NewTicketsInAdvance>
<NewTicketValid>45</NewTicketValid>
</u:AddTicketTimeToHostEntryByIPResponse>
</s:Body>
</s:Envelope>`
			w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, respXML)
			return
		}

		t.Errorf("Unexpected action: %s", soapAction)
	}))
	defer ts.Close()

	client := fritzbox.NewTR064Client(ts.URL, "admin", "secret")
	res, devHost, err := client.AddTicketTimeToHostEntryByMAC(context.Background(), "02:00:00:00:00:02")
	if err != nil {
		t.Fatalf("AddTicketTimeToHostEntryByMAC failed: %v", err)
	}

	if devHost.IPAddress != "198.51.100.88" {
		t.Errorf("Expected IP 198.51.100.88, got %s", devHost.IPAddress)
	}
	if res.TicketValid != 45 {
		t.Errorf("Expected TicketValid 45, got %d", res.TicketValid)
	}
	if res.TicketsInAdvance != 1 {
		t.Errorf("Expected TicketsInAdvance 1, got %d", res.TicketsInAdvance)
	}
}

func TestTR064_DisallowWANAccessByMAC(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Digest realm="HTTPS Access",nonce="NONCE_MAC_WAN",algorithm=MD5,qop="auth"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		soapAction := r.Header.Get("SoapAction")
		if strings.Contains(soapAction, "Hosts:1#GetSpecificHostEntry") {
			respXML := `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<s:Body>
<u:GetSpecificHostEntryResponse xmlns:u="urn:dslforum-org:service:Hosts:1">
<NewIPAddress>198.51.100.88</NewIPAddress>
<NewMACAddress>02:00:00:00:00:02</NewMACAddress>
<NewHostName>example-pc</NewHostName>
<NewInterfaceType>Ethernet</NewInterfaceType>
<NewActive>1</NewActive>
</u:GetSpecificHostEntryResponse>
</s:Body>
</s:Envelope>`
			w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, respXML)
			return
		}

		if strings.Contains(soapAction, "X_AVM-DE_HostFilter:1#DisallowWANAccessByIP") {
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), "<NewIPv4Address>198.51.100.88</NewIPv4Address>") {
				t.Errorf("Expected IP 198.51.100.88 in body, got: %s", string(body))
			}
			if !strings.Contains(string(body), "<NewDisallow>1</NewDisallow>") {
				t.Errorf("Expected NewDisallow 1 in body, got: %s", string(body))
			}
			respXML := `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
<s:Body>
<u:DisallowWANAccessByIPResponse xmlns:u="urn:dslforum-org:service:X_AVM-DE_HostFilter:1">
</u:DisallowWANAccessByIPResponse>
</s:Body>
</s:Envelope>`
			w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, respXML)
			return
		}

		t.Errorf("Unexpected action: %s", soapAction)
	}))
	defer ts.Close()

	client := fritzbox.NewTR064Client(ts.URL, "admin", "secret")
	devHost, err := client.DisallowWANAccessByMAC(context.Background(), "02:00:00:00:00:02", true)
	if err != nil {
		t.Fatalf("DisallowWANAccessByMAC failed: %v", err)
	}

	if devHost.IPAddress != "198.51.100.88" {
		t.Errorf("Expected IP 198.51.100.88, got %s", devHost.IPAddress)
	}
}


