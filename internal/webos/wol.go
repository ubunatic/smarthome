package webos

import (
	"errors"
	"fmt"
	"net"
)

// ErrNoMAC is returned when a Wake-on-LAN send has no target MAC address.
// Discovered or configured MACs are required; nothing is sent to a placeholder.
var ErrNoMAC = errors.New("no TV MAC configured: run 'smarthome tv discover' with the TV on, or set one with 'smarthome tv config --mac <mac>'")

// DefaultBroadcast is the UDP broadcast address used for Wake-on-LAN.
const DefaultBroadcast = "255.255.255.255:9"

// WakeTargets returns the unique, canonical, non-empty MAC addresses from macs.
// It returns ErrNoMAC when no MAC address is given, so callers never send to nothing.
func WakeTargets(macs ...string) ([]string, error) {
	seen := make(map[string]bool)
	var targets []string
	for _, m := range macs {
		can := CanonicalMAC(m)
		if can == "" || seen[can] {
			continue
		}
		seen[can] = true
		targets = append(targets, can)
	}
	if len(targets) == 0 {
		return nil, ErrNoMAC
	}
	return targets, nil
}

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
// If broadcast is empty, DefaultBroadcast is used. Returns ErrNoMAC when no MAC is given
// and joined errors if any send fails.
func WakeOnLanMulti(broadcast string, macs ...string) error {
	var errs []error
	sent := 0
	for _, mac := range macs {
		if mac == "" {
			continue
		}
		sent++
		if err := WakeOnLan(mac, broadcast); err != nil {
			errs = append(errs, fmt.Errorf("waking MAC %s: %w", mac, err))
		}
	}
	if sent == 0 {
		return ErrNoMAC
	}
	if len(errs) > 0 {
		return fmt.Errorf("failed to wake some target(s): %v", errs)
	}
	return nil
}
