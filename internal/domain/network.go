package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const (
	MaxInterfaceNameLen = 15

	MinIpv4MTU         = 576
	MaxMTU             = 65535
	DefaultUnderlayMTU = 1500

	VXLANIpv4Overhead = 50 // 20 IPv4 + 8 UDP + 8 VXLAN + 14 Internal Ethernet
	VXLANIPv6Overhead = 70 // 40 IPv6 + 8 UDP + 8 VXLAN + 14 Internal Ethernet
	VLAN8021QOverhead = 4
)

// ValidateInterfaceName checks if the provided interface name is valid according to the constraints defined in the CNI specification. It returns an error if the name is invalid.
func ValidateInterfaceName(name string) error {
	if len(name) == 0 || len(name) > MaxInterfaceNameLen {
		return fmt.Errorf("%w: length %d out [1, %d]", ErrInvalidInterface, len(name), MaxInterfaceNameLen)
	}
	if name == "." || name == ".." {
		return fmt.Errorf("%w: not leased %q", ErrInvalidInterface, name)
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c <= 0x20 || c >= 0x7f || c == '/' || c == ':' {
			return fmt.Errorf("%w: invalid character %q at position %d", ErrInvalidInterface, c, i)
		}
	}
	return nil
}

// HostVethName returns the name of the veth pair used by the host to connect the container to the underlay network.
func HostVethName(containerID, ifName string) string {
	sum := sha256.Sum256([]byte(containerID + "\x00" + ifName))
	return "veth" + hex.EncodeToString(sum[:])[:11]
}
