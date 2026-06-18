#!/usr/bin/env bash
# legacy.sh — v1 verbs (add/rm/ls/status), relocated unchanged in behavior.
# TEMPORARY: superseded by install/ps in later phases.

_legacy_sudo() { [ "$1" = "rootful" ] && printf 'sudo'; }

legacy_reload() {
  local mode="$1"
  if [ "${QUAD_RELOAD:-0}" = "1" ]; then
    q_ok "Reloading systemd daemon..."
    sys_cmd "$mode" daemon-reload
  else
    q_dim "Note: systemd daemon was NOT reloaded. Use -re to apply changes."
  fi
}

legacy_add() {
  local mode="$1" src="${2:-}" sudo_p; sudo_p="$(_legacy_sudo "$mode")"
  local target_dir; target_dir="$(quad_unit_dir "$mode")"
  [ -z "$src" ] && { q_err "Please specify a file path."; return 1; }
  local abs filename dest
  abs="$(realpath "$src")"; filename="$(basename "$abs")"; dest="$target_dir/$filename"
  if [ -e "$dest" ] || [ -L "$dest" ]; then
    if [ "${QUAD_ASSUME_YES:-0}" != "1" ]; then
      printf '%bWarning: %s exists. Overwrite? (y/N): %b' "$Q_WARN" "$filename" "$Q_TEXT"
      read -r confirm; [[ "$confirm" =~ ^[Yy]$ ]] || { q_dim "Aborted."; return 0; }
    fi
  fi
  q_ok "Linking $filename to $target_dir..."
  $sudo_p mkdir -p "$target_dir"
  $sudo_p ln -sfn "$abs" "$dest"
  legacy_reload "$mode"
}

legacy_rm() {
  local mode="$1" filename="${2:-}" sudo_p; sudo_p="$(_legacy_sudo "$mode")"
  local target_dir; target_dir="$(quad_unit_dir "$mode")"
  [ -z "$filename" ] && { q_err "Please specify a filename to remove."; return 1; }
  if [ ! -e "$target_dir/$filename" ] && [ ! -L "$target_dir/$filename" ]; then
    if [ -e "$target_dir/$filename.container" ] || [ -L "$target_dir/$filename.container" ]; then
      filename="$filename.container"
    fi
  fi
  local dest="$target_dir/$filename"
  { [ ! -e "$dest" ] && [ ! -L "$dest" ]; } && { q_err "File '$filename' not found in $target_dir"; return 1; }
  q_warn "Removing $filename from $target_dir..."
  $sudo_p rm "$dest"
  q_dim "NOTE: removing a file does not stop the service unless you reload (-re). Use 'quad status'."
  legacy_reload "$mode"
}

legacy_status() {
  local mode="$1" target_name="${2:-}"
  local target_dir; target_dir="$(quad_unit_dir "$mode")"
  local services=()
  if [ -z "$target_name" ]; then
    if [ -d "$target_dir" ]; then
      local file base
      for file in "$target_dir"/*; do
        { [ -f "$file" ] || [ -L "$file" ]; } || continue
        base="$(basename "$file")"
        [[ "$base" == *.* ]] && services+=("${base%.*}.service")
      done
    fi
    [ ${#services[@]} -eq 0 ] && { q_dim "No active Quadlets found in $target_dir."; return 0; }
    q_say "Checking ALL active Quadlets..."
  else
    services+=("${target_name%.*}.service")
  fi
  sys_cmd "$mode" status "${services[@]}"
}

legacy_ls() {
  local mode="$1" sudo_p; sudo_p="$(_legacy_sudo "$mode")"
  local target_dir; target_dir="$(quad_unit_dir "$mode")"
  q_say "Active Quadlets in: $target_dir"
  q_dim "---------------------------------------------------"
  if [ -d "$target_dir" ]; then $sudo_p ls -lh --color=always "$target_dir"; else q_dim "Directory does not exist yet."; fi
}
