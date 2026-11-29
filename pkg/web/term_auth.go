package web

// isAdmin says whether a signed-in web user may use the root-level pages (interfaces, routes,
// traffic, VPP, terminal). With server-account login it needs root/sudo. With --file-auth every
// listed user is an administrator: they can already rewrite the BGP config. The terminal does
// not ask for a password again; it relies on this check, HTTPS and the IP allowlist.
func (s *server) isAdmin(sess *session) bool {
	if s.auth.system {
		return canTerminal(sess.user)
	}
	return true
}
