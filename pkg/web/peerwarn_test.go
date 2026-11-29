package web

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestPeerSecurityWarnings(t *testing.T) {
	doc := "templates:\n  upstream:\n    password: s3cret\n    ttl-security: true\n    import-limit4: 100\npeers:\n  A:\n    template: upstream\n  C:\n    asn: 2\n    password: x\n    import-limit6: 10\n"
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(doc), &root); err != nil {
		t.Fatal(err)
	}
	top := root.Content[0]
	tpl := top.Content[1].Content[1] // templates.upstream
	peers := top.Content[3]
	var a, b, c peerMeta
	secKeys(tpl, &a)
	if got := a.warnList(true); got != "" {
		t.Errorf("template-protected peer flagged: %q", got)
	}
	if got := b.warnList(true); got != "no MD5 password, no GTSM (ttl-security), no import limit" {
		t.Errorf("bare eBGP: %q", got)
	}
	if got := b.warnList(false); got != "no import limit" {
		t.Errorf("bare iBGP: %q", got)
	}
	secKeys(peers.Content[3], &c)
	if got := c.warnList(true); got != "no GTSM (ttl-security)" {
		t.Errorf("partial: %q", got)
	}
}
