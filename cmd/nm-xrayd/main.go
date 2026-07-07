package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/godbus/dbus/v5"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/config"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusapi"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusserver"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/service"
)

func main() {
	bus := flag.String("bus", "system", "D-Bus bus: system or session")
	flag.Parse()

	storeDir := envOr("NM_XRAYD_STORE", "/var/lib/nm-xrayd/subscriptions")
	workDir := envOr("NM_XRAYD_WORKDIR", "/run/nm-xrayd")
	xrayBin := envOr("NM_XRAYD_XRAY_BINARY", "")

	daemon, err := service.NewDaemon(service.Config{
		StoreDir:   storeDir,
		WorkDir:    workDir,
		XrayBinary: xrayBin,
		TunOpts:    config.DefaultOptions(),
	})
	if err != nil {
		log.Fatalf("init daemon: %v", err)
	}

	var conn *dbus.Conn
	switch *bus {
	case "session":
		conn, err = dbus.ConnectSessionBus()
	default:
		conn, err = dbus.ConnectSystemBus()
	}
	if err != nil {
		log.Fatalf("dbus connect: %v", err)
	}
	defer conn.Close()

	reply, err := conn.RequestName(dbusapi.DaemonBusName, dbus.NameFlagDoNotQueue)
	if err != nil {
		log.Fatalf("request name: %v", err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		log.Fatalf("name %s already taken", dbusapi.DaemonBusName)
	}

	svc := dbusserver.NewDaemonService(daemon)
	if err := svc.Export(conn); err != nil {
		log.Fatalf("export dbus: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(storeDir), 0o755); err != nil {
		log.Fatalf("prepare store: %v", err)
	}

	log.Printf("nm-xrayd ready on %s", dbusapi.DaemonBusName)

	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, syscall.SIGINT, syscall.SIGTERM)
	<-sigc

	log.Printf("shutting down")
	_ = daemon.Disconnect()
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
