package web

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mfr411/boxvector/pkg/bird"
	"gopkg.in/yaml.v3"
)

// renamePeer changes the key of one peer in the peers map and nothing else.
func renamePeer(doc, from, to string) (string, error) {
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(doc), &root); err != nil {
		return "", fmt.Errorf("current config is not valid YAML: %w", err)
	}
	ps := findPeers(&root)
	if ps == nil {
		return "", fmt.Errorf("no peers section in the config file")
	}
	var key *yaml.Node
	for i := 0; i+1 < len(ps.Content); i += 2 {
		switch ps.Content[i].Value {
		case to:
			return "", fmt.Errorf("a peer named %q already exists", to)
		case from:
			key = ps.Content[i]
		}
	}
	if key == nil {
		return "", fmt.Errorf("peer %q is not defined in the config file", from)
	}
	key.Value = to
	var b strings.Builder
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(&root); err != nil {
		return "", err
	}
	return b.String(), nil
}

func (s *server) renameFail(w http.ResponseWriter, sess *session, from, to, msg string) {
	s.render(w, "peer_rename", ctxPage{Title: "Rename peer", Nav: "peers", User: sess.user, CSRF: sess.csrf, Data: map[string]any{"Name": from, "To": to, "Err": msg}})
}

func (s *server) peerRenamePage(w http.ResponseWriter, r *http.Request, sess *session) {
	n := r.URL.Query().Get("name")
	s.renameFail(w, sess, n, n, "")
}

func (s *server) peerRenamePost(w http.ResponseWriter, r *http.Request, sess *session) {
	from, to := strings.TrimSpace(r.PostFormValue("name")), strings.TrimSpace(r.PostFormValue("to"))
	if !reName.MatchString(to) {
		s.renameFail(w, sess, from, to, "New name: letters, digits, space . _ - only, max 64, must start with a letter or digit.")
		return
	}
	if from == to {
		s.renameFail(w, sess, from, to, "That is already the name.")
		return
	}
	cur, err := s.store.current()
	if err != nil {
		s.renameFail(w, sess, from, to, "Read config: "+err.Error())
		return
	}
	cand, err := renamePeer(cur, from, to)
	if err != nil {
		s.renameFail(w, sess, from, to, err.Error())
		return
	}
	s.reviewX(w, sess, cur, cand, "Rename peer "+from+" to "+to, from, to)
}

// applyRename is a two step change: the old peer is disabled and applied first, so its
// session goes down and BIRD flushes the routes learned from it; only after that the
// renamed peer is applied and the session is established again under the new name.
func (s *server) applyRename(user, cand, from string) Event {
	cur, err := s.store.current()
	if err != nil {
		return Event{Time: time.Now(), User: user, Action: "apply", Summary: "read config: " + err.Error()}
	}
	if !s.peerMeta()[from].off {
		down, err := setPeerKey(cur, from, "disabled", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
		if err != nil {
			return Event{Time: time.Now(), User: user, Action: "apply", Summary: "rename aborted: " + err.Error()}
		}
		ev := s.store.Apply(user, down, "apply")
		ev.Summary = "rename step 1/2 (disable " + from + "): " + ev.Summary
		if !ev.OK {
			return ev
		}
		s.waitDown(from)
	}
	ev := s.store.Apply(user, cand, "apply")
	ev.Summary = "rename step 2/2: " + ev.Summary
	return ev
}

// waitDown waits (max 15 s) until BIRD no longer reports the peer as Established.
func (s *server) waitDown(name string) {
	want := strings.ToLower(strings.NewReplacer(" ", "_", "-", "_", ".", "_").Replace(name))
	for i := 0; i < 15; i++ {
		out, _, err := bird.RunCommand("show protocols", s.router().Socket)
		if err != nil {
			break
		}
		up := false
		for _, l := range strings.Split(out, "\n") {
			ll := strings.ToLower(strings.NewReplacer("-", "_", ".", "_").Replace(l))
			if strings.Contains(ll, want) && strings.Contains(l, "Established") {
				up = true
			}
		}
		if !up {
			break
		}
		time.Sleep(time.Second)
	}
	time.Sleep(2 * time.Second)
}
