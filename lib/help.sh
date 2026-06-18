#!/usr/bin/env bash
# help.sh — command/usage help. `help quadlet` cheatsheet deferred.

help_main() {
  printf '%bQUAD — Quadlet management (v%s)%b\n' "$Q_HEAD" "$QUAD_VERSION" "$Q_TEXT"
  printf 'Usage: quad %b<command>%b [target] [flags]\n\n' "$Q_NAME" "$Q_TEXT"
  printf '%bCommands:%b\n' "$Q_HEAD" "$Q_TEXT"
  printf '  %bdoctor%b      check host readiness (read-only)\n' "$Q_NAME" "$Q_TEXT"
  printf '  %bsocket%b      manage podman.socket [status|enable|disable|start|stop|restart]\n' "$Q_NAME" "$Q_TEXT"
  printf '  %badd%b         (legacy) link a unit file into the Quadlet dir\n' "$Q_NAME" "$Q_TEXT"
  printf '  %brm%b          (legacy) remove a linked unit\n' "$Q_NAME" "$Q_TEXT"
  printf '  %bls%b          (legacy) list the Quadlet dir\n' "$Q_NAME" "$Q_TEXT"
  printf '  %bstatus%b      (legacy) systemctl status for Quadlets\n' "$Q_NAME" "$Q_TEXT"
  printf '  %bhelp%b        show this help\n\n' "$Q_NAME" "$Q_TEXT"
  printf '%bFlags:%b\n' "$Q_HEAD" "$Q_TEXT"
  printf '  -r, --root      target system-level (rootful)\n'
  printf '  -re, --reload   trigger systemd daemon-reload\n'
  printf '  -y, --yes       assume yes (non-interactive)\n'
  printf '  -v, --version   show version\n'
}

help_quadlet() {
  q_dim "Quadlet cheatsheet is coming in a later release."
  q_dim "For now see: man podman-systemd.unit  (https://docs.podman.io)"
}

help_cmd() {
  case "${1:-}" in
    quadlet) help_quadlet ;;
    *) help_main ;;
  esac
}
