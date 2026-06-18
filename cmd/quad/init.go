package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/frozenKelp/quad-tool/internal/discovery"
	"github.com/frozenKelp/quad-tool/internal/scaffold"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init [root]",
		Short: "discover projects, scaffold .ccm manifests, and set up the GEN repo",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 1 {
				root = args[0]
			}
			return runInit(cmd, root)
		},
	}
}

func runInit(cmd *cobra.Command, root string) error {
	projects, err := discovery.Discover(root)
	if err != nil {
		return err
	}

	if err := writeIfAbsent(filepath.Join(root, "root.ccm"), scaffold.RootCCM(projects)); err != nil {
		return err
	}
	for _, p := range projects {
		dest := filepath.Join(root, p.Path, "project.ccm")
		if err := writeIfAbsent(dest, scaffold.ProjectCCM(p.Name)); err != nil {
			return err
		}
	}

	if err := ensureGitignore(filepath.Join(root, ".gitignore"), "GEN/"); err != nil {
		return err
	}
	if err := gitInitGEN(filepath.Join(root, "GEN")); err != nil {
		return err
	}

	names := make([]string, len(projects))
	for i, p := range projects {
		names[i] = p.Name
	}
	fmt.Fprintf(cmd.OutOrStdout(), "initialized %d project(s): %s\n", len(projects), strings.Join(names, ", "))
	return nil
}

// writeIfAbsent writes content to path only if path does not already exist, so
// re-running init never clobbers a user's edited manifest.
func writeIfAbsent(path, content string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

// ensureGitignore appends entry to the gitignore at path unless already present.
func ensureGitignore(path, entry string) error {
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == entry {
			return nil
		}
	}
	prefix := ""
	if len(data) > 0 && !strings.HasSuffix(string(data), "\n") {
		prefix = "\n"
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(prefix + entry + "\n")
	return err
}

// gitInitGEN creates the GEN dir and initializes it as its own git repo (the
// history store for generated snapshots), unless it already is one.
func gitInitGEN(gen string) error {
	if err := os.MkdirAll(gen, 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(gen, ".git")); err == nil {
		return nil
	}
	if out, err := exec.Command("git", "init", gen).CombinedOutput(); err != nil {
		return fmt.Errorf("git init GEN: %v: %s", err, out)
	}
	return nil
}
