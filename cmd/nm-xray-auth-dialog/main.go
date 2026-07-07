package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/godbus/dbus/v5"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/dbusclient"
)

func main() {
	subURL := flag.String("sub", "", "subscription URL")
	flag.Parse()
	if *subURL == "" {
		fmt.Fprintln(os.Stderr, "usage: nm-xray-auth-dialog --sub <url>")
		os.Exit(2)
	}

	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		fail(err)
	}
	defer conn.Close()

	client, err := dbusclient.WaitForDaemon(conn, 40)
	if err != nil {
		fail(err)
	}

	subID, err := client.SubscriptionRefresh(*subURL)
	if err != nil {
		fail(err)
	}
	nodes, err := client.SubscriptionNodes(subID)
	if err != nil {
		fail(err)
	}
	if len(nodes) == 0 {
		fail(fmt.Errorf("no nodes in subscription"))
	}

	labels := make([]string, 0, len(nodes))
	ids := make([]string, 0, len(nodes))
	for _, n := range nodes {
		label := n.Name
		if label == "" {
			label = fmt.Sprintf("%s:%d", n.Address, n.Port)
		}
		labels = append(labels, label)
		ids = append(ids, n.ID)
	}

	selected, err := zenitySelect("Select VPN node", labels)
	if err != nil {
		fail(err)
	}
	idx := indexOf(labels, selected)
	if idx < 0 {
		fail(fmt.Errorf("invalid selection"))
	}
	fmt.Print(ids[idx])
}

func zenitySelect(title string, options []string) (string, error) {
	if _, err := exec.LookPath("zenity"); err != nil {
		// fallback: first node
		if len(options) == 0 {
			return "", fmt.Errorf("zenity not found and no options")
		}
		return options[0], nil
	}
	args := []string{"--list", "--title", title, "--column", "Node", "--height", "400", "--width", "500"}
	args = append(args, options...)
	out, err := exec.Command("zenity", args...).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func indexOf(items []string, want string) int {
	for i, v := range items {
		if v == want {
			return i
		}
	}
	return -1
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
