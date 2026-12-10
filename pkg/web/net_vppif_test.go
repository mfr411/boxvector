package web

import "testing"

func TestVPPOverlayBond(t *testing.T) {
	old := vppExec
	defer func() { vppExec = old }()
	oldP := vppPresent
	defer func() { vppPresent = oldP }()
	vppPresent = func() bool { return true }
	vppExec = func(c string) (string, error) {
		switch c {
		case "show bond details":
			return "BondEthernet0\n  mode: lacp\n  number of active members: 2\n    Ten0\n    Ten1\n  number of members: 2\n    Ten0\n    Ten1\n  device instance: 0\n", nil
		case "show lcp":
			return "itf-pair: [0] BondEthernet0 tap4096 bond0 8 type tap\n", nil
		case "show hardware-interfaces":
			return "              Name                Idx   Link  Hardware\nTen0  1  up  Ten0\n  Link speed: 10 Gbps\n  Ethernet address 90:e3:ba:00:be:80\nTen1  2  up  Ten1\n  Link speed: 10 Gbps\n  Ethernet address 90:e3:ba:00:be:80\n", nil
		}
		return "", nil
	}
	in := []ifaceInfo{{Name: "bond0", Type: "Tun", Up: true}, {Name: "vl32", Master: "bond0", Up: true}}
	out := vppOverlay(in)
	if len(out) != 4 || out[0].Type != "Bond" || out[0].Speed != 20000 || out[1].Speed != 20000 || out[2].Speed != 10000 || out[3].Master != "bond0" {
		t.Fatalf("%+v", out)
	}
}
