package session

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gossipauthorxpm/networkmanager-vless/internal/config"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/core"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/netmgr"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/node"
)

// Orchestrator coordinates xray lifecycle and OS networking.
type Orchestrator struct {
	mu         sync.Mutex
	xray       *core.Runner
	xrayBinary string
	net        *netmgr.Manager
	workDir    string
	opts       config.Options
}

// New creates a session orchestrator. Xray binary is resolved lazily on Connect.
func New(xrayBinary, workDir string, opts config.Options) (*Orchestrator, error) {
	return &Orchestrator{
		xrayBinary: xrayBinary,
		net:        &netmgr.Manager{},
		workDir:    workDir,
		opts:       opts,
	}, nil
}

// Connect starts xray and applies routing for the selected node.
func (o *Orchestrator) Connect(ctx context.Context, p *node.Profile) error {
	if p == nil {
		return fmt.Errorf("node is nil")
	}

	o.mu.Lock()
	defer o.mu.Unlock()

	if o.xray != nil && o.xray.Running() {
		return fmt.Errorf("already connected")
	}

	bin, err := core.FindBinary(o.xrayBinary)
	if err != nil {
		return err
	}
	if o.xray == nil {
		o.xray = core.NewRunner(bin)
	}

	opts := o.opts
	if name, err := netmgr.PhysicalInterfaceName(); err == nil {
		opts.PhysicalIface = name
	}

	cfg, err := config.Generate(p, opts)
	if err != nil {
		return err
	}
	raw, err := config.MarshalJSON(cfg)
	if err != nil {
		return err
	}

	if err := o.xray.Start(ctx, o.workDir, raw); err != nil {
		return err
	}

	if _, err := netmgr.WaitForTUN(o.opts.TunName, 15*time.Second); err != nil {
		_ = o.xray.Stop(3 * time.Second)
		return err
	}

	if err := o.net.Setup(o.opts.TunName, p.Address, o.opts.TunGateway); err != nil {
		_ = o.xray.Stop(3 * time.Second)
		return err
	}
	return nil
}

// Disconnect stops xray and rolls back routes.
func (o *Orchestrator) Disconnect() error {
	o.mu.Lock()
	defer o.mu.Unlock()

	var errs []error
	if err := o.net.Teardown(); err != nil {
		errs = append(errs, err)
	}
	if o.xray != nil {
		if err := o.xray.Stop(5 * time.Second); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("disconnect: %v", errs)
	}
	return nil
}

// Running reports active session state.
func (o *Orchestrator) Running() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.xray != nil && o.xray.Running()
}
