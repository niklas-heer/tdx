package markdown

import (
	"os"
	"testing"
)

// Tests must not reach the settings, history and locks of whoever runs them.
func TestMain(m *testing.M) {
	if os.Getenv("TDX_SAVE_HELPER") == "1" {
		os.Exit(m.Run()) // Shares the folder, and so the locks, of its parent.
	}
	dir, err := os.MkdirTemp("", "tdx-test-config-")
	if err != nil {
		panic(err)
	}
	if err := os.Setenv("XDG_CONFIG_HOME", dir); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
