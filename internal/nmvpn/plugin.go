package nmvpn

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/config"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusapi"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusclient"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/netmgr"
)

// Plugin implements NetworkManager VPN.Plugin D-Bus interface.
type Plugin struct {
	conn   *dbus.Conn
	mu     sync.Mutex
	client *dbusclient.Client
}

// NewPlugin creates a VPN plugin bound to a D-Bus connection.
func NewPlugin(conn *dbus.Conn) *Plugin {
	return &Plugin{conn: conn, client: dbusclient.New(conn)}
}

// Connect is called by NetworkManager to start VPN.
func (p *Plugin) Connect(connection map[string]map[string]dbus.Variant) *dbus.Error {
	return p.connect(connection, false)
}

// ConnectInteractive allows interactive node selection.
func (p *Plugin) ConnectInteractive(connection map[string]map[string]dbus.Variant, _ map[string]dbus.Variant) *dbus.Error {
	return p.connect(connection, true)
}

func (p *Plugin) connect(connection map[string]map[string]dbus.Variant, interactive bool) *dbus.Error {
	p.mu.Lock()
	defer p.mu.Unlock()

	subURL, nodeID, nodeName := extractVPNData(connection)
	if subURL == "" {
		return dbus.MakeFailedError(fmt.Errorf("subscription-url is required"))
	}

	log.Printf("nm-xray-vpn connect: sub=%q nodeID=%q nodeName=%q interactive=%v", subURL, nodeID, nodeName, interactive)

	if interactive && nodeID == "" && nodeName == "" {
		selected, err := runAuthDialog(subURL)
		if err != nil {
			return dbus.MakeFailedError(err)
		}
		nodeID = selected
	}

	if err := p.emitState(dbusapi.VPNStateStarting); err != nil {
		return dbus.MakeFailedError(err)
	}

	if _, err := dbusclient.WaitForDaemon(p.conn, 20); err != nil {
		if startErr := tryStartDaemon(); startErr != nil {
			_ = p.emitFailure(dbusapi.VPNFailureConnectFailed)
			return dbus.MakeFailedError(fmt.Errorf("%v; %v", err, startErr))
		}
		if _, err = dbusclient.WaitForDaemon(p.conn, 40); err != nil {
			_ = p.emitFailure(dbusapi.VPNFailureConnectFailed)
			return dbus.MakeFailedError(err)
		}
	}

	if err := p.client.Connect(subURL, nodeID, nodeName); err != nil {
		_ = p.emitFailure(dbusapi.VPNFailureConnectFailed)
		return dbus.MakeFailedError(err)
	}

	if err := p.emitConfig(); err != nil {
		_ = p.client.Disconnect()
		_ = p.emitFailure(dbusapi.VPNFailureBadIPConfig)
		return dbus.MakeFailedError(err)
	}

	if err := p.emitState(dbusapi.VPNStateStarted); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// Disconnect stops VPN.
func (p *Plugin) Disconnect() *dbus.Error {
	p.mu.Lock()
	defer p.mu.Unlock()

	_ = p.emitState(dbusapi.VPNStateStopping)
	if err := p.client.Disconnect(); err != nil {
		_ = p.emitFailure(dbusapi.VPNFailureConnectFailed)
		return dbus.MakeFailedError(err)
	}
	_ = p.emitState(dbusapi.VPNStateStopped)
	return nil
}

// NeedSecrets reports whether secrets are required.
func (p *Plugin) NeedSecrets(settings map[string]map[string]dbus.Variant) (string, *dbus.Error) {
	// Never block activation on NM secrets agent. Plasma agent round-trips are
	// unreliable for subscription-url stored in vpn.data; ConnectInteractive
	// handles missing fields via nm-xray-auth-dialog.
	logVPNSettings("NeedSecrets", settings)
	return "", nil
}

// NewSecrets applies updated secrets from NM.
func (p *Plugin) NewSecrets(connection map[string]map[string]dbus.Variant) *dbus.Error {
	return nil
}

// Export registers plugin on bus.
func (p *Plugin) Export() error {
	if err := p.conn.Export(p, dbus.ObjectPath(dbusapi.VPNObjectPath), dbusapi.VPNInterface); err != nil {
		return err
	}
	node := &introspect.Node{
		Name: dbusapi.VPNObjectPath,
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			{
				Name: dbusapi.VPNInterface,
				Methods: []introspect.Method{
					{Name: "Connect"},
					{Name: "ConnectInteractive"},
					{Name: "Disconnect"},
					{Name: "NeedSecrets"},
					{Name: "NewSecrets"},
				},
				Signals: []introspect.Signal{
					{Name: "StateChanged", Args: []introspect.Arg{{Name: "state", Type: "u"}}},
					{Name: "Config", Args: []introspect.Arg{{Name: "config", Type: "a{sv}"}}},
					{Name: "Ip4Config", Args: []introspect.Arg{{Name: "ip4config", Type: "a{sv}"}}},
					{Name: "Failure", Args: []introspect.Arg{{Name: "reason", Type: "u"}}},
				},
			},
		},
	}
	return p.conn.Export(introspect.NewIntrospectable(node), dbus.ObjectPath(dbusapi.VPNObjectPath), "org.freedesktop.DBus.Introspectable")
}

// EmitState emits VPN state changed signal.
func (p *Plugin) EmitState(state uint32) error {
	return p.emitState(state)
}

func (p *Plugin) emitState(state uint32) error {
	return p.conn.Emit(dbus.ObjectPath(dbusapi.VPNObjectPath), dbusapi.VPNInterface+".StateChanged", state)
}

func (p *Plugin) emitFailure(reason uint32) error {
	return p.conn.Emit(dbus.ObjectPath(dbusapi.VPNObjectPath), dbusapi.VPNInterface+".Failure", reason)
}

func (p *Plugin) emitConfig() error {
	opts := config.DefaultOptions()
	tunIP, prefix, err := netmgr.HostCIDR(opts.TunGateway)
	if err != nil {
		return err
	}
	extGW, err := netmgr.PhysicalDefaultGatewayIP()
	if err != nil {
		return fmt.Errorf("physical gateway: %w", err)
	}
	v4 := tunIP.To4()
	gw4 := extGW.To4()
	if v4 == nil || gw4 == nil {
		return fmt.Errorf("invalid tun or physical gateway address")
	}
	gwU32 := dbusapi.IPv4ToU32(gw4)
	addrU32 := dbusapi.IPv4ToU32(v4)

	log.Printf("nm-xray-vpn emitConfig: tun=%s addr=%s/%d gateway=%s", opts.TunName, v4, prefix, gw4)

	cfg := map[string]dbus.Variant{
		dbusapi.VPNConfigHasIP4:    dbus.MakeVariant(true),
		dbusapi.VPNConfigHasIP6:    dbus.MakeVariant(false),
		dbusapi.VPNConfigTunDev:    dbus.MakeVariant(opts.TunName),
		dbusapi.VPNConfigGateway:   dbus.MakeVariant(gwU32),
		dbusapi.VPNConfigMTU:       dbus.MakeVariant(uint32(opts.TunMTU)),
	}
	if err := p.conn.Emit(dbus.ObjectPath(dbusapi.VPNObjectPath), dbusapi.VPNInterface+".Config", cfg); err != nil {
		return err
	}

	ip4 := map[string]dbus.Variant{
		dbusapi.VPNIP4Address:         dbus.MakeVariant(addrU32),
		dbusapi.VPNIP4Prefix:          dbus.MakeVariant(uint32(prefix)),
		dbusapi.VPNIP4InternalGateway: dbus.MakeVariant(addrU32),
		dbusapi.VPNIP4NeverDefault:    dbus.MakeVariant(true),
		dbusapi.VPNIP4TunDev:          dbus.MakeVariant(opts.TunName),
		dbusapi.VPNConfigGateway:      dbus.MakeVariant(gwU32),
	}
	return p.conn.Emit(dbus.ObjectPath(dbusapi.VPNObjectPath), dbusapi.VPNInterface+".Ip4Config", ip4)
}

func extractVPNData(connection map[string]map[string]dbus.Variant) (subURL, nodeID, nodeName string) {
	vpn, ok := connection["vpn"]
	if !ok {
		return "", "", ""
	}
	data := vpnDataItems(vpn)
	subURL = data[dbusapi.KeySubscriptionURL]
	nodeID = data[dbusapi.KeySelectedNodeID]
	nodeName = data[dbusapi.KeySelectedNode]
	return subURL, nodeID, nodeName
}

func vpnDataItems(vpn map[string]dbus.Variant) map[string]string {
	out := map[string]string{}
	for k, v := range variantStringMap(vpn["secrets"]) {
		out[k] = v
	}
	for k, v := range variantStringMap(vpn["data"]) {
		out[k] = v
	}
	for _, key := range []string{
		dbusapi.KeySubscriptionURL,
		dbusapi.KeySelectedNodeID,
		dbusapi.KeySelectedNode,
	} {
		if s := variantString(vpn[key]); s != "" {
			out[key] = s
		}
	}
	for k, v := range vpn {
		switch k {
		case "service-type", "persistent", "timeout", "user-name", "data", "secrets":
			continue
		}
		if strings.HasSuffix(k, "-flags") {
			continue
		}
		if m := variantStringMap(v); len(m) > 0 {
			for dk, dv := range m {
				out[dk] = dv
			}
			continue
		}
		if s := variantString(v); s != "" {
			out[k] = s
		}
	}
	return out
}

func logVPNSettings(where string, settings map[string]map[string]dbus.Variant) {
	vpn, ok := settings["vpn"]
	if !ok {
		log.Printf("nm-xray-vpn %s: no vpn section (settings=%d)", where, len(settings))
		return
	}
	keys := make([]string, 0, len(vpn))
	for k := range vpn {
		keys = append(keys, k)
	}
	data := vpnDataItems(vpn)
	log.Printf("nm-xray-vpn %s: vpn keys=%v parsed sub=%q nodeID=%q", where, keys, data[dbusapi.KeySubscriptionURL], data[dbusapi.KeySelectedNodeID])
}

func variantStringMap(v dbus.Variant) map[string]string {
	if v.Value() == nil {
		return nil
	}
	switch m := v.Value().(type) {
	case map[string]string:
		return m
	case map[string]dbus.Variant:
		out := make(map[string]string, len(m))
		for k, val := range m {
			out[k] = variantString(val)
		}
		return out
	case map[string]interface{}:
		out := make(map[string]string, len(m))
		for k, val := range m {
			out[k] = fmt.Sprint(val)
		}
		return out
	case []interface{}:
		// Some dbus bindings decode a{ss} oddly; accept flat pairs.
		out := map[string]string{}
		for i := 0; i+1 < len(m); i += 2 {
			k, ok := m[i].(string)
			if !ok {
				continue
			}
			out[k] = fmt.Sprint(m[i+1])
		}
		return out
	}
	return nil
}

func variantString(v dbus.Variant) string {
	if v.Value() == nil {
		return ""
	}
	if s, ok := v.Value().(string); ok {
		return s
	}
	return fmt.Sprint(v.Value())
}

func runAuthDialog(subURL string) (string, error) {
	candidates := []string{
		"/usr/libexec/nm-xray-auth-dialog",
		"/usr/local/libexec/nm-xray-auth-dialog",
		"nm-xray-auth-dialog",
	}
	var bin string
	for _, c := range candidates {
		if c == "nm-xray-auth-dialog" {
			if p, err := exec.LookPath(c); err == nil {
				bin = p
				break
			}
			continue
		}
		if _, err := os.Stat(c); err == nil {
			bin = c
			break
		}
	}
	if bin == "" {
		return "", fmt.Errorf("nm-xray-auth-dialog not found")
	}
	out, err := exec.Command(bin, "--sub", subURL).Output()
	if err != nil {
		return "", fmt.Errorf("auth dialog: %w", err)
	}
	id := strings.TrimSpace(string(out))
	if id == "" {
		return "", fmt.Errorf("no node selected")
	}
	return id, nil
}

func tryStartDaemon() error {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return fmt.Errorf("systemctl not found")
	}
	return exec.Command("systemctl", "start", "nm-xrayd.service").Run()
}
