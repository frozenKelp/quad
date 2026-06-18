package deploy

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/frozenKelp/quad-tool/internal/generate"
)

func gitInitRoot(t *testing.T, dir string) {
	t.Helper()
	for _, args := range [][]string{
		{"init"}, {"config", "user.email", "quad@test"}, {"config", "user.name", "quad"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
}

func TestDeployWarnsOnDirtyTree(t *testing.T) {
	root := t.TempDir()
	gitInitRoot(t, root)
	writeF(t, filepath.Join(root, "root.ccm"), "[settings]\ngit.warn_dirty = true\n")
	writeF(t, filepath.Join(root, "web", "web.container"),
		"#> /etc/containers/systemd/web.container\n[Container]\nImage=nginx\n")
	gen := filepath.Join(root, "GEN")
	if err := os.MkdirAll(gen, 0o755); err != nil {
		t.Fatal(err)
	}
	gitInit(t, gen)

	var warn bytes.Buffer
	if _, err := Deploy(root, t.TempDir(), &recExecer{}, &warn); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(warn.String(), "dirty") {
		t.Errorf("expected a dirty-tree warning, got %q", warn.String())
	}
}

func TestDeployNoDirtyWarnWhenSettingOff(t *testing.T) {
	root := t.TempDir()
	gitInitRoot(t, root)
	writeF(t, filepath.Join(root, "web", "web.container"),
		"#> /etc/containers/systemd/web.container\n[Container]\nImage=nginx\n")
	gen := filepath.Join(root, "GEN")
	if err := os.MkdirAll(gen, 0o755); err != nil {
		t.Fatal(err)
	}
	gitInit(t, gen)

	var warn bytes.Buffer
	if _, err := Deploy(root, t.TempDir(), &recExecer{}, &warn); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(warn.String(), "dirty") {
		t.Errorf("did not expect a dirty warning (setting off), got %q", warn.String())
	}
}

func TestScanSecrets(t *testing.T) {
	gen := t.TempDir()
	staged := filepath.Join(gen, "etc", "db.container")
	writeF(t, staged, "[Container]\nSecret=db_password,type=env,target=PW\nSecret=api_token\nImage=x\n")
	names, err := scanSecrets([]generate.Unit{{Staged: staged}})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 || names[0] != "db_password" || names[1] != "api_token" {
		t.Errorf("scanSecrets = %v, want [db_password api_token]", names)
	}
}

func TestDeployWarnsMissingSecret(t *testing.T) {
	root := t.TempDir()
	writeF(t, filepath.Join(root, "db", "db.container"),
		"#> /etc/containers/systemd/db.container\n[Container]\nSecret=db_password\nImage=postgres\n")
	gen := filepath.Join(root, "GEN")
	if err := os.MkdirAll(gen, 0o755); err != nil {
		t.Fatal(err)
	}
	gitInit(t, gen)

	var warn bytes.Buffer
	if _, err := Deploy(root, t.TempDir(), &failExecer{}, &warn); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(warn.String(), "db_password") {
		t.Errorf("expected a missing-secret warning, got %q", warn.String())
	}
}

// failExecer fails "podman ..." calls (simulating a missing secret) but
// succeeds for everything else so reload doesn't error the deploy.
type failExecer struct{}

func (failExecer) Run(name string, args ...string) error {
	if name == "podman" {
		return errSecretMissing
	}
	return nil
}

type errString string

func (e errString) Error() string { return string(e) }

const errSecretMissing = errString("secret not found")
