#!/usr/bin/env bash
# socket.sh — manage podman.socket (ported from v1 `sokt`).

socket_cmd() {
  local mode="$1"; shift
  local cmd="${1:-status}"

  case "$cmd" in
    enable|add)
      q_ok "Enabling and starting $QUAD_SOCKET_UNIT..."
      sys_cmd "$mode" enable --now "$QUAD_SOCKET_UNIT"
      if [ "$mode" = "rootless" ]; then
        if ! loginctl user-status "$USER" 2>/dev/null | grep -q "Linger: yes"; then
          q_warn "Enabling user lingering so services survive logout..."
          sudo loginctl enable-linger "$USER"
        fi
      fi
      printf '\n'; q_say "--- Status ---"
      socket_cmd "$mode" status
      ;;
    start)
      if [ "${QUAD_PERSIST:-0}" = "1" ]; then
        sys_cmd "$mode" enable --now "$QUAD_SOCKET_UNIT"; q_ok "Socket started and enabled on boot."
      else
        sys_cmd "$mode" start "$QUAD_SOCKET_UNIT"; q_ok "Socket started for this session."
      fi
      ;;
    stop)
      if [ "${QUAD_PERSIST:-0}" = "1" ]; then
        sys_cmd "$mode" disable --now "$QUAD_SOCKET_UNIT"; q_warn "Socket stopped and disabled."
      else
        sys_cmd "$mode" stop "$QUAD_SOCKET_UNIT"; q_warn "Socket stopped for this session."
      fi
      ;;
    disable|rm)
      sys_cmd "$mode" disable --now "$QUAD_SOCKET_UNIT"; q_ok "Socket disabled and stopped."
      ;;
    restart)
      sys_cmd "$mode" restart "$QUAD_SOCKET_UNIT"; q_ok "Socket restarted."
      ;;
    status)
      printf "%b%-10s | %-45s | %-10s | %-12s%b\n" "$Q_HEAD" "OWNER" "SOCKET PATH" "STATE" "PERSISTENT" "$Q_TEXT"
      printf "%b%-10s-+-%-45s-+-%-10s-+-%-12s%b\n" "$Q_LINE" "----------" "---------------------------------------------" "----------" "------------" "$Q_TEXT"
      _socket_row() {
        local m="$1" s active enabled path pers="SESSION"
        if [ "$m" = "root" ]; then s="sudo systemctl"; else s="systemctl --user"; fi
        active="$($s is-active "$QUAD_SOCKET_UNIT" 2>/dev/null || true)"
        enabled="$($s is-enabled "$QUAD_SOCKET_UNIT" 2>/dev/null || true)"
        path="$($s show "$QUAD_SOCKET_UNIT" -p Listen --value 2>/dev/null | cut -d' ' -f1)"
        [ -z "$active" ] && active="not-found"; [ -z "$enabled" ] && enabled="not-found"; [ -z "$path" ] && path="N/A"
        [ "$enabled" = "enabled" ] && pers="BOOT"
        printf "%b%-10s%b | %b%-45s%b | %-10s | %-12s\n" "$Q_NAME" "$m" "$Q_TEXT" "$Q_PATH" "$path" "$Q_TEXT" "$active" "$pers"
      }
      _socket_row "user"
      _socket_row "root"
      ;;
    *) q_err "Unknown socket command '$cmd'. Use [status|enable|disable|start|stop|restart]"; return 1 ;;
  esac
}
