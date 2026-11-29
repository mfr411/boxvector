package web

import (
	"net/http"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type tplRow struct {
	Name  string
	Props int
	Peers []string
	YAML  string
}

// templatesData reads the config file on every call, so manual edits show up immediately
// (no cache, no snapshot).
func (s *server) templatesData() ([]tplRow, string) {
	cur, err := s.store.current()
	if err != nil {
		return nil, "Cannot read the config: " + err.Error()
	}
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(cur), &root); err != nil {
		return nil, "The config is not valid YAML: " + err.Error()
	}
	if len(root.Content) == 0 || root.Content[0].Kind != yaml.MappingNode {
		return nil, ""
	}
	top := root.Content[0]
	var tpls *yaml.Node
	for i := 0; i+1 < len(top.Content); i += 2 {
		if top.Content[i].Value == "templates" && top.Content[i+1].Kind == yaml.MappingNode {
			tpls = top.Content[i+1]
		}
	}
	users := map[string][]string{}
	if ps := findPeers(&root); ps != nil {
		for i := 0; i+1 < len(ps.Content); i += 2 {
			p := ps.Content[i+1]
			for k := 0; p.Kind == yaml.MappingNode && k+1 < len(p.Content); k += 2 {
				if p.Content[k].Value == "template" {
					users[p.Content[k+1].Value] = append(users[p.Content[k+1].Value], ps.Content[i].Value)
				}
			}
		}
	}
	var rows []tplRow
	if tpls != nil {
		for i := 0; i+1 < len(tpls.Content); i += 2 {
			n := tpls.Content[i+1]
			b, _ := yaml.Marshal(n)
			name := tpls.Content[i].Value
			u := users[name]
			sort.Strings(u)
			rows = append(rows, tplRow{Name: name, Props: len(n.Content) / 2, Peers: u, YAML: strings.TrimRight(string(b), "\n")})
		}
	}
	sort.Slice(rows, func(a, b int) bool { return rows[a].Name < rows[b].Name })
	return rows, ""
}

func (s *server) templatesPage(w http.ResponseWriter, r *http.Request, sess *session) {
	rows, msg := s.templatesData()
	s.render(w, "templates", ctxPage{Title: "Templates", Nav: "templates", User: sess.user, CSRF: sess.csrf, Data: map[string]any{"Rows": rows, "Err": msg}})
}
