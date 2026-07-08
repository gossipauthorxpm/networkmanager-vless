package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gossipauthorxpm/networkmanager-vless/internal/config"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/node"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/session"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/store"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/subscription"
)

// Status describes daemon session state.
type Status struct {
	Connected bool   `json:"connected"`
	NodeID    string `json:"node_id,omitempty"`
	NodeName  string `json:"node_name,omitempty"`
	Since     string `json:"since,omitempty"`
	Error     string `json:"error,omitempty"`
}

// Daemon is the core service backing D-Bus API and NM plugin.
type Daemon struct {
	mu         sync.Mutex
	store      *store.Store
	orch       *session.Orchestrator
	workDir    string
	xrayBinary string
	status     Status
}

// Config configures daemon paths.
type Config struct {
	StoreDir   string
	WorkDir    string
	XrayBinary string
	TunOpts    config.Options
}

// NewDaemon creates a daemon instance.
func NewDaemon(cfg Config) (*Daemon, error) {
	st, err := store.New(cfg.StoreDir)
	if err != nil {
		return nil, err
	}
	orch, err := session.New(cfg.XrayBinary, cfg.WorkDir, cfg.TunOpts)
	if err != nil {
		return nil, err
	}
	return &Daemon{
		store:      st,
		orch:       orch,
		workDir:    cfg.WorkDir,
		xrayBinary: cfg.XrayBinary,
	}, nil
}

// Ping health check.
func (d *Daemon) Ping() (string, error) {
	return "pong", nil
}

// SubscriptionRefresh fetches subscription and updates cache.
func (d *Daemon) SubscriptionRefresh(url string) (string, error) {
	if url == "" {
		return "", fmt.Errorf("subscription url is empty")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	entry, err := d.store.Refresh(func() (string, error) {
		return subscription.Fetch(ctx, url)
	}, url)
	if err != nil {
		return "", err
	}
	return entry.ID, nil
}

// NodeInfo is a lightweight node descriptor for UI.
type NodeInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Port    int    `json:"port"`
}

// SubscriptionNodes lists cached nodes for a subscription id.
func (d *Daemon) SubscriptionNodes(subID string) ([]NodeInfo, error) {
	entry, err := d.store.Get(subID)
	if err != nil {
		return nil, err
	}
	out := make([]NodeInfo, 0, len(entry.Nodes))
	for _, n := range entry.Nodes {
		out = append(out, NodeInfo{
			ID:      n.ID,
			Name:    n.Remarks,
			Address: n.Address,
			Port:    n.Port,
		})
	}
	return out, nil
}

// ConnectRequest holds connect parameters.
type ConnectRequest struct {
	SubscriptionURL string
	NodeID          string
	NodeName        string
}

// Connect starts or switches VPN session for the selected node.
func (d *Daemon) Connect(req ConnectRequest) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if req.SubscriptionURL == "" {
		return fmt.Errorf("subscription-url is required")
	}

	entry, err := d.ensureSubscriptionLocked(req.SubscriptionURL)
	if err != nil {
		return err
	}

	selector := req.NodeID
	if selector == "" {
		selector = req.NodeName
	}
	profile, err := entry.FindNode(selector)
	if err != nil {
		return err
	}

	if d.orch.Running() {
		if profile.ID == d.status.NodeID {
			return nil
		}
		if err := d.orch.Disconnect(); err != nil {
			return fmt.Errorf("switch node: disconnect: %w", err)
		}
	}

	ctx := context.Background()
	if err := d.orch.Connect(ctx, profile); err != nil {
		d.status = Status{Connected: false, Error: err.Error()}
		return err
	}

	d.status = Status{
		Connected: true,
		NodeID:    profile.ID,
		NodeName:  profile.Remarks,
		Since:     time.Now().UTC().Format(time.RFC3339),
	}
	return nil
}

// Disconnect stops active session.
func (d *Daemon) Disconnect() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := d.orch.Disconnect(); err != nil {
		d.status.Error = err.Error()
		return err
	}
	d.status = Status{}
	return nil
}

// GetStatus returns current session status.
func (d *Daemon) GetStatus() (Status, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	st := d.status
	st.Connected = d.orch.Running()
	if !st.Connected {
		st.Since = ""
	}
	return st, nil
}

// ResolveNode returns profile for interactive selection flows.
func (d *Daemon) ResolveNode(subURL, selector string) (*node.Profile, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	entry, err := d.ensureSubscriptionLocked(subURL)
	if err != nil {
		return nil, err
	}
	return entry.FindNode(selector)
}

func (d *Daemon) ensureSubscriptionLocked(url string) (*store.Entry, error) {
	entry, err := d.store.GetByURL(url)
	if err == nil && len(entry.Nodes) > 0 {
		// refresh if older than metadata interval when present
		if entry.Meta.UpdateInterval > 0 && time.Since(entry.UpdatedAt) > entry.Meta.UpdateInterval {
			return d.refreshLocked(url)
		}
		return entry, nil
	}
	return d.refreshLocked(url)
}

func (d *Daemon) refreshLocked(url string) (*store.Entry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	return d.store.Refresh(func() (string, error) {
		return subscription.Fetch(ctx, url)
	}, url)
}
