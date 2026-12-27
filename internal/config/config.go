// Package config locates the tdx configuration directory and stores recent files
// and saved views. Settings live in cmd/tdx/userconfig.go.
package config

import (
	"os"
	"path/filepath"
)

// XDGConfigHome returns $XDG_CONFIG_HOME, or "" when it is unset or relative.
// The XDG Base Directory specification requires ignoring relative paths, which
// would otherwise scatter configuration and history across working directories.
func XDGConfigHome() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
		return dir
	}
	return ""
}

// GetConfigDir returns the tdx config directory
// Follows XDG Base Directory specification on Unix-like systems
func GetConfigDir() (string, error) {
	var configDir string

	// Check XDG_CONFIG_HOME first
	if xdgConfig := XDGConfigHome(); xdgConfig != "" {
		configDir = xdgConfig
	} else {
		// Fall back to ~/.config
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(homeDir, ".config")
	}

	return filepath.Join(configDir, "tdx"), nil
}
