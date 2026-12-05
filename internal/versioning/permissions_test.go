//go:build unix

package versioning

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("%s mode = %o, want %o", filepath.Base(path), got, want)
	}
}

func TestStoreFilesAreOwnerOnly(t *testing.T) {
	old := syscall.Umask(0o022)
	defer syscall.Umask(old)
	dir := filepath.Join(t.TempDir(), "tdx")
	SetStoreDirForTesting(dir)
	defer ResetStoreDirForTesting()

	s := openStore(t)
	if err := s.SaveVersion("/todo.md", "secret"); err != nil {
		t.Fatal(err)
	}
	assertMode(t, dir, 0o700)
	for _, suffix := range []string{"", "-wal", "-shm"} {
		assertMode(t, s.dbPath+suffix, 0o600)
	}

	// Files left world-readable by earlier releases are tightened on open,
	// including WAL files still present beside the database.
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if err := os.Chmod(s.dbPath+suffix, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	second := openStore(t)
	for _, suffix := range []string{"", "-wal", "-shm"} {
		assertMode(t, s.dbPath+suffix, 0o600)
	}
	if got := rowCount(t, second.db); got != 1 {
		t.Fatalf("version rows = %d, want 1", got)
	}
}
