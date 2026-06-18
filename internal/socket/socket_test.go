package socket

import (
	"strings"
	"testing"
)

// recRunner records Run calls and returns canned Output.
type recRunner struct {
	calls [][]string
	out   map[string]string
}

func (r *recRunner) Run(name string, args ...string) error {
	r.calls = append(r.calls, append([]string{name}, args...))
	return nil
}
func (r *recRunner) Output(name string, args ...string) (string, error) {
	return r.out[strings.TrimSpace(name+" "+strings.Join(args, " "))], nil
}

func last(r *recRunner) []string { return r.calls[len(r.calls)-1] }

func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestEnableRootlessAndRootful(t *testing.T) {
	r := &recRunner{}
	if err := Enable(r, "rootless"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"systemctl", "--user", "enable", "--now", "podman.socket"}; !eq(last(r), want) {
		t.Errorf("rootless enable = %v, want %v", last(r), want)
	}
	if err := Enable(r, "rootful"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"sudo", "systemctl", "enable", "--now", "podman.socket"}; !eq(last(r), want) {
		t.Errorf("rootful enable = %v, want %v", last(r), want)
	}
}

func TestStartPersistVsSession(t *testing.T) {
	r := &recRunner{}
	if err := Start(r, "rootless", false); err != nil {
		t.Fatal(err)
	}
	if want := []string{"systemctl", "--user", "start", "podman.socket"}; !eq(last(r), want) {
		t.Errorf("session start = %v, want %v", last(r), want)
	}
	if err := Start(r, "rootless", true); err != nil {
		t.Fatal(err)
	}
	if want := []string{"systemctl", "--user", "enable", "--now", "podman.socket"}; !eq(last(r), want) {
		t.Errorf("persist start = %v, want %v", last(r), want)
	}
}

func TestStatus(t *testing.T) {
	r := &recRunner{out: map[string]string{
		"systemctl --user is-active podman.socket":  "active",
		"systemctl --user is-enabled podman.socket": "enabled",
	}}
	active, enabled := Status(r, "rootless")
	if active != "active" || enabled != "enabled" {
		t.Errorf("status = %q/%q, want active/enabled", active, enabled)
	}
}
