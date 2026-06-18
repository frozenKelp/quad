package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/frozenKelp/quad-tool/internal/paths"
)

const defaultConfig = "# QUAD global config.\nversion = \"2.0.0\"\n"

func newSetupCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "setup",
		Short: "create QUAD's global config directory (idempotent)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, err := paths.ConfigDir()
			if err != nil {
				return err
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
			cfg, err := paths.ConfigFile()
			if err != nil {
				return err
			}
			// Don't clobber an existing config on re-run.
			if _, err := os.Stat(cfg); os.IsNotExist(err) {
				if err := os.WriteFile(cfg, []byte(defaultConfig), 0o644); err != nil {
					return err
				}
			}
			fmt.Fprintf(cmd.OutOrStdout(), "config ready at %s\n", dir)
			return nil
		},
	}
}
