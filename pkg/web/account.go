package web

import (
	"net/http"
	"strings"
)

func (s *server) accountPage(w http.ResponseWriter, r *http.Request, sess *session) {
	s.render(w, "account", ctxPage{Title: "Account", Nav: "account", User: sess.user, CSRF: sess.csrf, Data: map[string]any{"Err": "", "Ok": false, "System": s.auth.system}})
}

func (s *server) accountPost(w http.ResponseWriter, r *http.Request, sess *session) {
	show := func(msg string, ok bool) {
		s.render(w, "account", ctxPage{Title: "Account", Nav: "account", User: sess.user, CSRF: sess.csrf, Data: map[string]any{"Err": msg, "Ok": ok, "System": s.auth.system}})
	}
	cur, n1, n2 := r.PostFormValue("current"), r.PostFormValue("new"), r.PostFormValue("again")
	switch {
	case n1 != n2:
		show("The two new passwords do not match.", false)
		return
	case n1 == cur:
		show("The new password must differ from the current one.", false)
		return
	case strings.ContainsAny(n1, "\n\r"):
		show("Invalid characters in the new password.", false)
		return
	}
	if msg := s.auth.changePassword(s.auth.clientIP(r), sess.user, cur, n1); msg != "" {
		show(msg, false)
		return
	}
	if _, tok := s.auth.get(r); tok != "" {
		s.auth.revokeOthers(sess.user, tok)
	}
	show("", true)
}
