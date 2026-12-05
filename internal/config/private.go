package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// EnsurePrivateFile creates path with owner-only access when it is missing and
// removes group and other access when it exists. SQLite gives its -wal and -shm
// files the database's mode, so call this before opening a database.
//
// An existing file is never opened here: closing a descriptor would drop the
// POSIX locks this process may hold on it.
func EnsurePrivateFile(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil {
		return file.Close()
	}
	if !errors.Is(err, fs.ErrExist) {
		return err
	}
	TightenFile(path)
	return nil
}

// TightenFile removes group and other access from an existing regular file,
// following symlinks. It is best effort: a missing file, or one this user may
// not change, is left for the following read or write to report.
func TightenFile(path string) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o077 == 0 {
		return
	}
	_ = os.Chmod(resolved, info.Mode().Perm()&^0o077)
}
