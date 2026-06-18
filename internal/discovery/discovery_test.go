package discovery

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsQuadletFile(t *testing.T) {
	cases := map[string]bool{
		"web.container": true, "data.volume": true, "x.network": true,
		"p.pod": true, "b.build": true, "i.image": true, "k.kube": true,
		"notes.txt": false, "README.md": false, "Makefile": false,
	}
	for name, want := range cases {
		if got := IsQuadletFile(name); got != want {
			t.Errorf("IsQuadletFile(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestDiscover(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "nginx", "nginx.container"), "[Container]\n")
	mustWrite(t, filepath.Join(root, "db", "sub", "db.container"), "[Container]\n")
	mustWrite(t, filepath.Join(root, "db", "readme.txt"), "x")
	// nested GEN/ and dotdirs inside a project must not pollute its file list
	mustWrite(t, filepath.Join(root, "db", "GEN", "old.container"), "[Container]\n")
	mustWrite(t, filepath.Join(root, "db", ".git", "junk.container"), "x")
	mustWrite(t, filepath.Join(root, "docs", "guide.md"), "x")
	mustWrite(t, filepath.Join(root, "GEN", "etc", "x.container"), "[Container]\n")
	mustWrite(t, filepath.Join(root, ".hidden", "y.container"), "[Container]\n")
	mustWrite(t, filepath.Join(root, "loose.container"), "[Container]\n")

	got, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d projects %+v, want 2 (db, nginx)", len(got), got)
	}
	if got[0].Name != "db" || got[1].Name != "nginx" {
		t.Fatalf("projects not sorted/named as expected: %+v", got)
	}
	if len(got[0].Files) != 1 || got[0].Files[0] != "sub/db.container" {
		t.Errorf("db files = %v, want [sub/db.container]", got[0].Files)
	}
	if got[1].Path != "nginx" {
		t.Errorf("nginx path = %q, want nginx", got[1].Path)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
