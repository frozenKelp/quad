// Package socket manages the podman.socket systemd unit in the rootless
// (systemctl --user) or rootful (sudo systemctl) context. The systemctl calls
// are abstracted behind Runner so the logic is testable off a Linux host.
package socket

import (
	"fmt"
	"os/exec"
	"strings"
)

// Unit is the systemd unit socket manages.
const Unit = "podman.socket"

// Runner runs systemctl actions (Run) and captures query output (Output).
type Runner interface {
	Run(name string, args ...string) error
	Output(name string, args ...string) (string, error)
}

// SystemRunner is the real Runner.
type SystemRunner struct{}

func (SystemRunner) Run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %v: %v: %s", name, args, err, out)
	}
	return nil
}

func (SystemRunner) Output(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	return strings.TrimSpace(string(out)), err
}

// invoke returns the command name + args for a systemctl call in the given mode.
// rootful -> "sudo systemctl <parts...>"; rootless -> "systemctl --user <parts...>".
func invoke(mode string, parts ...string) (string, []string) {
	if mode == "rootful" {
		return "sudo", append([]string{"systemctl"}, parts...)
	}
	return "systemctl", append([]string{"--user"}, parts...)
}

func do(r Runner, mode string, parts ...string) error {
	name, args := invoke(mode, parts...)
	return r.Run(name, args...)
}

func query(r Runner, mode string, parts ...string) string {
	name, args := invoke(mode, parts...)
	// The error is intentionally ignored: systemctl is-active/is-enabled exit
	// non-zero for inactive/disabled units yet still print the state on stdout,
	// which is exactly what we want to report. Empty stdout yields "".
	out, _ := r.Output(name, args...)
	return out
}

// Status returns the unit's is-active and is-enabled states.
func Status(r Runner, mode string) (active, enabled string) {
	return query(r, mode, "is-active", Unit), query(r, mode, "is-enabled", Unit)
}

// Enable enables and starts the socket.
func Enable(r Runner, mode string) error { return do(r, mode, "enable", "--now", Unit) }

// Disable disables and stops the socket.
func Disable(r Runner, mode string) error { return do(r, mode, "disable", "--now", Unit) }

// Start starts the socket; with persist it also enables it on boot.
func Start(r Runner, mode string, persist bool) error {
	if persist {
		return do(r, mode, "enable", "--now", Unit)
	}
	return do(r, mode, "start", Unit)
}

// Stop stops the socket; with persist it also disables it on boot.
func Stop(r Runner, mode string, persist bool) error {
	if persist {
		return do(r, mode, "disable", "--now", Unit)
	}
	return do(r, mode, "stop", Unit)
}

// Restart restarts the socket.
func Restart(r Runner, mode string) error { return do(r, mode, "restart", Unit) }
