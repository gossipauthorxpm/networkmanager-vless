package dbusapi

import "encoding/binary"

// IPv4ToU32 encodes an IPv4 address the way NetworkManager VPN plugins expect (native u32).
func IPv4ToU32(ip []byte) uint32 {
	if len(ip) != 4 {
		return 0
	}
	return binary.NativeEndian.Uint32(ip)
}
