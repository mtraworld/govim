# Development guide

Set up, build, test and debug Neru, and decide where new code goes. The
contribution process is in [CONTRIBUTING.md](../../CONTRIBUTING.md) and code
conventions are in the root [AGENTS.md](../../AGENTS.md).

## Quick start

```bash
git clone https://github.com/y3owk1n/neru.git
cd neru
oku sync && oku allow   # or install the tools by hand, see Option B
just build
./bin/neru launch       # runs in the foreground
./bin/neru hints        # from a second terminal, should show hint overlays
```

> [!IMPORTANT]
> On macOS the app that starts the daemon needs Accessibility permission. When
> you run `./bin/neru launch` by hand, that app is your terminal. Without it the
> smoke test reports an accessibility error and draws no overlays.

There is no `just run` recipe. The daemon and the CLI are the same
`./bin/neru` binary. On Linux, install the
[build dependencies](#build-dependencies) before your first build. To install
Neru for use, see [installation](../guide/installation.md).

## Development setup

### Prerequisites

- **Go 1.27+**, **Just** and **golangci-lint**, from oku or by hand (below)
- **Xcode Command Line Tools** (macOS): `xcode-select --install`
- **Build dependencies** (Linux): see [Build dependencies](#build-dependencies)
- **A POSIX shell and Bash** (Windows): `just` runs recipes with `sh` by
  default, and several call `bash` directly. Run them from Git Bash, which
  comes with Git for Windows, or another shell with both `sh` and `bash` on
  `PATH`. CI runs them under bash.
- An EditorConfig plugin (optional), which applies `.editorconfig` as you type

### Option A: oku (recommended)

[oku](https://github.com/y3owk1n/oku) installs the tools `oku.toml` lists, at
the versions in `oku.lock`, into a profile for this repo:

```bash
curl -fsSL https://raw.githubusercontent.com/y3owk1n/oku/main/install.sh | sh
oku sync               # install the toolchain
oku allow              # let the shell hook put it on PATH inside this repo
```

The installer's shell hook activates the profile when you `cd` in, or put
`eval "$(oku env --shell bash)"` in a [direnv](https://direnv.net/) `.envrc`.
CI installs the same versions from `oku.lock`. `oku update` moves each tool to
the newest version `oku.toml` allows, and `oku outdated` shows what is behind.

### Option B: manual installation

```bash
brew install go just golangci-lint llvm
export PATH="$(brew --prefix llvm)/bin:$PATH"   # add to your shell's rc file
```

llvm supplies clang-format and clang-tidy, which `just fmt` and `just lint` need
on macOS. Homebrew does not put them on `PATH`, so the second line does.

Use the golangci-lint version in `oku.lock`, which CI uses. gopls, gofumpt
and golines are optional, through `go install`.

## Common tasks

`just --list` shows all recipes, including the Wayland protocol and icon ones.

| Command | Description |
| ------- | ----------- |
| `just build` | Compile for the current platform |
| `just build-darwin`, `build-linux [ARCH]`, `build-windows [ARCH]` | Build for one OS. `ARCH` defaults to amd64 |
| `just build-version v1.0.0` | Build with an explicit version string |
| `just release` | Optimized, stripped release build |
| `just dist` | Assemble the release layout (bin, man, `Neru.app`) in `build/dist` |
| `just install [-y]` | Build, `dist`, then run the release installer, `-y` auto-accepts |
| `just test` | Unit + integration, desktop-safe |
| `just test-unit`, `test-integration` | One tier only, desktop-safe |
| `just test-desktop` | Integration including the tests that drive the real cursor, keyboard and overlays |
| `just test-foundation` | Fast cross-platform-safe slice, CI runs it too |
| `just test-race`, `test-race-unit`, `test-race-integration` | The same tiers with `-race` |
| `just test-all` | `test` and `test-race`, desktop tests included, the deepest local check |
| `just test-ci` | What CI gates on: foundation, unit, race-unit, short integration |
| `just test-linux [ARGS]` | Run the Linux test suite in a virtual machine, with [niwa](https://github.com/y3owk1n/niwa). `ARGS` go to `go test` |
| `just test-nocgo` | Run the tests with CGO off on a Linux host, which builds the no-cgo backends. `test-linux-nocgo` runs the same tests with niwa |
| `just coverage`, `coverage-html` | Unit coverage as a total, or as a browsable `coverage.html` |
| `just loc` | Line counts by layer and platform, split into code, comments and tests, then the docs |
| `just lint` | golangci-lint, plus clang-tidy on `.m` files (macOS) |
| `just vet`, `vuln` | `go vet`, and `govulncheck` for reachable CVEs in dependencies |
| `just check-cross` | CGO-off type-check of the Linux and Windows builds |
| `just lint-cross` | Lint the Linux build with niwa and CGO on, and the Windows build on this host with CGO off |
| `just ci` | The pre-push gate: the checks CI gates on, on this host |
| `just fmt`, `fmt-check` | Format Go and Objective-C, or check Objective-C formatting |
| `just genman` | Generate man pages |
| `just genflagref` | Rewrite the mode-flag reference in `docs/reference/cli.md` |
| `just gensupportref` | Rewrite the platform-support table in `docs/reference/platform-support.md` |
| `just genhookref` | Rewrite the hooks and hook-variable tables in `docs/reference/configuration.md` from the event catalog |
| `just genschema` | Rewrite `schemas/config.schema.json` and `schemas/ipc.schema.json` through `cmd/genschema` |
| `just clean` | Remove build artifacts |

Targeting a single package or test:

```bash
go test ./internal/domain/hint/
go test -run TestScrollMode_HandleKey_DoesNothing ./internal/app/modes/
go test -tags=integration ./internal/adapter/accessibility/
```

### What `just ci` covers, and what it does not

`just ci` runs `fmt-check lint vet build check-cross test-ci vuln`, in that
order, on this host. CI runs the same checks natively on macOS, Linux and
Windows, in two jobs per OS. `static` runs `lint`, `vet`, `build` and `vuln`,
plus `fmt-check` on macOS. `test` runs `test-ci`. So a green local run
covers one leg of three.

The Linux test leg also runs `test-nocgo`. `coverage` runs on macOS for pushes
to `main` only. The [desktop jobs](#what-the-desktop-jobs-cover-and-what-they-do-not)
use Neru on five Linux desktops. CI does not run `check-cross`. For the deepest
local check on a real desktop session, also run `just test-all`.

| Check | Covers | Misses |
| ----- | ------ | ------ |
| `just lint`, `just vet` | the host build | every other GOOS |
| `just check-cross` (in `just ci`, no niwa) | plain `//go:build linux` and `//go:build windows` files, CGO off | cgo-tagged files |
| `just lint-cross`, `just test-linux` (niwa) | the cgo Linux paths | left out of `just ci` so it runs without niwa ([ADR 0012](../adr/0012-the-first-hour-must-not-lie.md)). No workflow calls them. They are local stand-ins for CI's native Linux leg. On an ARM Mac they build for ARM, so a problem that only x86-64 has shows up first in CI |

## Building

### Without Just

```bash
VERSION=$(git describe --tags --always --dirty)
go build -trimpath -o bin/neru \
  -ldflags="-s -w -X github.com/y3owk1n/neru/v2/internal/buildinfo.Version=$VERSION" ./cmd/neru
```

### Cross-platform checks

Before or during Linux or Windows work, run `just build && just test-foundation`.
`just test-foundation` runs the packages whose behavior is the same on all
three platforms. A failure there is a real cross-platform regression.
`just test` is complete only on the target OS, because integration tests are
tagged per OS.

- `just build-windows` cross-compiles from any host, with CGO off.
- `just build-linux` refuses unless the C compiler targets Linux, because Linux
  needs CGO. From macOS, use `just check-cross` or `just lint-cross`. CI builds
  tagged Linux release binaries on a native runner.
- `just build-linux arm64` on another architecture needs an arm64 C compiler
  as `CC`. Check the result with `file bin/neru-linux-arm64`.
- `just lint` sees only the host platform. Reproduce Linux findings with
  `CGO_ENABLED=0 GOOS=linux golangci-lint run ./internal/...` and ignore the
  `unused` and `unparam` reports caused by the excluded `*_cgo.go` files.

CGO and modifier expectations depend on the backend, not the OS. Start from
[profile.go](../../internal/adapter/platform/profile.go) and
[CGO guidance](porting.md#cgo-guidance).

## Building on Linux

### Build dependencies

A Linux build uses CGO and links against distribution libraries that oku does
not provide. `just linux-deps` installs them, with a C compiler and pkg-config,
through apt, dnf or pacman.

- On Fedora 42 and later, also install `liboeffis-devel`. It ships
  separately there, and the recipe does not list it.
- On another distribution, install the equivalents of: cairo, wayland and
  wayland-protocols, libX11, libXtst, libXrandr, libXrender, libXext,
  libXfixes, libxkbcommon, libei and liboeffis, fontconfig, pipewire, and the
  DejaVu fonts.

The build links libei and liboeffis even if you only test on wlroots. DejaVu
is the default font when `font_family` is unset. What each library does at
run time is in the [Linux setup guide](../guide/linux.md).

## Testing

| Layer | What it checks | File pattern, tag | Command |
| ----- | -------------- | ----------------- | ------- |
| Unit | shared Go logic, using mocks from `internal/ports/mocks` | `*_test.go`, none | `just test-unit` |
| Contract | ports and adapters agree on error semantics such as `CodeNotSupported` | `*_test.go`, an OS tag where needed | `just test-unit` |
| Integration | real OS behavior | `*_integration_<os>_test.go`, `integration && <os>` | `just test-integration` |
| Desktop | Neru on five Linux desktops, macOS and Windows, by what is on the screen | `test/desktop/checks/*`, none | `cd test/desktop && niwa check` |
| Architecture | the guardrails in `internal/architecture/`, from package boundaries to generated docs, indexed in [doc.go](../../internal/architecture/doc.go) | `*_test.go`, none | `just test-unit` |

When you stub a platform feature, update the subsystem's contract test, or
write one if a caller could read the stub's `nil` as success
([platform/AGENTS.md](../../internal/adapter/platform/AGENTS.md) names them).
Test naming and mocks are in the root [AGENTS.md](../../AGENTS.md), and the
macOS main-run-loop harness in
[darwin/AGENTS.md](../../internal/adapter/platform/darwin/AGENTS.md).

Each OS has its own integration tests, next to the code they test. From another
OS, run the Linux ones in a virtual machine, with
[niwa](https://github.com/y3owk1n/niwa):

```bash
just test-linux -tags=integration
```

The first run builds the machine, which takes minutes. The machine stays on
after a run, and `niwa down neru-build` stops it. It has no display server, and
neither does CI's `test` job, so the tests that need one skip there. The
[desktop jobs](#what-the-desktop-jobs-cover-and-what-they-do-not) run those.

### Running integration tests

- **`just test` and `just test-integration` are desktop-safe.** Tests that
  would drive the real cursor, keyboard or overlays skip themselves.
- **`just test-desktop` and `just test-all` include them.** They set
  `NERU_DESKTOP_TESTS=1` and take over the cursor and keyboard while they run.
  On macOS your terminal needs Accessibility permission.
- **Quit any running `neru` daemon first.** A live daemon holds the IPC socket,
  which makes the IPC integration tests skip.
- The recipes run with `-p 1` because the tests share one input device,
  daemon sockets and log files. They run with `-count=1` because Go's test
  cache cannot see whether Accessibility was granted or a daemon held the
  socket.

### What the desktop jobs cover, and what they do not

The checks in `test/desktop` use Neru the way a person does. They press a
hotkey, type a label, and look for the result on the screen, not in what Neru
reports. [niwa](https://github.com/y3owk1n/niwa) runs them in virtual machines,
and resets the machine before each check.

| Check | What it does |
| ----- | ------------ |
| `hints` | Presses the hints hotkey, types the label of a button in the browser, and clicks it. The label must be on the screen with the page behind it, and go away after `Escape`. |
| `grid` | Does the same with the recursive grid, which does not use the accessibility tree. |
| `scroll-distance` | One `j` must scroll the browser as far as one notch of the mouse wheel. On macOS a notch has no fixed distance, so `j` must scroll `scroll_step`. |
| `long-page` | Scrolls to the end of a page of 30,000 px with `Shift+G`. The page must get there and take a key within seconds. |
| `modifiers` | Scrolls with Ctrl, which must zoom the page. Safari does not zoom, so there the page must get the scroll with Ctrl. Then taps Super in a mode, which must open nothing. After the mode, the page must get a letter without a modifier. |
| `window-grid` | Opens the recursive grid with `--capture-scope window`. It must end where the window does. |
| `scroll` | Scrolls down with `j`, then to the end of the page with `Shift+G`. The page must not get the keys during scroll mode, and must get them after `Escape`. |
| `scale` | Sets the monitor to 160%, or 100% on macOS, where the other checks use 200%. The label must be drawn in the middle of the button, and typing it must click the button. |
| `resize` | Gives the monitor another size and scale while Neru runs. The next grid must fill it, and a label must be in the middle of the button. |
| `chromium` | Opens the page in Chromium at 160% and 200%, or in Chrome at 100% and 200% on macOS. The label must be drawn in the middle of the button, and typing it must click the button. |
| `second-monitor` | Gives the second monitor another scale than the first, and opens the page there. Hints and the recursive grid must open on that monitor only, fit it, and click the button. A grid on the first monitor must stay off the second. |
| `focused-monitor` | Puts the page on the second monitor and the pointer on the first. Hints and a `focused_screen` grid must open on the second, and the pointer must stay where it was. |
| `integration` | Runs the integration tests that need a display server, on Sway and X11. A test that skips for any reason but the other display server fails the check. |
| `compositor` | Runs `integration` and `hints` again on X11 with picom. The other X11 checks have no compositor. |

CI runs all of them on GNOME, KDE Plasma, Hyprland, niri, Sway, and X11 with Openbox,
in one job each. A failed job fails the run, but the ruleset does not require these
jobs, so it does not block a merge. A failed job uploads `desktop-MACHINE`, with
the steps of the check, a screenshot from before each one, and the log of Neru.

To run them on your computer, install niwa and name the machines, or none for
all six. The first run builds the machines, which takes minutes:

```bash
cd test/desktop && niwa check sway gnome
```

All but `chromium`, `integration` and `compositor` also run on Windows 11, with
Edge and the x86-64 build. CI cannot do that, since the machine needs an ARM
computer such as a Mac. Give niwa the
[installer](https://github.com/y3owk1n/niwa/blob/main/docs/windows.md) once, and
name the machine:

```bash
niwa check windows
```

All but `second-monitor`, `focused-monitor`, `integration` and `compositor` also
run on macOS 27, with Safari. That machine has one monitor. It needs niwa 0.3.0
or newer and a Mac with Apple silicon, so CI cannot run it.
[Build the machine](https://github.com/y3owk1n/niwa/blob/main/docs/macos.md)
once, and name it:

```bash
niwa check macos
```

The desktop checks leave out the integration tests for macOS and Windows, and
those of the packages that `build-neru` does not list. The `test` jobs run them,
but the tests that need a desktop skip there.

## Debugging

File logging is off by default. To turn it on, see
[Log file locations](../guide/troubleshooting.md#log-file-locations). For a step
debugger, run `dlv debug ./cmd/neru`.

### Timing a key

With `log_level = "debug"`, Neru logs how long each key pressed in a mode took,
split into segments. Releases and modifier presses are not timed. These are
only measurements. Nothing fails on them.

On macOS the clock is the key event's timestamp. The first segment is the
time the key waited before Neru's tap saw it, and the last ends at the frame.

- `Key timed` is a key pressed in a mode. `tap_wait` is the wait for the tap,
  `to_go` the call into Go, `handle` the dispatcher queue plus the mode's
  handling, and `render` the time to the frame the key asked for. `drew=false`
  means the key asked for no frame.
- `Hotkey timed` is an activation, from the hotkey press to the first frame
  with content after the overlay window came up. `to_overlay` covers the
  activation itself, including any accessibility walk.

A frame counts as done when its Core Animation transaction is committed. The
display shows it a little after that. Two keys that share one frame report the
later key. With timing off, the cost is a few atomic reads per key and per
frame.

On Linux and Windows the clock starts when the tap reads the key, and
activations are not timed. `Key timed` has `queue`, the wait in the dispatcher
queue. It also has `handle`, which covers the queue plus the mode's handling, as
`handle` does on macOS. On Linux the overlay paints inside that handling, so
`handle` includes the paint. On Windows the handling ends when the frame is
passed to the overlay thread, so the paint is not counted.

Windows reads the performance counter, because Go's clock there moves in
steps of 0.34 ms or more. With timing off, a key costs a nil check and two
zero checks.

## Adding code

### Where things go

| Directory                  | Role                                               |
| -------------------------- | -------------------------------------------------- |
| `internal/domain/`         | Pure business logic, entities, value objects       |
| `internal/ports/`          | Interface contracts (Accessibility, Overlay, Font) |
| `internal/adapter/`        | Platform-specific adapter implementations          |
| `internal/app/`            | Application orchestration, services, modes         |
| `internal/app/components/` | The state each mode keeps for one session          |
| `internal/app/modes/`      | Navigation mode implementations                    |
| `internal/cli/`            | Cobra CLI commands, IPC dispatch                   |
| `internal/config/`         | TOML parsing, validation, defaults                 |
| `internal/configschema/`   | Renders the `config.toml` JSON Schema from the config structs |
| `internal/ipcschema/`      | Renders the IPC JSON Schema from the wire types    |
| `internal/schematest/`     | Checks a document against a published schema, for tests |
| `internal/ipcendpoint/`    | Finds, binds and dials the per-user IPC endpoint   |
| `internal/derrors/`        | The shared error vocabulary                        |
| `internal/flagref/`        | Renders the mode-flag reference from the `modecmd` descriptor table |
| `internal/supportref/`     | Renders the platform-support table from the platform declarations |
| `internal/hookref/`        | Renders the hooks tables from the event catalog    |
| `internal/describe/`       | Builds what `neru describe` returns                |
| `internal/buildinfo/`      | The build's version, commit and docs URLs          |
| `internal/docsregion/`     | Finds and replaces a generated region in a docs page |
| `internal/architecture/`   | Guardrail tests, indexed in [doc.go](../../internal/architecture/doc.go) |
| `client/`                  | The public Go client for the IPC protocol          |
| `cmd/`                     | `neru`, plus the `genman`, `genflagref`, `gensupportref`, `genhookref` and `genschema` generators |
| `schemas/`                 | The published JSON Schemas, written by `just genschema` |

What `client/` may import is in [Runtime shape](architecture.md#runtime-shape).
Layer boundaries are in
[Component architecture](architecture.md#component-architecture), and platform
file names in [File Layout Rules](porting.md#file-layout-rules).

**Configuration options**: follow [config/AGENTS.md](../../internal/config/AGENTS.md)
or the `neru-add-config-option` skill.

**Actions**:

1. Define the action in `internal/domain/action/action.go`
2. Implement it in `internal/app/services/action_service.go`
3. Wire pending-action dispatch in `internal/app/modes/mode_handlers.go` (the
   per-mode files set it via `Context.SetPendingAction`)
4. Update config and documentation

**UI components**:

1. Keep the mode's session state in `internal/app/components/`
2. Implement drawing in `internal/adapter/overlay/render/`
3. Put macOS Objective-C in `internal/adapter/platform/darwin/` behind
   `//go:build darwin`, with a no-op stub elsewhere
4. Build the render overlay in `internal/adapter/overlay/manager/components.go`
   and the app-side component in `internal/app/component_factory.go`

**CLI commands**: a cobra command in `internal/cli/` (registered in an
`init()`), the IPC handler in `internal/app/ipcctrl/`, `just genman`, and the
[CLI reference](../reference/cli.md). A new IPC command also needs a row in
the Commands table of the [IPC protocol](../reference/ipc.md#commands), which
[ipc_reference_test.go](../../internal/architecture/ipc_reference_test.go)
checks. When a reply type changes, run `just genschema`, or
[ipc_schema_test.go](../../internal/architecture/ipc_schema_test.go) fails.
The `neru-add-cli-command` skill covers these steps.

**Mode flags**: add one entry to the descriptor table in
`internal/domain/modecmd`, then run `just genflagref`. The entry registers the
flag on each command that accepts it and writes its
[CLI reference](../reference/cli.md) row. Declare its platforms in
`platform_support.go` beside the table, as config options and actions do in
their packages, then run `just gensupportref`.

[mode_flag_contract_test.go](../../internal/architecture/mode_flag_contract_test.go)
fails while the reference is out of date with the descriptor entry.
[platform_support_test.go](../../internal/architecture/platform_support_test.go)
fails while the flag has no platform declaration. At load, the daemon warns
once about inert words a configuration uses.

### Dependency injection

Constructors take their dependencies. `internal/app/new.go` assembles them
in numbered phases that unwind in reverse on failure. `app.New` takes
functional options such as `WithSystemPort`
([options.go](../../internal/app/options.go)), which tests use to substitute
doubles. An option left out falls back to the real adapter.

### Mode interface contract

Each navigation mode implements `Mode` (`Activate(modecmd.Activation)`,
`HandleKey(string)`, `Exit()`,
`RefreshForMonitorMove(context.Context, image.Rectangle)`) from
[handler.go](../../internal/app/modes/handler.go). A flag that varies
activation is a [modecmd](../../internal/domain/modecmd) descriptor plus an
`Activation` field, not a new method. The shape of a new mode and its locking
contract are in [modes/AGENTS.md](../../internal/app/modes/AGENTS.md).

## Docs site

The site in [website/](../../website/) renders the user docs in `docs/guide/`,
`docs/concepts/`, `docs/reference/` and `docs/project/` with Astro Starlight.
It reads them in place and copies nothing. Contributor docs stay on GitHub,
and site links to them go there.

Each page's first heading is its title. The sidebar follows the sections and
links in [docs/README.md](../README.md), so a new page needs a link there. The
site publishes two channels: the newest release tag's docs at the root, and
`main` under `nightly/`.

Node comes from [website/oku.toml](../../website/oku.toml). Run
`oku sync && oku allow` in `website/` once, then:

| Recipe                 | What it does                                          |
| ---------------------- | ----------------------------------------------------- |
| `just website-install` | Install the site's npm dependencies                   |
| `just website-dev`     | Serve this checkout's docs as nightly, with reloading. The latest channel is not built, so the version switcher is disabled |
| `just website-check`   | Type-check the site                                   |
| `just website-build`   | Build both channels into `website/dist/site`, then check every internal link |
| `just website-preview` | Serve the build as GitHub Pages does, 404 page included. Use this to try the version switcher and 404 redirects |

The website workflow builds the site on pull requests that touch `docs/`,
`website/` or the workflow file. It deploys to GitHub Pages on pushes to
`main` that touch the same paths, on releases, and once a day.

## Release process

Merging the [Release Please](https://github.com/googleapis/release-please) PR
publishes a semantic version and its binaries on GitHub, with a changelog built
from the [PR titles](../../CONTRIBUTING.md#commit-messages) on `main`. The
Homebrew bump happens in a separate repo.
