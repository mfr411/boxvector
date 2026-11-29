package web

import "net/http"

// addressesPage lists every IP of the system. Rows are filled live by /api/ifaces; add and
// remove go through the same /ifaces/act flow (ifupdown2 + commit-confirm) as before.
func (s *server) addressesPage(w http.ResponseWriter, r *http.Request, sess *session) {
	s.render(w, "addresses", ctxPage{Title: "IP addresses", Nav: "addresses", User: sess.user, CSRF: sess.csrf})
}
