# Troubleshooting

Find what you see in the list, and follow the link to the fix. If nothing fits,
run the [quick diagnosis](#quick-diagnosis).

## Find your problem

**Nothing opens**

- [My hotkey does nothing](#a-hotkey-does-nothing)
- [My hotkey works in some apps only](#a-hotkey-works-in-some-apps-but-not-others)
- [My hotkey also does something else](#a-hotkey-clashes-with-a-system-shortcut)
- [No labels and no grid appear](#no-hints-or-grids-appear)
- **macOS:** [Neru does nothing at all](#neru-does-nothing-on-macos)
- **macOS:** [Modes do not open when I am in a password field](#modes-do-not-open-while-a-password-field-is-focused)

**Hints are missing or wrong**

- [No hints in my browser, or in an app such as Slack or VS Code](#no-hints-in-a-browser-or-electron-app)
- [One button or link has no hint](#an-element-i-can-see-has-no-hint)
- [There are hints on things I cannot see](#hints-appear-on-things-i-cannot-see)
- [The labels sit next to the wrong things](#hints-or-grids-are-misaligned)
- [The labels take long to appear](#hints-are-slow-to-appear)
- [No hints on my other monitor](#no-hints-on-my-other-monitor)
- **macOS:** [No hints in the menu bar or the Dock](#no-hints-in-the-menu-bar-or-dock)
- **macOS:** [No hints in Mission Control](#no-hints-in-mission-control-macos)
- **macOS:** [Hints are wrong in Illustrator and other Adobe apps](#hints-are-misaligned-or-missing-in-adobe-apps-macos)

**Something acts in the wrong place or on the wrong key**

- [A mode opens on the wrong monitor](#a-mode-opened-on-the-wrong-monitor)
- [Keys type the wrong characters](#keys-type-the-wrong-characters)
- [A key I remapped does the wrong thing](#a-remapped-key-does-the-wrong-thing-in-neru)
- [My Chinese, Japanese or Korean input method misbehaves](#a-cjk-input-method-misbehaves)
- **macOS:** [The cursor lands in the wrong place while the screen is zoomed](#the-cursor-lands-in-the-wrong-place-under-accessibility-zoom-macos)
- **Linux:** [The touchpad stays active while I type](linux.md#the-touchpad-stays-active-while-typing)
- **Linux:** [The sticky modifier label shows empty boxes](linux.md#sticky-modifier-indicator-shows-boxes)

**My config**

- [My change does nothing](#my-config-changes-do-nothing)
- [Neru refuses my config file](#configuration-parse-config-file-failed)

**Installing, starting and quitting**

- [The terminal does not find `neru`](#command-not-found-neru)
- [Neru quits right after it starts](#the-daemon-exits-on-startup)
- [Every command says that Neru is not running](#the-cli-cannot-reach-the-daemon)
- [Neru hangs, or does not quit](#the-daemon-stops-responding-or-will-not-quit)
- [Neru uses a lot of CPU](#neru-uses-a-lot-of-cpu)
- ["version mismatch" after an update](#version-mismatch-after-an-upgrade)
- ["client needs protocol N, daemon speaks M"](#client-needs-protocol-n-daemon-speaks-m)
- **macOS:** ["the developer cannot be verified"](#cannot-open-neru-because-the-developer-cannot-be-verified)
- **macOS:** [Homebrew fails](#homebrew-install-or-upgrade-fails)
- **macOS:** [Neru still asks for Screen Recording after I allowed it](#screen-recording-stays-not-granted-after-you-grant-it-macos)
- **Windows:** ["profile.ps1 cannot be loaded"](#profileps1-cannot-be-loaded-because-running-scripts-is-disabled)
- **Linux:** ["error while loading shared libraries"](#error-while-loading-shared-libraries)
- **Linux:** [Other error messages](linux.md#troubleshooting), such as
  "could not detect a Linux display server"

Each Linux desktop has its own problems under [Linux desktops](linux-desktops.md).

## Quick diagnosis

Run these three if you are not sure where the problem is. Most problems show up in
one of them.

```bash
neru status   # is the daemon running?
neru doctor   # does Neru have what it needs?
neru hints    # does a mode open without the hotkey?
```

| Result | Go to |
| :----- | :---- |
| `neru` is not found | [command not found](#command-not-found-neru) |
| `neru status` cannot reach the daemon | Run `neru launch`, then [The daemon](#the-daemon) |
| `neru doctor` reports a permission | [Permissions](#permissions) |
| `neru hints` opens, but the hotkey does not | [Hotkeys](#hotkeys) |
| `neru hints` shows no labels, or wrong ones | [Hints and grids](#hints-and-grids) |
| None of these | [Collecting diagnostics](#collecting-diagnostics), then [ask for help](#getting-help) |

## Installing

### "Cannot open Neru because the developer cannot be verified"

macOS quarantined the download. Remove the flag, then open Neru:

```bash
xattr -cr /Applications/Neru.app
open -a Neru
```

### "command not found: neru"

The install directory is not on your `PATH`. The install script prints which
directory it used. Add it in your shell's rc file, for example
`export PATH="$HOME/.local/bin:$PATH"`.

### Homebrew install or upgrade fails

Run `brew update && brew reinstall --cask neru`.

### "profile.ps1 cannot be loaded because running scripts is disabled"

Windows blocks the tab completion the installer added to your PowerShell
profile. Allow signed scripts for your user, then open a new window:

```powershell
Set-ExecutionPolicy -Scope CurrentUser -ExecutionPolicy RemoteSigned
```

To drop the completion instead, delete the line
`# neru shell completion (managed by install.ps1)` and the one after it from the
profile.

### "error while loading shared libraries"

On Linux a runtime library is missing. See
[Linux setup](linux.md#runtime-libraries) for the list and the command that
installs it on your distribution.

## Permissions

### Neru does nothing on macOS

Neru needs Accessibility permission. See
[Grant permissions](getting-started.md#macos).

Neru is not signed with a developer certificate, so macOS treats each update
as a new app. The old entry stays in the list but no longer applies. Neru
shows its permission alert at launch. Click **Open System Settings**
(**Request Permission** before macOS 27.3) to remove the stale entry, then add
Neru again as Grant permissions describes. The alert closes and Neru starts by
itself. Until then `neru doctor` and `neru status` say that Neru waits for your
answer.

On macOS 27.3, Neru treats a **Choose Apps** grant as not granted. Pick
**Override System Protections** instead.

If `neru doctor` still reports an error, remove Neru from the list with **-**,
add it again, and [restart the daemon](#restart-the-daemon).

**Open System Settings** removes the stale entry only when `neru` runs from `Neru.app`. For
a plain binary such as `bin/neru`, remove the old entry with **-** after each
rebuild.

### Screen Recording stays not granted after you grant it (macOS)

<a id="screen-recording-stays-not-granted-after-you-grant-it"></a>
`neru doctor` shows the grant as `screen_recording`. Neru restarts by itself
when you allow it while its alert is open. If it says `not granted` while Neru
is switched on in System Settings, [restart the daemon](#restart-the-daemon)
first. If it still says `not granted`, the entry belongs to an older build,
which can happen after an update. Run `neru vim`, click **Request Permission**
once in Neru's alert to reset the entry, and switch Neru on.

### Modes do not open while a password field is focused

macOS secure input is on. It blocks all apps from reading keys, including
Neru. Click out of the password field and try again.

## Hints and grids

### No hints or grids appear

1. Run the [quick diagnosis](#quick-diagnosis).
2. Check the [permissions](#neru-does-nothing-on-macos).
3. Check the app is not in `excluded_apps`.
4. Try another app, to tell an app problem from a Neru problem.

### No hints on my other monitor

Hints open on one display at a time, the one with the focused window. With
`capture_scope = "screen"` they stay on the display the cursor is on instead.
If every element is on another display, Neru then shows a notification and
`neru hints` fails with `no hints found on this screen`. To fix that, set
`capture_scope` back to `"window"`.

### A mode opened on the wrong monitor

Neru could not tell which window has focus, so it used the display under the
cursor and showed a notification once. On Wayfire, add the
[`foreign-toplevel` plugin](linux-desktops.md#wlroots-compositors). Otherwise
move the cursor to the other display first, or run
[`move_monitor`](../reference/cli.md#neru-action-move_monitor) while the mode
is open.

### No hints in a browser or Electron app

Hints come from what the app reports about its controls. Neru can find them in
a picture of the window instead. To try that, run
`sleep 3; neru hints --strategy segment` and switch to the app before the three
seconds are up.

On macOS this needs the Screen Recording permission, see
[Getting started](getting-started.md#macos).

If it works, set it for that app only. See
[Change how Neru finds elements](hints.md#change-how-neru-finds-elements).

To get hints from the app itself:

- **macOS:** Neru detects Chromium, Firefox, WebKit and Electron from the app
  bundle. With [file logging](#log-file-locations) and
  [debug logging](#enable-debug-logging) on, show hints in the browser, then
  run `grep bundle_type ~/Library/Logs/neru/app.log`. An empty `bundle_type`
  on the browser's `Built accessibility tree` line means Neru did not detect
  it. Open an issue with its
  [bundle ID](../reference/configuration.md#app-identity-across-platforms-bundle_id).
- **Linux:** start Chromium and Electron apps with
  `--force-renderer-accessibility`.

### An element I can see has no hint

Run `neru roles --explain` to see which roles your config hints. If you changed
`hints.clickable_roles`, restore it from the
[default config](https://github.com/y3owk1n/neru/blob/main/configs/default-config.toml)
and run `neru config reload`.

If the default misses it too, the app probably reports the element under a role
Neru does not hint. See
[Find a missing role and add it](hints.md#find-a-missing-role-and-add-it).

### Hints appear on things I cannot see

Neru may be hinting invisible elements such as `row`, `list_item` and `cell`.
Copy the `clickable_roles` list from the
[default config](https://github.com/y3owk1n/neru/blob/main/configs/default-config.toml),
remove those roles, and run `neru config reload`.

### Hints or grids are misaligned

On Wayland, hints in native apps depend on the compositor reporting window
positions, and some do not. See
[Linux desktops](linux-desktops.md#wlroots-compositors).

Anywhere else this is a bug. Turn on [file logging](#log-file-locations) and
[debug logging](#enable-debug-logging), reproduce it, and open an issue with
the log, a screenshot, your OS version, and the app name and version.

### No hints in the menu bar or Dock

Both are off by default on macOS. Under `[hints]`, set
`include_menubar_hints = true` and `include_dock_hints = true`.

To hint another app's menu bar item, add its bundle ID to
`additional_menubar_hints_targets`. Your list replaces the default one, so copy
the defaults from the
[default config](https://github.com/y3owk1n/neru/blob/main/configs/default-config.toml)
and add yours:

```toml
[hints]
additional_menubar_hints_targets = [
    "com.apple.TextInputMenuAgent",
    "com.apple.controlcenter",
    "com.apple.MenuBarAgent",
    "com.apple.systemuiserver",
    "com.y3owk1n.neru",
    "com.example.MenuBarApp",   # your app
]
```

## Hotkeys

### A hotkey does nothing

1. Run the mode from the CLI, such as `neru hints`. If it opens, the hotkey is
   at fault.
2. Check the daemon is running with `neru status`.
3. Check the app is not in `excluded_apps`.
4. Run `neru config validate`, and check the binding against the
   [hotkey syntax](../reference/configuration.md#global-hotkeys).
5. Run `neru doctor`. Its `hotkeys` row counts the bindings the system
   refused, and the log names each one. On Linux X11 and Windows a binding is
   refused when another app has already registered the chord, so try another
   chord. On macOS it is refused when Neru lacks the Accessibility permission, or
   when macOS has no code for the key, such as `Insert`.

On Linux, see [Bind your first hotkey](getting-started.md#bind-your-first-hotkey)
first.

### A hotkey works in some apps but not others

The app is in `[general].excluded_apps`, so remove it. Entries name apps by
[app identity](../reference/configuration.md#app-identity-across-platforms-bundle_id).

### A hotkey clashes with a system shortcut

Change the system shortcut, in **System Settings > Keyboard > Keyboard
Shortcuts** on macOS, or move Neru's binding:

```toml
[hotkeys]
"Primary+Shift+Space" = "__disabled__"
"Ctrl+Alt+Space" = "hints"
```

To drive Neru from another hotkey tool such as skhd, see
[Recipes](recipes.md#leave-global-hotkeys-to-another-tool).

### A remapped key does the wrong thing in Neru

Write Neru's hotkeys and mode keys as the keys the remapper sends. If you map
`caps` to `esc`, bind `Escape`. On Linux with Wayland, some remappers need Neru's
devices excluded. See [Key remappers](key-remappers.md).

### Keys type the wrong characters

Neru reads keys through your OS keyboard layout. Check the layout is selected
in your OS. Neru cannot resolve some custom layouts by itself, so set
[`kb_layout_to_use`](../reference/configuration.md#general) to the one you want,
copied from the `keyboard_layouts` row of `neru doctor`.

Neru re-registers global hotkeys after a layout switch. On Windows this can
take up to a second. If hotkeys still fail,
[restart the daemon](#restart-the-daemon).

### A CJK input method misbehaves

Neru works with input methods such as Pinyin and Wubi. Check the method is
installed and active in your OS, and on macOS that Neru has
[Accessibility permission](#neru-does-nothing-on-macos).

Hint search and vim mode read keys before the input method does. To find text
in another script, type its romanization, so `nihao` finds 你好.

## Performance

### Hints are slow to appear

The usual causes, most likely first:

1. Too many entries in `hints.clickable_roles`.
2. [Debug logging](#enable-debug-logging) left on.
3. A system under load.

### Neru uses a lot of CPU

Check with `top -pid $(pgrep neru)` on macOS, `top -p $(pgrep neru)` on Linux,
or Task Manager on Windows. Look for errors in the [log](#log-file-locations)
and [restart the daemon](#restart-the-daemon). If it happens again, open an
issue with the log.

## The daemon

### The CLI cannot reach the daemon

On first launch, Neru asks whether to create a config file. Until you answer,
every command says that Neru is not running, so look for that window first.

Otherwise run `neru doctor`, then `neru launch`, then `neru status`. Neru removes
a stale socket file itself, so there is nothing to delete.

If `neru launch` says Neru is already running but other commands still cannot
reach it, look for a Neru dialog first. The daemon starts responding only once
its config and Accessibility prompts are closed. With no dialog open, the
daemon has stopped responding. See
[The daemon stops responding](#the-daemon-stops-responding-or-will-not-quit).

A daemon started with a different `XDG_RUNTIME_DIR` or `TMPDIR`, such as a
login service, listens at another path. Compare the
[endpoint](../reference/ipc.md#endpoint) the daemon prints at startup with
`ipc_endpoint.path` in `neru doctor --json`.

### The daemon exits on startup

It is usually a config error, and `neru config validate` names the key.

To rule the config out, move `config.toml` aside and run `neru launch` in a
terminal.

On macOS it asks whether to create a config, with **Create Config**,
**Use Defaults (No Config)** and **Quit**. Windows asks the same with Yes, No
and Cancel. Choose **Use Defaults**. Linux shows a notice and continues. Neru
then runs on built-in defaults and prints why it exits.

### "version mismatch" after an upgrade

The running daemon is still the old binary.
[Restart the daemon](#restart-the-daemon).

### "client needs protocol N, daemon speaks M"

A program built on the Go client, or a script that sends `protocol` over the
socket, asked for a newer [protocol](../reference/ipc.md#compatibility) than
the daemon has. This happens after a downgrade, or when the program was
updated and the daemon was not. Upgrade Neru and
[restart the daemon](#restart-the-daemon), or build the program against the
client of the release you run.

### The daemon stops responding or will not quit

Force it to quit and start it again:

```bash
pkill -9 neru && neru launch                  # macOS, Linux
taskkill /IM neru.exe /F; neru launch         # Windows PowerShell
```

If `neru launch` still says Neru is already running, a daemon process is still
alive. Find it with `pgrep -l neru` on macOS or Linux, or in Task Manager on
Windows, and end it.

## Config

### My config changes do nothing

Neru does not watch the file. See
[Apply your changes](configuring.md#apply-your-changes). Run
`neru config validate`, then `neru config reload`. If the file has one error,
Neru rejects the reload and keeps the previous config. To check which file the
daemon read, see
[Where Neru looks for the file](configuring.md#where-neru-looks-for-the-file).

A misspelled key is not an error. Neru skips it, and `neru config validate`
names it in a warning, so check its output for `not a Neru option`. The daemon
also logs each one as a `Configuration warning` at launch and on each reload.
An editor that reads the [schema](../reference/configuration.md#editor-support)
flags it as you type.

An option that does nothing on your OS is not an error either. The
`platform_support` row of [`neru doctor`](../reference/cli.md#neru-doctor)
lists each one.

A value set with `neru config set` wins over your file. See
[How the layers combine](configuring.md#how-the-layers-combine).
`neru config reset <key>` removes it.

### "configuration parse config file failed"

The file is not valid TOML, or a value has the wrong type. At launch and in
`neru config validate`, the message follows `Configuration validation failed:`
and names the line. Common causes:

- the same key or the same `[table]` twice
- a key containing `+` without quotes
- a Windows path in double quotes, where single quotes were meant
- a string where a number belongs, such as `max_depth = "50"`

A value Neru refuses prints `configuration validate configuration failed`
instead, with the key and the reason. Common causes:

- a color without its leading `#`
- a hotkey bound to an empty string, where `__disabled__` was meant

## Specific apps

### Hints are misaligned or missing in Adobe apps (macOS)

Add roles for the app, named by its
[bundle ID](../reference/configuration.md#app-identity-across-platforms-bundle_id).

```toml
[[hints.app_configs]]
bundle_id = "com.adobe.illustrator"
additional_clickable_roles = ["static_text", "image"]
ignore_clickable_check = true
```

### No hints in Mission Control (macOS)

Dock hints include Mission Control. Set `include_dock_hints = true` and
`detect_mission_control = true` under `[hints]` to get hints on the current
desktop's windows. The desktops in the Spaces bar get hints once the bar
expands, so move the pointer to the top edge before showing hints.

### The cursor lands in the wrong place under Accessibility Zoom (macOS)

With **System Settings > Accessibility > Zoom** zoomed in, Neru places the
cursor exactly and pans the zoomed view to the target. If the cursor misses or
the view does not follow, open an issue with your macOS version and zoom
factor.

## Collecting diagnostics

How to restart Neru, where its log is, and how to make the log say more. Use
these for any problem above, or before filing a bug.

### Restart the daemon

`neru stop` only pauses Neru and leaves the process running. To restart it:

```bash
neru services restart                   # if you installed the login service
pkill neru && neru launch               # macOS, Linux
taskkill /IM neru.exe /F; neru launch   # Windows PowerShell
```

If `neru launch` says Neru is already running, the old daemon is still exiting.
Run it again. If oku, Nix or home-manager installed the service, restart it with
that tool, because `neru services` manages only its own.

### Log file locations

By default the daemon logs only to the terminal that started it. To write a
log file, set `disable_file_logging = false` under `[logging]` and
[restart the daemon](#restart-the-daemon).

| Platform | Log file                              |
| -------- | ------------------------------------- |
| macOS    | `~/Library/Logs/neru/app.log`         |
| Linux    | `~/.local/state/neru/log/app.log`     |
| Windows  | `%LOCALAPPDATA%\neru\log\app.log`     |

When the [login service](../reference/cli.md#neru-services) runs Neru, a
crash or a failure before the log file opens is not in `app.log`:

- **macOS:** read `~/Library/Logs/neru/daemon.err.log`, where the service sends
  the daemon's stderr.
- **Linux:** run `journalctl --user -u neru`. The journal holds everything the
  daemon printed, with or without file logging.

`[logging].log_file` overrides the path. Each line is JSON.
`grep ERROR ~/Library/Logs/neru/app.log` finds failures Neru could not recover
from. `grep WARN` finds ones it worked around. Rotation is in the
[logging reference](../reference/configuration.md#logging). To start a fresh
log, delete the file and restart the daemon.

### Enable debug logging

Neru logs key routing, overlay redraws and hint filtering only at `debug`.
Set `log_level = "debug"` under `[logging]` and
[restart the daemon](#restart-the-daemon). Set it back to `"info"` afterwards,
because debug logging slows hint activation.

| Log message                             | Meaning                                                                                                                  |
| --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| `Found usable accessibility tree`       | The app's accessibility tree was found (macOS)                                                                           |
| `Hints mode activated`                  | The hint overlay is up, with the hint count when available                                                               |
| `Clickable element collection was slow` | Reading the accessibility tree took longer than expected                                                                 |
| `Failed to show hints`                  | Collecting elements or drawing hints failed. Check permissions and `excluded_apps`                                       |
| `Mode activation refused`               | A mode did not start. The `error` field says why: secure input, an excluded app, the mode disabled, or Neru stopped |

## Getting help

Search the [issues](https://github.com/y3owk1n/neru/issues), then open one
with the bug-report form. It asks for `neru --version`, your OS version,
`neru doctor --report` output, the relevant config, and any other keyboard or
window tools you run. Attach the [log](#log-file-locations) if it shows an
error.
