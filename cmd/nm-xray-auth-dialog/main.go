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

	idx, err := uiSelect("Select VPN node", ids, labels)
	if err != nil {
		fail(err)
	}
	if idx < 0 || idx >= len(ids) {
		fail(fmt.Errorf("invalid selection"))
	}
	fmt.Printf("%s\n%s\n", ids[idx], labels[idx])
}

func uiSelect(title string, ids, labels []string) (int, error) {
	if _, err := exec.LookPath("kdialog"); err == nil {
		return kdialogSelect(title, ids, labels)
	}
	if _, err := exec.LookPath("zenity"); err == nil {
		return zenitySelect(title, labels)
	}
	return -1, fmt.Errorf("install kdialog (KDE) or zenity (GNOME) to select a VPN node")
}

func kdialogSelect(title string, ids, labels []string) (int, error) {
	args := []string{"--title", title, "--menu", title}
	for i, label := range labels {
		args = append(args, ids[i], label)
	}
	out, err := exec.Command("kdialog", args...).Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return -1, fmt.Errorf("selection cancelled")
		}
		return -1, err
	}
	selectedID := strings.TrimSpace(string(out))
	for i, id := range ids {
		if id == selectedID {
			return i, nil
		}
	}
	return -1, fmt.Errorf("invalid selection")
}

func zenitySelect(title string, options []string) (int, error) {
	args := []string{"--list", "--title", title, "--column", "Node", "--height", "400", "--width", "500"}
	args = append(args, options...)
	out, err := exec.Command("zenity", args...).Output()
	if err != nil {
		return -1, err
	}
	return indexOf(options, strings.TrimSpace(string(out))), nil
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
