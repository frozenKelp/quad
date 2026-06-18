# QUAD

Quadlets are the most reliable way to run containers under systemd, but the management experience is clunky: you jump between project folders and system directories, copy unit files around by hand, and forget to reload the daemon.

**QUAD** is a lightweight Bash tool that makes Quadlet management less painful. It keeps your unit files in your project and wraps the placement, `systemctl`, and `podman.socket` plumbing behind friendly commands.

*The name **Quad** is just short for **Quadlets** — nothing grand like "Quadlets Utility And Deployment tool".*

> **Status:** This branch is `0.6.9`, a modular rewrite in progress. **What's documented below is what actually works today.** The larger 0.6.9 goal (copy-install, `.env` rendering, `up`/`down`/`ps`/`logs`, deployment records) is tracked in [Roadmap](#roadmap) and is **not** all built yet.

## The WHY

- Standard Quadlet management makes you copy files into `~/.config/containers/systemd/` or `/etc/containers/systemd/`, which splits your project across two places and fights version control.
- If you break something, there's no easy rollback, and running a git repo *inside* the systemd directory is a bad idea.

QUAD keeps the source in your project and gives you one interface over the systemd search paths, rootless or rootful, plus a wrapper for `podman.socket`.

## Architecture

QUAD is a thin dispatcher (`quad`) that sources focused modules from `lib/` and routes to a command:

```text
quad            # dispatcher: resolves its own path, parses flags, routes
lib/
  common.sh     # config, logging, mode detection, unit-name derivation, helpers
  doctor.sh     # read-only host readiness
  socket.sh     # podman.socket management
  legacy.sh     # add / rm / ls / status (the classic verbs)
  help.sh       # usage help
quad.conf       # version, paths, socket unit, state dirs, colour palette
install.sh      # installs dependencies + symlinks quad and quad.conf
```

The `quad` entrypoint resolves its own symlink to find `lib/`, so it works when installed via `~/.local/bin/quad`.

## Requirements

QUAD targets **modern hosts** — primary target is **Debian 13 (Trixie)** with **Podman 5.4.2**. `quad doctor` checks all of this for you and prints the fix for anything missing.

| Need | Notes |
| --- | --- |
| Podman | **≥ 5.0** (Quadlet generator + `.pod`); the 5.6 `podman quadlet` CLI is *not* required |
| systemd | with the Quadlet generator installed |
| cgroup v2 | unified hierarchy |
| `jq` | dependency for the upcoming records engine; installed by `install.sh` |
| `gettext-base`, `util-linux`, `iproute2`, `git`, `coreutils` | supporting tools |

One-liner (Debian/Ubuntu) — or just run `./install.sh install`, which does this for you:

```bash
sudo apt update && sudo apt install -y podman systemd jq gettext-base util-linux iproute2 git coreutils
```

## Setup

```bash
git clone https://github.com/frozenKelp/quad-tool.git
cd quad-tool
chmod +x install.sh
./install.sh install      # installs deps, then symlinks quad + quad.conf into place

# Uninstall:
./install.sh uninstall
```

The installer symlinks `quad` → `$HOME/.local/bin/quad` and `quad.conf` → `$HOME/.config/quad/quad.conf`, and adds `~/.local/bin` to your PATH if needed.

> **Note:** the script itself isn't copied anywhere — `install.sh` just symlinks `quad` and `quad.conf` from the cloned directory. If you delete the clone, `quad` stops working.

## Usage

QUAD handles both rootless and rootful through a single interface. Add `-r`/`--root` to any command to target the system level (`/etc/containers/systemd`) with `sudo`.

### Check your host

```bash
quad doctor          # read-only readiness report (Podman version, generator,
                     # systemd, cgroup v2, lingering, journalctl, tooling, ...)
```

`doctor` never changes anything — it detects problems and prints the exact fix.

### Container / unit management

```bash
quad add ./web.container -re   # link a unit file into the Quadlet dir, then reload
quad ls                        # list the Quadlet dir
quad status                    # systemctl status for all Quadlets
quad status web                # status for web.service (derived from web.container)
quad rm web.container -re      # remove the link, then reload
```

The `-re`/`--reload` flag triggers a `daemon-reload` so your changes take effect.

> **Note:** today `add` still **symlinks** the file into the systemd directory (the v1 mechanism). 0.6.9 will replace this with a deliberate **copy-install** — see [Roadmap](#roadmap).

### Socket management

```bash
quad socket status              # owner / path / state / persistence table
quad socket enable             # enable + start podman.socket (and lingering)
quad socket start -p           # start and enable on boot (-p / --persist)
quad socket stop
```

(`sokt` still works as an alias for `socket`.)

### Help & version

```bash
quad help                      # command overview
quad -v                        # version, with the git commit it was built from
```

## Flags

| Flag | Meaning |
| --- | --- |
| `-r`, `--root` | target system-level (rootful) with `sudo` |
| `-re`, `--reload` | run `systemctl daemon-reload` |
| `-y`, `--yes` | assume yes — skip confirmation prompts (useful over SSH) |
| `-p`, `--persist` | for `socket`: also enable/disable on boot |
| `-v`, `--version` | print version |

## Configuration

`quad.conf` (symlinked to `~/.config/quad/quad.conf`) holds the version, the rootless/rootful Quadlet directories (`QUAD_USER_DIR` / `QUAD_ROOT_DIR`), the socket unit, the state directories (used by the upcoming records engine), and the colour palette. Edit it to taste.

## Roadmap

`0.6.9` is being built in phases. Landed: the modular structure, `doctor`, `socket`, and the classic verbs. Coming next:

- **Copy-install** — `add`/`install` copies the rendered unit into the systemd dir (a deliberate snapshot) instead of symlinking.
- **`.env` rendering** — substitute `${VAR}` placeholders from a project `.env` at install time.
- **Lifecycle** — `up` / `down` / `restart` / `start` / `stop` / `enable` / `disable`.
- **`ps`** — correlated status (file → unit → active/enabled/failed) with drift detection.
- **`logs`** — a `journalctl` wrapper.
- **Deployment records** — rich JSON history per deploy, enabling future history/rollback.

## Dependencies (detail)

* Linux kernel 5.15+, `systemd`, cgroup v2
* `podman` ≥ 5.0 (Quadlet generator) & `conmon`
* `systemd-container` (`loginctl`) for user lingering
* `bash` 4+, `coreutils`, `grep`, `sed`, `awk`
* `jq`, `gettext-base` (`envsubst`), `util-linux` (`flock`, `column`), `iproute2` (`ss`), `git`
* `sudo` — only for `--root` / system-level sockets

## Contributing

The goal is a pragmatic, systemd-native Quadlet manager. PRs and issues welcome — fork it and make it yours.

## License

MIT. Free to use, modify, and distribute.
