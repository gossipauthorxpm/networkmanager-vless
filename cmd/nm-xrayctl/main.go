package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/gossipauthorxpm/networkmanager-vless/internal/config"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/node"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/parse"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/session"
	"github.com/gossipauthorxpm/networkmanager-vless/internal/subscription"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "sub":
		os.Exit(runSub(os.Args[2:]))
	case "gen":
		os.Exit(runGen(os.Args[2:]))
	case "connect":
		os.Exit(runConnect(os.Args[2:]))
	case "parse":
		os.Exit(runParse(os.Args[2:]))
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `nm-xrayctl - Xray helper CLI

Usage:
  nm-xrayctl sub fetch <url>              Fetch and list subscription nodes
  nm-xrayctl parse <vless-uri>            Parse a single VLESS URI
  nm-xrayctl gen <vless-uri> [-o file]    Generate Xray JSON config
  nm-xrayctl connect --sub <url> --node <id|name>
  nm-xrayctl connect --uri <vless-uri>

Requires: xray binary in PATH (or -xray-binary)
`)
}

func runSub(args []string) int {
	if len(args) < 2 || args[0] != "fetch" {
		fmt.Fprintln(os.Stderr, "usage: nm-xrayctl sub fetch <url>")
		return 2
	}
	ctx := context.Background()
	body, err := subscription.Fetch(ctx, args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "fetch failed: %v\n", err)
		return 1
	}
	res, err := subscription.Parse(body, args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse failed: %v\n", err)
		return 1
	}
	if res.Meta.UpdateInterval > 0 {
		fmt.Printf("update-interval: %s\n", res.Meta.UpdateInterval)
	}
	if res.Meta.UserInfo != "" {
		fmt.Printf("userinfo: %s\n", res.Meta.UserInfo)
	}
	for _, n := range res.Nodes {
		fmt.Printf("%s\t%s\t%s\n", n.ID, n.Remarks, n.Summary())
	}
	return 0
}

func runParse(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: nm-xrayctl parse <vless-uri>")
		return 2
	}
	p, err := parse.ParseVLESS(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse failed: %v\n", err)
		return 1
	}
	printNode(p)
	return 0
}

func runGen(args []string) int {
	fs := flag.NewFlagSet("gen", flag.ExitOnError)
	out := fs.String("o", "", "output file (default stdout)")
	_ = fs.Parse(args)
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: nm-xrayctl gen <vless-uri> [-o file]")
		return 2
	}
	p, err := parse.ParseVLESS(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse failed: %v\n", err)
		return 1
	}
	cfg, err := config.Generate(p, config.DefaultOptions())
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate failed: %v\n", err)
		return 1
	}
	raw, err := config.MarshalJSON(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal failed: %v\n", err)
		return 1
	}
	if *out == "" {
		fmt.Print(string(raw))
		return 0
	}
	if err := os.WriteFile(*out, raw, 0o600); err != nil {
		fmt.Fprintf(os.Stderr, "write failed: %v\n", err)
		return 1
	}
	fmt.Printf("wrote %s\n", *out)
	return 0
}

func runConnect(args []string) int {
	fs := flag.NewFlagSet("connect", flag.ExitOnError)
	subURL := fs.String("sub", "", "subscription URL")
	nodeSel := fs.String("node", "", "node id or remarks substring")
	uri := fs.String("uri", "", "direct vless URI")
	xrayBin := fs.String("xray-binary", "", "path to xray")
	workDir := fs.String("workdir", filepath.Join(os.TempDir(), "nm-xrayd"), "runtime work directory")
	_ = fs.Parse(args)

	var profile *node.Profile
	switch {
	case *uri != "":
		p, err := parse.ParseVLESS(*uri)
		if err != nil {
			fmt.Fprintf(os.Stderr, "parse uri: %v\n", err)
			return 1
		}
		profile = p
	case *subURL != "":
		p, err := resolveFromSubscription(context.Background(), *subURL, *nodeSel)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			return 1
		}
		profile = p
	default:
		fmt.Fprintln(os.Stderr, "provide --sub or --uri")
		return 2
	}

	orch, err := session.New(*xrayBin, *workDir, config.DefaultOptions())
	if err != nil {
		fmt.Fprintf(os.Stderr, "init: %v\n", err)
		return 1
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	fmt.Printf("connecting: %s\n", profile.Summary())
	if err := orch.Connect(ctx, profile); err != nil {
		fmt.Fprintf(os.Stderr, "connect failed: %v\n", err)
		return 1
	}
	fmt.Println("connected (Ctrl+C to disconnect)")

	<-ctx.Done()
	fmt.Println("\ndisconnecting...")
	if err := orch.Disconnect(); err != nil {
		fmt.Fprintf(os.Stderr, "disconnect: %v\n", err)
		return 1
	}
	fmt.Println("disconnected")
	return 0
}

func resolveFromSubscription(ctx context.Context, url, selector string) (*node.Profile, error) {
	body, err := subscription.Fetch(ctx, url)
	if err != nil {
		return nil, err
	}
	res, err := subscription.Parse(body, url)
	if err != nil {
		return nil, err
	}
	if selector == "" {
		return res.Nodes[0], nil
	}
	for _, n := range res.Nodes {
		if n.ID == selector || strings.Contains(strings.ToLower(n.Remarks), strings.ToLower(selector)) {
			return n, nil
		}
	}
	return nil, fmt.Errorf("node not found: %s", selector)
}

func printNode(p *node.Profile) {
	fmt.Printf("id: %s\n", p.ID)
	fmt.Printf("remarks: %s\n", p.Remarks)
	fmt.Printf("address: %s:%d\n", p.Address, p.Port)
	fmt.Printf("uuid: %s\n", p.UUID)
	fmt.Printf("security: %s\n", p.Config.Security)
	fmt.Printf("flow: %s\n", p.Config.Flow)
	fmt.Printf("sni: %s\n", p.Config.SNI)
}
