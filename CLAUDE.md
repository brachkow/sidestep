# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`sidestep` is a CLI that copies the current project into `~/.sidestep/<project>-<random-name>` (or creates a git worktree with `-w`) so agents can work on isolated full copies. Commands: `create` (default), `list`, `remove`, `clean`, `shrink`, `herdr install|uninstall|prune`.

## Commands

- `pnpm dev` — run the CLI from source (`bun src/cli.ts`), e.g. `pnpm dev list`
- `pnpm test` — run all tests (vitest)
- `pnpm vitest run src/create.test.ts` — run a single test file
- `pnpm typecheck` — type check (`tsc --noEmit`)
- `pnpm build` — compile a self-contained binary into `dist/sidestep` (`scripts/build.ts`, `Bun.build` with `compile`)
- `pnpm install:local` — build and install globally from this checkout

Node 24 (tests and typecheck), bun and pnpm are required (managed via `mise.toml`). Bun is pinned to 1.3.14: 1.3.12 and 1.4.x produce binaries that macOS kills on launch (oven-sh/bun#29270, #39764). The build stubs `react-devtools-core`, which ink imports behind a DEV-only guard the bundler cannot skip.

## Architecture

Three layers, strictly separated:

- **Core logic** (`src/*.ts`) — pure, testable functions that take explicit inputs (a `root` dir, an `Instance`, a `log` callback) and never touch `process.cwd()`, `console`, or exit codes. `create.ts` orchestrates: name generation (`names.ts` + `project-name.ts`) → copy (`copy.ts`) or worktree (`git.ts`) → branch checkout → setup-step discovery and execution (`discovery.ts`). `removal.ts` moves instances to Trash (via `trash.ts`, never deletes — `/usr/bin/trash` on macOS, since the `trash` package spawns a helper binary that does not exist inside a compiled binary; the package itself elsewhere) and prunes worktrees. `instances.ts` owns the sidestep home directory (`~/.sidestep`, overridable with `SIDESTEP_HOME`).
- **Command adapters** (`src/commands/*.ts`) — thin wrappers wired into commander in `cli.ts`. Only they read `process.cwd()`, write to `console`, and set `process.exitCode`. Convention: results go to stdout, progress/errors to stderr (so `$(sidestep create)` yields just the path).
- **Interactive UI** (`src/ui/`) — Ink/React components. `InstanceList.tsx` (browse/open/remove) and `CleanSelection.tsx` (the `clean` checklist) receive data and callbacks as props, keeping them renderable in tests via `ink-testing-library`; the `render` wrappers live beside them (`interactive.tsx`, `clean.tsx`). Arrow keys in those tests need real escape sequences (`\x1b[B`).

Cross-cutting details worth knowing:

- Worktree vs copy: a copy walks the tree and copies files through a bounded worker pool (`copy.ts`, 16 at a time — roughly 2.5x a sequential copy) with an optional branch created inside it; a worktree is created via `git worktree add` and detected later by `.git` being a file (`git.ts:worktreeParent`), which triggers `git worktree prune` on removal.
- What a copy skips comes from `ignore.ts`: a project-level `.sidestepignore` (gitignore syntax, matched with the `ignore` package) when present, otherwise `DEFAULT_IGNORE` — dependency dirs, `.sidestep`, and common build outputs. A project's own file replaces the defaults rather than extending them, and ignored directories are never descended into, so negations inside them do not apply.
- Setup steps (`discovery.ts`) are language-agnostic: mise first when a mise config exists, then one install per ecosystem in `ECOSYSTEMS` (JS, Python, Ruby, Rust, Go, PHP, Elixir, Dart, Swift). Within an ecosystem the first marker found wins (`pnpm-lock.yaml` over `package-lock.json`); across ecosystems every match runs, so a polyglot repo installs all of them. A project-level `.sidestepsetup` (one shell command per line, `#` comments) replaces detection entirely — steps from it carry `shell: true`.
- Branches are kebab-cased and created from `main`/`master` when one exists, else from HEAD. With no branch argument, a copy gets a branch named after its short name — unless the source repo has uncommitted or untracked files, in which case the copy stays on the current branch so the dirty work is kept.
- `herdr.ts` integrates with the herdr terminal: when `HERDR_*` env vars are present, `create` opens a new workspace over a JSON-RPC unix socket instead of spawning a shell (`shell.ts`), and `notifyHerdr` shows a toast over the same socket.
- Auto-prune closes the loop: `create` records the id `workspace.create` returns against the instance name (`herdr-links.ts`, `~/.sidestep/.herdr-workspaces.json`, stale entries dropped on every write), `sidestep herdr install` links a generated plugin from `~/.sidestep/.herdr-plugin` whose `[[events]] on = "workspace.closed"` hook runs `sidestep herdr prune` (`herdr-plugin.ts`), and the hook reads `HERDR_PLUGIN_EVENT_JSON` to trash the linked instance (`herdr-prune.ts`). It goes through `removeInstance` without `force`, so a dirty instance is kept and a notification says why; the link is dropped on close either way, since a closed workspace's id must never map to an instance again. Upgrading sidestep needs no re-link because the hook command is the launcher path, not the versioned file it resolves to — but re-running `install` is idempotent and refreshes the manifest. Herdr runs hook commands without a shell, hence the executable check in `hookCommand`; inside the compiled binary `process.argv[1]` is a virtual `/$bunfs/` path, so the hook is `process.execPath` alone; `worktree.remove` also emits `workspace.closed`, so `-w` instances are covered.
- `createInstance` refuses to run from inside an instance (`isInsideInstance`).
- `shrink.ts` reclaims disk without deleting instances: it walks every instance for `SHRINK_DIRS` (regenerable dependency and build dirs across ecosystems — `node_modules`, `.wrangler`, `.venv`, `target`, `Pods`, `.gradle`, …), never descending into a match or into `.git`, sizes them with one `du -sk`, and hands the whole list to `trash` in a single call.
- `clean` never removes anything unprompted: `previewRemoval` classifies every instance, then a TTY gets the `CleanSelection` checklist (clean instances checked, dirty ones flagged and unchecked; `--force` preselects them too) and only the checked ones are removed — a checked dirty instance is removed with `force`. Without a TTY the plan is printed and the run aborts, so scripted runs need `--yes`.

## Tests

Co-located `*.test.ts(x)` next to sources. They are black-box and integration-flavored: real temp dirs (`mkdtemp`), real `git` commands, `SIDESTEP_HOME` pointed at a temp dir in `beforeEach` and cleaned in `afterEach`. Silence core-logic logging with a `{ log: () => {} }` option. Test data comes from `@faker-js/faker`; structure is Arrange/Act/Assert.
