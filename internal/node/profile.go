package node

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// Profile represents a parsed proxy node (v2rayN ProfileItem equivalent).
type Profile struct {
	ID       string
	Remarks  string
	Address  string
	Port     int
	UUID     string
	Config   VLESSConfig
	SubID    string
}

// VLESSConfig holds VLESS-specific transport and security settings.
type VLESSConfig struct {
	Encryption string
	Flow       string
	Security   string
	Network    string
	SNI        string
	Fingerprint string
	PublicKey  string
	ShortID    string
	SpiderX    string
	Host       string
	Path       string
	ServiceName string
}

// Summary returns a short human-readable node description.
func (p *Profile) Summary() string {
	if p.Remarks != "" {
		return fmt.Sprintf("%s (%s:%d)", p.Remarks, p.Address, p.Port)
	}
	return fmt.Sprintf("%s:%d", p.Address, p.Port)
}

// StableID derives a deterministic node identifier from the full share link.
func StableID(rawURI string) string {
	h := sha256.Sum256([]byte(strings.TrimSpace(rawURI)))
	return hex.EncodeToString(h[:16])
}
