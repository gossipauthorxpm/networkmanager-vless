package dbusapi

import (
	"net"
	"testing"
)

func TestIPv4ToU32(t *testing.T) {
	ip := net.ParseIP("192.168.1.1").To4()
	got := IPv4ToU32(ip)
	if got == 0 {
		t.Fatal("expected non-zero encoding")
	}
}
