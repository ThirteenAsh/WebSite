package httpapi

import (
	"net/netip"
	"testing"
)

func TestExternalLinkAddresses(t *testing.T) {
	for _, addr := range []string{"127.0.0.1", "10.30.0.1", "169.254.169.254", "192.168.1.1", "100.64.0.1", "172.16.1.1", "::1", "::ffff:127.0.0.1", "fc00::1", "0.0.0.0"} {
		if publicIP(netip.MustParseAddr(addr)) {
			t.Errorf("non-public destination allowed: %s", addr)
		}
	}
	if !publicIP(netip.MustParseAddr("1.1.1.1")) {
		t.Fatal("public destination rejected")
	}
}
func TestTrafficAgent(t *testing.T) {
	device, os, browser := agentInfo("Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit Mobile Safari/604.1")
	if device != "手机" || os != "iOS" || browser != "Safari" {
		t.Fatal(device, os, browser)
	}
	device, os, browser = agentInfo("Mozilla/5.0 (Windows NT 10.0) Chrome/123.0 Safari/537.36 Edg/123.0")
	if device != "电脑" || os != "Windows" || browser != "Edge" {
		t.Fatal(device, os, browser)
	}
}
