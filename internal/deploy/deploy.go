package deploy

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/frozenKelp/quad-tool/internal/generate"
)

// Deploy regenerates the fakeroot, commits a snapshot, overlays it onto target
// (install + reload only — no enable/start), and returns the number of units
// installed. Advisory warnings (e.g. a dirty tree) are written to warn and never
// block the deploy. target is "/" for a real deploy.
func Deploy(root, target string, run Execer, warn io.Writer) (int, error) {
	gen := filepath.Join(root, "GEN")
	units, err := generate.Generate(root, gen)
	if err != nil {
		return 0, err
	}
	if _, err := generate.Commit(gen); err != nil {
		return 0, err
	}

	if warnDirtyEnabled(root) && gitDirty(root) {
		fmt.Fprintln(warn, "warning: deploying from a dirty git tree")
	}

	if err := warnMissingSecrets(units, run, warn); err != nil {
		return 0, err
	}

	system, user, err := Overlay(units, target, run)
	if err != nil {
		return 0, err
	}
	if err := Reload(system, user, run); err != nil {
		return 0, err
	}
	return len(units), nil
}
