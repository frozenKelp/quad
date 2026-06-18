package main

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/frozenKelp/quad-tool/internal/generate"
)

func newGenerateCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "generate [root]",
		Aliases: []string{"gen"},
		Short:   "render projects into the fakeroot GEN and commit a snapshot",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 1 {
				root = args[0]
			}
			gen := filepath.Join(root, "GEN")
			units, err := generate.Generate(root, gen)
			if err != nil {
				return err
			}
			committed, err := generate.Commit(gen)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if committed {
				fmt.Fprintf(out, "generated %d file(s) into GEN and committed a snapshot\n", len(units))
			} else {
				fmt.Fprintf(out, "generated %d file(s) into GEN (no changes)\n", len(units))
			}
			return nil
		},
	}
}
