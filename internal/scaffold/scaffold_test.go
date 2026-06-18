package scaffold

import (
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"github.com/frozenKelp/quad-tool/internal/discovery"
	"github.com/frozenKelp/quad-tool/internal/manifest"
)

func TestRootCCMRoundTrips(t *testing.T) {
	projects := []discovery.Project{
		{Name: "db", Path: "db"},
		{Name: "nginx", Path: "nginx"},
	}
	out := RootCCM(projects)

	if !strings.Contains(out, "[projects]") {
		t.Errorf("missing [projects] section:\n%s", out)
	}

	var r manifest.Root
	if err := toml.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("scaffold output is not valid TOML: %v\n%s", err, out)
	}
	if r.Projects["nginx"].Path != "nginx" || r.Projects["db"].Path != "db" {
		t.Errorf("round-tripped projects = %+v", r.Projects)
	}
}

func TestProjectCCMValid(t *testing.T) {
	out := ProjectCCM("nginx")
	if !strings.Contains(out, "[vars]") {
		t.Errorf("missing [vars] section:\n%s", out)
	}
	var p manifest.Project
	if err := toml.Unmarshal([]byte(out), &p); err != nil {
		t.Fatalf("project scaffold is not valid TOML: %v\n%s", err, out)
	}
}
