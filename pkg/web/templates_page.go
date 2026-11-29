package web

import (
	"fmt"
	"net/http"
	"regexp"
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

// ---- edit / add / remove ----

var tplNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

func (s *server) tplForm(w http.ResponseWriter, sess *session, name, body, err string, isNew bool) {
	s.render(w, "template_edit", ctxPage{Title: "Template", Nav: "templates", User: sess.user, CSRF: sess.csrf,
		Data: map[string]any{"Name": name, "Body": body, "Err": err, "New": isNew}})
}

func (s *server) templateEditPage(w http.ResponseWriter, r *http.Request, sess *session) {
	name := r.URL.Query().Get("name")
	if name == "" {
		s.tplForm(w, sess, "", "", "", true)
		return
	}
	rows, _ := s.templatesData()
	for _, t := range rows {
		if t.Name == name {
			s.tplForm(w, sess, name, t.YAML, "", false)
			return
		}
	}
	s.tplForm(w, sess, name, "", "Template "+name+" is not defined in the config file.", false)
}

func (s *server) templateEditPost(w http.ResponseWriter, r *http.Request, sess *session) {
	name := strings.TrimSpace(r.PostFormValue("name"))
	body := strings.TrimRight(r.PostFormValue("body"), " \t\r\n")
	isNew := r.PostFormValue("new") == "1"
	fail := func(m string) { s.tplForm(w, sess, name, body, m, isNew) }
	if !tplNameRe.MatchString(name) {
		fail("Name: letters, digits, '-', '_' or '.', max 64 characters.")
		return
	}
	var val yaml.Node
	if err := yaml.Unmarshal([]byte(body), &val); err != nil || len(val.Content) == 0 || val.Content[0].Kind != yaml.MappingNode {
		fail("Body must be valid YAML key: value pairs (e.g. local-pref: 200).")
		return
	}
	cur, err := s.store.current()
	if err != nil {
		fail("Read config: " + err.Error())
		return
	}
	cand, err := setTemplate(cur, name, val.Content[0], isNew)
	if err != nil {
		fail(err.Error())
		return
	}
	what := "Edit template "
	if isNew {
		what = "Add template "
	}
	s.review(w, sess, cur, cand, what+name)
}

func (s *server) templateDeletePage(w http.ResponseWriter, r *http.Request, sess *session) {
	s.render(w, "template_delete", ctxPage{Title: "Remove template", Nav: "templates", User: sess.user, CSRF: sess.csrf,
		Data: map[string]any{"Name": r.URL.Query().Get("name"), "Err": ""}})
}

func (s *server) templateDeletePost(w http.ResponseWriter, r *http.Request, sess *session) {
	name := strings.TrimSpace(r.PostFormValue("name"))
	fail := func(m string) {
		s.render(w, "template_delete", ctxPage{Title: "Remove template", Nav: "templates", User: sess.user, CSRF: sess.csrf, Data: map[string]any{"Name": name, "Err": m}})
	}
	rows, _ := s.templatesData()
	for _, t := range rows {
		if t.Name == name && len(t.Peers) > 0 {
			fail("Template " + name + " is still used by: " + strings.Join(t.Peers, ", ") + ". Change those peers first.")
			return
		}
	}
	cur, err := s.store.current()
	if err != nil {
		fail("Read config: " + err.Error())
		return
	}
	cand, err := setTemplate(cur, name, nil, false)
	if err != nil {
		fail(err.Error())
		return
	}
	s.review(w, sess, cur, cand, "Remove template "+name)
}

// setTemplate replaces (val != nil), adds (isNew) or removes (val == nil) one entry of the templates map.
func setTemplate(doc, name string, val *yaml.Node, isNew bool) (string, error) {
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(doc), &root); err != nil {
		return "", fmt.Errorf("current config is not valid YAML: %w", err)
	}
	if len(root.Content) == 0 || root.Content[0].Kind != yaml.MappingNode {
		return "", fmt.Errorf("config has no top-level mapping")
	}
	top := root.Content[0]
	var tpls *yaml.Node
	for i := 0; i+1 < len(top.Content); i += 2 {
		if top.Content[i].Value == "templates" && top.Content[i+1].Kind == yaml.MappingNode {
			tpls = top.Content[i+1]
		}
	}
	if tpls == nil {
		if val == nil || !isNew {
			return "", fmt.Errorf("template %q is not defined in the config file", name)
		}
		tpls = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		top.Content = append(top.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "templates"}, tpls)
	}
	idx := -1
	for i := 0; i+1 < len(tpls.Content); i += 2 {
		if tpls.Content[i].Value == name {
			idx = i
		}
	}
	switch {
	case isNew && idx >= 0:
		return "", fmt.Errorf("template %q already exists", name)
	case isNew:
		tpls.Content = append(tpls.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: name}, val)
	case idx < 0:
		return "", fmt.Errorf("template %q is not defined in the config file", name)
	case val == nil:
		tpls.Content = append(tpls.Content[:idx], tpls.Content[idx+2:]...)
	default:
		tpls.Content[idx+1] = val
	}
	var b strings.Builder
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(&root); err != nil {
		return "", err
	}
	return b.String(), nil
}
