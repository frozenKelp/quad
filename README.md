# QUAD

Quadlets are the most reliable way to run containers under systemd, but the management
experience is clunky: you copy unit files into system directories by hand, juggle variables and
`.env` files, and forget to `daemon-reload`.

**QUAD** , Now a Go tool that makes Quadlet management less painful. It keeps your unit files in a project system, and layers of configuration through a **cascading manifest** system,like css. renders clean deployable units into a versioned snapshot, and installs them under systemd.

> **Status: v2 WIP** A Go rewrite (Bash version is thrown out; it lives on the `bash` branch .)
> The current command set — `setup`, `init`, `generate`, `deploy`, `doctor`, `socket` .


## Model

**Warning:** this is highly specific for my own use. and may not be to your liking. \
it assumes that you keep all quadletfiles in a centralised folder `root`(often git controlled). and subfolders[`projects`] with the container file and its configs/data.

QUAD reads three tiers of **cascading config manifests** (`.ccm`, TOML):

    root < project < file
and simmilar to css, the most specific wins 

- **`root.ccm`** at your quadlet root: discovered projects, repo-wide settings/vars, and the
  user-annotation registry.
- **`project.ccm`** per project: project vars, per-file overrides, settings.
- **in-file annotations** eg. `#> /etc/containers/systemd/web.container` (deploy here).
  - Users can register their own annotations that devolve into settings.

`quad generate` resolves every unit, expands `${VAR}`, strips the annotations, and writes a
clean copy into a **fakeroot, `GEN/`** folder that mirrors `/` (`/etc/...`, `~/.config/...`). `GEN/` is its
own git repo, auto-committed each run, so deployment history and rollback are just git.

## Commands

| Command | Purpose |
| --- | --- |
| `quad version` | print version |
| `quad setup` | create the global config dir (`~/.config/quad`) |
| `quad init [root]` | discover projects, scaffold `root.ccm` + `project.ccm`, gitignore + `git init` `GEN/` |
| `quad generate` (`gen`) | render projects into `GEN/` and commit a timestamped snapshot |
| `quad deploy` | overlay `GEN/` onto `/` (copy/symlink, per-file privilege) + `daemon-reload`; warns on dirty tree / missing `Secret=` |
| `quad doctor` | read-only host readiness report |
| `quad socket` | manage `podman.socket` (status/enable/disable/start/stop/restart) |
| `quad up` _*[ wip ]*_ | deploy, then enable/start |

## Build

Requires Go 1.26+.

```bash
go build -o quad ./cmd/quad     # or: go install ./cmd/quad
go test ./...
```

QUAD targets Linux hosts (Debian 13 / Podman 5.4.2). It cross-compiles from any OS:

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o quad ./cmd/quad
```
