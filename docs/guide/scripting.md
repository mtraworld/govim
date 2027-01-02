# Scripting

Anything a hotkey does, a shell command does too. So a script, a launcher or
another hotkey tool can drive Neru. Most sections here have a script to copy. To
choose an interface for a larger program, see [Build on Neru](integrations.md).

Each `neru` command prints its reply, writes errors to stderr, and exits
non-zero on failure. Commands are in the [CLI reference](../reference/cli.md).
The `neru status --json` fields are under
[`neru status`](../reference/cli.md#neru-status).

The bash scripts here read JSON with [jq](https://jqlang.org). PowerShell on
Windows reads it without another tool.

## Pause and resume Neru

```bash
if [ "$(neru status --json | jq -r .enabled)" = true ]; then neru stop; else neru start; fi
```

```powershell
# Windows
if ((neru status --json | ConvertFrom-Json).enabled) { neru stop } else { neru start }
```

## Check whether the daemon is running

```bash
neru status &>/dev/null && echo "Running" || echo "Not running"
```

```powershell
# Windows
neru status *> $null; if ($LASTEXITCODE -eq 0) { "Running" } else { "Not running" }
```

## Show Neru's state in a launcher

A launcher command, such as a Raycast script, can show the mode and whether Neru
is paused. It fails when no daemon is running:

```bash
neru status --json | jq -r '"\(.mode), \(if .enabled then "running" else "paused" end)"'
```

```powershell
# Windows
$s = neru status --json | ConvertFrom-Json
"$($s.mode), $(if ($s.enabled) { 'running' } else { 'paused' })"
```

## Check Neru's health

[`neru doctor --json`](../reference/cli.md#neru-doctor) prints all checks as
one object. The reference explains each key. This notifies when the check
fails:

```bash
neru doctor --json | jq -e .healthy >/dev/null || notify-send "Neru is unhealthy"
```

`notify-send` is on Linux. On macOS, use
`osascript -e 'display notification "Neru is unhealthy"'`.

This prints the parts a health check usually needs:

```bash
neru doctor --json | jq '{healthy, config_error: .config.error, reachable: .ipc_endpoint.reachable}'
```

[`neru services status --json`](../reference/cli.md#neru-services) reports
whether the login service is installed and running, and
[`neru roles --json`](../reference/cli.md#neru-roles) how your roles resolve on
this machine.

## Drive Neru from another hotkey daemon

Any tool that runs a command on a key can do it. In skhd on macOS:

```text
# ~/.config/skhd/skhdrc
ctrl - f : neru hints
ctrl - g : neru grid
ctrl - r : neru hints --action right_click
```

In [AutoHotkey](https://www.autohotkey.com) v2 on Windows:

```text
; neru.ahk
#Requires AutoHotkey v2.0
^!f::Run "neru hints", , "Hide"
^!g::Run "neru grid", , "Hide"
^!r::Run "neru hints --action right_click", , "Hide"
```

On Linux, bind them in your compositor. Sway, i3, Hyprland, niri, River, labwc,
KDE and GNOME are under
[Compositor bindings](linux-desktops.md#compositor-bindings).

To leave all global hotkeys to the other daemon, see
[Recipes](recipes.md#leave-global-hotkeys-to-another-tool).

## Run several steps as one unit

Use [`neru run`](../reference/cli.md#neru-run) instead of chaining `neru`
calls with `&&`. It sends all the steps in one request, under hotkey
binding rules.

## React to what Neru does

Steps under [`[hooks]`](../reference/configuration.md#hooks) run when
something happens, such as a mode opening or the focused app changing. Their
`exec` steps see the event as environment variables.

```toml
# ~/.config/neru/config.toml
[hooks]
on_mode_enter = "exec sketchybar --trigger neru_mode MODE=\"$NERU_MODE\""
on_mode_exit  = "exec [ \"$NERU_REASON\" = switched ] || sketchybar --trigger neru_mode MODE=idle"
```

The exit hook skips the trigger when `NERU_REASON` is `switched`, because the
next mode's enter hook follows. Neru starts the two hooks at the same time, so
an idle trigger sent on a switch can reach sketchybar after the new mode and
leave the bar showing idle.

On Windows, `exec` runs `cmd.exe`, which writes a variable as `%NERU_MODE%`. This
adds each mode to `neru-modes.txt` in your temp folder:

```toml
# %APPDATA%\neru\config.toml
[hooks]
on_mode_enter = 'exec cd /d %TEMP% && echo %NERU_MODE%>> neru-modes.txt'
```

To write your hooks in PowerShell instead, set
[`general.shell`](../reference/configuration.md#per-platform-options).

Hooks also fire on each selection a mode makes, sticky modifiers, cursor
slots, display changes, and the daemon starting and quitting. The reference
lists all events and what each one passes.

## Hand the picked point to a script

A binding's [`--on-exit`](../reference/cli.md#mode-flag-reference) steps see
the selection in `NERU_X` and `NERU_Y`, so a script can use the point you pick
without a hook running for every binding. This copies it to the clipboard on
macOS:

```toml
# ~/.config/neru/config.toml
[hotkeys]
"Primary+Shift+P" = "hints --action move_mouse --on-exit 'exec printf \"%s,%s\" \"$NERU_X\" \"$NERU_Y\" | pbcopy'"
```

On Linux, replace `pbcopy` with `wl-copy` on Wayland or
`xclip -selection clipboard` on X11. On Windows, write:

```toml
# %APPDATA%\neru\config.toml
[hotkeys]
"Primary+Shift+P" = "hints --action move_mouse --on-exit 'exec echo %NERU_X%,%NERU_Y%| clip'"
```

This replaces the default hints launcher. To keep it, add
`"Primary+Shift+Space" = "hints"`.

## Keep a status bar in sync

A hook starts a process per event. A bar that runs a long-lived command, such
as Waybar's `exec` or an Eww `deflisten`, can read
[`neru watch`](../reference/cli.md#neru-watch) instead.

The script below prints the current mode, then a new line each time the mode
changes. `--event` drops the other events. A `mode_exit` with reason
`switched` prints nothing, because the next mode's `mode_enter` follows.
`neru watch` ends when Neru quits, so the loop starts
it again:

```bash
#!/bin/bash
# ~/.local/bin/neru-mode
export PATH="$HOME/.local/bin:$PATH"   # a bar often starts without it
while true; do
  neru watch --event mode_enter,mode_exit | jq --unbuffered -r '
    if .event == "snapshot" then .status.mode
    elif .event == "mode_enter" then .mode
    elif .reason != "switched" then "idle"
    else empty end'
  sleep 2
done
```

The mode names it prints are under
[`neru status`](../reference/cli.md#neru-status).

Save it as `~/.local/bin/neru-mode`, make it executable with `chmod +x`, and
point the bar at it. In Waybar, add `custom/neru` to one of your module lists:

```jsonc
// ~/.config/waybar/config.jsonc
"custom/neru": {
  "exec": "~/.local/bin/neru-mode",
  "format": "neru: {}",
  "on-click": "~/.local/bin/neru hints"
}
```

In Polybar, add `neru` to one of your module lists:

```ini
; ~/.config/polybar/config.ini
[module/neru]
type = custom/script
exec = ~/.local/bin/neru-mode
tail = true
click-left = ~/.local/bin/neru hints
```

In Eww:

```text
; eww.yuck
(deflisten neru_mode "~/.local/bin/neru-mode")
```

The same script for a bar on Windows:

```powershell
# neru-mode.ps1
while ($true) {
    neru watch --event mode_enter,mode_exit | ForEach-Object {
        $e = $_ | ConvertFrom-Json
        if ($e.event -eq 'snapshot') { $e.status.mode }
        elseif ($e.event -eq 'mode_enter') { $e.mode }
        elseif ($e.reason -ne 'switched') { 'idle' }
    }
    Start-Sleep 2
}
```

To also show vim mode's state, such as `normal` or `visual`, add
`vim_state_change`. `vim_state` is set only in vim mode. With this command in the
loop, the script prints it there, and the mode's name in other modes:

```bash
neru watch --event mode_enter,mode_exit,vim_state_change | jq --unbuffered -r '
  if .event == "snapshot" then .status.vim_state // .status.mode
  elif .event != "mode_exit" then .vim_state // .mode
  elif .reason != "switched" then "idle"
  else empty end'
```

SketchyBar does not run long-lived commands, so a second script sets an item's
label to each line. Here the item is `neru`:

```bash
#!/bin/bash
# ~/.local/bin/neru-bar
neru-mode | while read -r mode; do sketchybar --set neru label="$mode"; done
```

Start it from SketchyBar's config. A reload runs the config again, so stop the
copy from the last run first. `set -m` gives `neru-bar` a process group, and the
`kill` stops everything in it:

```bash
# ~/.config/sketchybar/sketchybarrc
pidfile="$TMPDIR/neru-bar.pid"
[ -f "$pidfile" ] && kill -- "-$(cat "$pidfile")"
set -m
neru-bar &
echo $! > "$pidfile"
```

The `on_vim_state_change` hook runs on the same changes, but
[a busy hook misses events](../reference/configuration.md#when-a-hook-runs).
If you press `v` and then `Escape` quickly, a bar that uses the hook can keep
showing `visual`.

### Show a drag in the bar

To show which mouse buttons Neru holds, such as `left` during a drag, put this
command in the loop instead. It prints an empty line when Neru holds none:

```bash
neru watch --event held_mouse_buttons | jq --unbuffered -r '
  if .event == "snapshot" then .status.held_mouse_buttons
  else .held_mouse_buttons end'
```

To show the mode as well, give this script its own bar item. In SketchyBar, give
it its own PID file too.

## Ask what Neru sees

[`neru query`](../reference/cli.md#neru-query) reports the displays and the
cursor in the coordinates `neru action move_mouse` takes, so a script can pass
them straight back. This prints the name of the display under the cursor:

```bash
neru query cursor --json | jq -r .display
```

```powershell
# Windows
(neru query cursor --json | ConvertFrom-Json).display
```

## Select an element by its label

[`neru query hints`](../reference/cli.md#neru-query) reports the label hints
mode would draw on each element. To select one, open hints mode with the same
flags and feed it the label. This script clicks the first element its flags
select:

```bash
#!/bin/sh
# neru-click: click the first element the given hints flags select
label=$(neru query hints "$@" --json | jq -r '.hints[0].label // empty')
[ -n "$label" ] || { echo "neru-click: no match" >&2; exit 1; }
neru hints "$@" --action left_click
neru action feed --mode $(echo "$label" | fold -w1)
```

Save it as an executable script, for example `~/.local/bin/neru-click`, and
run `neru-click --text Save`. It passes the same flags to both commands.
Neru assigns new labels on each scan, and a label is valid only for the same
flags. `fold -w1` splits a label such as `AS` into one key per argument.

The same script on Windows:

```powershell
# neru-click.ps1: click the first element the given hints flags select
$label = (neru query hints @args --json | ConvertFrom-Json).hints[0].label
if (-not $label) { Write-Error 'neru-click: no match'; exit 1 }
neru hints @args --action left_click
neru action feed --mode $label.ToCharArray()
```

## Click what another tool found

When an app hides its controls from all strategies, a tool that finds
them another way can pass them to hints mode. `--targets` takes the JSON `neru query
hints --json` prints, so you can filter a query and feed it back. Any tool
that writes the same shape works too:

```bash
some-tool --emit-targets | neru hints --targets - --action left_click
```

Each target needs `x`, `y`, `width` and `height`:

```bash
echo '{"hints":[{"x":100,"y":38,"width":44,"height":52,"title":"Back"}]}' \
  | neru hints --targets - --action left_click
```

The details are under
[Supplying your own targets](../reference/cli.md#supplying-your-own-targets).

## Talking to the daemon directly

To skip the `neru` binary, send JSON over the socket, or import the Go client
`github.com/y3owk1n/neru/v2/client`. See [Build on Neru](integrations.md) for
programs built this way, and [IPC protocol](../reference/ipc.md) for the
protocol and its schemas.
