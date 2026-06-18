package doctor

import (
	"strings"
	"testing"
)

// fakeHost is a scriptable Host for tests.
type fakeHost struct {
	present map[string]bool
	out     map[string]string
	errs    map[string]bool
	files   map[string]bool
	env     map[string]string
}

func (h fakeHost) Look(name string) bool    { return h.present[name] }
func (h fakeHost) FileExists(p string) bool { return h.files[p] }
func (h fakeHost) Getenv(k string) string   { return h.env[k] }
func (h fakeHost) Output(name string, args ...string) (string, error) {
	key := strings.TrimSpace(name + " " + strings.Join(args, " "))
	if h.errs[key] {
		return "", errProbe
	}
	return h.out[key], nil
}

type errStr string

func (e errStr) Error() string { return string(e) }

const errProbe = errStr("probe failed")

func find(rs []Result, label string) (Result, bool) {
	for _, r := range rs {
		if r.Label == label {
			return r, true
		}
	}
	return Result{}, false
}

func TestRunHealthyRootful(t *testing.T) {
	h := fakeHost{
		present: map[string]bool{"podman": true, "systemctl": true, "git": true, "journalctl": true},
		out:     map[string]string{"podman version --format {{.Client.Version}}": "5.4.2"},
		files: map[string]bool{
			"/usr/lib/systemd/system-generators/podman-system-generator": true,
			"/sys/fs/cgroup/cgroup.controllers":                          true,
		},
	}
	rs := Run(h, "rootful")
	if r, _ := find(rs, "podman"); r.Status != OK {
		t.Errorf("podman = %+v, want OK", r)
	}
	if r, _ := find(rs, "cgroup v2"); r.Status != OK {
		t.Errorf("cgroup = %+v, want OK", r)
	}
	if r, _ := find(rs, "git"); r.Status != OK {
		t.Errorf("git = %+v, want OK", r)
	}
	if AnyFail(rs) {
		t.Errorf("healthy host should not have FAILs: %+v", rs)
	}
}

func TestRunPodmanMissingAndOld(t *testing.T) {
	if r, _ := find(Run(fakeHost{}, "rootful"), "podman"); r.Status != FAIL {
		t.Errorf("podman absent = %+v, want FAIL", r)
	}
	h := fakeHost{
		present: map[string]bool{"podman": true},
		out:     map[string]string{"podman version --format {{.Client.Version}}": "4.9"},
	}
	if r, _ := find(Run(h, "rootful"), "podman"); r.Status != FAIL {
		t.Errorf("podman 4.9 = %+v, want FAIL", r)
	}
}

func TestRunRootlessLingering(t *testing.T) {
	h := fakeHost{
		present: map[string]bool{"podman": true, "loginctl": true, "systemctl": true},
		out: map[string]string{
			"podman version --format {{.Client.Version}}":                "5.4.2",
			"loginctl show-user " + currentUser() + " -p Linger --value": "no",
		},
	}
	rs := Run(h, "rootless")
	if r, ok := find(rs, "lingering"); !ok || r.Status != WARN {
		t.Errorf("lingering = %+v ok=%v, want WARN", r, ok)
	}
}
