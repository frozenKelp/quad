package paths

import (
	"path/filepath"
	"testing"
)

func TestConfigDirXDG(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	dir, err := ConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(tmp, "quad") {
		t.Errorf("ConfigDir = %q, want %q", dir, filepath.Join(tmp, "quad"))
	}

	cfg, err := ConfigFile()
	if err != nil {
		t.Fatal(err)
	}
	if cfg != filepath.Join(tmp, "quad", "config.toml") {
		t.Errorf("ConfigFile = %q", cfg)
	}
}
