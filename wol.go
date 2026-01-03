package main

import (
	"errors"
	"fmt"
	"net"
	"os/exec"
)

// MagicPacket represents a Wake-on-LAN magic packet.
type MagicPacket [102]byte

// NewMagicPacket creates a new magic packet for the given MAC address.
func NewMagicPacket(mac net.HardwareAddr) (MagicPacket, error) {
	if len(mac) != 6 {
		return MagicPacket{}, errors.New("invalid MAC address length")
	}

	var packet MagicPacket

	// First 6 bytes are 0xFF
	for i := 0; i < 6; i++ {
		packet[i] = 0xFF
	}

	// Followed by 16 repetitions of the MAC address
	for i := 0; i < 16; i++ {
		copy(packet[6+i*6:], mac)
	}

	return packet, nil
}

// Wake sends a magic packet to the given MAC address via UDP broadcast.
func Wake(macAddr string) error {
	mac, err := net.ParseMAC(macAddr)
	if err != nil {
		return fmt.Errorf("parsing MAC address: %w", err)
	}

	packet, err := NewMagicPacket(mac)
	if err != nil {
		return err
	}

	// We send to the local broadcast address on port 9 (standard WoL port)
	addr, err := net.ResolveUDPAddr("udp", "255.255.255.255:9")
	if err != nil {
		return fmt.Errorf("resolving UDP address: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return fmt.Errorf("dialing UDP: %w", err)
	}
	defer conn.Close()

	_, err = conn.Write(packet[:])
	if err != nil {
		return fmt.Errorf("writing packet: %w", err)
	}

	// Also try broadcasting on all interfaces for better reliability
	interfaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range interfaces {
			if iface.Flags&net.FlagBroadcast != 0 && iface.Flags&net.FlagUp != 0 {
				addrs, err := iface.Addrs()
				if err != nil {
					continue
				}
				for _, a := range addrs {
					if ipnet, ok := a.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
						if ip4 := ipnet.IP.To4(); ip4 != nil {
							// Calculate broadcast address
							binaryIP := ip4
							mask := ipnet.Mask
							broadcast := make(net.IP, len(binaryIP))
							for i := 0; i < len(binaryIP); i++ {
								broadcast[i] = binaryIP[i] | ^mask[i]
							}

							bAddr, err := net.ResolveUDPAddr("udp", broadcast.String()+":9")
							if err == nil {
								c, err := net.DialUDP("udp", nil, bAddr)
								if err == nil {
									c.Write(packet[:])
									c.Close()
								}
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// Poweroff sends a remote poweroff command via SSH.
func Poweroff(username, ip string) error {
	if username == "" || ip == "" {
		return fmt.Errorf("username and IP are required for poweroff")
	}
	addr := fmt.Sprintf("%s@%s", username, ip)
	// -o BatchMode=yes: Prevents interactive prompts (passwords, host key confirmation)
	// -o ConnectTimeout=5: Fails fast if host is down
	cmd := exec.Command("ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=5", addr, "sudo poweroff")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("SSH failed: %w. Output: %s", err, string(output))
	}
	return nil
}
