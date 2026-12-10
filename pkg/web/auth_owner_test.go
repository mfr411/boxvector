package web

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// SetPassword must keep the owner of an existing user file: the service reads it as a different user than the one
// running `web passwd`, and a root-owned replacement locks everybody out.
func TestSetPasswordKeepsOwner(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root to chown")
	}
	f := filepath.Join(t.TempDir(), "web.users")
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(f, 12345, 12345); err != nil {
		t.Fatal(err)
	}
	if err := SetPassword(f, "admin", "a-long-enough-password"); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(f)
	if err != nil {
		t.Fatal(err)
	}
	if sys := st.Sys().(*syscall.Stat_t); sys.Uid != 12345 || sys.Gid != 12345 {
		t.Fatalf("owner changed to %d:%d", sys.Uid, sys.Gid)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", st.Mode().Perm())
	}
}

// Regression: the web service runs as a non-root user under a seccomp filter that kills the process on chown
// (SIGSYS), which lost every password changed from the UI. keepOwner must be a no-op when not root.
func TestKeepOwnerNoopWhenNotRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("only meaningful for a non-root process")
	}
	f := filepath.Join(t.TempDir(), "web.users")
	if err := SetPassword(f, "admin", "a-long-enough-password"); err != nil {
		t.Fatal(err)
	}
	if err := SetPassword(f, "admin", "another-long-password"); err != nil {
		t.Fatal(err)
	}
}
