package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/frozenKelp/quad-tool/internal/socket"
)

func newSocketCmd() *cobra.Command {
	var root, persist bool
	cmd := &cobra.Command{
		Use:   "socket [action]",
		Short: "manage podman.socket [status|enable|disable|start|stop|restart]",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			action := "status"
			if len(args) == 1 {
				action = args[0]
			}
			mode := "rootless"
			if root || os.Geteuid() == 0 {
				mode = "rootful"
			}
			out := cmd.OutOrStdout()
			r := socket.SystemRunner{}
			switch action {
			case "status":
				active, enabled := socket.Status(r, mode)
				fmt.Fprintf(out, "podman.socket (%s): active=%s enabled=%s\n", mode, active, enabled)
				return nil
			case "enable":
				return socket.Enable(r, mode)
			case "disable":
				return socket.Disable(r, mode)
			case "start":
				return socket.Start(r, mode, persist)
			case "stop":
				return socket.Stop(r, mode, persist)
			case "restart":
				return socket.Restart(r, mode)
			default:
				return fmt.Errorf("unknown socket action %q (use status|enable|disable|start|stop|restart)", action)
			}
		},
	}
	cmd.Flags().BoolVarP(&root, "root", "r", false, "target the rootful (system) socket")
	cmd.Flags().BoolVarP(&persist, "persist", "p", false, "for start/stop: also enable/disable on boot")
	return cmd
}
