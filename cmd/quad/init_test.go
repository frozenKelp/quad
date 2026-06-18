package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitScaffoldsRoot(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "nginx", "nginx.container"), "[Container]\n")
	writeFile(t, filepath.Join(root, "db", "db.container"), "[Container]\n")

	cmd := newRootCmd()
	cmd.SetArgs([]string{"init", root})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("init: %v", err)
	}

	rc := readFile(t, filepath.Join(root, "root.ccm"))
	if !strings.Contains(rc, `"nginx"`) || !strings.Contains(rc, `"db"`) {
		t.Errorf("root.ccm missing projects:\n%s", rc)
	}
	for _, p := range []string{"nginx", "db"} {
		if _, err := os.Stat(filepath.Join(root, p, "project.ccm")); err != nil {
			t.Errorf("missing %s/project.ccm: %v", p, err)
		}
	}
	gi := readFile(t, filepath.Join(root, ".gitignore"))
	if !strings.Contains(gi, "GEN/") {
		t.Errorf(".gitignore missing GEN/: %q", gi)
	}
	if _, err := os.Stat(filepath.Join(root, "GEN", ".git")); err != nil {
		t.Errorf("GEN/.git not created: %v", err)
	}

	// idempotent: second run does not error and does not clobber root.ccm
	cmd2 := newRootCmd()
	cmd2.SetArgs([]string{"init", root})
	if err := cmd2.Execute(); err != nil {
		t.Fatalf("second init: %v", err)
	}
	if got := readFile(t, filepath.Join(root, "root.ccm")); got != rc {
		t.Error("re-running init clobbered root.ccm")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
