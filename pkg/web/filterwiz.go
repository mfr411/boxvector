package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Filter wizard mirrors a RouterOS route filter (Matchers, BGP, Actions, BGP Actions). Every
// filled field becomes one rule line in the existing rule language, which compiles to BIRD that
// is valid for version 2 and 3; nothing here is RouterOS specific.
//
// The page shows the rule and the resulting BIRD next to each filled field, so the filter is
// visible before anything is saved. What comes back are plain rule lines for the peer form.
type wzField struct {
	Key, Tab, Label, Hint, Ph string
	Rule                      string // rule line, "<value>" is replaced
	Pre                       string // pre-filled value, from the Add peer page
	One                       bool   // needs a value, otherwise it is a button
}

type wzTab struct {
	ID, Title string
	Fields    []wzField
}

var wzTabs = []wzTab{
	{"match", "Matchers", []wzField{
		{Key: "w_pref", Tab: "match", Label: "Prefix", Hint: "one prefix or a list, comma separated", Ph: "203.0.113.0/24", Rule: "only prefix <value>", One: true},
		{Key: "w_plen", Tab: "match", Label: "Prefix length", Hint: "match on the mask length", Ph: "24", Rule: "only prefix-len = <value>", One: true},
		{Key: "w_src", Tab: "match", Label: "Source prefix", Hint: "origin network of the route", Ph: "198.51.100.0/24", Rule: "only src <value>", Pre: "src", One: true},
		{Key: "w_proto", Tab: "match", Label: "Protocol", Hint: "bird, bgp or static", Ph: "bgp", Rule: "only protocol <value>", One: true},
		{Key: "w_dist", Tab: "match", Label: "Distance", Hint: "0-255", Ph: "20", Rule: "only distance <value>", One: true},
		{Key: "w_scope", Tab: "match", Label: "Scope", Hint: "0-255", Ph: "0", Rule: "only scope <value>", One: true},
		{Key: "w_tscope", Tab: "match", Label: "Target scope", Hint: "0-255", Ph: "1000", Rule: "only scope-max <value>", One: true},
		{Key: "w_pref2", Tab: "match", Label: "Preference", Hint: "0-65535", Ph: "100", Rule: "only preference <value>", One: true},
		{Key: "w_med", Tab: "match", Label: "MED", Hint: "received MED", Ph: "100", Rule: "only med <value>", One: true},
		{Key: "w_tag", Tab: "match", Label: "Route tag", Hint: "0-4294967295", Ph: "10", Rule: "only tag <value>", One: true},
		{Key: "w_comm", Tab: "match", Label: "Community", Hint: "A:B", Ph: "65000:100", Rule: "only community <value>", One: true},
		{Key: "w_lcomm", Tab: "match", Label: "Large community", Hint: "A:B:C", Ph: "65000:1:2", Rule: "only large-community <value>", One: true},
		{Key: "w_rt", Tab: "match", Label: "Route target", Hint: "ASN:number", Ph: "65000:100", Rule: "only route-target <value>", One: true},
		{Key: "w_soo", Tab: "match", Label: "Site of origin", Hint: "ASN:number", Ph: "65000:100", Rule: "only site-of-origin <value>", One: true},
		{Key: "w_fam", Tab: "match", Label: "Address family", Hint: "ipv4 or ipv6", Ph: "ipv4", Rule: "only <value>", One: true},
		{Key: "w_match", Tab: "match", Label: "Match (free text)", Hint: "appended as its own rule", Ph: "only community 65000:100", Rule: "<value>", One: true},
		{Key: "w_inv", Tab: "match", Label: "Invert match", Hint: "prefix the rules below with not", Ph: ""},
	}},
	{"bgp", "BGP", []wzField{
		{Key: "w_oras", Tab: "bgp", Label: "Origin AS", Hint: "AS that may originate", Ph: "65001", Rule: "only origin <value>", Pre: "asn", One: true},
		{Key: "w_fas", Tab: "bgp", Label: "First AS", Hint: "neighbor AS on the path", Ph: "65001", Rule: "only first-as <value>", Pre: "asn", One: true},
		{Key: "w_contains", Tab: "bgp", Label: "Path contains AS", Hint: "reject transit leaks through this AS", Ph: "64512", Rule: "reject path-contains <value>", One: true},
		{Key: "w_pathlen", Tab: "bgp", Label: "Path length", Hint: "reject prepended or deep paths", Ph: "> 8", Rule: "reject path-len <value>", One: true},
	}},
	{"act", "Actions", []wzField{
		{Key: "w_accept", Tab: "act", Label: "Accept", Hint: "keep matching routes, the rest of the policy still applies"},
		{Key: "w_arej", Tab: "act", Label: "Reject", Hint: "reject matching routes", Rule: "reject"},
		{Key: "w_arp", Tab: "act", Label: "Reject prefix", Hint: "reject one prefix", Ph: "203.0.113.0/24", Rule: "reject prefix <value>", One: true},
		{Key: "w_adist", Tab: "act", Label: "Set distance", Hint: "0-255", Ph: "120", Rule: "distance <value>", One: true},
		{Key: "w_atag", Tab: "act", Label: "Route tag", Hint: "0-4294967295", Ph: "10", Rule: "tag <value>", One: true},
	}},
	{"bgpact", "BGP Actions", []wzField{
		{Key: "w_w", Tab: "bgpact", Label: "BGP weight", Hint: "0-65535", Ph: "100", Rule: "weight <value>", One: true},
		{Key: "w_lp", Tab: "bgpact", Label: "Local pref", Hint: "0-4294967295", Ph: "200", Rule: "local-pref <value>", Pre: "locpref", One: true},
		{Key: "w_pp", Tab: "bgpact", Label: "Prepend", Hint: "times to prepend our AS", Ph: "3", Rule: "prepend <value>", One: true},
		{Key: "w_ppp", Tab: "bgpact", Label: "Prepend path", Hint: "ASN list for prepend", Ph: "65000 65000", Rule: "prepend-path <value>", One: true},
		{Key: "w_amed", Tab: "bgpact", Label: "MED", Hint: "0-4294967295", Ph: "50", Rule: "med <value>", One: true},
		{Key: "w_com", Tab: "bgpact", Label: "Set community", Hint: "replaces the community", Ph: "65000:100", Rule: "add-community <value>", One: true},
		{Key: "w_acom", Tab: "bgpact", Label: "Append community", Hint: "A:B", Ph: "65000:666", Rule: "add-community <value>", One: true},
		{Key: "w_alcom", Tab: "bgpact", Label: "Add large community", Hint: "A:B:C", Ph: "65000:1:2", Rule: "add-large-community <value>", One: true},
	}},
}

func (s *server) filterWizPage(w http.ResponseWriter, r *http.Request, sess *session) {
	q := r.URL.Query()
	dir := "import"
	if q.Get("dir") == "export" {
		dir = "export"
	}
	vals := map[string]string{"asn": q.Get("asn"), "src": q.Get("src"), "locpref": "200"}
	tabs := make([]wzTab, len(wzTabs))
	for i, t := range wzTabs {
		tabs[i] = t
		for j, f := range t.Fields {
			if f.Pre != "" {
				tabs[i].Fields[j].Pre = vals[f.Pre]
			}
		}
	}
	s.render(w, "filterwiz", ctxPage{Title: "Filter wizard", Nav: "peers", User: sess.user, CSRF: sess.csrf,
		Data: map[string]any{"Tabs": tabs, "Dir": dir}})
}

// wzRaw prints a rule attribute with its <value> placeholder unescaped, so the browser can find
// the field by rule line.
func wzRaw(rule string) string { return strings.ReplaceAll(rule, "<", "\u003c") }

// wzRule makes the rule line of one field, empty when unfilled.
func wzRule(f wzField, v string) string {
	v = strings.TrimSpace(v)
	if f.One && v == "" || f.Rule == "" {
		return ""
	}
	return strings.TrimSpace(strings.ReplaceAll(f.Rule, "<value>", v))
}

type wzReq struct {
	Rules string `json:"rules"`
	Dir   string `json:"dir"`
}

// wzCompile answers the wizard: rule lines in, compiled BIRD per line out. It goes through the
// same compileRule used when a peer is saved, so the preview cannot drift from what is stored.
func wzCompile(rules string, dir polDir) (lines []string, bird string, err error) {
	for _, raw := range strings.Split(strings.ReplaceAll(rules, "\r", ""), "\n") {
		if raw = strings.TrimSpace(raw); raw == "" {
			continue
		}
		out, err := compileRule(raw, dir)
		if err != nil {
			return nil, "", fmt.Errorf("%s: %v", raw, err)
		}
		lines = append(lines, out)
		bird = strings.TrimSpace(bird + "\n" + out)
	}
	return lines, bird, nil
}

func (s *server) filterWizCompile(w http.ResponseWriter, r *http.Request, sess *session) {
	var q wzReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&q); err != nil {
		wzJSON(w, 400, map[string]string{"error": "bad request"})
		return
	}
	dir := polImport
	if q.Dir == "export" {
		dir = polExport
	}
	lines, bird, err := wzCompile(q.Rules, dir)
	if err != nil {
		wzJSON(w, 200, map[string]string{"error": err.Error()})
		return
	}
	wzJSON(w, 200, map[string]any{"lines": lines, "bird": bird})
}

func wzJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
