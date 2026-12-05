package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCLI_RelativeXDGConfigHomeWritesNothingIntoWorkingDirectory(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	command := exec.Command(testBinary, "todo.md", "add", "task")
	command.Dir = work
	command.Env = append(os.Environ(), "HOME="+home, "USERPROFILE="+home, "XDG_CONFIG_HOME=relative")
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(work, "relative")); !os.IsNotExist(err) {
		t.Fatalf("relative XDG_CONFIG_HOME was used: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "tdx", "versions.sqlite")); err != nil {
		t.Fatalf("history not in the default location: %v", err)
	}
}
