// Package discovery scans a quadlet root for projects. A project is an
// immediate subdirectory of the root that contains at least one Quadlet file
// (searched recursively within it).
package discovery

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// quadletExts are the Quadlet unit file extensions QUAD recognizes.
var quadletExts = map[string]bool{
	".container": true, ".volume": true, ".network": true,
	".pod": true, ".image": true, ".build": true, ".kube": true,
}

// IsQuadletFile reports whether name has a recognized Quadlet extension.
func IsQuadletFile(name string) bool {
	return quadletExts[filepath.Ext(name)]
}

// Project is a discovered project.
type Project struct {
	Name  string   // directory base name
	Path  string   // path relative to the root (currently == Name)
	Files []string // quadlet files relative to the project dir, slash-separated, sorted
}

// Discover returns one Project per immediate subdirectory of root that holds at
// least one Quadlet file. Subdirs named "GEN" or starting with "." are skipped
// (GEN is generated output; dotdirs are VCS/tooling), and loose files directly
// in root are ignored — projects are folders.
func Discover(root string) ([]Project, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var projects []Project
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if name == "GEN" || strings.HasPrefix(name, ".") {
			continue
		}
		files, err := quadletFiles(filepath.Join(root, name))
		if err != nil {
			return nil, err
		}
		if len(files) == 0 {
			continue
		}
		projects = append(projects, Project{Name: name, Path: name, Files: files})
	}
	sort.Slice(projects, func(i, j int) bool { return projects[i].Name < projects[j].Name })
	return projects, nil
}

// quadletFiles returns the Quadlet files under dir (recursive), each relative to
// dir and slash-separated, sorted.
func quadletFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Skip nested generated output and VCS/tooling dirs so a stray
			// .git or GEN inside a project can't pollute its file list.
			if path != dir && (d.Name() == "GEN" || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !IsQuadletFile(d.Name()) {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}
