package doctor

// generatorPaths are where the Quadlet generator binary may live (distro-varying).
var generatorPaths = []string{
	"/usr/lib/systemd/system-generators/podman-system-generator",
	"/usr/libexec/podman/quadlet",
}

// Run performs the read-only readiness checks for the given mode
// ("rootless" | "rootful") and returns the rows in display order.
func Run(h Host, mode string) []Result {
	var rs []Result
	add := func(s Status, label, detail, fix string) {
		rs = append(rs, Result{Status: s, Label: label, Detail: detail, Fix: fix})
	}

	if !h.Look("podman") {
		add(FAIL, "podman", "not found", "install podman (>= 5.0)")
	} else if v, err := h.Output("podman", "version", "--format", "{{.Client.Version}}"); err != nil || v == "" {
		add(WARN, "podman", "version unknown", "check 'podman version'")
	} else if versionGE(v, "5.0") {
		add(OK, "podman", v+" (>= 5.0)", "")
	} else {
		add(FAIL, "podman", v+" (< 5.0)", "upgrade podman to >= 5.0")
	}

	gen := ""
	for _, p := range generatorPaths {
		if h.FileExists(p) {
			gen = p
			break
		}
	}
	if gen != "" {
		add(OK, "quadlet generator", gen, "")
	} else {
		add(FAIL, "quadlet generator", "not found", "install the podman quadlet generator")
	}

	if h.Look("systemctl") {
		add(OK, "systemd", "systemctl present", "")
	} else {
		add(FAIL, "systemd", "systemctl not found", "this tool requires systemd")
	}

	if h.FileExists("/sys/fs/cgroup/cgroup.controllers") {
		add(OK, "cgroup v2", "unified hierarchy", "")
	} else {
		add(FAIL, "cgroup v2", "not unified", "boot with systemd.unified_cgroup_hierarchy=1")
	}

	if h.Look("git") {
		add(OK, "git", "present", "")
	} else {
		add(FAIL, "git", "not found", "apt install git")
	}

	if h.Look("journalctl") {
		add(OK, "journalctl", "present", "")
	} else {
		add(WARN, "journalctl", "not found", "logs will be limited")
	}

	if mode == "rootless" {
		if h.Getenv("XDG_RUNTIME_DIR") != "" && h.Getenv("DBUS_SESSION_BUS_ADDRESS") != "" {
			add(OK, "user bus", "XDG_RUNTIME_DIR + DBUS set", "")
		} else {
			add(WARN, "user bus", "XDG_RUNTIME_DIR/DBUS unset (common over SSH)", "ensure lingering is on; re-login")
		}
		if h.Look("loginctl") {
			linger, _ := h.Output("loginctl", "show-user", currentUser(), "-p", "Linger", "--value")
			if linger == "yes" {
				add(OK, "lingering", "enabled", "")
			} else {
				add(WARN, "lingering", "off — user services stop at logout", "sudo loginctl enable-linger "+currentUser())
			}
		} else {
			add(WARN, "loginctl", "not found", "apt install systemd-container")
		}
	}

	return rs
}

// AnyFail reports whether any result is a FAIL.
func AnyFail(rs []Result) bool {
	for _, r := range rs {
		if r.Status == FAIL {
			return true
		}
	}
	return false
}
