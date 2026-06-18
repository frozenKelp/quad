package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRoot(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "root.ccm")
	content := `
[settings]
git.warn_dirty = true

[vars]
REGISTRY = "docker.io"

[annotations]
wdh = { sets = "git.warn_dirty", flag = true }

[projects]
nginx = { path = "nginx" }
`
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	r, err := LoadRoot(p)
	if err != nil {
		t.Fatalf("LoadRoot: %v", err)
	}
	if r.Vars["REGISTRY"] != "docker.io" {
		t.Errorf("REGISTRY = %q, want docker.io", r.Vars["REGISTRY"])
	}
	if r.Projects["nginx"].Path != "nginx" {
		t.Errorf("nginx.path = %q, want nginx", r.Projects["nginx"].Path)
	}
	a := r.Annotations["wdh"]
	if a.Sets != "git.warn_dirty" || !a.Flag {
		t.Errorf("wdh = %+v, want {Sets:git.warn_dirty Flag:true}", a)
	}
	git, ok := r.Settings["git"].(map[string]any)
	if !ok || git["warn_dirty"] != true {
		t.Errorf("settings.git.warn_dirty not parsed: %#v", r.Settings)
	}
}

func TestLoadProject(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "project.ccm")
	content := `
[vars]
IMAGE = "${REGISTRY}/nginx:1.27"

[settings]
git.warn_dirty = true

[files."nginx.container"]
deploy.dest = "/etc/containers/systemd/nginx.container"
deploy.mode = "copy"
`
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	pr, err := LoadProject(p)
	if err != nil {
		t.Fatalf("LoadProject: %v", err)
	}
	if pr.Vars["IMAGE"] != "${REGISTRY}/nginx:1.27" {
		t.Errorf("IMAGE = %q", pr.Vars["IMAGE"])
	}
	fo := pr.Files["nginx.container"]
	if fo.Deploy.Dest != "/etc/containers/systemd/nginx.container" || fo.Deploy.Mode != "copy" {
		t.Errorf("file override = %+v", fo)
	}
	gw, ok := pr.Settings["git"].(map[string]any)
	if !ok || gw["warn_dirty"] != true {
		t.Errorf("settings.git.warn_dirty not parsed: %#v", pr.Settings)
	}
}
