# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`sidestep` is a Go CLI that copies the current project into `~/.sidestep/<project>/<name>` (or creates a git worktree with `-w`) so agents can work on isolated full copies. Commands: `create` (default), `list`, `remove`, `clean`, `shrink`, `herdr install|uninstall|prune`.

## Commands

Go comes from `mise.toml`. Every task is a `mise run` task:

- `mise run dev list` runs the CLI from source (`go run .`)
- `mise run test` runs all tests (`go test ./...`)
- `go test ./internal/sidestep -run TestCreateInstance` runs matching tests in one package
- `mise run lint` runs `go vet` and fails on unformatted files
- `mise run build` builds `dist/sidestep`
- `mise run install` installs the binary from this checkout into `~/.local/bin` (or `$SIDESTEP_INSTALL_DIR`). It overrides `GOBIN` because mise points it at its own Go install dir, which is off PATH outside mise and replaced on a Go upgrade

## Architecture

Three layers, strictly separated:

- **Core logic** (`internal/sidestep`). Functions take explicit inputs (a `root` dir, an `Instance`, a `Logger` callback) and never read the working directory, print, or set exit codes. `create.go` orchestrates: name generation (`names.go` + `project_name.go`), then copy (`copy.go`) or worktree (`git.go`), branch checkout, and setup-step discovery and execution (`discovery.go`). `removal.go` moves instances to the Trash and prunes worktrees. `instances.go` owns the sidestep home (`~/.sidestep`, overridable with `SIDESTEP_HOME`).
- **Commands** (`internal/cli`). cobra commands run through charm's `fang`, which styles help and errors. Only this package reads `os.Getwd()`, writes to the terminal and returns errors that become exit code 1. Results go to stdout, progress and errors to stderr, so `$(sidestep create)` yields just the path. `handleError` in `root.go` replaces fang's error handler, which styles errors even when stderr is a pipe and capitalizes the first word.
- **Interactive UI** (`internal/ui`). `InstanceList` is a Bubble Tea v2 model (browse, open, remove) that receives instances and a `RemoveFunc`, so tests drive it by calling `Update` with `tea.KeyPressMsg` values. The `clean` checklist is a huh `MultiSelect` built by `NewCleanForm`. It needs an explicit `Height`, because huh hides the last option otherwise. `ProgressBar` renders the copy progress line with bubbles' `progress` outside a Bubble Tea program.

Cross-cutting details worth knowing:

- Nothing is deleted outright. `internal/trash` moves paths to the Trash: `/usr/bin/trash` on macOS (system file API, many paths per call), wastebasket (FreeDesktop trash spec) elsewhere. Tests swap it with `trash.Replace` so they never fill the real Trash.
- Worktree vs copy. A copy walks the tree and copies files through an errgroup limited to 16 workers (`copy.go`), with an optional branch created inside it. On macOS each file is cloned with `clonefile(2)`, which is instant on APFS, and copied byte by byte when cloning fails (another volume). A worktree is created via `git worktree add` and detected later by `.git` being a file (`WorktreeParent`), which triggers `git worktree prune` on removal.
- What a copy skips comes from `ignore.go`: a project-level `.sidestepignore` (gitignore syntax, matched with go-git's `gitignore` package) when present, otherwise `DefaultIgnore`, which lists dependency dirs, `.sidestep` and common build outputs. A project's own file replaces the defaults rather than extending them, and ignored directories are never descended into, so negations inside them do not apply. Sockets, pipes and devices are skipped.
- Setup steps (`discovery.go`) are language-agnostic: mise first when a mise config exists, then one install per ecosystem in `ecosystems` (JS, Python, Ruby, Rust, Go, PHP, Elixir, Dart, Swift). Within an ecosystem the first marker found wins (`pnpm-lock.yaml` over `package-lock.json`). Across ecosystems every match runs, so a polyglot repo installs all of them. A project-level `.sidestepsetup` (one shell command per line, `#` comments) replaces detection entirely, and its steps run through `/bin/sh -c`.
- Branches are kebab-cased by `KebabCase` (anything that is not a letter or digit becomes a separator, so `feature/x` becomes `feature-x`) and created from `main` or `master` when one exists, else from HEAD. With no branch argument, a copy gets a branch named after its short name, unless the source repo has uncommitted or untracked files. Then the copy stays on the current branch so the dirty work is kept.
- `herdr.go` integrates with the herdr terminal. When `HERDR_ENV` and `HERDR_SOCKET_PATH` are set, `create` opens a new workspace over a JSON-RPC unix socket instead of spawning a shell (`shell.go`), and `NotifyHerdr` shows a toast over the same socket. Requests give up after 500ms.
- `rex.go` integrates with the Rex terminal. When `REX_BLOCK` is set (and herdr is not), `create` runs `rex new <project>/<name> --cwd <path> --json`, then switches every app attached to the current pane's session to it with the `session.select` client action (`rex client ls -s $REX_BLOCK`, `rex -C <client> do session.select`). `rex new` alone never displays the session. Apps refuse client actions while Remote Control is off, so a failed switch only prints where the session is. A missing or failing `rex` falls back to a shell. Closing the session does not prune the instance. `main_test.go` puts a fake `rex` script on `PATH` and clears `REX_BLOCK` in every run, so tests never touch the real server.
- Auto-prune closes the loop. `create` records the id `workspace.create` returns against the instance name (`herdr_links.go`, `~/.sidestep/.herdr-workspaces.json`, stale entries dropped on every write). `sidestep herdr install` links a generated plugin from `~/.sidestep/.herdr-plugin` whose `[[events]] on = "workspace.closed"` hook runs `sidestep herdr prune` (`herdr_plugin.go`), and the hook reads `HERDR_PLUGIN_EVENT_JSON` to trash the linked instance (`herdr_prune.go`). It goes through `RemoveInstance` without `force`, so a dirty instance is kept and a notification says why. The link is dropped on close either way, since a closed workspace's id must never map to an instance again. The hook command is the launcher path from `LauncherPath` (`os.Args[0]` resolved through `PATH` without following symlinks), so a Homebrew upgrade that swaps the versioned binary needs no re-link. Re-running `install` is idempotent and refreshes the manifest. `worktree.remove` also emits `workspace.closed`, so `-w` instances are covered.
- Instance names are `<project>/<short-name>` and double as the path under the sidestep home. The short name is the kebab-cased branch when one is given, else a random adjective-noun pair, and random words are appended to a branch only on a collision (`names.go`). `ListInstances` treats a top-level dir with its own `.git` as a flat instance from the older `<project>-<short-name>` layout, sorts by birth time (`djherbis/times`), and `RemoveInstance` deletes a project dir once its last instance is gone.
- `CreateInstance` refuses to run from inside an instance (`IsInsideInstance`).
- `shrink.go` reclaims disk without deleting instances. It walks every instance for `ShrinkDirs` (regenerable dependency and build dirs across ecosystems: `node_modules`, `.wrangler`, `.venv`, `target`, `Pods`, `.gradle` and others), never descending into a match or into `.git`, sizes them with one `du -sk` and moves the whole list to the Trash in one call.
- `clean` never removes anything unprompted. Every instance is classified with `PreviewRemoval`, then a TTY gets the huh checklist (clean instances checked, dirty ones flagged and unchecked; `--force` preselects them too) and only the checked ones are removed. A checked dirty instance is removed with `force`. Without a TTY the plan is printed and the run aborts, so scripted runs need `--yes`.
- The version comes from `-ldflags "-X main.version=..."` when set, else from the module version Go stamps into the build info (`go install ...@v1.2.3`, or a pseudo-version in a git checkout).

## Tests

Co-located `*_test.go` files, using the standard `testing` package. They are black-box and integration-flavored: real temp dirs (`t.TempDir`, resolved with `filepath.EvalSymlinks` because macOS puts them behind `/var` -> `/private/var`), real `git` commands, and `SIDESTEP_HOME` pointed at a temp dir with `t.Setenv`. Silence core logging with a no-op `Logger` and `io.Discard` as `SetupOutput`. Test data comes from `gofakeit`; structure is Arrange/Act/Assert.

- `main_test.go` builds the binary in `TestMain` and runs it as a user would, covering the default command and the stdout/stderr split.
- `internal/cli` tests run the cobra tree in-process and replace `selectInstancesToClean` and `cleanIsInteractive` to answer the checklist.
- Fake herdr servers listen on a socket under `/tmp`, because macOS caps unix socket paths at 104 bytes and `t.TempDir()` paths are longer.
- `internal/trash` has one test against the real Trash, skipped unless `SIDESTEP_TEST_REAL_TRASH=1`.
