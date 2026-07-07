package dbusapi

const (
	// Daemon D-Bus names.
	DaemonBusName    = "org.freedesktop.nm_xrayd"
	DaemonObjectPath = "/org/freedesktop/nm_xrayd"
	DaemonInterface  = "org.freedesktop.nm_xrayd"

	// VPN plugin D-Bus names (NetworkManager convention).
	VPNBusName    = "org.freedesktop.NetworkManager.xray"
	VPNObjectPath = "/org/freedesktop/NetworkManager/VPN/Plugin"
	VPNInterface  = "org.freedesktop.NetworkManager.VPN.Plugin"

	// VPN connection data keys (NM setting vpn.data).
	KeySubscriptionURL = "subscription-url"
	KeySelectedNodeID  = "selected-node-id"
	KeySelectedNode    = "selected-node-name"
	KeyXrayBinary      = "xray-binary"
)

// NMVpnServiceState mirrors NetworkManager vpn service states.
const (
	VPNStateInit      uint32 = 1
	VPNStateShutdown  uint32 = 2
	VPNStateStarting  uint32 = 3
	VPNStateStarted   uint32 = 4
	VPNStateStopping  uint32 = 5
	VPNStateStopped   uint32 = 6
)

// NMVpnPluginFailure mirrors NetworkManager VPN plugin failure reasons.
const (
	VPNFailureLoginFailed    uint32 = 0
	VPNFailureConnectFailed  uint32 = 1
	VPNFailureBadIPConfig    uint32 = 2
	VPNFailureBadState       uint32 = 3
)

// VPN config keys emitted in Config signal.
const (
	VPNConfigHasIP4 = "has-ip4"
	VPNConfigHasIP6 = "has-ip6"
	VPNConfigTunDev = "tundev"
	VPNConfigGateway = "gateway" // NM_VPN_PLUGIN_CONFIG_EXT_GATEWAY
	VPNConfigMTU    = "mtu"
)

// VPN ip4-config keys emitted in Ip4Config signal.
const (
	VPNIP4Address         = "address"
	VPNIP4Prefix          = "prefix"
	VPNIP4InternalGateway = "internal-gateway"
	VPNIP4NeverDefault    = "never-default"
	VPNIP4TunDev          = "tundev"
)
