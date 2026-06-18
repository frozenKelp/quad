package deploy

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func gitInit(t *testing.T, dir string) {
	t.Helper()
	for _, args := range [][]string{
		{"init"}, {"config", "user.email", "quad@test"}, {"config", "user.name", "quad"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
}

func TestDeploy(t *testing.T) {
	root := t.TempDir()
	writeF(t, filepath.Join(root, "web", "web.container"),
		"#> /etc/containers/systemd/web.container\n[Container]\nImage=nginx\n")
	gen := filepath.Join(root, "GEN")
	if err := os.MkdirAll(gen, 0o755); err != nil {
		t.Fatal(err)
	}
	gitInit(t, gen)

	target := t.TempDir()
	rec := &recExecer{}
	n, err := Deploy(root, target, rec, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("deployed %d, want 1", n)
	}
	got, err := os.ReadFile(filepath.Join(target, "etc", "containers", "systemd", "web.container"))
	if err != nil || string(got) == "" {
		t.Errorf("unit not overlaid: %v", err)
	}
	if len(rec.calls) == 0 {
		t.Error("expected a daemon-reload call")
	}
}
