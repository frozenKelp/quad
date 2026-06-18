package generate

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestStagedPathAbsolute(t *testing.T) {
	gen := filepath.Join("x", "GEN")
	got, err := StagedPath(gen, "/etc/containers/systemd/nginx.container")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(gen, "etc", "containers", "systemd", "nginx.container")
	if got != want {
		t.Errorf("StagedPath = %q, want %q", got, want)
	}
}

func TestStagedPathTilde(t *testing.T) {
	gen := filepath.Join("x", "GEN")
	got, err := StagedPath(gen, "~/.config/containers/systemd/web.container")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, gen+string(filepath.Separator)) {
		t.Errorf("staged path not under gen: %q", got)
	}
	if !strings.HasSuffix(filepath.ToSlash(got), ".config/containers/systemd/web.container") {
		t.Errorf("tilde not expanded into path: %q", got)
	}
}

func TestStagedPathRejectsRelative(t *testing.T) {
	gen := filepath.Join("x", "GEN")
	for _, dest := range []string{"../../escape", "foo/bar", `..\..\escape`} {
		if _, err := StagedPath(gen, dest); err == nil {
			t.Errorf("StagedPath(%q) = nil error, want a relative-dest rejection", dest)
		}
	}
}

func TestStagedPathAbsoluteDotDotStaysUnderGen(t *testing.T) {
	gen := filepath.Join("x", "GEN")
	got, err := StagedPath(gen, "/etc/../../escape")
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(gen, got)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Errorf("absolute dest with .. escaped gen: %q (rel %q)", got, rel)
	}
}

func TestRenderStripsAndSubstitutes(t *testing.T) {
	src := "#> /etc/x.container\n[Container]\nImage=${IMAGE}\nPublishPort=${PORT}:80\n"
	got, err := Render(src, map[string]string{"IMAGE": "nginx:1.27", "PORT": "8080"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "#>") {
		t.Errorf("annotation not stripped:\n%s", got)
	}
	if !strings.Contains(got, "Image=nginx:1.27") || !strings.Contains(got, "PublishPort=8080:80") {
		t.Errorf("vars not substituted:\n%s", got)
	}
}

func TestRenderUndefinedVarErrors(t *testing.T) {
	if _, err := Render("Image=${NOPE}\n", map[string]string{}, nil); err == nil {
		t.Fatal("expected error for undefined variable")
	}
}
