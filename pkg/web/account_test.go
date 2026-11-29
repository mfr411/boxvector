package web

import (
	"path/filepath"
	"testing"
	"time"
)

func newFileAuth(t *testing.T) *auth {
	t.Helper()
	f := filepath.Join(t.TempDir(), "users")
	if err := SetPassword(f, "rd", "oldpassword1"); err != nil {
		t.Fatal(err)
	}
	return &auth{file: f, sessions: map[string]*session{}, fails: map[string][]time.Time{}}
}

func TestChangePassword(t *testing.T) {
	a := newFileAuth(t)
	if m := a.changePassword("1.1.1.1", "rd", "wrong", "newpassword22"); m == "" {
		t.Fatal("wrong current password accepted")
	}
	if m := a.changePassword("1.1.1.1", "rd", "oldpassword1", "short"); m == "" {
		t.Fatal("short password accepted")
	}
	if m := a.changePassword("1.1.1.1", "rd", "oldpassword1", "newpassword22"); m != "" {
		t.Fatal(m)
	}
	if _, _, ok := a.login("1.1.1.1", "rd", "oldpassword1"); ok {
		t.Fatal("old password still works")
	}
	if _, _, ok := a.login("1.1.1.1", "rd", "newpassword22"); !ok {
		t.Fatal("new password does not work")
	}
}

func TestChangePasswordRefusedForSystemAccounts(t *testing.T) {
	a := newFileAuth(t)
	a.system = true
	if m := a.changePassword("1.1.1.1", "rd", "oldpassword1", "newpassword22"); m == "" {
		t.Fatal("system accounts must not be changed here")
	}
}

func TestRevokeOthersKeepsCurrent(t *testing.T) {
	a := newFileAuth(t)
	_, t1, _ := a.login("1.1.1.1", "rd", "oldpassword1")
	_, t2, _ := a.login("1.1.1.1", "rd", "oldpassword1")
	a.revokeOthers("rd", t1)
	if a.sessions[tokKey(t1)] == nil || a.sessions[tokKey(t2)] != nil {
		t.Fatal("revokeOthers must keep only the current session")
	}
}
