package web

import "net/http"

// Addresses pages: IPv4 and IPv6 are separate menu entries. Rows are filled live by /api/ifaces;
// add and remove go through the same /ifaces/act flow (ifupdown2 + commit-confirm).
func (s *server) addressesPage(fam string) func(http.ResponseWriter, *http.Request, *session) {
	return func(w http.ResponseWriter, r *http.Request, sess *session) {
		s.render(w, "addresses", ctxPage{Title: "IPv" + fam + " addresses", Nav: "addresses" + fam, User: sess.user, CSRF: sess.csrf, Data: map[string]any{"Fam": fam}})
	}
}
