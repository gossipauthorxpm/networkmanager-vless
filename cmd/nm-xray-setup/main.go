package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/godbus/dbus/v5"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusapi"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusclient"
)

func main() {
	subURL := flag.String("sub", "", "subscription URL")
	name := flag.String("name", "Xray VLESS", "connection name")
	node := flag.String("node", "", "node id or name substring")
	list := flag.Bool("list", false, "list nodes only")
	flag.Parse()

	if *subURL == "" {
		fmt.Fprintln(os.Stderr, "usage: nm-xray-setup --sub <url> [--name NAME] [--node NODE]")
		os.Exit(2)
	}

	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		die(err)
	}
	defer conn.Close()

	client, err := dbusclient.WaitForDaemon(conn, 40)
	if err != nil {
		die(fmt.Errorf("start nm-xrayd first: %w", err))
	}

	subID, err := client.SubscriptionRefresh(*subURL)
	if err != nil {
		die(err)
	}
	nodes, err := client.SubscriptionNodes(subID)
	if err != nil {
		die(err)
	}

	if *list {
		for _, n := range nodes {
			fmt.Printf("%s\t%s\n", n.ID, n.Name)
		}
		return
	}

	nodeID := *node
	nodeName := ""
	if nodeID == "" && len(nodes) > 0 {
		nodeID = nodes[0].ID
		nodeName = nodes[0].Name
	} else {
		for _, n := range nodes {
			if n.ID == *node || strings.Contains(strings.ToLower(n.Name), strings.ToLower(*node)) {
				nodeID = n.ID
				nodeName = n.Name
				break
			}
		}
	}
	if nodeID == "" {
		die(fmt.Errorf("node not found: %s", *node))
	}

	serviceType := dbusapi.VPNBusName
	secretData := fmt.Sprintf("%s=%s,%s=%s,%s=%s",
		dbusapi.KeySubscriptionURL, *subURL,
		dbusapi.KeySelectedNodeID, nodeID,
		dbusapi.KeySelectedNode, nodeName,
	)
	args := []string{
		"connection", "add",
		"type", "vpn",
		"con-name", *name,
		"ifname", "-",
		"vpn.service-type", serviceType,
		"vpn.data", secretData,
		"vpn.secrets", secretData,
	}
	cmd := exec.Command("nmcli", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		die(fmt.Errorf("nmcli: %w", err))
	}
	fmt.Printf("created connection %q\n", *name)
	fmt.Printf("connect: nmcli connection up %q\n", *name)
}

func die(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
