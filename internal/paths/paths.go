// Package paths resolves QUAD's global, machine-level file locations.
package paths

import (
	"os"
	"path/filepath"
)

// ConfigDir returns QUAD's global config directory: $XDG_CONFIG_HOME/quad, or
// ~/.config/quad when XDG_CONFIG_HOME is unset.
func ConfigDir() (string, error) {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "quad"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "quad"), nil
}

// ConfigFile returns the path to QUAD's global config.toml.
func ConfigFile() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}
