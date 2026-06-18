package generate

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/frozenKelp/quad-tool/internal/annotation"
	"github.com/frozenKelp/quad-tool/internal/cascade"
	"github.com/frozenKelp/quad-tool/internal/discovery"
	"github.com/frozenKelp/quad-tool/internal/manifest"
)

// Unit is a deployable unit produced by Generate: its staged path in GEN and
// the real destination + mode it should be installed to.
type Unit struct {
	Dest   string
	Mode   string
	Staged string
}

// Generate cascade-resolves every deployable unit in the quadlet root and
// renders it into the fakeroot gen dir. gen is rebuilt from scratch each run
// (its non-.git contents are cleared first), so it is always a faithful
// snapshot. Returns the list of units staged.
func Generate(root, gen string) ([]Unit, error) {
	rootManifest, err := loadRoot(root)
	if err != nil {
		return nil, err
	}
	projects, err := discovery.Discover(root)
	if err != nil {
		return nil, err
	}
	if err := cleanGEN(gen); err != nil {
		return nil, err
	}

	var units []Unit
	for _, p := range projects {
		proj, err := loadProject(filepath.Join(root, p.Path))
		if err != nil {
			return nil, err
		}
		reg := cascade.Registry(rootManifest, proj)
		for _, rel := range p.Files {
			src := filepath.Join(root, p.Path, rel)
			content, err := os.ReadFile(src)
			if err != nil {
				return nil, err
			}
			ft, err := annotation.Parse(string(content), reg)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", src, err)
			}
			eff, err := cascade.Resolve(rootManifest, proj, filepath.Base(rel), ft)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", src, err)
			}
			if !eff.Deploy {
				continue
			}
			rendered, err := Render(string(content), eff.Vars, reg)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", src, err)
			}
			dst, err := StagedPath(gen, eff.Dest)
			if err != nil {
				return nil, err
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(dst, []byte(rendered), 0o644); err != nil {
				return nil, err
			}
			units = append(units, Unit{Dest: eff.Dest, Mode: eff.Mode, Staged: dst})
		}
	}
	return units, nil
}

// loadRoot loads root.ccm if present; an absent manifest yields an empty Root
// (generate works on a bare folder, using whatever .ccm files exist).
func loadRoot(root string) (*manifest.Root, error) {
	p := filepath.Join(root, "root.ccm")
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return &manifest.Root{}, nil
	}
	return manifest.LoadRoot(p)
}

func loadProject(dir string) (*manifest.Project, error) {
	p := filepath.Join(dir, "project.ccm")
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return &manifest.Project{}, nil
	}
	return manifest.LoadProject(p)
}

// cleanGEN removes everything under gen except the .git repo, so each generate
// is a faithful from-scratch snapshot.
func cleanGEN(gen string) error {
	entries, err := os.ReadDir(gen)
	if err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(gen, 0o755)
		}
		return err
	}
	for _, e := range entries {
		if e.Name() == ".git" {
			continue
		}
		if err := os.RemoveAll(filepath.Join(gen, e.Name())); err != nil {
			return err
		}
	}
	return nil
}
