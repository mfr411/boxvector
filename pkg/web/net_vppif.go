package web

import (
	"os"
	"strconv"
	"strings"
)

var vppPresent = func() bool { _, err := os.Stat(vppSock); return err == nil }

// vppOverlay adds what the kernel cannot see when the NICs belong to VPP (DPDK): the physical bond members
// (e.g. TenGigabitEthernet1/0/0) with their real link speed, and a Bond type/speed for the Linux mirror
// (bond0 is only a tap, so /sys reports "Tun" with no speed). Read-only, fixed vppctl commands.
func vppOverlay(in []ifaceInfo) []ifaceInfo {
	if !vppPresent() {
		return in
	}
	bondOut, err := vppExec("show bond details")
	if err != nil {
		return in
	}
	bonds := parseVPPBonds(bondOut) // vpp bond name -> members
	if len(bonds) == 0 {
		return in
	}
	lcpOut, _ := vppExec("show lcp")
	host := map[string]string{} // vpp name -> linux name
	for _, l := range strings.Split(lcpOut, "\n") {
		if f := strings.Fields(l); len(f) >= 5 && f[0] == "itf-pair:" {
			host[f[2]] = f[4]
		}
	}
	hwOut, _ := vppExec("show hardware-interfaces")
	hw := parseVPPHW(hwOut)
	ifOut, _ := vppExec("show interface")
	mtu := map[string]int{}
	for _, l := range strings.Split(ifOut, "\n") {
		f := strings.Fields(l)
		if len(f) >= 4 && !strings.HasPrefix(l, " ") {
			if m, e := strconv.Atoi(strings.SplitN(f[3], "/", 2)[0]); e == nil {
				mtu[f[0]] = m
			}
		}
	}
	byName := map[string]int{}
	for i := range in {
		byName[in[i].Name] = i
	}
	next := 1000
	for bond, members := range bonds {
		lin := host[bond]
		total := 0
		for _, m := range members {
			h := hw[m]
			spd := 0
			if h.up {
				spd = h.speed
			}
			total += spd
			mt := mtu[m]
			if mt == 0 {
				mt = 1500
			}
			in = append(in, ifaceInfo{Name: m, Index: next, Type: "Ethernet", MTU: mt, MAC: strings.ToUpper(h.mac),
				Driver: "dpdk", Speed: spd, Master: lin, Up: h.up, V4: []string{}, V6: []string{}})
			next++
		}
		if i, ok := byName[lin]; ok && lin != "" {
			in[i].Type, in[i].Driver, in[i].Speed = "Bond", "vpp-bond", total
			for j := range in { // VLANs on the bond run at the bond's speed
				if in[j].Master == lin && in[j].Speed == 0 && in[j].Up {
					in[j].Speed = total
				}
			}
		}
	}
	return in
}

// parseVPPBonds reads "show bond details": bond name -> members.
func parseVPPBonds(s string) map[string][]string {
	out := map[string][]string{}
	cur, inMembers := "", false
	for _, l := range strings.Split(s, "\n") {
		if l != "" && !strings.HasPrefix(l, " ") {
			cur, inMembers = strings.TrimSpace(l), false
			continue
		}
		t := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(t, "number of members:"):
			inMembers = true
			if cur != "" {
				out[cur] = []string{}
			}
		case inMembers && strings.HasPrefix(l, "    ") && !strings.Contains(t, ":") && t != "":
			out[cur] = append(out[cur], t)
		default:
			if strings.Contains(t, ":") {
				inMembers = false
			}
		}
	}
	for k, v := range out {
		if len(v) == 0 {
			delete(out, k)
		}
	}
	return out
}

type vppHW struct {
	up    bool
	speed int // Mbps
	mac   string
}

// parseVPPHW reads "show hardware-interfaces": link, speed and MAC per interface.
func parseVPPHW(s string) map[string]vppHW {
	out := map[string]vppHW{}
	cur := ""
	for _, l := range strings.Split(s, "\n") {
		if l == "" {
			continue
		}
		f := strings.Fields(l)
		if !strings.HasPrefix(l, " ") {
			if len(f) >= 3 && f[0] != "Name" {
				cur = f[0]
				out[cur] = vppHW{up: f[2] == "up"}
			}
			continue
		}
		h := out[cur]
		t := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(t, "Link speed:"):
			v := strings.Fields(strings.TrimPrefix(t, "Link speed:"))
			if len(v) == 2 {
				if n, e := strconv.ParseFloat(v[0], 64); e == nil {
					if strings.HasPrefix(v[1], "G") {
						n *= 1000
					}
					h.speed = int(n)
				}
			}
		case strings.HasPrefix(t, "Ethernet address "):
			h.mac = strings.TrimPrefix(t, "Ethernet address ")
		}
		out[cur] = h
	}
	return out
}
