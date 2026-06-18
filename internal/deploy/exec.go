// Package deploy overlays a generated fakeroot onto the system and reloads
// systemd. The privileged sudo/systemctl calls are abstracted behind Execer so
// the logic is testable off a Linux host.
package deploy

import (
	"fmt"
	"os/exec"
)

// Execer runs an external command.
type Execer interface {
	Run(name string, args ...string) error
}

// SystemExecer runs commands for real, surfacing combined output on failure.
type SystemExecer struct{}

// Run executes name with args, returning any error with the command's output.
func (SystemExecer) Run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %v: %v: %s", name, args, err, out)
	}
	return nil
}
