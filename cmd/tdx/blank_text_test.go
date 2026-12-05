package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI_RejectsBlankTaskText(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "todo.md")
	run := func(args ...string) (string, error) {
		command := exec.Command(testBinary, append([]string{file}, args...)...)
		command.Env = append(os.Environ(), "XDG_CONFIG_HOME="+filepath.Join(dir, "config"))
		out, err := command.CombinedOutput()
		return string(out), err
	}
	rejected := func(args ...string) {
		t.Helper()
		if out, err := run(args...); err == nil || !strings.Contains(out, "non-empty task text") {
			t.Errorf("%q: err = %v, output %q", args, err, out)
		}
	}
	for _, args := range [][]string{{"add", ""}, {"add", "   "}, {"add", " \t\n "}, {"add", "", " "}} {
		rejected(args...)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("rejected add created the file: %v", err)
	}
	if out, err := run("add", "real", ""); err != nil {
		t.Fatalf("add with text: %v\n%s", err, out)
	}
	before := readTestFile(t, file)
	rejected("edit", "1", "  ")
	if got := readTestFile(t, file); got != before {
		t.Fatalf("rejected edit changed the file: %q", got)
	}
}
