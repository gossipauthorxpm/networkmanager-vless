package subscription

import (
	"strings"
	"testing"
)

const sampleSub = `#profile-title: base64:VlBORC5pbyB2bGVzcyDwn5qA
#profile-update-interval: 1
#subscription-userinfo: upload=0; download=0; total=0; expire=1791918249

vless://453da93e-4074-427a-b8d9-b56a1e5bfedf@n02.simplifymy.work:1135?type=tcp&security=reality&encryption=none&pbk=test&fp=firefox&sni=n01.simplifymy.work&sid=abc&flow=xtls-rprx-vision#Germany - Berlin
vless://9711f5fa-3a8d-42aa-bccb-161d63e3e9f0@nl-3-tun.simplifymy.work:1180?type=tcp&security=reality&encryption=none&pbk=test2&fp=firefox&sni=amazon.com&sid=def&flow=xtls-rprx-vision#Netherlands - Rotterdam
`

func TestParse_Subscription(t *testing.T) {
	res, err := Parse(sampleSub, "sub-1")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(res.Nodes) != 2 {
		t.Fatalf("nodes: %d", len(res.Nodes))
	}
	if res.Meta.UserInfo == "" {
		t.Fatal("expected userinfo meta")
	}
	if res.Meta.UpdateInterval.Hours() != 1 {
		t.Fatalf("interval: %s", res.Meta.UpdateInterval)
	}
	if !strings.Contains(res.Nodes[0].Remarks, "Germany") {
		t.Fatalf("remarks: %s", res.Nodes[0].Remarks)
	}
}
