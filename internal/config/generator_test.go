package config

import (
	"strings"
	"testing"

	"github.com/gossipauthorxpm/networkmanager-vless/internal/node"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/parse"
)

func TestGenerate_VLESSRealityTUN(t *testing.T) {
	raw := "vless://453da93e-4074-427a-b8d9-b56a1e5bfedf@n02.simplifymy.work:1135" +
		"?type=tcp&security=reality&encryption=none&pbk=abc&fp=firefox&sni=n01.simplifymy.work&sid=6b&flow=xtls-rprx-vision"
	p, err := parse.ParseVLESS(raw)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := Generate(p, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Inbounds) != 1 || cfg.Inbounds[0].Protocol != "tun" {
		t.Fatalf("inbound: %+v", cfg.Inbounds)
	}
	if cfg.Inbounds[0].Settings.Name != "xray0" {
		t.Fatalf("tun name: %s", cfg.Inbounds[0].Settings.Name)
	}

	proxy := cfg.Outbounds[0]
	if proxy.Protocol != "vless" {
		t.Fatalf("outbound: %s", proxy.Protocol)
	}
	if proxy.StreamSettings == nil || proxy.StreamSettings.Security != "reality" {
		t.Fatal("expected reality stream settings")
	}

	rawJSON, err := MarshalJSON(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawJSON), `"protocol": "tun"`) {
		t.Fatal("missing tun in json")
	}
	if cfg.Routing.Rules[0].Domain == nil || cfg.Routing.Rules[0].Domain[0] != p.Address {
		t.Fatalf("expected domain bypass rule, got %+v", cfg.Routing.Rules[0])
	}
}

func TestGenerate_PhysicalIface(t *testing.T) {
	p := &node.Profile{Address: "203.0.113.10", Port: 443, UUID: "test"}
	opts := DefaultOptions()
	opts.PhysicalIface = "enp42s0"
	cfg, err := Generate(p, opts)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Inbounds[0].Settings.AutoOutboundsInterface != "enp42s0" {
		t.Fatalf("iface: %q", cfg.Inbounds[0].Settings.AutoOutboundsInterface)
	}
	rawJSON, err := MarshalJSON(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawJSON), `"autoOutboundsInterface": "enp42s0"`) {
		t.Fatal("missing autoOutboundsInterface in json")
	}
}

func TestGenerate_ServerBypassUsesIPForLiteral(t *testing.T) {
	p := &node.Profile{Address: "203.0.113.10", Port: 443, UUID: "test"}
	cfg, err := Generate(p, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Routing.Rules[0].IP == nil || cfg.Routing.Rules[0].IP[0] != "203.0.113.10" {
		t.Fatalf("expected ip bypass rule, got %+v", cfg.Routing.Rules[0])
	}
}
