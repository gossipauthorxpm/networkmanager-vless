package netmgr

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gossipauthorxpm/networkmanager-vless/internal/netutil"
	"github.com/vishvananda/netlink"
)

const routeTable = 1001

// Snapshot stores OS network state for rollback.
type Snapshot struct {
	mu          sync.Mutex
	tunName     string
	serverIP    string
	rulesAdded  []netlink.Rule
	routesAdded []netlink.Route
	addrsAdded  []netlink.Addr
}

// Manager applies Linux policy routing for Xray TUN.
type Manager struct {
	snap Snapshot
}

// Setup configures bypass route to the proxy server and default route via TUN.
func (m *Manager) Setup(tunName, serverHost, tunGateway string) error {
	m.snap.mu.Lock()
	defer m.snap.mu.Unlock()

	if m.snap.tunName != "" {
		return fmt.Errorf("network already configured")
	}

	serverIPs, err := netutil.ResolveIPv4s(serverHost)
	if err != nil {
		return fmt.Errorf("resolve server %s: %w", serverHost, err)
	}

	link, err := netlink.LinkByName(tunName)
	if err != nil {
		return fmt.Errorf("find tun %s: %w", tunName, err)
	}
	if err := ensureLinkUp(link); err != nil {
		return fmt.Errorf("bring up tun %s: %w", tunName, err)
	}
	if addr, err := ensureTUNAddress(link, tunGateway); err != nil {
		return fmt.Errorf("assign tun address: %w", err)
	} else if addr != nil {
		m.snap.addrsAdded = append(m.snap.addrsAdded, *addr)
	}

	defaultRoute, err := defaultRouteViaPhysical()
	if err != nil {
		return fmt.Errorf("detect default route: %w", err)
	}

	for _, dst := range bypassCIDRs(defaultRoute, serverIPs) {
		bypass := netlink.Route{
			LinkIndex: defaultRoute.LinkIndex,
			Dst:       dst,
			Gw:        defaultRoute.Gw,
			Table:     routeTable,
		}
		if err := netlink.RouteAdd(&bypass); err != nil {
			_ = m.rollbackLocked()
			return fmt.Errorf("add bypass route %s: %w", dst, err)
		}
		m.snap.routesAdded = append(m.snap.routesAdded, bypass)
	}

	tunRoute := netlink.Route{
		LinkIndex: link.Attrs().Index,
		Dst:       ipNet("0.0.0.0/0"),
		Table:     routeTable,
	}
	if err := netlink.RouteAdd(&tunRoute); err != nil {
		_ = m.rollbackLocked()
		return fmt.Errorf("add tun default route: %w", err)
	}
	m.snap.routesAdded = append(m.snap.routesAdded, tunRoute)

	rule := netlink.NewRule()
	rule.Family = netlink.FAMILY_V4
	rule.Priority = 50
	rule.Table = routeTable
	if err := netlink.RuleAdd(rule); err != nil {
		_ = m.rollbackLocked()
		return fmt.Errorf("add ip rule: %w", err)
	}
	m.snap.rulesAdded = append(m.snap.rulesAdded, *rule)

	m.snap.tunName = tunName
	m.snap.serverIP = strings.Join(serverIPs, ",")
	return nil
}

// Teardown restores previous routing state.
func (m *Manager) Teardown() error {
	m.snap.mu.Lock()
	defer m.snap.mu.Unlock()
	return m.rollbackLocked()
}

func (m *Manager) rollbackLocked() error {
	var errs []error
	for i := len(m.snap.rulesAdded) - 1; i >= 0; i-- {
		if err := netlink.RuleDel(&m.snap.rulesAdded[i]); err != nil {
			errs = append(errs, err)
		}
	}
	for i := len(m.snap.routesAdded) - 1; i >= 0; i-- {
		if err := netlink.RouteDel(&m.snap.routesAdded[i]); err != nil {
			errs = append(errs, err)
		}
	}
	for i := len(m.snap.addrsAdded) - 1; i >= 0; i-- {
		link, err := netlink.LinkByName(m.snap.tunName)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if err := netlink.AddrDel(link, &m.snap.addrsAdded[i]); err != nil {
			errs = append(errs, err)
		}
	}
	m.snap.tunName = ""
	m.snap.serverIP = ""
	m.snap.rulesAdded = nil
	m.snap.routesAdded = nil
	m.snap.addrsAdded = nil
	if len(errs) > 0 {
		return fmt.Errorf("rollback partial failure: %v", errs)
	}
	return nil
}

// WaitForTUN blocks until the interface exists.
func WaitForTUN(name string, timeout time.Duration) (netlink.Link, error) {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		link, err := netlink.LinkByName(name)
		if err == nil {
			return link, nil
		}
		lastErr = err
		time.Sleep(200 * time.Millisecond)
	}
	return nil, fmt.Errorf("tun %s not ready: %w", name, lastErr)
}

func ensureLinkUp(link netlink.Link) error {
	if link.Attrs().Flags&net.FlagUp != 0 {
		return nil
	}
	return netlink.LinkSetUp(link)
}

func ensureTUNAddress(link netlink.Link, gatewayCIDR string) (*netlink.Addr, error) {
	want, err := hostIPNet(gatewayCIDR)
	if err != nil {
		return nil, err
	}
	addrs, err := netlink.AddrList(link, netlink.FAMILY_V4)
	if err != nil {
		return nil, err
	}
	for _, a := range addrs {
		if sameIPNet(a.IPNet, want) {
			return nil, nil
		}
	}
	addr := &netlink.Addr{IPNet: want}
	if err := netlink.AddrAdd(link, addr); err != nil {
		return nil, err
	}
	return addr, nil
}

func sameIPNet(a, b *net.IPNet) bool {
	if a == nil || b == nil {
		return a == b
	}
	onesA, bitsA := a.Mask.Size()
	onesB, bitsB := b.Mask.Size()
	return bitsA == bitsB && onesA == onesB && a.IP.Equal(b.IP)
}

func defaultRouteViaPhysical() (*netlink.Route, error) {
	routes, err := netlink.RouteList(nil, netlink.FAMILY_V4)
	if err != nil {
		return nil, err
	}
	var best *netlink.Route
	for i := range routes {
		r := &routes[i]
		if !isDefaultRoute(r) || !isMainTable(r.Table) {
			continue
		}
		link, err := netlink.LinkByIndex(r.LinkIndex)
		if err != nil {
			continue
		}
		if isTunnelLink(link) {
			continue
		}
		if best == nil || r.Priority < best.Priority {
			best = r
		}
	}
	if best == nil {
		return nil, fmt.Errorf("no default route found")
	}
	return best, nil
}

// PhysicalDefaultGatewayIP returns the current IPv4 default gateway on a physical interface.
func PhysicalDefaultGatewayIP() (net.IP, error) {
	r, err := defaultRouteViaPhysical()
	if err != nil {
		return nil, err
	}
	return r.Gw, nil
}

// HostCIDR parses "address/prefix" keeping the host portion of the address.
func HostCIDR(cidr string) (net.IP, int, error) {
	n, err := hostIPNet(cidr)
	if err != nil {
		return nil, 0, err
	}
	ones, bits := n.Mask.Size()
	if bits != 32 {
		return nil, 0, fmt.Errorf("invalid ipv4 cidr %q", cidr)
	}
	return n.IP, ones, nil
}

// PhysicalInterfaceName returns the interface used for the current default route.
func PhysicalInterfaceName() (string, error) {
	r, err := defaultRouteViaPhysical()
	if err != nil {
		return "", err
	}
	link, err := netlink.LinkByIndex(r.LinkIndex)
	if err != nil {
		return "", err
	}
	return link.Attrs().Name, nil
}

func bypassCIDRs(defaultRoute *netlink.Route, serverIPs []string) []*net.IPNet {
	seen := map[string]struct{}{}
	var out []*net.IPNet
	add := func(cidr string) {
		if cidr == "" {
			return
		}
		n := ipNet(cidr)
		if n == nil {
			return
		}
		key := n.String()
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, n)
	}
	if defaultRoute.Gw != nil {
		add(defaultRoute.Gw.String() + "/32")
	}
	if link, err := netlink.LinkByIndex(defaultRoute.LinkIndex); err == nil {
		addrs, err := netlink.AddrList(link, netlink.FAMILY_V4)
		if err == nil {
			for _, a := range addrs {
				add(a.IPNet.String())
			}
		}
	}
	for _, ip := range serverIPs {
		add(ip + "/32")
	}
	for _, dns := range []string{"1.1.1.1", "8.8.8.8", "8.8.4.4"} {
		add(dns + "/32")
	}
	for _, priv := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"} {
		add(priv)
	}
	return out
}

func hostIPNet(cidr string) (*net.IPNet, error) {
	hostStr, prefixStr, ok := strings.Cut(cidr, "/")
	if !ok {
		return nil, fmt.Errorf("invalid cidr %q", cidr)
	}
	ip := net.ParseIP(hostStr)
	if ip == nil {
		return nil, fmt.Errorf("invalid cidr %q", cidr)
	}
	ip = ip.To4()
	if ip == nil {
		return nil, fmt.Errorf("invalid ipv4 cidr %q", cidr)
	}
	ones, err := strconv.Atoi(prefixStr)
	if err != nil || ones < 0 || ones > 32 {
		return nil, fmt.Errorf("invalid prefix in %q", cidr)
	}
	return &net.IPNet{IP: ip, Mask: net.CIDRMask(ones, 32)}, nil
}

func isDefaultRoute(r *netlink.Route) bool {
	if r.Gw == nil {
		return false
	}
	if r.Dst == nil {
		return true
	}
	ones, bits := r.Dst.Mask.Size()
	return bits == 32 && ones == 0
}

func isMainTable(table int) bool {
	return table == 0 || table == 254
}

func isTunnelLink(link netlink.Link) bool {
	switch link.Type() {
	case "tun", "tap", "sit", "gre", "gretap", "ip6tnl", "ip6gre":
		return true
	}
	name := link.Attrs().Name
	return name == "lo" || len(name) >= 3 && (name[:3] == "tun" || name[:3] == "tap")
}

func ipNet(cidr string) *net.IPNet {
	_, n, err := net.ParseCIDR(cidr)
	if err != nil {
		ip := net.ParseIP(cidr)
		if ip == nil {
			return nil
		}
		if ip.To4() != nil {
			return &net.IPNet{IP: ip.To4(), Mask: net.CIDRMask(32, 32)}
		}
		return &net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)}
	}
	return n
}
