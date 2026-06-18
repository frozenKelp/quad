package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateCommand(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "nginx", "nginx.container"),
		"#> /etc/containers/systemd/nginx.container\n[Container]\nImage=nginx:1.27\n")

	// init sets up root.ccm, .gitignore, and the GEN git repo
	initCmd := newRootCmd()
	initCmd.SetArgs([]string{"init", root})
	if err := initCmd.Execute(); err != nil {
		t.Fatalf("init: %v", err)
	}
	// give the GEN repo a committer identity (deploy hosts configure this)
	gen := filepath.Join(root, "GEN")
	exec.Command("git", "-C", gen, "config", "user.email", "quad@test").Run()
	exec.Command("git", "-C", gen, "config", "user.name", "quad").Run()

	genCmd := newRootCmd()
	genCmd.SetArgs([]string{"generate", root})
	if err := genCmd.Execute(); err != nil {
		t.Fatalf("generate: %v", err)
	}

	out := readFile(t, filepath.Join(gen, "etc", "containers", "systemd", "nginx.container"))
	if !strings.Contains(out, "Image=nginx:1.27") || strings.Contains(out, "#>") {
		t.Errorf("generated unit wrong:\n%s", out)
	}
	count, err := exec.Command("git", "-C", gen, "rev-list", "--count", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	if c := strings.TrimSpace(string(count)); c != "1" {
		t.Errorf("GEN commit count = %q, want 1", c)
	}
}
