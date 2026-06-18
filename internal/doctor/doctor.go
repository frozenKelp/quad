// Package doctor runs read-only host-readiness checks for QUAD and reports
// them. Host probes are abstracted behind Host so the checks are testable.
package doctor

import (
	"os"
	"os/exec"
	"strings"
)

// Status is a check outcome.
type Status int

const (
	OK Status = iota
	WARN
	FAIL
)

// Result is one readiness row.
type Result struct {
	Status Status
	Label  string
	Detail string
	Fix    string // shown when Status != OK
}

// Host abstracts the read-only probes doctor performs, so tests can supply a
// fake host instead of touching the real machine.
type Host interface {
	Look(name string) bool // command is on PATH
	Output(name string, args ...string) (string, error)
	FileExists(path string) bool
	Getenv(key string) string
}

// SystemHost is the real Host: it inspects the running machine.
type SystemHost struct{}

func (SystemHost) Look(name string) bool { _, err := exec.LookPath(name); return err == nil }

func (SystemHost) Output(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	return strings.TrimSpace(string(out)), err
}

func (SystemHost) FileExists(path string) bool { _, err := os.Stat(path); return err == nil }

func (SystemHost) Getenv(key string) string { return os.Getenv(key) }

// currentUser returns the login name (for lingering checks), falling back to
// env vars when an os/user lookup is unavailable.
func currentUser() string {
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	if u := os.Getenv("USERNAME"); u != "" {
		return u
	}
	return ""
}
