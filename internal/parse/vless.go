package parse

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/gossipauthorxpm/networkmanager-vless/internal/node"
)

// ParseVLESS resolves a vless:// share link into a Profile.
// Logic mirrors v2rayN ServiceLib/Handler/Fmt/VLESSFmt.cs.
func ParseVLESS(raw string) (*node.Profile, error) {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "vless://") {
		return nil, fmt.Errorf("not a vless URI")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("parse URI: %w", err)
	}

	host, portStr, err := net.SplitHostPort(u.Host)
	if err != nil {
		return nil, fmt.Errorf("split host/port: %w", err)
	}

	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 || port > 65535 {
		return nil, fmt.Errorf("invalid port: %s", portStr)
	}

	uuid, err := url.QueryUnescape(u.User.Username())
	if err != nil {
		return nil, fmt.Errorf("decode uuid: %w", err)
	}
	if uuid == "" {
		return nil, fmt.Errorf("missing uuid")
	}

	q := u.Query()
	cfg := node.VLESSConfig{
		Encryption: queryOr(q, "encryption", "none"),
		Flow:       q.Get("flow"),
		Security:   q.Get("security"),
		Network:    queryOr(q, "type", "tcp"),
		SNI:        q.Get("sni"),
		Fingerprint: q.Get("fp"),
		PublicKey:  q.Get("pbk"),
		ShortID:    q.Get("sid"),
		SpiderX:    q.Get("spx"),
		Host:       q.Get("host"),
		Path:       q.Get("path"),
		ServiceName: q.Get("serviceName"),
	}

	remarks, _ := url.QueryUnescape(strings.TrimPrefix(u.Fragment, ""))

	p := &node.Profile{
		ID:      node.StableID(raw),
		Remarks: remarks,
		Address: host,
		Port:    port,
		UUID:    uuid,
		Config:  cfg,
	}
	return p, nil
}

func queryOr(q url.Values, key, fallback string) string {
	if v := q.Get(key); v != "" {
		return v
	}
	return fallback
}
