#!/usr/bin/env bash
# common.sh — shared helpers for quad. SOURCE-SAFE: defines functions and
# defaults only; performs no actions when sourced (so tests can source it).

# --- derive_unit: Quadlet filename -> generated systemd unit name ---
# Quadlet rules: .container/.kube -> NAME.service ; everything else -> NAME-EXT.service
derive_unit() {
  local file="$1" name ext
  name="${file%.*}"
  ext="${file##*.}"
  case "$ext" in
    container|kube)               printf '%s.service\n' "$name" ;;
    volume|network|pod|image|build) printf '%s-%s.service\n' "$name" "$ext" ;;
    *) return 1 ;;
  esac
}

# --- quad_version_ge A B: succeed (0) iff version A >= version B ---
# Uses `sort -V` (coreutils) for correct numeric/dotted ordering.
quad_version_ge() {
  local a="$1" b="$2"
  [ "$a" = "$b" ] && return 0
  # If the smaller of {a,b} is b, then a > b.
  [ "$(printf '%s\n%s\n' "$a" "$b" | sort -V | head -n1)" = "$b" ]
}

# --- detect_mode: echo "rootful" or "rootless" ---
detect_mode() {
  if [ "${QUAD_FORCE_ROOT:-0}" = "1" ] || [ "$(id -u)" -eq 0 ]; then
    printf 'rootful\n'
  else
    printf 'rootless\n'
  fi
}

# --- project_name DIR: echo project name (.quad name= or basename) ---
quad_conf_get() {
  # $1=file $2=key ; echo the value of `key = value` (last wins), quotes stripped.
  [ -f "$1" ] || return 1
  awk -F= -v k="$2" '
    { gsub(/^[ \t]+|[ \t]+$/, "", $1) }
    $1==k { v=$2; sub(/^[ \t]*"?/,"",v); sub(/"?[ \t]*$/,"",v); val=v }
    END { if (val=="") exit 1; print val }
  ' "$1"
}

project_name() {
  local dir="$1" name
  name="$(quad_conf_get "$dir/.quad" name 2>/dev/null)" || name=""
  if [ -n "$name" ]; then
    printf '%s\n' "$name"
  else
    basename "$dir"
  fi
}

# --- config bootstrap (idempotent; safe to source) ---
quad_load_conf() {
  local conf="${QUAD_CONF:-$HOME/.config/quad/quad.conf}"
  [ -f "$conf" ] && . "$conf"
  : "${QUAD_USER_DIR:=$HOME/.config/containers/systemd}"
  : "${QUAD_ROOT_DIR:=/etc/containers/systemd}"
  : "${QUAD_STATE_DIR_USER:=${XDG_DATA_HOME:-$HOME/.local/share}/quad}"
  : "${QUAD_STATE_DIR_ROOT:=/var/lib/quad}"
  : "${QUAD_SOCKET_UNIT:=podman.socket}"
  : "${QUAD_VERSION:=0.0.0}"
  # Fallback color palette if conf is absent.
  : "${Q_HEAD:=$'\e[1;35m'}" "${Q_NAME:=$'\e[1;34m'}" "${Q_PATH:=$'\e[36m'}"
  : "${Q_WARN:=$'\e[1;31m'}" "${Q_LINE:=$'\e[90m'}" "${Q_TEXT:=$'\e[0m'}" "${Q_GOOD:=$'\e[32m'}"
}

# --- logging helpers ---
q_say()  { printf '%b%s%b\n' "$Q_TEXT" "$*" "$Q_TEXT"; }
q_ok()   { printf '%b%s%b\n' "$Q_GOOD" "$*" "$Q_TEXT"; }
q_warn() { printf '%b%s%b\n' "$Q_WARN" "$*" "$Q_TEXT" >&2; }
q_err()  { printf '%berror:%b %s\n' "$Q_WARN" "$Q_TEXT" "$*" >&2; }
q_dim()  { printf '%b%s%b\n' "$Q_LINE" "$*" "$Q_TEXT"; }

# --- dir + state helpers (take mode: rootless|rootful) ---
quad_unit_dir()  { [ "$1" = "rootful" ] && printf '%s\n' "$QUAD_ROOT_DIR" || printf '%s\n' "$QUAD_USER_DIR"; }
quad_state_dir() { [ "$1" = "rootful" ] && printf '%s\n' "$QUAD_STATE_DIR_ROOT" || printf '%s\n' "$QUAD_STATE_DIR_USER"; }

# --- sys_cmd MODE ARGS... : run systemctl in the right context ---
sys_cmd() {
  local mode="$1"; shift
  if [ "$mode" = "rootful" ]; then sudo systemctl "$@"; else systemctl --user "$@"; fi
}

# --- need_cmd CMD : true if CMD is on PATH ---
need_cmd() { command -v "$1" >/dev/null 2>&1; }

# --- git_provenance DIR : echo "<commit> <branch> <dirty:0|1>" (best-effort) ---
git_provenance() {
  local dir="$1" commit branch dirty=0
  git -C "$dir" rev-parse --is-inside-work-tree >/dev/null 2>&1 || return 1
  commit="$(git -C "$dir" rev-parse --short HEAD 2>/dev/null)"
  branch="$(git -C "$dir" rev-parse --abbrev-ref HEAD 2>/dev/null)"
  [ -n "$(git -C "$dir" status --porcelain 2>/dev/null)" ] && dirty=1
  printf '%s %s %s\n' "${commit:--}" "${branch:--}" "$dirty"
}
