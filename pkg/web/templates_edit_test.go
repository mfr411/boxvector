package web

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func tplBody(t *testing.T, s string) *yaml.Node {
	var n yaml.Node
	if err := yaml.Unmarshal([]byte(s), &n); err != nil {
		t.Fatal(err)
	}
	return n.Content[0]
}

func TestSetTemplate(t *testing.T) {
	doc := "templates:\n  up:\n    local-pref: 100\n  down:\n    local-pref: 50\npeers:\n  A:\n    asn: 1\n"
	c, err := setTemplate(doc, "up", tplBody(t, "local-pref: 200"), false)
	if err != nil || !strings.Contains(c, "local-pref: 200") || !strings.Contains(c, "down:") || !strings.Contains(c, "peers:") {
		t.Fatalf("edit: %v\n%s", err, c)
	}
	c, err = setTemplate(doc, "down", nil, false)
	if err != nil || strings.Contains(c, "down:") || !strings.Contains(c, "up:") {
		t.Fatalf("remove: %v\n%s", err, c)
	}
	c, err = setTemplate(doc, "new1", tplBody(t, "local-pref: 10"), true)
	if err != nil || !strings.Contains(c, "new1:") {
		t.Fatalf("add: %v\n%s", err, c)
	}
	if _, err = setTemplate(doc, "up", tplBody(t, "a: 1"), true); err == nil {
		t.Fatal("duplicate add accepted")
	}
	if _, err = setTemplate(doc, "nope", nil, false); err == nil {
		t.Fatal("remove missing accepted")
	}
	c, err = setTemplate("peers:\n  A:\n    asn: 1\n", "t", tplBody(t, "a: 1"), true)
	if err != nil || !strings.Contains(c, "templates:") {
		t.Fatalf("add w/o section: %v\n%s", err, c)
	}
}
