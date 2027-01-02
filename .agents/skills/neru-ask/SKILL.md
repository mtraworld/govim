---
name: neru-ask
description: "Answer what Neru can do and which command, flag, or config key does it, from the installed version's own help and docs. Use when a Neru user asks how to do something with Neru."
---

# Answering questions about Neru

Neru is a keyboard-driven mouse replacement. A daemon watches global hotkeys
and draws overlays, and a CLI sends it commands over a socket. A mode takes
the keyboard until a target is picked:

- hints label clickable elements
- grid and recursive grid divide the screen
- scroll moves content
- monitor select jumps between displays

Actions click, scroll, and move the cursor without a mode. Commands, flags,
and keys change between releases, so answer from the installed version.

## What every install has

Check these before anything remote. The install script, Homebrew, Nix, and a
source build all ship them.

- `neru agent-guide` and `neru describe`, since v1.63.0. The guide names the
  installed build's version and docs. `neru describe --json` lists every mode,
  mode flag, action, config key and event the build reads. Its `here` field
  says whether each one works on this machine.
- `neru --help`, then `neru <command> --help`. The help lists the flags and
  accepted values of the installed version.
- `man neru` on macOS and Linux, and one page per subcommand such as
  `man neru-hints`, `man neru-config-set`, and `man neru-action-left_click`.
  `apropos neru` lists them. Windows has no `man`, but `--help` has the
  same text.
- `neru status` for whether the daemon runs and which mode is open.
- `neru doctor` for config validity, socket health, permissions, and which
  capabilities this platform has. It runs without the daemon.
- `neru query hints` lists every element hints would label in the focused
  window, with its role and text. It draws nothing. From a terminal it reports
  the terminal, so run it from a hotkey or as `sleep 3; neru query hints`.
  Older versions have `neru hints --debug` instead, which prints a sample.
- `neru config dump` for the config in force, defaults filled in.
- `neru roles --explain` for the clickable roles and how each resolves here.
- `neru docs cli` and `neru docs config` open the two references in a
  browser at the installed version.

For anything the help does not cover, read the docs. `neru agent-guide` prints a
link to the docs of the installed version, as
`https://github.com/y3owk1n/neru/blob/<ref>/docs/README.md`. Fetch a page from
`https://raw.githubusercontent.com/y3owk1n/neru/<ref>/docs/<page>`. A release
older than v1.63.0 has no `agent-guide`, so use the tag `neru --version`
prints, or `main` when it is not of the form `v1.2.3`. Before v1.57.0 the pages
had other names, listed in `docs/` at that tag.

| Page | What it covers |
| :-- | :-- |
| `reference/cli.md` | every command and flag |
| `reference/configuration.md` | every key with its default and platform column |
| `reference/platform-support.md` | what each platform supports |
| `reference/ipc.md` | the IPC protocol |
| `guide/getting-started.md` | first launch, permissions, first hotkey, first click |
| `guide/using-neru.md` | which mode to use, how each one works, clicks, drag, sticky modifiers |
| `guide/recipes.md` | worked recipes, such as click on select, drag with any button, one key that cycles modes, driving Neru from skhd |
| `guide/configuring.md` | config file location, layering, reloading, `config set` |
| `guide/scripting.md` | driving Neru from scripts and other hotkey tools |
| `guide/hints.md` | apps with few or no hints, hint strategies, hint search, missing roles |
| `guide/key-remappers.md` | kanata, keyd, xremap and others next to Neru |
| `guide/installation.md` | install script, Homebrew, login service, update, uninstall |
| `guide/install-other.md` | oku, Nix, prebuilt binaries, from source |
| `reference/install-script.md` | install script flags and files |
| `guide/linux.md`, `guide/linux-desktops.md` | Linux permissions and per-compositor notes |
| `concepts/bindings.md` | what a binding can run, and which binding answers a key |
| `concepts/glossary.md` | the words the docs use |

v2.0.0 and earlier lack `hints.md`, `key-remappers.md`, `install-other.md` and
`install-script.md`. There, read `recipes.md`, `linux.md` and
`installation.md` instead.

## What Neru does

| Ask | Answer with |
| --- | --- |
| Click something on screen by keyboard | `neru hints --action left_click`, or `right_click`, `middle_click` |
| Click where hints find nothing | `neru grid`, `neru recursive_grid` or `neru bisect`, or `neru hints --strategy vision` |
| Filter hints by typing | `neru hints --search`, or `/` inside hints |
| Scroll without a mouse | `neru scroll`, or `neru action scroll_down --steps N` |
| Move the cursor to a spot, display, or grid cell | `neru action move_mouse`, `move_monitor`, `move_cell` |
| Nudge the cursor and keep it moving while held | `neru action move_mouse_relative`, glide under `[held_repeat]` |
| Drag | `left_click --state down`, move, `left_click --state up` |
| Jump between monitors | `neru monitor_select` |
| Type text or press keys | `neru action feed` |
| Click without moving the real cursor | `save_cursor_pos`, then the click, then `restore_cursor_pos` |
| Chain steps as one unit | `neru run "..." "..."`, or `[macros]` in config, see `neru-setup-config` |
| Bind a key to any of the above | `[hotkeys]` in config, see `neru-setup-config` |
| Change hint letters, colours, grid size | `neru config set <key> <value>`, see `neru-setup-config` |
| Make one app behave differently | `[[hints.app_configs]]` by bundle id, see `neru-setup-config` |
| Hide overlays while screen sharing | `neru toggle-screen-share` |
| Run Neru at login | `neru services install`, see `neru-setup-config` |
| Pause Neru without quitting | `neru stop`, then `neru start` |

Things a user often does not know:

- **Hints have four strategies.** `axtree` reads the accessibility tree
  and is the default. `vision` recognises text and button shapes on a
  screen capture. `contour` finds edges on every platform.
  `segment` finds controls and words from pixels on every platform. For an
  app with a poor tree, such as an Electron app or a game, use `--strategy
  vision` for one call or set a per-app strategy in config.
- **Grid modes need no accessibility tree.** When hints show nothing in an
  app, grid and recursive grid still work. They divide the screen and read
  no elements.
- **Hints only label roles in `hints.clickable_roles`.** A missing hint is
  usually a role outside that list. `neru query hints` shows what was
  collected, `neru roles --explain` shows what the platform can name, and
  `neru hints --role` overrides the list for one call.
- **Inside a mode the keys are bindable too.** Each mode has its own
  `[<mode>.hotkeys]` table. Shift+L for a left click inside hints, Tab to
  cycle, and the arrow keys to nudge are all defaults that can be changed.
- **Linux ships no default global hotkeys.** The modes exist but nothing is
  bound until `[hotkeys]` or the compositor binds them. This is on purpose.
- **One config works on every platform.** A key, flag, or action the current
  platform cannot use loads with a warning, not an error. `neru doctor` lists
  it under `platform_support`.
- **Runtime toggles do not persist.** `toggle-scroll-invert`,
  `toggle-cursor-follow-selection`, and `toggle-screen-share` last until the
  daemon restarts. To keep the setting, use the config key.
- **The CLI needs the daemon for most things.** Modes, actions, `config set`,
  `config dump`, and `status` all talk to it. `config init`, `config validate`,
  `doctor`, and `roles` run without it.

## Routing

- Config, hotkeys, macros, modes, per-app overrides, or service work goes to
  `neru-setup-config`.
- Something that does not work goes to `neru-troubleshoot`. When it is not
  installed, follow `guide/troubleshooting.md` from the docs.
- A tool built on Neru goes to `neru-build-integration`.
- A bug with a known cause, or a missing feature, goes to `neru-file-issue`, or
  to the issue forms on `y3owk1n/neru`. Questions go in Discussions.

## Completion

Done when the answer names the command, flag or key, each one appears in the
installed version's `--help`, `neru describe` or docs, and the user knows which
page to read for more. When it does nothing on their platform, the answer says
so.
