package cascade

import (
	"testing"

	"github.com/frozenKelp/quad-tool/internal/annotation"
	"github.com/frozenKelp/quad-tool/internal/manifest"
)

func TestResolveVarsCascade(t *testing.T) {
	root := &manifest.Root{Vars: map[string]string{"REGISTRY": "docker.io"}}
	proj := &manifest.Project{Vars: map[string]string{"IMAGE": "${REGISTRY}/nginx:1.27"}}
	ft := annotation.FileTier{Vars: map[string]string{"PORT": "8080"}}

	eff, err := Resolve(root, proj, "nginx.container", ft)
	if err != nil {
		t.Fatal(err)
	}
	if eff.Vars["IMAGE"] != "docker.io/nginx:1.27" {
		t.Errorf("IMAGE = %q", eff.Vars["IMAGE"])
	}
	if eff.Vars["PORT"] != "8080" {
		t.Errorf("PORT = %q", eff.Vars["PORT"])
	}
}

func TestFileDestBeatsProject(t *testing.T) {
	proj := &manifest.Project{Files: map[string]manifest.FileOverride{
		"nginx.container": {Deploy: manifest.DeploySpec{Dest: "/from/project", Mode: "copy"}},
	}}
	ft := annotation.FileTier{Dest: "/from/file", Mode: "symlink"}

	eff, err := Resolve(nil, proj, "nginx.container", ft)
	if err != nil {
		t.Fatal(err)
	}
	if eff.Dest != "/from/file" || eff.Mode != "symlink" {
		t.Errorf("got Dest=%q Mode=%q, want file tier to win", eff.Dest, eff.Mode)
	}
	if !eff.Deploy {
		t.Error("Deploy = false, want true")
	}
}

func TestNoDestinationNotDeployed(t *testing.T) {
	eff, err := Resolve(nil, &manifest.Project{}, "data.txt", annotation.FileTier{})
	if err != nil {
		t.Fatal(err)
	}
	if eff.Deploy {
		t.Error("Deploy = true, want false (no destination)")
	}
}

func TestProjectOnlyDestDefaultsCopy(t *testing.T) {
	proj := &manifest.Project{Files: map[string]manifest.FileOverride{
		"nginx.container": {Deploy: manifest.DeploySpec{Dest: "/etc/x"}},
	}}
	eff, err := Resolve(nil, proj, "nginx.container", annotation.FileTier{})
	if err != nil {
		t.Fatal(err)
	}
	if eff.Dest != "/etc/x" || eff.Mode != "copy" {
		t.Errorf("got Dest=%q Mode=%q, want /etc/x copy", eff.Dest, eff.Mode)
	}
}

func TestRegistryProjectOverridesRoot(t *testing.T) {
	root := &manifest.Root{Annotations: map[string]manifest.AnnotationDef{
		"a": {Sets: "root.path", Flag: true},
	}}
	proj := &manifest.Project{Annotations: map[string]manifest.AnnotationDef{
		"a": {Sets: "proj.path", Flag: true},
		"b": {Sets: "other", Flag: false},
	}}
	reg := Registry(root, proj)
	if reg["a"].Sets != "proj.path" {
		t.Errorf("a.Sets = %q, want proj.path (project wins)", reg["a"].Sets)
	}
	if reg["b"].Sets != "other" {
		t.Errorf("b missing: %#v", reg)
	}
}

func TestResolveSettingsCascade(t *testing.T) {
	root := &manifest.Root{Settings: map[string]any{"git": map[string]any{"warn_dirty": true}}}
	proj := &manifest.Project{}
	ft := annotation.FileTier{Sets: map[string]any{"git.warn_dirty": false}}

	eff, err := Resolve(root, proj, "x.container", ft)
	if err != nil {
		t.Fatal(err)
	}
	if eff.Settings["git.warn_dirty"] != false {
		t.Errorf("file Sets should override root settings: %#v", eff.Settings)
	}
}

func TestResolveSettingsProjectBeatsRoot(t *testing.T) {
	root := &manifest.Root{Settings: map[string]any{
		"git":  map[string]any{"warn_dirty": true},
		"keep": map[string]any{"me": "rootval"},
	}}
	proj := &manifest.Project{Settings: map[string]any{
		"git": map[string]any{"warn_dirty": false},
	}}

	eff, err := Resolve(root, proj, "x.container", annotation.FileTier{})
	if err != nil {
		t.Fatal(err)
	}
	if eff.Settings["git.warn_dirty"] != false {
		t.Errorf("project should override root: %#v", eff.Settings)
	}
	if eff.Settings["keep.me"] != "rootval" {
		t.Errorf("root-only setting lost: %#v", eff.Settings)
	}
}
