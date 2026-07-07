package subscription

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/gossipauthorxpm/networkmanager-vless/internal/node"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/parse"
)

// Meta holds subscription-level directives from comment lines.
type Meta struct {
	Title          string
	UpdateInterval time.Duration
	UserInfo       string
	SupportURL     string
	WebPageURL     string
}

// Result is a parsed subscription payload.
type Result struct {
	Meta  Meta
	Nodes []*node.Profile
}

// Parse decodes subscription body and extracts VLESS nodes.
// Supports plain text, base64-wrapped bodies, and #directives.
func Parse(body string, subID string) (*Result, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, fmt.Errorf("empty subscription body")
	}

	if decoded, ok := tryBase64(body); ok {
		body = decoded
	}

	res := &Result{}
	lines := strings.Split(body, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "#") {
			parseDirective(line, &res.Meta)
			continue
		}

		if !strings.HasPrefix(line, "vless://") {
			continue
		}

		p, err := parse.ParseVLESS(line)
		if err != nil {
			continue
		}
		p.SubID = subID
		res.Nodes = append(res.Nodes, p)
	}

	if len(res.Nodes) == 0 {
		return nil, fmt.Errorf("no vless nodes found in subscription")
	}
	return res, nil
}

func tryBase64(s string) (string, bool) {
	// Subscriptions often ship as a single base64 line without padding.
	clean := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' {
			return -1
		}
		return r
	}, s)

	if !looksBase64(clean) {
		return "", false
	}

	if pad := len(clean) % 4; pad != 0 {
		clean += strings.Repeat("=", 4-pad)
	}

	decoded, err := base64.StdEncoding.DecodeString(clean)
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(clean)
		if err != nil {
			return "", false
		}
	}
	text := strings.TrimSpace(string(decoded))
	if text == "" || !strings.Contains(text, "://") {
		return "", false
	}
	return text, true
}

func looksBase64(s string) bool {
	if len(s) < 16 {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		case r == '+', r == '/', r == '=', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

func parseDirective(line string, meta *Meta) {
	line = strings.TrimPrefix(line, "#")
	parts := strings.SplitN(line, ":", 2)
	if len(parts) != 2 {
		return
	}
	key := strings.TrimSpace(parts[0])
	val := strings.TrimSpace(parts[1])

	switch key {
	case "profile-title":
		meta.Title = val
	case "profile-update-interval":
		if hours, err := parse.AtoiSafe(val); err == nil && hours > 0 {
			meta.UpdateInterval = time.Duration(hours) * time.Hour
		}
	case "subscription-userinfo":
		meta.UserInfo = val
	case "support-url":
		meta.SupportURL = val
	case "profile-web-page-url":
		meta.WebPageURL = val
	}
}
