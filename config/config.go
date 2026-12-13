// Package config locates the application config directory.
package config

import (
	"os"
	"path/filepath"
)

// appDir is the directory name under the user config dir.
const appDir = "asura"

// envDir overrides the config directory, used by tests.
const envDir = "ASURA_CONFIG_DIR"

// Dir returns the config directory, creating it if needed.
func Dir() (string, error) {
	dir := os.Getenv(envDir)
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(base, appDir)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// Path joins name onto the config directory.
func Path(name string) (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}
