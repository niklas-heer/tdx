//go:build unix

package util

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stubHelper(t *testing.T, script string) SystemClipboard {
	t.Helper()
	path := filepath.Join(t.TempDir(), "wl-copy")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return SystemClipboard{
		Platform: "linux",
		Getenv: func(key string) string {
			if key == "WAYLAND_DISPLAY" {
				return "wayland-test"
			}
			return ""
		},
		LookPath: func(string) (string, error) { return path, nil },
	}
}

// wl-copy and xclip exit after forking a daemon that keeps stdout and stderr.
func TestClipboardCopyWithForkingDaemon(t *testing.T) {
	received := filepath.Join(t.TempDir(), "received")
	c := stubHelper(t, "cat > '"+received+"'\nsleep 3 &")
	if err := c.Copy("hello"); err != nil {
		t.Fatalf("Copy() = %v, want success", err)
	}
	if got, err := os.ReadFile(received); err != nil || string(got) != "hello" {
		t.Fatalf("helper received %q (%v)", got, err)
	}
}

func TestClipboardCopyReportsHelperFailure(t *testing.T) {
	c := stubHelper(t, "cat >/dev/null\necho 'no compositor' >&2\nexit 1")
	if err := c.Copy("hello"); err == nil || !strings.Contains(err.Error(), "exit status 1") {
		t.Fatalf("Copy() = %v, want the helper's failure", err)
	}
	c.LookPath = func(string) (string, error) { return filepath.Join(t.TempDir(), "missing"), nil }
	if err := c.Copy("hello"); err == nil {
		t.Fatal("Copy() hid a helper that could not start")
	}
}
