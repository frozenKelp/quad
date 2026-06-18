package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func gitT(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func TestCommitSnapshot(t *testing.T) {
	gen := t.TempDir()
	gitT(t, gen, "init")
	gitT(t, gen, "config", "user.email", "quad@test")
	gitT(t, gen, "config", "user.name", "quad")

	if err := os.WriteFile(filepath.Join(gen, "a.container"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	committed, err := Commit(gen)
	if err != nil {
		t.Fatal(err)
	}
	if !committed {
		t.Fatal("expected a commit for new content")
	}

	// no changes -> no-op
	again, err := Commit(gen)
	if err != nil {
		t.Fatal(err)
	}
	if again {
		t.Fatal("expected no commit when nothing changed")
	}

	out, err := exec.Command("git", "-C", gen, "rev-list", "--count", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := string(out); got != "1\n" && got != "1\r\n" {
		t.Errorf("commit count = %q, want 1", got)
	}
}
