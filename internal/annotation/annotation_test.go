package annotation

import (
	"strings"
	"testing"
)

func TestParseBuiltins(t *testing.T) {
	content := "" +
		"#> /etc/containers/systemd/nginx.container\n" +
		"#$ PORT = 8080\n" +
		"# just a normal comment\n" +
		"[Container]\n" +
		"#> /ignored/after/header\n"

	ft, err := Parse(content, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ft.Dest != "/etc/containers/systemd/nginx.container" {
		t.Errorf("Dest = %q", ft.Dest)
	}
	if ft.Mode != "copy" {
		t.Errorf("Mode = %q, want copy", ft.Mode)
	}
	if ft.Vars["PORT"] != "8080" {
		t.Errorf("PORT = %q, want 8080", ft.Vars["PORT"])
	}
}

func TestParseSymlink(t *testing.T) {
	ft, err := Parse("#~> ~/.config/containers/systemd/web.container\n[Container]\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	if ft.Dest != "~/.config/containers/systemd/web.container" || ft.Mode != "symlink" {
		t.Errorf("got Dest=%q Mode=%q, want symlink dest", ft.Dest, ft.Mode)
	}
}

func TestParseNoDestination(t *testing.T) {
	ft, err := Parse("# a unit with no deploy header\n[Container]\nImage=x\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	if ft.Dest != "" {
		t.Errorf("Dest = %q, want empty (not deployed)", ft.Dest)
	}
}

func TestStrip(t *testing.T) {
	in := "#> /etc/x.container\n#$ PORT = 8080\n# keep me\n[Container]\nImage=x\n"
	got := Strip(in, nil)
	if strings.Contains(got, "#>") {
		t.Errorf("dest annotation not stripped:\n%s", got)
	}
	if strings.Contains(got, "#$ PORT") {
		t.Errorf("var annotation not stripped:\n%s", got)
	}
	if !strings.Contains(got, "# keep me") {
		t.Errorf("ordinary comment removed:\n%s", got)
	}
	if !strings.Contains(got, "[Container]") || !strings.Contains(got, "Image=x") {
		t.Errorf("body removed:\n%s", got)
	}
}

func TestParseUserAnnotation(t *testing.T) {
	reg := map[string]Def{
		"wdh":   {Sets: "git.warn_dirty", Flag: true},
		"owner": {Sets: "meta.owner"},
	}
	ft, err := Parse("#wdh\n#owner alice\n[Container]\n", reg)
	if err != nil {
		t.Fatal(err)
	}
	if ft.Sets["git.warn_dirty"] != true {
		t.Errorf("flag annotation not set: %#v", ft.Sets)
	}
	if ft.Sets["meta.owner"] != "alice" {
		t.Errorf("valued annotation = %v, want alice", ft.Sets["meta.owner"])
	}
}

func TestStripUserAnnotation(t *testing.T) {
	reg := map[string]Def{"wdh": {Sets: "git.warn_dirty", Flag: true}}
	got := Strip("#wdh\n# keep me\n[Container]\n", reg)
	if strings.Contains(got, "#wdh") {
		t.Errorf("user annotation not stripped:\n%s", got)
	}
	if !strings.Contains(got, "# keep me") || !strings.Contains(got, "[Container]") {
		t.Errorf("non-annotation content removed:\n%s", got)
	}
}
