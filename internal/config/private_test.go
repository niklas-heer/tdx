//go:build unix

package config

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestRecentFilesAreOwnerOnly(t *testing.T) {
	old := syscall.Umask(0o022)
	defer syscall.Umask(old)
	root := t.TempDir()
	store := RecentStore{Dir: filepath.Join(root, "tdx")}
	file := filepath.Join(root, "todo.md")
	if err := os.WriteFile(file, []byte("- [ ] a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveFile(file, 0); err != nil {
		t.Fatal(err)
	}
	list := filepath.Join(store.Dir, "recent.json")
	mode := func(path string) os.FileMode {
		t.Helper()
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return info.Mode().Perm()
	}
	if mode(store.Dir) != 0o700 || mode(list) != 0o600 {
		t.Fatalf("dir = %o, recent.json = %o", mode(store.Dir), mode(list))
	}
	for name, use := range map[string]func() error{
		"load": func() error { _, err := store.Load(); return err },
		"save": func() error { return store.SaveFile(file, 1) },
	} {
		if err := os.Chmod(list, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := use(); err != nil {
			t.Fatal(err)
		}
		if mode(list) != 0o600 {
			t.Errorf("%s left recent.json at %o", name, mode(list))
		}
	}
	// A symlinked list stays a link and its target is tightened.
	target := filepath.Join(root, "elsewhere.json")
	if err := os.Rename(list, target); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(target, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, list); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveFile(file, 2); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(list); err != nil || info.Mode()&os.ModeSymlink == 0 || mode(target) != 0o600 {
		t.Fatalf("symlinked list: %v %v target %o", info, err, mode(target))
	}
	if err := EnsurePrivateFile(filepath.Join(root, "missing", "db")); err == nil {
		t.Fatal("creation failure hidden")
	}
}
