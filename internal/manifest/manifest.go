// Package manifest defines the TOML types for QUAD's cascading config
// manifests (.ccm) and loads them from disk.
package manifest

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// Root is the root.ccm at the quadlet root.
type Root struct {
	Settings    map[string]any           `toml:"settings"`
	Vars        map[string]string        `toml:"vars"`
	Annotations map[string]AnnotationDef `toml:"annotations"`
	Projects    map[string]ProjectRef    `toml:"projects"`
}

// Project is a per-project project.ccm.
type Project struct {
	Settings    map[string]any           `toml:"settings"`
	Vars        map[string]string        `toml:"vars"`
	Files       map[string]FileOverride  `toml:"files"`
	Annotations map[string]AnnotationDef `toml:"annotations"`
}

// ProjectRef is a discovered project entry under [projects].
type ProjectRef struct {
	Path string `toml:"path"`
}

// AnnotationDef binds a user annotation token to a config path (consumed later).
type AnnotationDef struct {
	Sets string `toml:"sets"`
	Flag bool   `toml:"flag"`
}

// FileOverride is a per-file entry under [files."name"].
type FileOverride struct {
	Deploy DeploySpec `toml:"deploy"`
}

// DeploySpec is the deploy destination + mode ("copy" | "symlink").
type DeploySpec struct {
	Dest string `toml:"dest"`
	Mode string `toml:"mode"`
}

// LoadRoot reads and parses a root.ccm file.
func LoadRoot(path string) (*Root, error) {
	var r Root
	if err := load(path, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// LoadProject reads and parses a project.ccm file.
func LoadProject(path string) (*Project, error) {
	var p Project
	if err := load(path, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

func load(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := toml.Unmarshal(data, v); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
