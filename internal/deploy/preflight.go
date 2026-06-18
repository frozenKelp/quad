package deploy

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/frozenKelp/quad-tool/internal/cascade"
	"github.com/frozenKelp/quad-tool/internal/generate"
	"github.com/frozenKelp/quad-tool/internal/manifest"
)

// warnDirtyEnabled reports whether the root manifest enables git.warn_dirty.
func warnDirtyEnabled(root string) bool {
	r, err := manifest.LoadRoot(filepath.Join(root, "root.ccm"))
	if err != nil {
		return false
	}
	return cascade.Flatten(r.Settings)["git.warn_dirty"] == true
}

// gitDirty reports whether dir is a git work tree with uncommitted changes. A
// non-git dir (or any git error) is treated as not-dirty.
func gitDirty(dir string) bool {
	out, err := exec.Command("git", "-C", dir, "status", "--porcelain").Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) != ""
}

// scanSecrets returns the distinct Podman secret names referenced by the units'
// staged files via `Secret=NAME[,opt...]` directives, in first-seen order.
func scanSecrets(units []generate.Unit) ([]string, error) {
	seen := map[string]bool{}
	var names []string
	for _, u := range units {
		data, err := os.ReadFile(u.Staged)
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "Secret=") {
				continue
			}
			v := strings.TrimPrefix(line, "Secret=")
			if i := strings.IndexByte(v, ','); i >= 0 {
				v = v[:i]
			}
			if name := strings.TrimSpace(v); name != "" && !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	return names, nil
}

// warnMissingSecrets warns (to warn) for each referenced Podman secret that
// `podman secret exists` reports as absent. Advisory only.
func warnMissingSecrets(units []generate.Unit, run Execer, warn io.Writer) error {
	names, err := scanSecrets(units)
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := run.Run("podman", "secret", "exists", name); err != nil {
			fmt.Fprintf(warn, "warning: podman secret %q is referenced but not found\n", name)
		}
	}
	return nil
}
