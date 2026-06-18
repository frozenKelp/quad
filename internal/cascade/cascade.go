// Package cascade resolves QUAD's three config tiers (root, project, file)
// into the Effective config for a single unit file. Most-specific wins:
// file > project > root.
package cascade

import (
	"github.com/frozenKelp/quad-tool/internal/annotation"
	"github.com/frozenKelp/quad-tool/internal/manifest"
	"github.com/frozenKelp/quad-tool/internal/vars"
)

// Effective is the resolved config for one file.
type Effective struct {
	Dest     string            // "" => not deployed
	Mode     string            // "copy" | "symlink"
	Deploy   bool              // Dest != ""
	Vars     map[string]string // fully resolved
	Settings map[string]any    // merged, dotted-path keys
}

// Registry merges the user-annotation definitions from root and project
// (project wins) into the form annotation.Parse consumes.
func Registry(root *manifest.Root, proj *manifest.Project) map[string]annotation.Def {
	reg := map[string]annotation.Def{}
	if root != nil {
		for tok, d := range root.Annotations {
			reg[tok] = annotation.Def{Sets: d.Sets, Flag: d.Flag}
		}
	}
	if proj != nil {
		for tok, d := range proj.Annotations {
			reg[tok] = annotation.Def{Sets: d.Sets, Flag: d.Flag}
		}
	}
	return reg
}

// Resolve merges the tiers for filename into an Effective config.
func Resolve(root *manifest.Root, proj *manifest.Project, filename string, ft annotation.FileTier) (Effective, error) {
	merged := map[string]string{}
	if root != nil {
		for k, v := range root.Vars {
			merged[k] = v
		}
	}
	if proj != nil {
		for k, v := range proj.Vars {
			merged[k] = v
		}
	}
	for k, v := range ft.Vars {
		merged[k] = v
	}

	resolved, err := vars.Resolve(merged)
	if err != nil {
		return Effective{}, err
	}
	eff := Effective{Vars: resolved}

	// Deploy dest/mode: project first, then the file tier overrides (file wins).
	if proj != nil {
		if fo, ok := proj.Files[filename]; ok && fo.Deploy.Dest != "" {
			eff.Dest = fo.Deploy.Dest
			eff.Mode = fo.Deploy.Mode
		}
	}
	if ft.Dest != "" {
		eff.Dest = ft.Dest
		eff.Mode = ft.Mode
	}
	if eff.Dest != "" && eff.Mode == "" {
		eff.Mode = "copy"
	}
	eff.Deploy = eff.Dest != ""

	// Settings: root ← project ← file Sets (most-specific wins).
	settings := map[string]any{}
	if root != nil {
		for k, v := range Flatten(root.Settings) {
			settings[k] = v
		}
	}
	if proj != nil {
		for k, v := range Flatten(proj.Settings) {
			settings[k] = v
		}
	}
	for k, v := range ft.Sets {
		settings[k] = v
	}
	eff.Settings = settings

	return eff, nil
}
