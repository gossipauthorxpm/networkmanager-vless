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
	rule := cfg.Routing.Rules[0]
	if rule.OutboundTag != "direct" {
		t.Fatalf("expected direct bypass rule, got %+v", rule)
	}
	if rule.Domain != nil && rule.Domain[0] == p.Address {
		return
	}
	if rule.IP != nil && len(rule.IP) > 0 {
		return
	}
	t.Fatalf("expected domain or ip bypass rule, got %+v", rule)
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

func TestGenerate_DirectOutboundNoStreamSettings(t *testing.T) {
	p := &node.Profile{Address: "203.0.113.10", Port: 443, UUID: "test"}
	opts := DefaultOptions()
	opts.PhysicalIface = "enp42s0"
	cfg, err := Generate(p, opts)
	if err != nil {
		t.Fatal(err)
	}
	direct := cfg.Outbounds[1]
	if direct.Tag != "direct" {
		t.Fatalf("outbound: %+v", direct)
	}
	if direct.StreamSettings != nil {
		t.Fatalf("direct outbound must not set streamSettings, got %+v", direct.StreamSettings)
	}
	raw, err := MarshalJSON(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"network": ""`) {
		t.Fatal("config must not contain empty network field")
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
