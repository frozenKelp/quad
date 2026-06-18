package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetupCreatesConfig(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	cmd := newRootCmd()
	cmd.SetArgs([]string{"setup"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("setup: %v", err)
	}

	cfg := filepath.Join(tmp, "quad", "config.toml")
	if _, err := os.Stat(cfg); err != nil {
		t.Fatalf("config.toml not created: %v", err)
	}

	// idempotent: a second run must not error
	cmd2 := newRootCmd()
	cmd2.SetArgs([]string{"setup"})
	if err := cmd2.Execute(); err != nil {
		t.Fatalf("second setup: %v", err)
	}
}
