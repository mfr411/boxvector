package web

import (
	"strings"
	"testing"
)

func TestRenamePeer(t *testing.T) {
	doc := "asn: 65000\npeers:\n  alpha:\n    asn: 65001\n  beta:\n    asn: 65002\n"
	out, err := renamePeer(doc, "alpha", "gamma")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "gamma:") || strings.Contains(out, "alpha:") || !strings.Contains(out, "beta:") {
		t.Fatalf("bad rename:\n%s", out)
	}
	if _, err := renamePeer(doc, "alpha", "beta"); err == nil {
		t.Fatal("duplicate name must be refused")
	}
	if _, err := renamePeer(doc, "nope", "x"); err == nil {
		t.Fatal("unknown peer must be refused")
	}
}
