package netutil

import "testing"

func TestResolveIPv4s_Literal(t *testing.T) {
	ips, err := ResolveIPv4s("203.0.113.10")
	if err != nil {
		t.Fatal(err)
	}
	if len(ips) != 1 || ips[0] != "203.0.113.10" {
		t.Fatalf("got %v", ips)
	}
}
