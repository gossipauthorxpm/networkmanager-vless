package parse

import (
	"testing"
)

func TestParseVLESS_Reality(t *testing.T) {
	raw := "vless://453da93e-4074-427a-b8d9-b56a1e5bfedf@n02.simplifymy.work:1135" +
		"?type=tcp&security=reality&encryption=none" +
		"&pbk=0OjbaFdJ3LVEpRBR4dfX2dnZK5ZdBGK58lKbvPaABg8" +
		"&fp=firefox&sni=n01.simplifymy.work&sid=6b7294d7b5ec&spx=%2F&flow=xtls-rprx-vision" +
		"#Germany"

	p, err := ParseVLESS(raw)
	if err != nil {
		t.Fatalf("ParseVLESS: %v", err)
	}
	if p.Address != "n02.simplifymy.work" || p.Port != 1135 {
		t.Fatalf("host/port: %s:%d", p.Address, p.Port)
	}
	if p.UUID != "453da93e-4074-427a-b8d9-b56a1e5bfedf" {
		t.Fatalf("uuid: %s", p.UUID)
	}
	if p.Config.Security != "reality" || p.Config.Flow != "xtls-rprx-vision" {
		t.Fatalf("security/flow: %s %s", p.Config.Security, p.Config.Flow)
	}
	if p.Config.PublicKey == "" || p.Config.SNI == "" {
		t.Fatalf("reality params missing")
	}
	if p.ID == "" {
		t.Fatal("expected stable id")
	}
}
