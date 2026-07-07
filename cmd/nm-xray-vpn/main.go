package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/godbus/dbus/v5"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusapi"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/nmvpn"
)

func main() {
	bus := flag.String("bus", "system", "D-Bus bus: system or session")
	flag.Parse()

	var (
		conn *dbus.Conn
		err  error
	)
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

	reply, err := conn.RequestName(dbusapi.VPNBusName, dbus.NameFlagDoNotQueue)
	if err != nil {
		log.Fatalf("request name: %v", err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		log.Fatalf("name %s already taken", dbusapi.VPNBusName)
	}

	plugin := nmvpn.NewPlugin(conn)
	if err := plugin.Export(); err != nil {
		log.Fatalf("export plugin: %v", err)
	}
	if err := plugin.EmitState(dbusapi.VPNStateInit); err != nil {
		log.Fatalf("emit init: %v", err)
	}

	log.Printf("nm-xray-vpn ready (%s bus)", *bus)

	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, syscall.SIGINT, syscall.SIGTERM)
	<-sigc
}
