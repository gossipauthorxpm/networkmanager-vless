package config

import (
	"encoding/json"
	"fmt"
	"net"

	"github.com/gossipauthorxpm/networkmanager-vless/internal/netutil"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/node"
)

// Options tune generated Xray runtime config.
type Options struct {
	TunName       string
	TunMTU        int
	TunGateway    string
	LogLevel      string
	PhysicalIface string
}

// DefaultOptions returns sensible Linux TUN defaults.
func DefaultOptions() Options {
	return Options{
		TunName:    "xray0",
		TunMTU:     1500,
		TunGateway: "198.18.0.1/15",
		LogLevel:   "error",
	}
}

// XrayConfig is the top-level Xray JSON document.
type XrayConfig struct {
	Log       LogConfig       `json:"log"`
	Inbounds  []Inbound       `json:"inbounds"`
	Outbounds []Outbound      `json:"outbounds"`
	Routing   RoutingConfig   `json:"routing"`
	DNS       *DNSConfig      `json:"dns,omitempty"`
}

type LogConfig struct {
	Loglevel string `json:"loglevel"`
	Access   string `json:"access,omitempty"`
}

type Inbound struct {
	Tag       string         `json:"tag"`
	Protocol  string         `json:"protocol"`
	Settings  TunSettings    `json:"settings"`
	Sniffing  *Sniffing      `json:"sniffing,omitempty"`
}

type TunSettings struct {
	Name                   string   `json:"name"`
	MTU                    int      `json:"mtu"`
	Gateway                []string `json:"gateway,omitempty"`
	AutoOutboundsInterface string   `json:"autoOutboundsInterface,omitempty"`
}

type Sniffing struct {
	Enabled      bool     `json:"enabled"`
	DestOverride []string `json:"destOverride"`
}

type Outbound struct {
	Tag            string          `json:"tag"`
	Protocol       string          `json:"protocol"`
	Settings       json.RawMessage `json:"settings,omitempty"`
	StreamSettings *StreamSettings `json:"streamSettings,omitempty"`
}

type StreamSettings struct {
	Network         string           `json:"network,omitempty"`
	Security        string           `json:"security,omitempty"`
	RealitySettings *RealitySettings `json:"realitySettings,omitempty"`
	TLSSettings     *TLSSettings     `json:"tlsSettings,omitempty"`
	WSSettings      *WSSettings      `json:"wsSettings,omitempty"`
	GRPCSettings    *GRPCSettings    `json:"grpcSettings,omitempty"`
	Sockopt         *Sockopt         `json:"sockopt,omitempty"`
}

type Sockopt struct {
	Interface string `json:"interface,omitempty"`
}

type RealitySettings struct {
	ServerName  string `json:"serverName"`
	Fingerprint string `json:"fingerprint,omitempty"`
	PublicKey   string `json:"publicKey"`
	ShortID     string `json:"shortId,omitempty"`
	SpiderX     string `json:"spiderX,omitempty"`
}

type TLSSettings struct {
	ServerName string `json:"serverName"`
	Fingerprint string `json:"fingerprint,omitempty"`
}

type WSSettings struct {
	Path    string            `json:"path,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

type GRPCSettings struct {
	ServiceName string `json:"serviceName,omitempty"`
}

type RoutingConfig struct {
	DomainStrategy string        `json:"domainStrategy"`
	Rules          []RoutingRule `json:"rules"`
}

type RoutingRule struct {
	Type        string   `json:"type"`
	Domain      []string `json:"domain,omitempty"`
	IP          []string `json:"ip,omitempty"`
	OutboundTag string   `json:"outboundTag"`
}

type DNSConfig struct {
	Servers []any `json:"servers"`
}

type vlessOutboundSettings struct {
	Vnext []vlessVnext `json:"vnext"`
}

type vlessVnext struct {
	Address string      `json:"address"`
	Port    int         `json:"port"`
	Users   []vlessUser `json:"users"`
}

type vlessUser struct {
	ID         string `json:"id"`
	Encryption string `json:"encryption"`
	Flow       string `json:"flow,omitempty"`
}

// Generate builds an Xray config for TUN mode with the given node.
func Generate(p *node.Profile, opts Options) (*XrayConfig, error) {
	if p == nil {
		return nil, fmt.Errorf("node is nil")
	}
	if opts.TunName == "" {
		opts.TunName = DefaultOptions().TunName
	}
	if opts.TunMTU <= 0 {
		opts.TunMTU = DefaultOptions().TunMTU
	}
	if opts.TunGateway == "" {
		opts.TunGateway = DefaultOptions().TunGateway
	}
	if opts.LogLevel == "" {
		opts.LogLevel = DefaultOptions().LogLevel
	}

	proxyOutbound, err := buildVLESSOutbound(p)
	if err != nil {
		return nil, err
	}

	outboundIface := opts.PhysicalIface
	if outboundIface == "" {
		outboundIface = "auto"
	}

	directSettings, _ := json.Marshal(map[string]any{"domainStrategy": "UseIP"})
	blockSettings, _ := json.Marshal(map[string]any{})

	bypassRules := serverBypassRules(p.Address)

	cfg := &XrayConfig{
		Log: LogConfig{Loglevel: opts.LogLevel, Access: "none"},
		Inbounds: []Inbound{{
			Tag:      "tun-in",
			Protocol: "tun",
			Settings: TunSettings{
				Name:                   opts.TunName,
				MTU:                    opts.TunMTU,
				Gateway:                []string{opts.TunGateway},
				AutoOutboundsInterface: outboundIface,
			},
			Sniffing: &Sniffing{
				Enabled:      true,
				DestOverride: []string{"http", "tls", "quic"},
			},
		}},
		Outbounds: []Outbound{
			proxyOutbound,
			directOutbound(opts.PhysicalIface, directSettings),
			{Tag: "block", Protocol: "blackhole", Settings: blockSettings},
		},
		Routing: RoutingConfig{
			DomainStrategy: "IPIfNonMatch",
			Rules: append(bypassRules, RoutingRule{
				Type:        "field",
				IP:          []string{"geoip:private"},
				OutboundTag: "direct",
			}),
		},
		DNS: &DNSConfig{
			Servers: []any{
				"1.1.1.1",
				"8.8.8.8",
			},
		},
	}
	return cfg, nil
}

func buildVLESSOutbound(p *node.Profile) (Outbound, error) {
	settings := vlessOutboundSettings{
		Vnext: []vlessVnext{{
			Address: p.Address,
			Port:    p.Port,
			Users: []vlessUser{{
				ID:         p.UUID,
				Encryption: p.Config.Encryption,
				Flow:       p.Config.Flow,
			}},
		}},
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		return Outbound{}, fmt.Errorf("marshal vless settings: %w", err)
	}

	stream := &StreamSettings{Network: p.Config.Network}
	switch p.Config.Security {
	case "reality":
		stream.Security = "reality"
		stream.RealitySettings = &RealitySettings{
			ServerName:  firstNonEmpty(p.Config.SNI, p.Address),
			Fingerprint: p.Config.Fingerprint,
			PublicKey:   p.Config.PublicKey,
			ShortID:     p.Config.ShortID,
			SpiderX:     p.Config.SpiderX,
		}
	case "tls":
		stream.Security = "tls"
		stream.TLSSettings = &TLSSettings{
			ServerName:  p.Config.SNI,
			Fingerprint: p.Config.Fingerprint,
		}
	}

	switch p.Config.Network {
	case "ws":
		headers := map[string]string{}
		if p.Config.Host != "" {
			headers["Host"] = p.Config.Host
		}
		stream.WSSettings = &WSSettings{Path: p.Config.Path, Headers: headers}
	case "grpc":
		stream.GRPCSettings = &GRPCSettings{ServiceName: p.Config.ServiceName}
	}

	return Outbound{
		Tag:            "proxy",
		Protocol:       "vless",
		Settings:       raw,
		StreamSettings: stream,
	}, nil
}

// MarshalJSON serializes config with indentation for runtime files.
func MarshalJSON(cfg *XrayConfig) ([]byte, error) {
	return json.MarshalIndent(cfg, "", "  ")
}

func directOutbound(_ string, settings json.RawMessage) Outbound {
	return Outbound{Tag: "direct", Protocol: "freedom", Settings: settings}
}

func serverBypassRules(address string) []RoutingRule {
	ips, err := netutil.ResolveIPv4s(address)
	if err == nil {
		return []RoutingRule{{
			Type:        "field",
			IP:          ips,
			OutboundTag: "direct",
		}}
	}
	return []RoutingRule{{
		Type:        "field",
		Domain:      []string{address},
		OutboundTag: "direct",
	}}
}

func serverBypassRule(address string) RoutingRule {
	rule := RoutingRule{
		Type:        "field",
		OutboundTag: "direct",
	}
	if net.ParseIP(address) != nil {
		rule.IP = []string{address}
	} else {
		rule.Domain = []string{address}
	}
	return rule
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
