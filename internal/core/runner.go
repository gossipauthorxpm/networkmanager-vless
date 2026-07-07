package core

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

// Runner manages an xray subprocess.
type Runner struct {
	mu       sync.Mutex
	binary   string
	cmd      *exec.Cmd
	config   string
	running  bool
}

// NewRunner creates a runner for the given xray binary path.
func NewRunner(binary string) *Runner {
	return &Runner{binary: binary}
}

// Start writes config to workDir and launches xray.
func (r *Runner) Start(ctx context.Context, workDir string, configJSON []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.running {
		return fmt.Errorf("xray already running")
	}
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return fmt.Errorf("create work dir: %w", err)
	}

	configPath := filepath.Join(workDir, "config.json")
	if err := os.WriteFile(configPath, configJSON, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	cmd := exec.CommandContext(ctx, r.binary, "run", "-c", configPath)
	cmd.Dir = workDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start xray: %w", err)
	}

	r.cmd = cmd
	r.config = configPath
	r.running = true
	return nil
}

// Stop terminates xray if running.
func (r *Runner) Stop(timeout time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.running || r.cmd == nil || r.cmd.Process == nil {
		r.running = false
		return nil
	}

	_ = r.cmd.Process.Signal(syscall.SIGTERM)

	done := make(chan error, 1)
	go func() {
		done <- r.cmd.Wait()
	}()

	select {
	case <-done:
	case <-time.After(timeout):
		_ = r.cmd.Process.Kill()
		<-done
	}

	r.running = false
	r.cmd = nil
	return nil
}

// Running reports whether xray is active.
func (r *Runner) Running() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running
}

// ConfigPath returns the last written config path.
func (r *Runner) ConfigPath() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.config
}

// FindBinary resolves xray from PATH when binary is empty.
func FindBinary(explicit string) (string, error) {
	if explicit != "" {
		if _, err := os.Stat(explicit); err != nil {
			return "", fmt.Errorf("xray binary not found: %s", explicit)
		}
		return explicit, nil
	}
	path, err := exec.LookPath("xray")
	if err != nil {
		return "", fmt.Errorf("xray not found in PATH: %w", err)
	}
	return path, nil
}
