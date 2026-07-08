package netutil

import (
	"fmt"
	"net"
)

// ResolveIPv4s returns all IPv4 addresses for a host or a single literal address.
func ResolveIPv4s(host string) ([]string, error) {
	if ip := net.ParseIP(host); ip != nil {
		if v4 := ip.To4(); v4 != nil {
			return []string{v4.String()}, nil
		}
		return nil, fmt.Errorf("ipv6 server address is not supported: %s", host)
	}

	ips, err := net.LookupIP(host)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(ips))
	seen := map[string]struct{}{}
	for _, ip := range ips {
		v4 := ip.To4()
		if v4 == nil {
			continue
		}
		s := v4.String()
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no ipv4 address for %s", host)
	}
	return out, nil
}
