package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/frozenKelp/quad-tool/internal/doctor"
)

func newDoctorCmd() *cobra.Command {
	var root bool
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "read-only host readiness report",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			mode := "rootless"
			if root || os.Geteuid() == 0 {
				mode = "rootful"
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "quad doctor (mode: %s)\n", mode)
			results := doctor.Run(doctor.SystemHost{}, mode)
			for _, r := range results {
				fmt.Fprintf(out, "  %-4s %-20s %s\n", label(r.Status), r.Label, r.Detail)
				if r.Status != doctor.OK && r.Fix != "" {
					fmt.Fprintf(out, "       fix: %s\n", r.Fix)
				}
			}
			if doctor.AnyFail(results) {
				fmt.Fprintln(out, "doctor: one or more checks failed (see fixes above)")
			} else {
				fmt.Fprintln(out, "doctor: host is ready")
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&root, "root", "r", false, "check the rootful (system) context")
	return cmd
}

func label(s doctor.Status) string {
	switch s {
	case doctor.OK:
		return "OK"
	case doctor.WARN:
		return "WARN"
	default:
		return "FAIL"
	}
}
