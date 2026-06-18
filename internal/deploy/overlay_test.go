package deploy

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/frozenKelp/quad-tool/internal/generate"
)

type recExecer struct{ calls [][]string }

func (r *recExecer) Run(name string, args ...string) error {
	r.calls = append(r.calls, append([]string{name}, args...))
	return nil
}

func writeF(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestOverlayCopy(t *testing.T) {
	gen := t.TempDir()
	staged := filepath.Join(gen, "etc", "a.container")
	writeF(t, staged, "unit-a\n")
	units := []generate.Unit{{Dest: "/etc/a.container", Mode: "copy", Staged: staged}}

	target := t.TempDir()
	rec := &recExecer{}
	system, user, err := Overlay(units, target, rec)
	if err != nil {
		t.Fatal(err)
	}
	if !system || user {
		t.Errorf("flags system=%v user=%v, want system only", system, user)
	}
	got, err := os.ReadFile(filepath.Join(target, "etc", "a.container"))
	if err != nil || string(got) != "unit-a\n" {
		t.Errorf("copied file wrong: %q err=%v", got, err)
	}
	if len(rec.calls) != 0 {
		t.Errorf("temp target should not need sudo, got calls %v", rec.calls)
	}
}

func TestOverlayUserFlag(t *testing.T) {
	gen := t.TempDir()
	staged := filepath.Join(gen, "home", "u", "b.container")
	writeF(t, staged, "unit-b\n")
	units := []generate.Unit{{Dest: "/home/u/b.container", Mode: "copy", Staged: staged}}

	system, user, err := Overlay(units, t.TempDir(), &recExecer{})
	if err != nil {
		t.Fatal(err)
	}
	if system || !user {
		t.Errorf("flags system=%v user=%v, want user only", system, user)
	}
}

func TestOverlaySymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation needs privilege on Windows")
	}
	gen := t.TempDir()
	staged := filepath.Join(gen, "etc", "c.container")
	writeF(t, staged, "unit-c\n")
	units := []generate.Unit{{Dest: "/home/u/c.container", Mode: "symlink", Staged: staged}}

	target := t.TempDir()
	if _, _, err := Overlay(units, target, &recExecer{}); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(target, "home", "u", "c.container")
	fi, err := os.Lstat(link)
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("expected symlink at %s: %v", link, err)
	}
}
