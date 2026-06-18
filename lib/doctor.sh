#!/usr/bin/env bash
# doctor.sh — read-only host readiness. Detect & print fixes; never apply.

# _doc_row STATUS LABEL DETAIL [FIX]   STATUS in OK|WARN|FAIL
_DOC_FAIL=0
_doc_row() {
  local st="$1" label="$2" detail="$3" fix="${4:-}" color
  case "$st" in OK) color="$Q_GOOD" ;; WARN) color="$Q_WARN" ;; FAIL) color="$Q_WARN"; _DOC_FAIL=1 ;; esac
  printf '  %b%-4s%b %-22s %s\n' "$color" "$st" "$Q_TEXT" "$label" "$detail"
  [ -n "$fix" ] && printf '       %bfix:%b %s\n' "$Q_LINE" "$Q_TEXT" "$fix"
}

doctor_run() {
  local mode="$1"
  _DOC_FAIL=0
  printf '%bquad doctor%b  (mode: %s)\n' "$Q_HEAD" "$Q_TEXT" "$mode"

  # 1. podman + version >= 5.0
  if need_cmd podman; then
    local pv; pv="$(podman version --format '{{.Client.Version}}' 2>/dev/null || podman --version 2>/dev/null | awk '{print $3}')"
    if [ -n "$pv" ] && quad_version_ge "$pv" 5.0; then
      _doc_row OK "podman" "$pv (>= 5.0)"
      quad_version_ge "$pv" 5.6 || _doc_row WARN "podman 5.6 CLI" "absent ($pv) — quad uses the classic mechanism, fine"
    else
      _doc_row FAIL "podman" "${pv:-unknown} (< 5.0)" "upgrade podman to >= 5.0"
    fi
  else
    _doc_row FAIL "podman" "not found" "apt install podman"
  fi

  # 2. Quadlet generator binary
  local gen="" g
  for g in /usr/lib/systemd/system-generators/podman-system-generator \
           /usr/libexec/podman/quadlet; do
    [ -x "$g" ] && { gen="$g"; break; }
  done
  if [ -n "$gen" ]; then _doc_row OK "quadlet generator" "$gen"
  else _doc_row FAIL "quadlet generator" "not found" "install the podman quadlet generator (part of podman)"; fi

  # 3. systemd
  if need_cmd systemctl; then _doc_row OK "systemd" "$(systemctl --version | head -n1)"
  else _doc_row FAIL "systemd" "systemctl not found" "this tool requires systemd"; fi

  # 4. cgroup v2
  if [ -f /sys/fs/cgroup/cgroup.controllers ]; then _doc_row OK "cgroup v2" "unified hierarchy"
  else _doc_row FAIL "cgroup v2" "not unified" "boot with systemd.unified_cgroup_hierarchy=1"; fi

  # 5/6. rootless user-bus + lingering
  if [ "$mode" = "rootless" ]; then
    if [ -n "${XDG_RUNTIME_DIR:-}" ] && [ -n "${DBUS_SESSION_BUS_ADDRESS:-}" ]; then
      _doc_row OK "user bus" "XDG_RUNTIME_DIR + DBUS set"
    else
      _doc_row WARN "user bus" "XDG_RUNTIME_DIR/DBUS unset (common over SSH)" "ensure lingering is on (next check); re-login or 'systemctl --user' env"
    fi
    if need_cmd loginctl; then
      local linger; linger="$(loginctl show-user "$USER" -p Linger --value 2>/dev/null)"
      if [ "$linger" = "yes" ]; then _doc_row OK "lingering" "enabled for $USER"
      else _doc_row WARN "lingering" "off — user services stop at logout" "sudo loginctl enable-linger $USER"; fi
    else
      _doc_row WARN "loginctl" "not found" "apt install systemd-container"
    fi
  fi

  # 7. journalctl
  if need_cmd journalctl; then _doc_row OK "journalctl" "present"
  else _doc_row WARN "journalctl" "not found" "logs command will be limited"; fi

  # 8. Quadlet dir writable
  local udir; udir="$(quad_unit_dir "$mode")"
  if [ -d "$udir" ] && [ -w "$udir" ]; then _doc_row OK "quadlet dir" "$udir (writable)"
  elif [ ! -e "$udir" ]; then _doc_row WARN "quadlet dir" "$udir (absent; created on first install)"
  else _doc_row WARN "quadlet dir" "$udir (not writable)" "check ownership/permissions"; fi

  # 9. podman.socket state
  local sockstate; sockstate="$(sys_cmd "$mode" is-active "$QUAD_SOCKET_UNIT" 2>/dev/null || true)"
  _doc_row OK "podman.socket" "${sockstate:-inactive} (optional; 'quad socket enable')"

  # 10. tooling for later phases
  local t cmd sev
  for t in jq:FAIL envsubst:WARN flock:WARN git:WARN sha256sum:WARN column:WARN; do
    cmd="${t%%:*}"; sev="${t##*:}"
    if need_cmd "$cmd"; then _doc_row OK "tool: $cmd" "present"
    else _doc_row "$sev" "tool: $cmd" "missing" "apt install (see install.sh)"; fi
  done

  printf '\n'
  if [ "$_DOC_FAIL" -eq 1 ]; then q_warn "doctor: one or more FAIL checks — see fixes above."; return 1
  else q_ok "doctor: host is ready."; return 0; fi
}
