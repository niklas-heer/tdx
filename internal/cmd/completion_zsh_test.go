package cmd

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Both documented installations must register the completion and offer values.
func TestZshCompletionAutoloadsAndSources(t *testing.T) {
	if _, err := exec.LookPath("zsh"); err != nil {
		t.Skip("zsh unavailable")
	}
	var script bytes.Buffer
	if err := WriteCompletion(&script, "zsh"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(script.String(), "#compdef tdx\n") {
		t.Fatalf("missing #compdef header: %q", script.String()[:40])
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "_tdx"), script.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	// Stand in for the line editor builtins and ask for the completion shells.
	const invoke = `
_arguments() { state=arguments }
_files() { }
compadd() { print -r -- "offered: $*" }
words=(tdx completion ''); CURRENT=3
${_comps[tdx]}
${_comps[tdx]}
`
	for name, load := range map[string]string{
		"autoload": `fpath=("$1" $fpath); autoload -Uz compinit; compinit -u -D`,
		"source":   `autoload -Uz compinit; compinit -u -D; source "$1/_tdx"`,
		"eval":     `autoload -Uz compinit; compinit -u -D; eval "$(<"$1/_tdx")"`,
	} {
		command := exec.Command("zsh", "-f", "-c", load+invoke, "zsh", dir)
		command.Env = append(os.Environ(), "HOME="+dir, "ZDOTDIR="+dir)
		out, err := command.CombinedOutput()
		// Two invocations cover both the first autoload and later calls.
		if want := strings.Repeat("offered: bash zsh fish\n", 2); err != nil || string(out) != want {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
	}
}
