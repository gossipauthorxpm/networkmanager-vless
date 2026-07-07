package dbusserver

import (
	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusapi"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/service"
)

// DaemonService exports org.freedesktop.nm_xrayd on D-Bus.
type DaemonService struct {
	daemon *service.Daemon
}

// NewDaemonService wraps the core daemon for D-Bus.
func NewDaemonService(d *service.Daemon) *DaemonService {
	return &DaemonService{daemon: d}
}

// Ping health check.
func (s *DaemonService) Ping() (string, *dbus.Error) {
	out, err := s.daemon.Ping()
	return out, dbusError(err)
}

// SubscriptionRefresh downloads subscription and returns cache id.
func (s *DaemonService) SubscriptionRefresh(url string) (string, *dbus.Error) {
	id, err := s.daemon.SubscriptionRefresh(url)
	return id, dbusError(err)
}

// SubscriptionNodes returns cached node list.
func (s *DaemonService) SubscriptionNodes(subID string) (string, *dbus.Error) {
	nodes, err := s.daemon.SubscriptionNodes(subID)
	if err != nil {
		return "", dbusError(err)
	}
	raw, err := marshalNodes(nodes)
	if err != nil {
		return "", dbus.MakeFailedError(err)
	}
	return raw, nil
}

// Connect starts VPN.
func (s *DaemonService) Connect(subscriptionURL, nodeID, nodeName string) *dbus.Error {
	err := s.daemon.Connect(service.ConnectRequest{
		SubscriptionURL: subscriptionURL,
		NodeID:          nodeID,
		NodeName:        nodeName,
	})
	return dbusError(err)
}

// Disconnect stops VPN.
func (s *DaemonService) Disconnect() *dbus.Error {
	return dbusError(s.daemon.Disconnect())
}

// GetStatus returns JSON status.
func (s *DaemonService) GetStatus() (string, *dbus.Error) {
	st, err := s.daemon.GetStatus()
	if err != nil {
		return "", dbusError(err)
	}
	raw, err := marshalStatus(st)
	if err != nil {
		return "", dbus.MakeFailedError(err)
	}
	return raw, nil
}

// Export registers the service on conn.
func (s *DaemonService) Export(conn *dbus.Conn) error {
	if err := conn.Export(s, dbusapi.DaemonObjectPath, dbusapi.DaemonInterface); err != nil {
		return err
	}
	node := &introspect.Node{
		Name: dbusapi.DaemonObjectPath,
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			{
				Name: dbusapi.DaemonInterface,
				Methods: []introspect.Method{
					{Name: "Ping"},
					{Name: "SubscriptionRefresh", Args: []introspect.Arg{{Name: "url", Type: "s", Direction: "in"}, {Name: "id", Type: "s", Direction: "out"}}},
					{Name: "SubscriptionNodes", Args: []introspect.Arg{{Name: "subID", Type: "s", Direction: "in"}, {Name: "nodesJSON", Type: "s", Direction: "out"}}},
					{Name: "Connect", Args: []introspect.Arg{{Name: "subscriptionURL", Type: "s"}, {Name: "nodeID", Type: "s"}, {Name: "nodeName", Type: "s"}}},
					{Name: "Disconnect"},
					{Name: "GetStatus", Args: []introspect.Arg{{Name: "statusJSON", Type: "s", Direction: "out"}}},
				},
			},
		},
	}
	return conn.Export(introspect.NewIntrospectable(node), dbusapi.DaemonObjectPath, "org.freedesktop.DBus.Introspectable")
}

func dbusError(err error) *dbus.Error {
	if err == nil {
		return nil
	}
	return dbus.MakeFailedError(err)
}
