package deploy

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/frozenKelp/quad-tool/internal/generate"
)

var systemPrefixes = []string{"/etc/", "/usr/", "/var/", "/run/", "/opt/", "/boot/"}

// isSystemDest reports whether a destination targets a system (root-owned)
// location rather than the user's home.
func isSystemDest(dest string) bool {
	p := filepath.ToSlash(dest)
	for _, pre := range systemPrefixes {
		if strings.HasPrefix(p, pre) {
			return true
		}
	}
	return false
}

// needsRoot reports whether writing realPath requires escalation: it targets a
// system location and the process is not already root.
func needsRoot(realPath string) bool {
	if os.Geteuid() == 0 {
		return false
	}
	return isSystemDest(realPath)
}

// Overlay installs each unit's staged GEN file at its real destination under
// target ("/" for a real deploy, a temp dir in tests). Copy or symlink per the
// unit mode; system paths are written via sudo (through run), user paths
// directly. Returns whether any system and/or user destinations were touched.
func Overlay(units []generate.Unit, target string, run Execer) (system, user bool, err error) {
	for _, u := range units {
		real, err := generate.StagedPath(target, u.Dest)
		if err != nil {
			return false, false, err
		}
		if err := placeFile(u, real, needsRoot(real), run); err != nil {
			return false, false, err
		}
		if isSystemDest(u.Dest) {
			system = true
		} else {
			user = true
		}
	}
	return system, user, nil
}

func placeFile(u generate.Unit, real string, root bool, run Execer) error {
	dir := filepath.Dir(real)
	if root {
		if err := run.Run("sudo", "mkdir", "-p", dir); err != nil {
			return err
		}
		if u.Mode == "symlink" {
			return run.Run("sudo", "ln", "-sfn", u.Staged, real)
		}
		return run.Run("sudo", "cp", "-f", u.Staged, real)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if u.Mode == "symlink" {
		_ = os.Remove(real) // replace an existing link/file
		return os.Symlink(u.Staged, real)
	}
	return copyFile(u.Staged, real)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
