package dbusclient

import (
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusapi"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusserver"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/service"
)

// Client talks to nm-xrayd over system D-Bus.
type Client struct {
	obj dbus.BusObject
}

// New connects to the daemon on the given bus.
func New(conn *dbus.Conn) *Client {
	return &Client{obj: conn.Object(dbusapi.DaemonBusName, dbus.ObjectPath(dbusapi.DaemonObjectPath))}
}

// Ping checks daemon availability.
func (c *Client) Ping() (string, error) {
	var out string
	err := c.obj.Call(dbusapi.DaemonInterface+".Ping", 0).Store(&out)
	return out, err
}

// SubscriptionRefresh fetches subscription.
func (c *Client) SubscriptionRefresh(url string) (string, error) {
	var id string
	err := c.obj.Call(dbusapi.DaemonInterface+".SubscriptionRefresh", 0, url).Store(&id)
	return id, err
}

// SubscriptionNodes lists nodes.
func (c *Client) SubscriptionNodes(subID string) ([]service.NodeInfo, error) {
	var raw string
	if err := c.obj.Call(dbusapi.DaemonInterface+".SubscriptionNodes", 0, subID).Store(&raw); err != nil {
		return nil, err
	}
	return dbusserver.UnmarshalNodes(raw)
}

// Connect starts VPN.
func (c *Client) Connect(subURL, nodeID, nodeName string) error {
	return c.obj.Call(dbusapi.DaemonInterface+".Connect", 0, subURL, nodeID, nodeName).Err
}

// Disconnect stops VPN.
func (c *Client) Disconnect() error {
	return c.obj.Call(dbusapi.DaemonInterface+".Disconnect", 0).Err
}

// GetStatus returns session status.
func (c *Client) GetStatus() (service.Status, error) {
	var raw string
	if err := c.obj.Call(dbusapi.DaemonInterface+".GetStatus", 0).Store(&raw); err != nil {
		return service.Status{}, err
	}
	return dbusserver.UnmarshalStatus(raw)
}

// WaitForDaemon retries Ping until daemon is reachable.
func WaitForDaemon(conn *dbus.Conn, attempts int) (*Client, error) {
	c := New(conn)
	var last error
	for i := 0; i < attempts; i++ {
		if _, err := c.Ping(); err == nil {
			return c, nil
		} else {
			last = err
		}
		time.Sleep(250 * time.Millisecond)
	}
	return nil, fmt.Errorf("daemon unavailable: %w", last)
}
