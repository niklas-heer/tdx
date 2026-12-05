package config

import (
	"path/filepath"
	"testing"
)

func TestGetConfigDirIgnoresRelativeXDGConfigHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	fallback := filepath.Join(home, ".config", "tdx")
	absolute := t.TempDir()
	for value, want := range map[string]string{
		"":               fallback,
		"relative":       fallback,
		"./config":       fallback,
		"../up":          fallback,
		"~/not-expanded": fallback,
		absolute:         filepath.Join(absolute, "tdx"),
	} {
		t.Setenv("XDG_CONFIG_HOME", value)
		if got, err := GetConfigDir(); err != nil || got != want {
			t.Errorf("XDG_CONFIG_HOME=%q: GetConfigDir() = %q (%v), want %q", value, got, err, want)
		}
	}
}
