package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGenerate(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "root.ccm"), "[vars]\nREGISTRY = \"docker.io\"\n")
	writeFile(t, filepath.Join(root, "nginx", "project.ccm"), "[vars]\nIMAGE = \"${REGISTRY}/nginx:1.27\"\n")
	writeFile(t, filepath.Join(root, "nginx", "nginx.container"),
		"#> /etc/containers/systemd/nginx.container\n#$ PORT = 8080\n[Container]\nImage=${IMAGE}\nPublishPort=${PORT}:80\n")
	// a non-deployable file (no destination) must be skipped
	writeFile(t, filepath.Join(root, "nginx", "notes.container"), "[Container]\nImage=busybox\n")
	gen := filepath.Join(root, "GEN")
	// a stale file in GEN must be cleared by a clean rebuild
	writeFile(t, filepath.Join(gen, "etc", "stale.container"), "old\n")

	units, err := Generate(root, gen)
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 1 {
		t.Fatalf("staged %d files, want 1", len(units))
	}
	if units[0].Dest != "/etc/containers/systemd/nginx.container" || units[0].Mode != "copy" {
		t.Errorf("unit = %+v", units[0])
	}

	out := readFileT(t, filepath.Join(gen, "etc", "containers", "systemd", "nginx.container"))
	if strings.Contains(out, "#>") || strings.Contains(out, "#$") {
		t.Errorf("annotations not stripped:\n%s", out)
	}
	if !strings.Contains(out, "Image=docker.io/nginx:1.27") || !strings.Contains(out, "PublishPort=8080:80") {
		t.Errorf("vars not resolved:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(gen, "etc", "stale.container")); !os.IsNotExist(err) {
		t.Error("stale GEN file was not cleared")
	}
}

func readFileT(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGenerateStripsUserAnnotation(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "root.ccm"),
		"[annotations]\nwdh = { sets = \"git.warn_dirty\", flag = true }\n")
	writeFile(t, filepath.Join(root, "web", "web.container"),
		"#> /etc/containers/systemd/web.container\n#wdh\n[Container]\nImage=nginx\n")
	gen := filepath.Join(root, "GEN")

	if _, err := Generate(root, gen); err != nil {
		t.Fatal(err)
	}
	out := readFileT(t, filepath.Join(gen, "etc", "containers", "systemd", "web.container"))
	if strings.Contains(out, "#wdh") {
		t.Errorf("user annotation not stripped from generated unit:\n%s", out)
	}
	if !strings.Contains(out, "Image=nginx") {
		t.Errorf("body missing:\n%s", out)
	}
}
