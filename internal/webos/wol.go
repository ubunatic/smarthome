package webos

import (
	"fmt"
	"net"
)

// DefaultMAC is the example hardware MAC address for Wake-on-LAN.
const DefaultMAC = "00:11:22:33:44:55"

// DefaultOledWiredMAC is the wired Ethernet interface MAC address for Example TV OLED TV.
const DefaultOledWiredMAC = "02:00:00:00:00:01"

// DefaultOledWifiMAC is the Wi-Fi interface MAC address for Example TV OLED TV.
const DefaultOledWifiMAC = "02:00:00:00:00:02"

// DefaultBroadcast is the UDP broadcast address used for Wake-on-LAN.
const DefaultBroadcast = "255.255.255.255:9"

// BuildMagicPacket constructs a 102-byte Wake-on-LAN payload:
// 6 bytes of 0xFF followed by 16 repetitions of the target's 6-byte MAC address.
func BuildMagicPacket(macStr string) ([]byte, error) {
	hw, err := net.ParseMAC(macStr)
	if err != nil {
		return nil, fmt.Errorf("invalid MAC address %q: %w", macStr, err)
	}
	if len(hw) != 6 {
		return nil, fmt.Errorf("MAC address %q must be 6 bytes, got %d", macStr, len(hw))
	}

	packet := make([]byte, 6+16*6)
	for i := 0; i < 6; i++ {
		packet[i] = 0xFF
	}
	for i := 0; i < 16; i++ {
		copy(packet[6+i*6:6+(i+1)*6], hw)
	}
	return packet, nil
}

// WakeOnLan sends a Wake-on-LAN Magic Packet to the specified broadcast address.
// If broadcast is empty, DefaultBroadcast is used.
func WakeOnLan(macStr, broadcast string) error {
	if broadcast == "" {
		broadcast = DefaultBroadcast
	}

	packet, err := BuildMagicPacket(macStr)
	if err != nil {
		return err
	}

	dstAddr, err := net.ResolveUDPAddr("udp4", broadcast)
	if err != nil {
		return fmt.Errorf("resolving UDP broadcast address %q: %w", broadcast, err)
	}

	conn, err := net.DialUDP("udp4", nil, dstAddr)
	if err != nil {
		return fmt.Errorf("dialing UDP broadcast %q: %w", broadcast, err)
	}
	defer conn.Close()

	n, err := conn.Write(packet)
	if err != nil {
		return fmt.Errorf("writing WOL magic packet to %q: %w", broadcast, err)
	}
	if n != len(packet) {
		return fmt.Errorf("short write sending WOL packet: wrote %d of %d bytes", n, len(packet))
	}

	return nil
}

// WakeOnLanMulti sends Wake-on-LAN Magic Packets for multiple MAC addresses to the broadcast address.
// If broadcast is empty, DefaultBroadcast is used. Returns joined errors if any send fails.
func WakeOnLanMulti(broadcast string, macs ...string) error {
	var errs []error
	for _, mac := range macs {
		if mac == "" {
			continue
		}
		if err := WakeOnLan(mac, broadcast); err != nil {
			errs = append(errs, fmt.Errorf("waking MAC %s: %w", mac, err))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("failed to wake some target(s): %v", errs)
	}
	return nil
}

