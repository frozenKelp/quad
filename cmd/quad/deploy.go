package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/frozenKelp/quad-tool/internal/deploy"
)

func newDeployCmd() *cobra.Command {
	var target string
	cmd := &cobra.Command{
		Use:   "deploy [root]",
		Short: "render, overlay GEN onto the system, and daemon-reload (install + reload)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 1 {
				root = args[0]
			}
			n, err := deploy.Deploy(root, target, deploy.SystemExecer{}, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "deployed %d unit(s); daemon reloaded\n", n)
			return nil
		},
	}
	cmd.Flags().StringVar(&target, "target", "/", "filesystem root to overlay onto (advanced/testing)")
	return cmd
}
