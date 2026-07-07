package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gossipauthorxpm/networkmanager-vless/internal/node"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/subscription"
)

// Entry is a cached subscription with nodes.
type Entry struct {
	ID        string         `json:"id"`
	URL       string         `json:"url"`
	UpdatedAt time.Time      `json:"updated_at"`
	Meta      subscription.Meta `json:"meta"`
	Nodes     []*node.Profile `json:"nodes"`
}

// Store persists subscription caches on disk.
type Store struct {
	mu   sync.RWMutex
	dir  string
	data map[string]*Entry
}

// New opens or creates a store directory.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create store dir: %w", err)
	}
	s := &Store{dir: dir, data: map[string]*Entry{}}
	if err := s.loadAll(); err != nil {
		return nil, err
	}
	return s, nil
}

// IDForURL returns stable subscription id for a URL.
func IDForURL(url string) string {
	h := sha256.Sum256([]byte(url))
	return hex.EncodeToString(h[:16])
}

// Refresh downloads and caches a subscription.
func (s *Store) Refresh(fetch func() (string, error), url string) (*Entry, error) {
	body, err := fetch()
	if err != nil {
		return nil, err
	}
	subID := IDForURL(url)
	res, err := subscription.Parse(body, subID)
	if err != nil {
		return nil, err
	}
	entry := &Entry{
		ID:        subID,
		URL:       url,
		UpdatedAt: time.Now().UTC(),
		Meta:      res.Meta,
		Nodes:     res.Nodes,
	}
	s.mu.Lock()
	s.data[subID] = entry
	s.mu.Unlock()
	if err := s.save(entry); err != nil {
		return nil, err
	}
	return entry, nil
}

// Get returns cached entry by id.
func (s *Store) Get(id string) (*Entry, error) {
	s.mu.RLock()
	entry, ok := s.data[id]
	s.mu.RUnlock()
	if ok {
		return entry, nil
	}
	entry, err := s.load(id)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.data[id] = entry
	s.mu.Unlock()
	return entry, nil
}

// GetByURL returns cached entry by subscription URL.
func (s *Store) GetByURL(url string) (*Entry, error) {
	return s.Get(IDForURL(url))
}

// FindNode resolves node by id or remarks substring.
func (e *Entry) FindNode(selector string) (*node.Profile, error) {
	if selector == "" {
		if len(e.Nodes) == 0 {
			return nil, fmt.Errorf("subscription has no nodes")
		}
		return e.Nodes[0], nil
	}
	for _, n := range e.Nodes {
		if n.ID == selector {
			return n, nil
		}
	}
	lower := stringsToLower(selector)
	for _, n := range e.Nodes {
		if stringsContains(stringsToLower(n.Remarks), lower) {
			return n, nil
		}
	}
	return nil, fmt.Errorf("node not found: %s", selector)
}

func (s *Store) save(entry *Entry) error {
	path := filepath.Join(s.dir, entry.ID+".json")
	raw, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

func (s *Store) load(id string) (*Entry, error) {
	path := filepath.Join(s.dir, id+".json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("subscription cache miss: %w", err)
	}
	var entry Entry
	if err := json.Unmarshal(raw, &entry); err != nil {
		return nil, err
	}
	return &entry, nil
}

func (s *Store) loadAll() error {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		id := e.Name()[:len(e.Name())-len(".json")]
		entry, err := s.load(id)
		if err != nil {
			continue
		}
		s.data[id] = entry
	}
	return nil
}

func stringsToLower(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}

func stringsContains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexString(s, sub) >= 0)
}

func indexString(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
