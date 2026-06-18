package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// version is the QUAD v2 version string; overridden via -ldflags at release time.
var version = "2.0.0-dev"

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "quad",
		Short:         "QUAD v2 — cascading Quadlet deployment",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "print the QUAD version",
		RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Fprintf(cmd.OutOrStdout(), "quad %s\n", version)
			return nil
		},
	})
	root.AddCommand(newSetupCmd())
	root.AddCommand(newInitCmd())
	root.AddCommand(newGenerateCmd())
	root.AddCommand(newDeployCmd())
	root.AddCommand(newDoctorCmd())
	root.AddCommand(newSocketCmd())
	return root
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
