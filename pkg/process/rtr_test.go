package process

import "net"
import "testing"

func TestRTRServerSplit(t *testing.T) {
	for in, want := range map[string][2]string{
		"rtr.rpki.cloudflare.com:8282": {"rtr.rpki.cloudflare.com", "8282"},
		"172.65.0.2:8282":              {"172.65.0.2", "8282"},
		"[2606:4700:60::2]:8282":       {"2606:4700:60::2", "8282"},
	} {
		h, p, err := net.SplitHostPort(in)
		if err != nil || h != want[0] || p != want[1] {
			t.Fatalf("%s -> %s %s %v", in, h, p, err)
		}
	}
}
