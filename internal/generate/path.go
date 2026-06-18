// Package generate renders quadlet projects into the fakeroot GEN directory.
package generate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// StagedPath maps a deploy destination to its location inside the fakeroot gen
// dir: gen + abspath(dest). A leading ~ expands to the current user's home
// (QUAD runs on the deploy host). The destination must be absolute — a relative
// target is rejected, since it can't be mapped unambiguously and a leading ".."
// could otherwise escape gen. The volume and leading separator are then stripped
// so the result is always under gen.
func StagedPath(gen, dest string) (string, error) {
	d := dest
	if d == "~" || strings.HasPrefix(d, "~/") || strings.HasPrefix(d, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		d = home + d[1:]
	}
	// Require a rooted path: a leading separator or a Windows volume (C:\).
	// Linux dests like /etc/... are not filepath.IsAbs on Windows, so check the
	// roots explicitly instead. Once rooted, filepath.Clean cannot escape gen.
	if !strings.HasPrefix(d, "/") && !strings.HasPrefix(d, `\`) && filepath.VolumeName(d) == "" {
		return "", fmt.Errorf("deploy destination %q must be an absolute path", dest)
	}
	d = filepath.Clean(d)
	d = strings.TrimPrefix(d, filepath.VolumeName(d)) // drop C: etc. on Windows
	d = strings.TrimLeft(d, `/\`)                     // drop leading separator(s)
	return filepath.Join(gen, d), nil
}
