package netmgr

import (
	"net"
	"testing"

	"github.com/vishvananda/netlink"
)

func TestIsDefaultRoute(t *testing.T) {
	gw := net.ParseIP("192.168.1.1")
	_, cidr, _ := net.ParseCIDR("0.0.0.0/0")

	tests := []struct {
		name string
		r    netlink.Route
		want bool
	}{
		{"nil dst", netlink.Route{Gw: gw}, true},
		{"0.0.0.0/0", netlink.Route{Gw: gw, Dst: cidr}, true},
		{"no gw", netlink.Route{Dst: cidr}, false},
		{"host route", netlink.Route{Gw: gw, Dst: &net.IPNet{IP: net.ParseIP("1.2.3.4"), Mask: net.CIDRMask(32, 32)}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isDefaultRoute(&tt.r); got != tt.want {
				t.Fatalf("isDefaultRoute() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsMainTable(t *testing.T) {
	if !isMainTable(0) || !isMainTable(254) {
		t.Fatal("expected 0 and 254 to be main table")
	}
	if isMainTable(1001) {
		t.Fatal("expected 1001 not to be main table")
	}
}

func TestSameIPNet(t *testing.T) {
	_, a, _ := net.ParseCIDR("198.18.0.1/15")
	_, b, _ := net.ParseCIDR("198.18.0.1/15")
	_, c, _ := net.ParseCIDR("10.0.0.1/24")
	if !sameIPNet(a, b) {
		t.Fatal("expected equal CIDRs")
	}
	if sameIPNet(a, c) {
		t.Fatal("expected different CIDRs")
	}
}

func TestBypassCIDRsIncludesGatewayAndServer(t *testing.T) {
	gw := net.ParseIP("192.168.1.1")
	r := &netlink.Route{Gw: gw, LinkIndex: 1}
	cidrs := bypassCIDRs(r, []string{"203.0.113.5"})
	if len(cidrs) < 5 {
		t.Fatalf("expected gateway, server, dns and private bypasses, got %d", len(cidrs))
	}
	foundGW, foundSrv, foundPriv := false, false, false
	for _, n := range cidrs {
		if n.IP.Equal(gw) {
			foundGW = true
		}
		if n.IP.Equal(net.ParseIP("203.0.113.5")) {
			foundSrv = true
		}
		if n.String() == "10.0.0.0/8" {
			foundPriv = true
		}
	}
	if !foundGW || !foundSrv || !foundPriv {
		t.Fatalf("cidrs=%v", cidrs)
	}
}

func TestHostCIDR(t *testing.T) {
	ip, prefix, err := HostCIDR("198.18.0.1/15")
	if err != nil {
		t.Fatal(err)
	}
	if ip.String() != "198.18.0.1" || prefix != 15 {
		t.Fatalf("got %s/%d", ip, prefix)
	}
	n, err := hostIPNet("198.18.0.1/15")
	if err != nil {
		t.Fatal(err)
	}
	if n.IP.String() != "198.18.0.1" {
		t.Fatalf("hostIPNet normalized to network address %s", n.IP)
	}
}
