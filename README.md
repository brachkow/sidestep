# sidestep

A CLI that copies the current project into `~/.sidestep/<project>/<name>` so agents can work on a full, isolated copy. The copy has its own files, dependencies and branch, so several agents can run in parallel without touching your working tree.

## Install

sidestep is a single Go binary. With Go installed:

```sh
go install github.com/brachkow/sidestep@latest
```

From a checkout, with [mise](https://mise.jdx.dev) providing Go:

```sh
mise install
mise run install
```

`go install` puts `sidestep` in `$GOBIN` (by default `~/go/bin`). `mise run install` puts it in `~/.local/bin`, or in `$SIDESTEP_INSTALL_DIR` when set.

## Usage

```sh
sidestep                 # copy the project, run setup, open a shell in the copy
sidestep fix-login-bug   # same, and check out a new branch fix-login-bug
sidestep -w              # use a git worktree instead of a full copy
```

`create` is the default command, so `sidestep` and `sidestep create` are the same. The path of the new instance goes to stdout and progress goes to stderr, so `cd "$(sidestep)"` works in scripts. When stdout is a terminal, sidestep opens `$SHELL` inside the instance.

### Commands

| Command | What it does |
| --- | --- |
| `create [branch]` | Copy the project (or add a worktree with `-w`) and run setup steps |
| `list` | Print instances with creation time and path. `-i` opens an interactive list to open or remove them |
| `remove <name>` | Move an instance to the Trash. Refuses if it has uncommitted changes, unless `--force` |
| `clean` | Pick instances to remove from a checklist. `--force` preselects dirty ones, `--yes` removes every candidate without asking |
| `shrink` | Move dependency and build directories (`node_modules`, `.venv`, `target`, `Pods` and others) of every instance to the Trash |
| `herdr install` | Link the herdr plugin that removes an instance when its workspace closes |
| `herdr uninstall` | Unlink the herdr plugin |

sidestep never deletes files. Removal goes through the system Trash.

## How it works

### Names

Instances are grouped in one directory per project, `~/.sidestep/<project>/<name>`. The project name comes from the `origin` remote, or from the directory name when there is no remote.

Without a branch, the name is a random `<adjective>-<noun>` pair, for example `myapp/swift-otter`. With a branch, the name is the branch: `myapp/fix-login-bug`. If that instance already exists, the random pair is appended: `myapp/fix-login-bug-swift-otter`.

`list`, `remove` and `clean` use the full `<project>/<name>` form. Instances created before this layout sit directly in `~/.sidestep` as `<project>-<name>` and keep working under that name.

### Branches

sidestep kebab-cases branch names and creates them from `main` or `master` when one exists, otherwise from HEAD. Without a branch argument, a copy gets a branch named after its short name. If the source repo has uncommitted or untracked files, the copy stays on the current branch so that work comes with it.

### What gets copied

A copy skips dependency directories, `.sidestep` and common build outputs (`dist`, `build`, `.next`, `target`, `.venv` and others, see `internal/sidestep/ignore.go`). To change that, add a `.sidestepignore` to the project root. It uses gitignore syntax and replaces the defaults instead of extending them.

### Setup steps

After copying, sidestep installs dependencies in the instance:

1. `mise trust` and `mise install` when the project has `mise.toml` or `.mise.toml`
2. One install per detected ecosystem, picked by lockfile

| Ecosystem | Marker | Command |
| --- | --- | --- |
| JavaScript | `pnpm-lock.yaml`, `yarn.lock`, `package-lock.json`, `bun.lock`, `bun.lockb`, `deno.lock` | `pnpm install`, `yarn install`, `npm install`, `bun install`, `deno install` |
| Python | `uv.lock`, `poetry.lock`, `pdm.lock`, `Pipfile.lock` | `uv sync`, `poetry install`, `pdm install`, `pipenv sync --dev` |
| Ruby | `Gemfile.lock` | `bundle install` |
| Rust | `Cargo.lock` | `cargo fetch` |
| Go | `go.mod` | `go mod download` |
| PHP | `composer.lock` | `composer install` |
| Elixir | `mix.lock` | `mix deps.get` |
| Dart | `pubspec.lock` | `dart pub get` |
| Swift | `Package.resolved` | `swift package resolve` |

Within an ecosystem the first marker in the list wins. A repo with several ecosystems runs an install for each.

To replace detection, add a `.sidestepsetup` file with one shell command per line. Lines starting with `#` are comments.

```sh
# .sidestepsetup
pnpm install
pnpm db:migrate
```

If a step fails, sidestep keeps the instance and reports how many steps failed.

### herdr

Inside a [herdr](https://github.com/herdrdev/herdr) terminal, `create` opens a new herdr workspace for the instance instead of a shell. After `sidestep herdr install`, closing that workspace moves the instance to the Trash. An instance with uncommitted changes is kept, and herdr shows a notification about it.

### Rex

Inside a Rex terminal, `create` opens a new Rex session named after the instance (`<project>/<name>`), with its terminal in the instance directory, and switches the Rex app to it. Switching needs Remote Control turned on in Rex. Without it the session is still created, and sidestep says so. If the `rex` command fails, sidestep prints a warning and opens a shell as usual. Inside herdr, the herdr workspace wins. Closing the session does not remove the instance, so use `sidestep clean` or `sidestep remove`.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `SIDESTEP_HOME` | `~/.sidestep` | Where instances live |

## Development

```sh
mise run dev list    # run the CLI from source
mise run test        # run tests
mise run lint        # go vet and gofmt check
mise run build       # build dist/sidestep
```

The terminal UI uses [Charm](https://charm.land) libraries: fang and cobra for commands, Bubble Tea for `list -i`, huh for the `clean` checklist and Bubbles for the copy progress bar.

## License

MIT
