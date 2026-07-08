package nmvpn

import (
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusapi"
)

func TestExtractVPNData_FromDataDict(t *testing.T) {
	conn := map[string]map[string]dbus.Variant{
		"vpn": {
			"data": dbus.MakeVariant(map[string]string{
				dbusapi.KeySubscriptionURL: "https://example.test/sub",
				dbusapi.KeySelectedNodeID:  "node-1",
				dbusapi.KeySelectedNode:    "Germany",
			}),
		},
	}

	subURL, nodeID, nodeName := extractVPNData(conn)
	if subURL != "https://example.test/sub" || nodeID != "node-1" || nodeName != "Germany" {
		t.Fatalf("unexpected values: %q %q %q", subURL, nodeID, nodeName)
	}
}

func TestExtractVPNData_ASvStyle(t *testing.T) {
	conn := map[string]map[string]dbus.Variant{
		"vpn": {
			"service-type": dbus.MakeVariant("org.freedesktop.NetworkManager.xray"),
			"data": dbus.MakeVariant(map[string]dbus.Variant{
				dbusapi.KeySubscriptionURL: dbus.MakeVariant("https://example.test/sub"),
				dbusapi.KeySelectedNodeID:  dbus.MakeVariant("node-1"),
				dbusapi.KeySelectedNode:    dbus.MakeVariant("Germany"),
			}),
		},
	}

	subURL, nodeID, nodeName := extractVPNData(conn)
	if subURL != "https://example.test/sub" || nodeID != "node-1" || nodeName != "Germany" {
		t.Fatalf("unexpected values: %q %q %q", subURL, nodeID, nodeName)
	}
}

func TestNeedSecrets_NeverBlocks(t *testing.T) {
	p := &Plugin{}
	setting, err := p.NeedSecrets(map[string]map[string]dbus.Variant{})
	if err != nil || setting != "" {
		t.Fatalf("expected no secrets required, got %q %v", setting, err)
	}
}

func TestExtractVPNData_DataWinsOverSecrets(t *testing.T) {
	conn := map[string]map[string]dbus.Variant{
		"vpn": {
			"data": dbus.MakeVariant(map[string]string{
				dbusapi.KeySelectedNodeID: "node-new",
				dbusapi.KeySelectedNode:   "Germany",
			}),
			"secrets": dbus.MakeVariant(map[string]string{
				dbusapi.KeySelectedNodeID: "node-old",
				dbusapi.KeySelectedNode:   "Armenia",
			}),
		},
	}

	_, nodeID, nodeName := extractVPNData(conn)
	if nodeID != "node-new" || nodeName != "Germany" {
		t.Fatalf("expected data to win, got %q %q", nodeID, nodeName)
	}
}

func TestExtractVPNData_FlatKeys(t *testing.T) {
	conn := map[string]map[string]dbus.Variant{
		"vpn": {
			dbusapi.KeySubscriptionURL: dbus.MakeVariant("https://example.test/sub"),
			dbusapi.KeySelectedNodeID:  dbus.MakeVariant("node-1"),
		},
	}

	subURL, nodeID, nodeName := extractVPNData(conn)
	if subURL != "https://example.test/sub" || nodeID != "node-1" || nodeName != "" {
		t.Fatalf("unexpected values: %q %q %q", subURL, nodeID, nodeName)
	}
}
