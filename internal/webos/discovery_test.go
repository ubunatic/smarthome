package webos

import (
	"testing"
)

func TestParseSsdpPacket(t *testing.T) {
	packet := "HTTP/1.1 200 OK\r\n" +
		"Location: http://198.51.100.50:1983/\r\n" +
		"Server: Linux/3.10.19 UPnP/1.0 webOS TV\r\n" +
		"USN: uuid:1234-5678::urn:lge-com:service:webos-second-screen:1\r\n" +
		"ST: urn:lge-com:service:webos-second-screen:1\r\n" +
		"DLNADeviceName.lge.com: LG%20webOS%20TV\r\n" +
		"\r\n"

	headers := ParseSsdpPacket([]byte(packet))

	if headers["location"] != "http://198.51.100.50:1983/" {
		t.Errorf("expected location http://198.51.100.50:1983/, got %s", headers["location"])
	}
	if headers["server"] != "Linux/3.10.19 UPnP/1.0 webOS TV" {
		t.Errorf("expected server header, got %s", headers["server"])
	}
	if headers["dlnadevicename.lge.com"] != "LG%20webOS%20TV" {
		t.Errorf("expected dlna device name LG%%20webOS%%20TV, got %s", headers["dlnadevicename.lge.com"])
	}
}
