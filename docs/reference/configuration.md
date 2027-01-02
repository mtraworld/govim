# Configuration reference

Every option you can write in `config.toml`, with its type and default. You only
write the ones you want to change. Anything you leave out keeps its default.

New to the file? [Configuring Neru](../guide/configuring.md) shows how to create
it and apply changes. [Recipes](../guide/recipes.md) has examples to copy.

## Find an option

| I want to change | Look under |
| --- | --- |
| The keys that open a mode | [Global hotkeys](#global-hotkeys) |
| The keys inside a mode | [Per-mode hotkeys](#per-mode-hotkeys) |
| Something for one app only | [Per-app hotkey overrides](#per-app-hotkey-overrides), and the per-app section of each mode |
| Apps where Neru stays off | [`excluded_apps`](#general) |
| Colors | [`[theme]`](#theme) |
| The letters on hint labels | [Labels](#labels) |
| How hints find buttons, or what gets a hint | [`[hints]`](#hints) |
| The size and letters of a grid | [`[grid]`](#grid), [`[recursive_grid]`](#recursive_grid) |
| How far a key scrolls | [`[scroll]`](#scroll) |
| Smooth scrolling, or a cursor that travels | [`[smooth_scroll]`](#smooth_scroll), [`[smooth_cursor]`](#smooth_cursor) |
| What holding a key does | [`[held_repeat]`](#held_repeat) |
| A mark where a click lands | [`[mouse_action_indicator]`](#mouse_action_indicator) |
| The label that names the mode | [`[mode_indicator]`](#mode_indicator) |
| Whether others see Neru in a screen share | [`hide_overlay_in_screen_share`](#general) |
| A script that runs when something happens | [`[hooks]`](#hooks) |
| A list of steps with a name | [`[macros]`](#macros) |
| A mode of my own | [`[modes]`](#modes) |
| The tray icon, or the log | [`[systray]`](#systray), [`[logging]`](#logging) |

The other tables are [`[bisect]`](#bisect), [`[vim]`](#vim),
[`[monitor_select]`](#monitor_select), [`[virtual_pointer]`](#virtual_pointer)
and [`[sticky_modifiers]`](#sticky_modifiers).

A few options do nothing on some systems. They are listed under
[Platform support](platform-support.md#settings-that-do-nothing-on-some-systems).

## Values several tables share

### Automatic and derived values

A default of `-1` means Neru picks a size that fits. A default of "derived"
means the color comes from [`[theme]`](#theme), so you can leave it out and it
follows your theme.

### Capture scope

`capture_scope` says which part of the screen a mode works in. Every mode that
has it takes the same three values:

| Value | The mode works in |
| --- | --- |
| `"window"` | The focused window |
| `"screen"` | The whole display the cursor is on |
| `"focused_screen"` | The whole display the focused window is on |

If no window has focus, all three use the display the cursor is on. To change it
for one run, use [`--capture-scope`](cli.md#mode-flag-reference).

### Color format

A color is a hex value. Two extra digits at the front make it see-through:

| Format | Example | Notes |
| --- | --- | --- |
| `#AARRGGBB` | `#F2FF0000` | With alpha. The recommended format |
| `#RRGGBB` | `#FF0000` | Solid |
| `#RGB` | `#F00` | Solid, shorthand |

The alpha part is `round(opacity * 255)` in hex. 95% is `F2` and 70% is `B3`.

To use another color in dark mode, write a table:

```toml
[hints.ui]
background_color = { light = "#AAFF0000", dark = "#AA00FF00" }
```

### Fonts

Every `font_family` option takes the name of a font, or one of `sans`, `serif`
and `mono`, which pick a font your system has. Empty means `sans`, unless the
option says otherwise. On Linux and Windows, a font the system cannot find falls
back to DejaVu Sans or Segoe UI.

## Editor support

Neru publishes a JSON Schema for `config.toml`. With it, your editor completes
option names and marks mistakes while you type. Taplo and the Even Better TOML
extension find it through a comment on the first line of the file:

```toml
#:schema https://raw.githubusercontent.com/y3owk1n/neru/main/schemas/config.schema.json
```

[`neru config init`](cli.md#neru-config-init) writes that line for you, for the
version you run. In a file you already have, replace `main` with the tag of your
release to pin it. Releases from before the schema have no copy of it, so that
address does not load for them.

## Validation

Neru checks the file at launch and on every reload. To check it yourself, run
`neru config validate`. It does not need the daemon.

- **Refused.** Neru ignores the whole file, valid lines included. This happens
  for a TOML syntax error, a wrong type, a malformed color, a value out of
  range, anything [removed in v2](#removed-in-v2), and the conflicts this page
  marks as refused.
  - At launch, Neru prints the error, shows an alert where it can, and exits.
  - On a reload, it shows the same alert and keeps the config that is running.
    [`on_config_reload`](#hooks) then sees `NERU_OK=false`.
- **Warned.** The file loads, and the log has a line for each problem. This
  happens for an unknown or misspelled option, an option that does nothing on
  your system, and a setting that cannot take effect.
- **Not checked.** While `[grid]`, `[recursive_grid]`, `[bisect]`, `[vim]`,
  `[monitor_select]` or `[sticky_modifiers]` has `enabled = false`, Neru does
  not check its values. A mistake there shows up once you turn it on. Its
  hotkeys and their steps are always checked.

Why a problem is refused or only warned about is in
[ADR 0002](../adr/0002-severity-tiered-config-validation.md).

### Removed in v2

Neru refuses a file that still has one of these, and the error names the
replacement:

| Removed                                | Use instead                            |
| -------------------------------------- | -------------------------------------- |
| `general.exec_shell`, `general.exec_shell_args` | [`general.shell`](#general)   |
| `hints.on_mission_control_activated`   | [`hooks.on_mission_control_activated`](#hooks)   |
| `hints.on_mission_control_deactivated` | [`hooks.on_mission_control_deactivated`](#hooks) |
| `mouse_down`, `mouse_up` actions       | `left_mouse_down`, `left_mouse_up`               |
| `"Shift+:"`, and any other chord that names the character Shift types | `"Shift+;"`, the key Shift is held with |

The same goes for the
[override file](../guide/configuring.md#how-the-layers-combine) that
`neru config set` writes. Delete the line there by hand, because
`neru config reset` refuses a removed option.

## Hotkeys

This section has the syntax and the default keys. Which table answers a key is
explained in [How bindings work](../concepts/bindings.md).

### Global hotkeys

These work in every app, while no mode is open.

```toml
[hotkeys]
"Primary+Shift+Space" = "hints"
"Primary+Shift+W"     = ["action save_cursor_pos", "hints --action left_click"]
```

On the left is the key, with its modifiers joined by `+`. On the right is one
[step](../concepts/bindings.md#what-a-step-can-be), or a list of steps.

**Defaults on macOS and Windows.** Linux has none, see
[Getting started](../guide/getting-started.md#bind-your-first-hotkey).

| Key | Opens |
| --- | --- |
| `Primary+Shift+Space` | Hints |
| `Primary+Shift+G` | Grid |
| `Primary+Shift+C` | Recursive grid |
| `Primary+Shift+B` | Bisect |
| `Primary+Shift+S` | Scroll |

**Modifiers.**

| Modifier  | Aliases                                 |
| --------- | --------------------------------------- |
| `Cmd`     | `Command`, `Super`, `Meta`              |
| `Ctrl`    | `Control`                               |
| `Alt`     | `Option`                                |
| `Shift`   |                                         |
| `Primary` | Set per platform by [`general.primary_modifier`](#general), `Cmd` on macOS and `Ctrl` on Linux/Windows by default |

**Keys.**

| Category   | Keys                                                                                                  |
| ---------- | ----------------------------------------------------------------------------------------------------- |
| Letters    | `a` to `z`, `A` to `Z`                                                                                |
| Numbers    | `0` to `9`                                                                                            |
| Symbols    | `` ` ``, `-`, `=`, `[`, `]`, `\`, `;`, `'`, `,`, `.`, `/`                                             |
| Named      | `Space`, `Return`, `Enter`, `Escape`, `Tab`, `Delete`, `Backspace`                                    |
| Navigation | `Up`, `Down`, `Left`, `Right`, `Home`, `End`, `PageUp`, `PageDown`, `Insert` (Linux and Windows only) |
| Function   | `F1` to `F24` (`F21` to `F24` on Linux and Windows only)                                              |

- **Spelling.** Modifier names are case-sensitive and key names are not.
  `Cmd+Space` and `Cmd+space` both work, and Neru refuses `cmd+space`. Write
  `Escape`, because Neru refuses `Esc`.
- **Shift with a symbol.** Write the key, not the character it types. `Shift`
  with the `;` key is `"Shift+;"`. Neru refuses `"Shift+:"`. That covers every
  symbol Shift types on a US layout, even one that has its own key on yours,
  such as `#` on German or `:` on French.
- **Delete.** `Delete` and `Backspace` both name the key that erases to the
  left. Inside a mode, the forward-delete key matches them too, also for a
  `[hotkeys]` binding that the mode does not bind itself. Outside a mode, it
  does not.

The full key list, and what each system does with it, is under
[`neru action feed`](cli.md#neru-action-feed).

### Merging behavior

What you write is added to the defaults:

| Your file has | Result |
| --- | --- |
| No such section | All defaults |
| The section, with entries | The defaults, plus your entries |
| The section, empty | No hotkeys at all |

> [!WARNING]
> An empty `[<mode>.hotkeys]` or `[modes.<name>.hotkeys]` also removes `Escape`,
> so no key leaves that mode until you bind one. [`neru idle`](cli.md#neru-idle)
> still leaves it.

**Remove one default** with `__disabled__`:

```toml
[hotkeys]
"Primary+Shift+S" = "__disabled__"   # removes default scroll binding
"Ctrl+Space"      = "hints"          # moves hints off its default chord
```

**Move a default.** When your entry only opens a built-in mode, Neru drops the
default key for that mode. In the example, `Primary+Shift+Space` stops opening
hints. To keep both, write the default one too. Flags do not change this, so
`"Ctrl+Space" = "hints --action left_click"` also moves it.

**Turn a mode off** with `enabled = false`. That also removes every `[hotkeys]`
binding that only opens it, including your own. `neru <mode>` then fails with
[`ERR_MODE_DISABLED`](ipc.md#response-codes). Keep at least one of hints, grid,
recursive grid, bisect and vim on, or Neru refuses the file.

### Per-mode hotkeys

`[<mode>.hotkeys]` has the keys that work while that mode is open. It
[merges](#merging-behavior) in the same way, and also takes two-letter sequences
such as `gg`.

Every built-in mode except `monitor_select` and `vim` starts with these. Each
mode adds its own, listed in its section:

```toml
"Escape"    = "idle"
"Shift+L"   = "action left_click"
"Shift+R"   = "action right_click"
"Shift+M"   = "action middle_click"
"Shift+I"   = "action left_click --state down"
"Shift+U"   = "action left_click --state up"
"Up"        = "action move_mouse_relative --dx=0 --dy=-10"
"Down"      = "action move_mouse_relative --dx=0 --dy=10"
"Left"      = "action move_mouse_relative --dx=-10 --dy=0"
"Right"     = "action move_mouse_relative --dx=10 --dy=0"
```

Neru refuses the file when:

- **One key hides a sequence**, such as `"g"` in `[scroll.hotkeys]` next to the
  default `"gg"`. The single key always matches first, so the sequence could
  never run. Disable one of them.
- **Two of your keys are the same**, such as `"Ctrl+Space"` and
  `"Control+Space"`. `[hotkeys]` refuses this too. When your key is the same as
  a default, yours replaces it.

**While a binding is running**, pressing its key again does nothing, and neither
does holding it. So a binding that sleeps or waits for a mode ignores its own
key until it is done. Other bindings still run, and the same key in another mode
counts as another binding. What this means for a held key is under
[`[held_repeat]`](#held_repeat).

### Per-app hotkey overrides

To change a mode's keys in one app, add an `app_configs` entry for that mode:

```toml
[[hints.app_configs]]
bundle_id = "com.brave.Browser"
hotkeys = { "Return" = "action left_click", "Shift+L" = "__disabled__" }
```

It applies while that app has focus. This works for `hints`, `grid`,
`recursive_grid`, `bisect`, `vim`, `scroll` and your own modes
(`[[modes.<name>.app_configs]]`).

- **`hotkeys`** is added to the mode's table. `"__disabled__"` removes one key,
  and an empty `hotkeys` changes nothing.
- **Other fields** replace the mode's value. One that you leave out, or an empty
  string, keeps it.
- **`false` counts.** `ignore_clickable_check = false` turns off for one app
  what `[hints]` turns on.
- **One entry per app.** Neru refuses two entries in a mode with the same
  `bundle_id`, in any letter case.
- **Only the listed fields work.** Each mode's per-app section lists them. Neru
  refuses some others, such as `scroll_step` under `[[hints.app_configs]]`, and
  ignores the rest.

#### Per-app global hotkey overrides

An entry at the top level does the same for `[hotkeys]`:

```toml
[[app_configs]]
bundle_id = "com.apple.Terminal"
hotkeys = { "Cmd+Space" = "hints", "Cmd+Shift+Space" = "__disabled__" }
```

Here a new key for a mode does not remove the old one, so the example disables
it.

#### App identity across platforms (`bundle_id`)

`bundle_id` says which app an entry is for, and so does `excluded_apps`. To find
it, run this and switch to the app before the three seconds are up:

```bash
sleep 3; neru query app
```

It prints the exact text to use, on every system. What that text is:

| Platform | What it is | Another way to find it |
| --- | --- | --- |
| macOS | The bundle ID, such as `com.apple.Safari` | `osascript -e 'id of app "Safari"'` |
| Linux on X11 | The window's `WM_CLASS`, the *class* field | `xprop WM_CLASS`, then click the window |
| Linux on Wayland | The window's `app_id` | `swaymsg -t get_tree` (Sway), `hyprctl activewindow` (Hyprland), `niri msg windows` (niri), or your compositor's window inspector |
| Windows | The full path of the program, such as `C:\Program Files\Google\Chrome\Application\chrome.exe` | `(Get-Process chrome).Path` in PowerShell, or Task Manager, Details tab, right-click the process, **Open file location** |

The whole text has to match, in any letter case. There are no wildcards.

- **Linux:** the text differs by toolkit, as in `Google-chrome`, `code` and
  `org.kde.konsole`, so check it and do not guess.
- **Windows:** put the path in single quotes (`'C:\...'`), or double every
  backslash. A copy in another place, such as under `%LOCALAPPDATA%`, needs its
  own entry. Microsoft Store apps all count as `ApplicationFrameHost.exe` and
  cannot be told apart.
- **GNOME on Wayland:** nothing matches until the Neru extension loads, after
  you log in again once. See [GNOME](../guide/linux-desktops.md#gnome-wayland).

## [macros]

A macro is a list of steps with a name, which any binding can run.

```toml
[macros]
click_and_exit = ["action left_click --bail-on-error", "idle"]
say = ["exec say \"$1\""]

[hints.hotkeys]
"Enter" = "macro click_and_exit"
"Shift+S" = "macro say hello"
```

Run it with the step `macro <name> [args...]`, or from a terminal with
[`neru macro <name> [args...]`](cli.md#neru-macro). You write a macro yourself.
Neru does not record one. There is a longer example in
[Recipes](../guide/recipes.md#add-a-shortcut-for-a-button-an-app-lacks).

- **Names** use letters, digits, `_` and `-`, and start with a letter.
- **Arguments** are `$1`, `$2` and so on. Write `$$` for a dollar sign. Neru
  puts the text in before it splits the step, so quote an argument that can have
  spaces, as in `exec say "$1"`.
- **The number of arguments has to match.** Neru refuses a wrong number or an
  unknown name when it loads the file, also in [hooks](#hooks), `run` and
  `--on-exit` steps.
- **An argument cannot be the command itself.** Neru refuses
  `"$1 --action left_click"`.
- **A macro can run other macros.** It runs as a
  [sequence](../concepts/bindings.md#sequences) inside the one that called it,
  and if it fails, that counts as one failed step.
- **`--action` does not take a macro.** Use `--on-exit`.

## [modes]

You can make a mode of your own. While it is open, every key you bind in it
works without a modifier.

```toml
[modes.window]
indicator = "Window"

[modes.window.hotkeys]
"h" = "exec yabai -m window --focus west"
"f" = ["exec yabai -m window --toggle zoom-fullscreen", "idle"]
"s" = "scroll"

[hotkeys]
"Primary+Shift+W" = "mode window"
```

- **Open it** with the step `mode <name>`, or with
  [`neru mode <name>`](cli.md#neru-mode). It takes one flag, `--toggle`. Neru
  refuses a step that names a mode you did not make.
- **Leave it** with `Escape`, which is bound for you.
  `"Escape" = "__disabled__"` removes that. A binding that ends in `idle` or
  opens another mode also leaves.
- **Other keys** do nothing. A Ctrl, Alt or Cmd shortcut or a function key that
  you did not bind here goes to `[hotkeys]`, see
  [Which binding wins](../concepts/bindings.md#which-binding-wins).

### Declared mode options

| Option      | Type   | Default                 | Description                                                                    |
| ----------- | ------ | ----------------------- | ------------------------------------------------------------------------------ |
| `indicator` | string | `""`                    | [Mode indicator](#mode_indicator) text while the mode is open, empty hides it  |
| `hotkeys`   | map    | `{ "Escape" = "idle" }` | The mode's [hotkeys](#per-mode-hotkeys), merged over the default               |

The name is part of the table, as in `modes.window`. It uses letters, digits,
`_` and `-`, and starts with a letter. Neru refuses `mode` and the names of its
own modes (`hints`, `grid`, `recursive_grid`, `bisect`, `scroll`,
`monitor_select`, `vim`, `idle`). The look of the indicator comes from
[`[mode_indicator.ui]`](#mode_indicator).

### Declared mode per-app config

`[[modes.<name>.app_configs]]` takes `bundle_id` and
[`hotkeys`](#per-app-hotkey-overrides).

## [hooks]

A hook runs steps when something happens, such as a mode opening. You write them
like any [binding](../concepts/bindings.md#what-a-step-can-be), and Neru checks
them in the same way.

```toml
[hooks]
on_mode_enter = "exec sketchybar --trigger neru_mode MODE=\"$NERU_MODE\""
on_mode_exit = "exec [ \"$NERU_REASON\" = switched ] || sketchybar --trigger neru_mode MODE=idle"
on_config_reload = "exec [ \"$NERU_OK\" = true ] || say 'Neru config did not load'"
```

<!-- BEGIN GENERATED HOOKS: edit internal/domain/event/catalog.go, then run `just genhookref` -->

| Option | Type | Default | Runs when |
| ------ | ---- | ------- | --------- |
| `on_mode_enter` | string/array | none | A mode opens |
| `on_mode_exit` | string/array | none | A mode closes, including on the way into another one |
| `on_vim_state_change` | string/array | none | Vim mode changes state, such as from `normal` to `visual` |
| `on_cursor_follow_selection` | string/array | none | The open mode switches whether the cursor follows the selection, such as on `toggle-cursor-follow-selection` |
| `on_select` | string/array | none | A step you take moves a mode's target, such as a hint label, a grid cell or a recursive grid level, or a `snap` moves the cursor |
| `on_app_focus` | string/array | none | Another application comes to the front |
| `on_enable` | string/array | none | Neru resumes, such as on `neru start` |
| `on_disable` | string/array | none | Neru pauses, such as on `neru stop` |
| `on_config_reload` | string/array | none | A config reload finishes, whether or not the new file loaded |
| `on_config_set` | string/array | none | `neru config set` changes an option of the running Neru |
| `on_mission_control_activated` | string/array | none | Mission Control opens. macOS only, needs `hints.detect_mission_control` |
| `on_mission_control_deactivated` | string/array | none | Mission Control closes. macOS only, needs `hints.detect_mission_control` |
| `on_scroll_invert` | string/array | none | Scroll inversion switches on or off |
| `on_screen_share_hide` | string/array | none | `toggle-screen-share` switches on or off. macOS and Windows only, since nothing hides the overlay on Linux |
| `on_cursor_save` | string/array | none | `save_cursor_pos` saves a position |
| `on_cursor_restore` | string/array | none | `restore_cursor_pos` takes a saved position, which empties its slot |
| `on_sticky_modifiers` | string/array | none | A sticky modifier is armed or released. Needs `sticky_modifiers.enabled` |
| `on_held_mouse_buttons` | string/array | none | Neru starts or stops holding a mouse button |
| `on_monitor_move` | string/array | none | `move_monitor` or `monitor_select` moves the cursor to another display |
| `on_screen_change` | string/array | none | The displays change, such as on a dock, an undock or a wake |
| `on_ready` | string/array | none | The daemon has started and takes hotkeys |
| `on_quit` | string/array | none | The daemon starts to shut down. Runs `exec` steps only |

<!-- END GENERATED HOOKS -->

After a reload, your new hooks run from the next event on.

The two Mission Control hooks need `hints.detect_mission_control = true`.
Without it they load but never run, and `neru config validate` says so.

**`on_select`, `--on-exit` or `on_mode_exit`?** All three can run after you pick
something:

| | Runs for | When |
| --- | --- | --- |
| `on_select` | Every binding | Each time the target moves |
| [`--on-exit`](cli.md#mode-flag-reference) | The binding it is written on | Once, after the action. Never when you cancel |
| `on_mode_exit` | Every binding | Each time a mode closes, also when you cancel |

- Zooming a recursive grid three levels runs `on_select` three times. A
  `--repeat` mode runs it for each thing you pick.
- A click key such as `Shift+L` does not move the target, so it does not run
  `on_select`.
- A `snap` that moves the cursor runs `on_select` once, with `NERU_ACTION` set
  to `snap`, also while no mode is open.
- `on_select` and `--on-exit` start in no set order, so do not open a mode from
  both.

### What a hook's steps see

`exec` steps get the details as environment variables. Each one is set only for
the hooks named beside it.

<!-- BEGIN GENERATED HOOK VARIABLES: edit internal/domain/event/catalog.go, then run `just genhookref` -->

| Variable | Set for | Value |
| -------- | ------- | ----- |
| `NERU_EVENT` | every hook | The event, such as `mode_enter` |
| `NERU_MODE` | `on_mode_enter`, `on_mode_exit`, `on_vim_state_change`, `on_cursor_follow_selection`, `on_select` | The mode, named as `neru status` names it |
| `NERU_VIM_STATE` | `on_mode_enter`, `on_vim_state_change` | Vim mode's state, such as `normal` or `visual`, as `vim_state` in `neru status --json`. Unset in other modes |
| `NERU_CURSOR_FOLLOW_SELECTION` | `on_mode_enter`, `on_cursor_follow_selection` | `true` when the cursor follows the selection, else `false`. Unset in a mode without the setting |
| `NERU_REASON` | `on_mode_exit` | `completed` after a selection, `switched` when another mode opens in its place, else `canceled` |
| `NERU_ACTION` | `on_mode_exit`, `on_select` | The action the selection ran, such as `left_click`, or `left_click,left_click` for a chain, or `snap` for a snap. `on_mode_exit` sees it only when `NERU_REASON` is `completed`. Unset when it ran none, such as for a binding with no `--action` |
| `NERU_BUNDLE_ID` | `on_app_focus` | The application, as `bundle_id` names it |
| `NERU_OK` | `on_config_reload` | `true` or `false` |
| `NERU_CONFIG_KEY` | `on_config_set` | The option set, such as `hints.ui.font_size` |
| `NERU_ON` | `on_scroll_invert`, `on_screen_share_hide` | `true` when switched on, else `false` |
| `NERU_SLOT` | `on_cursor_save`, `on_cursor_restore` | The cursor slot, `default` when none was named |
| `NERU_X` | `on_select`, `on_cursor_save` | The x of the position saved, or of the point selected |
| `NERU_Y` | `on_select`, `on_cursor_save` | The y of the position saved, or of the point selected |
| `NERU_MODIFIERS` | `on_sticky_modifiers` | The set held now, such as `cmd,shift`, in the spelling `--modifier` takes. Empty when none is |
| `NERU_HELD_MOUSE_BUTTONS` | `on_held_mouse_buttons` | The set held now, such as `left,middle`, as `held_mouse_buttons` in `neru status --json`. Empty when none is |
| `NERU_MONITOR` | `on_monitor_move` | The display, as `move_monitor --name` takes it |

<!-- END GENERATED HOOK VARIABLES -->

- **Quote them** in the command, as in `"$NERU_MODE"`. Neru does not paste the
  value into the command, so a strange value cannot run as one. That matters for
  `NERU_BUNDLE_ID`, which the app sets, and on X11 any program can. A value such
  as `x; rm -rf ~` stays plain text.
- **On Windows** the default shell is `cmd.exe`, which writes them as
  `%NERU_MODE%`. A variable can be empty, such as `NERU_HELD_MOUSE_BUTTONS` when Neru
  holds no button. `cmd.exe` then leaves the text `%NERU_HELD_MOUSE_BUTTONS%` in the
  command. Check for that with `if defined NERU_HELD_MOUSE_BUTTONS`.
- **`--on-exit` steps** get the same variables as `on_select`, so `NERU_EVENT`
  is `select`. They are not a hook, and do not run while Neru is stopped.

### When a hook runs

- **It does not slow Neru down.** It runs after the change, apart from key
  handling.
- **A busy hook misses events.** While a hook runs, the same event does not
  start it again. So use a hook to react, and
  [`neru watch`](../guide/scripting.md#keep-a-status-bar-in-sync) to follow
  every change. This is also why `on_mode_enter = "grid"` opens the grid once
  and does not loop.
- **Different hooks can run at the same time.**
- **Two hooks can loop.** With `on_mode_exit = "hints"` and
  `on_mode_enter = "idle"`, each starts the other until you change the config.
  Neru does not catch this.
- **While Neru is stopped**, only `on_enable`, `on_disable`, `on_ready`,
  `on_quit`, and `on_mode_exit` for the mode that the pause closed still run.
  Their `exec` steps work. Neru refuses their other steps, such as opening a
  mode, until it starts again.
- **`on_quit`** runs before anything shuts down, and runs `exec` steps only.
  `neru config validate` warns about each step it will skip. Neru waits for it
  at most one second.

## [general]

Settings that are not about one mode.

```toml
[general]
excluded_apps = ["com.apple.Terminal"]
passthrough_unbounded_keys = true
```

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `excluded_apps` | array | `[]` | Apps where Neru stays off, by [`bundle_id`](#app-identity-across-platforms-bundle_id) |
| `hide_overlay_in_screen_share` | bool | `false` | Keep Neru out of screen shares. On Windows, also out of screenshots and recordings |
| `passthrough_unbounded_keys` | bool | `false` | While a mode is open, pass Cmd, Ctrl and Alt shortcuts that you did not bind on to the app |
| `should_exit_after_passthrough` | bool | `false` | Leave the mode after passing one on |
| `passthrough_unbounded_keys_blacklist` | array | `[]` | Shortcuts never to pass on. Each needs Cmd, Ctrl or Alt |
| `primary_modifier` | per platform | `Cmd` on macOS, else `Ctrl` | The modifier that `Primary` stands for |
| `shell` | per platform | see [below](#the-shell-for-exec) | The shell that runs `exec` steps |
| `kb_layout_to_use` | per platform | `""` | The [keyboard layout](#the-keyboard-layout) that key names refer to. Empty picks one |

Passing shortcuts on works on macOS, Windows, and Wayland with
[both permissions](platform-support.md#permissions-on-wayland). X11 cannot do
it.

### Per-platform options

`primary_modifier`, `shell` and `kb_layout_to_use` can have a different value on
each system, so you can use one file everywhere. Write `darwin` for macOS:

```toml
[general]
primary_modifier = { darwin = "Cmd", linux = "Super", windows = "Ctrl" }
kb_layout_to_use = { darwin = "com.apple.keylayout.Dvorak", linux = "English (Dvorak)" }

[general.shell]
darwin = ["/bin/zsh", "-lc"]
linux = ["/bin/bash", "-lc"]
```

- **A single value**, such as `shell = ["/bin/zsh", "-lc"]`, is used on every
  system.
- **A system you leave out** keeps its default.
- **Other names**, such as `macos`, are refused. Systems other than macOS and
  Windows read `linux`.
- **From a terminal**, name the system, as in
  `neru config set general.shell.linux '["/bin/zsh", "-c"]'`. Without one, as in
  `neru config set general.kb_layout_to_use 00010409`, every system gets the
  value.

#### The primary modifier

Each value is `Cmd`, `Ctrl` or `Alt`, or another name for one from the
[modifier table](#global-hotkeys). After a reload or `neru config set`, every
`Primary` hotkey uses it at once.

#### The shell for `exec`

Write the program and its arguments. Neru adds the command at the end.

| System | Default |
| --- | --- |
| macOS, Linux | `["/bin/bash", "-lc"]` |
| Windows | `['C:\Windows\System32\cmd.exe', "/c"]` |

It needs at least one argument, and the value for the system you are on has to
start with a full path. So `shell = ["/bin/zsh", "-lc"]` loads on macOS and
Linux, and Windows refuses it. If Windows is on another drive than `C:`, set
`windows`.

#### The keyboard layout

Neru matches a binding by the place of the key. Left empty, it uses a layout
with Latin letters, so your bindings stay on the same keys while you type in
another language. To choose one yourself, use the name your system has for it:

| Platform | Value | Example |
| --- | --- | --- |
| macOS | Input source ID | `com.apple.keylayout.Dvorak` |
| Linux | XKB layout name, in any letter case | `English (Dvorak)` |
| Windows | Keyboard layout identifier | `00010409` |

`neru doctor` lists the layouts it sees under `keyboard_layouts`, in this form,
and the one in use. If yours is not found, it says so there and in the log, and
Neru keeps choosing by itself.

## [theme]

Five colors that every part of Neru takes its own colors from. Change these
first. A color you set on one part, such as `[hints.ui]`, wins over the theme.

```toml
[theme.light]
accent = "#465FBC"

[theme.dark]
accent = "#6E82D6"
```

`[theme.light]` and `[theme.dark]` follow the system's appearance. Use solid
colors here, `#RRGGBB` or `#RGB`.

| Key | Used for | Light default | Dark default |
| --- | --- | --- | --- |
| `surface` | Backgrounds of labels and badges | `#EEF2FF` | `#0A1338` |
| `accent` | Borders and lines | `#465FBC` | `#6E82D6` |
| `accent_alt` | What is active or highlighted, and the virtual pointer | `#0B2377` | `#8FA2F0` |
| `on_accent_alt` | Text and icons on `accent_alt` | `#F8FAFF` | `#081022` |
| `text` | Text on `surface` | `#17327A` | `#E8EEFF` |

## [hints]

Hints put a label on everything you can click.

```toml
[hints]
hint_characters = "asdfghjkl"
strategy = "vision"

[hints.ui]
font_size = 12
```

### Hints options

<a id="strategy"></a>

**How hints find things.** `strategy` is the option to change when an app has no
hints or too few. [Better hints](../guide/hints.md) helps you choose.

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `true` | Turn hints on or off |
| `strategy` | string | `"axtree"` | How Neru finds things to click, see below. Can be set per app |
| `capture_scope` | string | `"window"` | Where to look, see [Capture scope](#capture-scope). Can be set per app |

| Strategy | How it works | Hint search |
| --- | --- | --- |
| `axtree` | Asks the app what is on screen, through the system's accessibility service | Yes |
| `vision` | Takes a picture and reads the text in it, and finds button shapes. Also allows `--split-word`. See [Vision](#vision) | Yes |
| `segment` | Takes a picture and splits it into controls, pictures and words. One hint for each, also on top of a photo. Takes a few milliseconds. See [Segment options](#segment-options) | No |
| `contour` | Takes a picture and finds shapes by their edges, as [wl-kbptr](https://github.com/moverest/wl-kbptr) does. Takes a few milliseconds. See [Contour options](#contour-options) | No |

- `vision`, `segment` and `contour` look in the region `capture_scope` names,
  and in the parts of macOS you turn on below. With `"window"` and no focused
  window, they look at the whole display.
- With `axtree`, hints cover the focused window, and `capture_scope` only picks
  the display they open on.
- None of them needs anything else installed. How `vision` reads the screen is
  under [Platform support](platform-support.md#how-vision-finds-things).

**What gets a hint.**

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `clickable_roles` | array | a shared list | The kinds of element that get a hint, see [Clickable roles](#clickable-roles). Cannot be empty |
| `ignore_clickable_check` | bool | `false` | Also hint elements the app reports as disabled. On macOS it also skips the press-action, hidden and hit tests |
| `visible_check_enabled` | bool | `false` | Check that each element can be seen. Fewer stray hints, but slower |
| `max_depth` | int | `50` | How many levels deep to read an app, `0` for no limit |

**Parts of macOS.** These do nothing on other systems.

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `include_menubar_hints` | bool | `false` | Also hint the menu bar |
| `additional_menubar_hints_targets` | array | a list of macOS apps | More apps whose menu bar items get a hint, by bundle ID |
| `include_dock_hints` | bool | `false` | Also hint the Dock. With `detect_mission_control`, also the windows and desktops in Mission Control |
| `detect_mission_control` | bool | `false` | Notice Mission Control, and hint it instead of the window behind it. Refused without `include_dock_hints = true` |
| `include_nc_hints` | bool | `false` | Also hint Notification Center |
| `include_stage_manager_hints` | bool | `false` | Also hint Stage Manager |
| `include_pip_hints` | bool | `false` | Also hint Picture in Picture controls |
| `include_screen_capture_hints` | bool | `false` | Also hint the screen capture controls |

### Labels

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `hint_characters` | string | `"asdfghjkl"` | The letters labels are made of, at least 2. Neru refuses non-ASCII and repeats, and `aA` counts as a repeat |
| `label_direction` | string | `"normal"` | Which labels get two letters first, `"normal"` or `"reverse"`. Can be set per app |
| `label_alternation` | string | `"none"` | `"halves"` makes two-letter labels use one key from each hand |
| `select_with` | table | none | What a held modifier does on the last letter, see [Select with modifiers](#select-with-modifiers). Can be set per app |

#### Choosing a label direction

When there are more hints than letters, some labels need two. With `asdf` and
five hints:

| Direction | Labels | Good for |
| --- | --- | --- |
| `normal` (default) | `A S D FA FS` | Most apps. As many one-letter labels as possible, so fewer keys to press |
| `reverse` | `AA SA DA FA AS` | Windows that often have more hints than letters. First letters are spread out, so neighbors differ |

Set it for [one app](#hints-per-app-config), or for one run with
[`neru hints --label-direction`](cli.md#neru-hints).

#### Alternating hands

With `label_alternation = "halves"`, each key of a longer label is for the other
hand than the key before. Neru takes the first half of `hint_characters` as one
hand and the second half as the other, so write each hand's letters together.
The default `asdfghjkl` splits into `asdfg` and `hjkl`. With an odd number, the
first half gets the extra letter. The order inside each half still sets which
keys are used first.

The cost is that labels get longer sooner. With the default letters:

| Hints on screen | Without | With `"halves"` |
| --- | --- | --- |
| Up to 9 | One letter | One letter |
| 10 to 40 | Two letters or fewer | Two letters or fewer, alternating |
| 41 to 81 | Two letters or fewer | Up to three, alternating |
| 82 to 180 | Up to three | Up to three, alternating |
| More than 180 | Three or more | The same as without |

For other letters, with L and R in the two halves and N in all, it works from
N+1 hints up to `L*R*N`. Labels reach three letters after `2*L*R` hints, and
without it after `N*N`. With fewer than four letters it does nothing. It works
with both label directions.

### Clickable roles

`hints.clickable_roles` decides which accessibility elements get a hint. Write
entries in Neru's semantic vocabulary, and Neru resolves them to the platform's
AX roles, AT-SPI role names or UI Automation control types.

```toml
[hints]
clickable_roles = ["button", "link", "text_field"]
```

`neru roles` shows the vocabulary and how each name resolves on this machine.
`neru roles --explain` shows how your config resolves.

#### Semantic roles

| Semantic       | macOS (`ax:`)          | Linux (`atspi:`)                        | Windows (`uia:`)      |
| -------------- | ---------------------- | --------------------------------------- | --------------------- |
| `button`       | `AXButton`             | `push button`, `button`, `toggle button` | `Button`, `SplitButton` |
| `menu_button`  | `AXMenuButton`         | `push button menu`                      | —                     |
| `popup_button` | `AXPopUpButton`        | `combo box`                             | `ComboBox`            |
| `combo_box`    | `AXComboBox`           | `combo box`                             | `ComboBox`            |
| `link`         | `AXLink`               | `link`                                  | `Hyperlink`           |
| `checkbox`     | `AXCheckBox`           | `check box`, `check menu item`          | `CheckBox`            |
| `radio`        | `AXRadioButton`        | `radio button`, `radio menu item`       | `RadioButton`         |
| `switch`       | `AXSwitch` †           | `switch`, `toggle button`               | —                     |
| `disclosure`   | `AXDisclosureTriangle` | —                                       | —                     |
| `text_field`   | `AXTextField`          | `entry` ‡, `password text`              | `Edit`                |
| `text_area`    | `AXTextArea`           | `entry` ‡                               | `Edit`                |
| `search_field` | `AXSearchField` †      | `entry` ‡                               | `Edit`                |
| `slider`       | `AXSlider`             | `slider`                                | `Slider`              |
| `stepper`      | `AXIncrementor`        | `spin button`                           | `Spinner`             |
| `tab`          | `AXTabButton` †        | `page tab`                              | `TabItem`             |
| `menu_item`    | `AXMenuItem`           | `menu item`                             | `MenuItem`            |
| `menubar_item` | `AXMenuBarItem`        | —                                       | —                     |
| `dock_item`    | `AXDockItem`           | —                                       | —                     |
| `cell`         | `AXCell`               | `table cell`                            | `DataItem`            |
| `row`          | `AXRow`                | `table row`                             | `TreeItem`            |
| `list_item`    | `AXRow`                | `list item`                             | `ListItem`            |
| `image`        | `AXImage`              | `image`, `icon`                         | `Image`               |
| `static_text`  | `AXStaticText`         | `static`, `label`, `text` ‡             | `Text`                |
| `heading`      | `AXHeading`            | `heading`                               | —                     |
| `color_well`   | `AXColorWell`          | `color chooser`                         | —                     |
| `toolbar_button` | `AXToolbarButton` †  | —                                       | —                     |

A `—` means the platform has no equivalent and the entry is ignored there.
`neru config validate` warns about such an entry once your `clickable_roles`
differs from the shipped list, and always for `additional_clickable_roles`.
`neru roles --explain` and `neru doctor` always report it.

† A subrole. AppKit reports it in the element's subrole while the role stays
generic. For example, a search field is an `AXTextField` with subrole
`AXSearchField`. Neru matches names against both role and subrole, so these work
as written.

‡ GTK 3 reports its entries and text views as `text`, which other toolkits use
for read-only text. Neru reads a `text` element as `entry` when AT-SPI marks it
editable, and as `text` otherwise.

#### Native roles

Address any native role directly with its vocabulary prefix:

```toml
clickable_roles = [
    "button",
    "ax:AXDisclosureTriangle",   # macOS only
    "atspi:page tab list",       # Linux only
    "uia:Custom",                # Windows only
]
```

Prefixed entries for another platform are ignored without an error. Many legacy
Win32 and WinForms controls appear only as `uia:Pane`, `uia:Custom` or
`uia:Document` and need naming directly. An unprefixed entry must be a semantic
role, and an unknown one is a config error:

```
hints.clickable_roles: unknown role "AXButton": use "button"
```

### Hints UI

How labels look, in `[hints.ui]`.

| Option               | Type   | Default    | Description                                                                                                                   |
| -------------------- | ------ | ---------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `font_size`          | int    | `10`       | Font size in points                                                                                                           |
| `font_family`        | string | `""`       | Font family. Accepts [generic aliases](#fonts), and empty means the platform's sans family    |
| `border_radius`      | int    | `-1`       | Corner radius, `-1` for automatic                                                                                                     |
| `padding_x`          | int    | `-1`       | Horizontal padding, `-1` for automatic                                                                                                |
| `padding_y`          | int    | `-1`       | Vertical padding, `-1` for automatic                                                                                                  |
| `border_width`       | int    | `1`        | Border width in pixels                                                                                                        |
| `placement`          | string | `"bottom"` | Label placement relative to the element: `top`, `center`, `bottom`. `top` and `bottom` draw a connector arrow |
| `x_offset`           | int    | `0`        | Moves the label sideways from its placement, in points, positive to the right |
| `y_offset`           | int    | `0`        | Moves the label up or down from its placement, in points, positive downward |
| `background_color`   | color  | derived    | Background color                                                                                                              |
| `text_color`         | color  | derived    | Text color                                                                                                                    |
| `matched_text_color` | color  | derived    | Text color for matched characters                                                                                             |
| `border_color`       | color  | derived    | Border color                                                                                                                  |

`bottom` starts at the middle of the element, so the label can cover part of its
text. `y_offset = 4` covers much less of it, but in a tight list it covers more
of the row below. Only the label and its arrow move. The click stays in the
middle of the element. An offset can push a label partly off the screen.

### Boundary highlight

Draws an outline around each element, which helps in crowded windows. In
`[hints.boundary_highlight]`.

| Option             | Type  | Default | Description                    |
| ------------------ | ----- | ------- | ------------------------------ |
| `enabled`          | bool  | `false` | Draw element boundaries        |
| `border_width`     | int   | `1`     | Stroke width in pixels         |
| `border_radius`    | int   | `-1`    | Corner radius, `-1` for an automatic pill |
| `background_color` | color | derived | Element fill color             |
| `border_color`     | color | derived | Element stroke color           |

### Search input UI

The box you type in when you
[search hints](../guide/hints.md#search-hints-by-text), in
`[hints.search_input_ui]`. It also takes the [hints UI](#hints-ui) options
except `placement` and `matched_text_color`.

| Option     | Type   | Default           | Description                                                                                             |
| ---------- | ------ | ----------------- | ------------------------------------------------------------------------------------------------------- |
| `position` | string | `"bottom_center"` | Anchor: `top_left`, `top_center`, `top_right`, `center`, `bottom_left`, `bottom_center`, `bottom_right` |
| `x_offset` | int    | `0`               | Horizontal offset from anchor                                                                           |
| `y_offset` | int    | `24`              | Vertical offset from anchor                                                                             |
| `width`    | int    | `320`             | Width in pixels                                                                                         |

### Select with modifiers

Hold a modifier while you type the last letter of a label, and something else
happens than usual. You choose what, in `[hints.select_with]`:

```toml
[hints.select_with]
ctrl = ["action session_action", "idle"]   # the session's action, then exit
alt = "action right_click"
cmd = "action left_click --modifier cmd"   # open a link in a new tab
"ctrl+alt" = ["action copy_text", "idle"]  # copy the hint's text, then exit
```

- **On the left** is one modifier or more: `cmd`, `ctrl`, `alt`, `shift` and
  `primary`, joined with `+`. Other names such as `command`, `control` and
  `option` work too. You have to hold exactly those.
- **On the right** are steps, as in a hotkey. They run after the cursor moves to
  the hint, in place of the `--action` that hints were opened with.
- **`action session_action`** runs that `--action` after all, with its
  `--modifier`. Use it to do the usual thing and then something more.

**Holding the modifier**

- You can hold it for the whole label. Only the last letter decides.
- It has to be a key you hold down yourself. A [sticky modifier](#sticky_modifiers)
  still means "hold this on the next click".
- On Linux, Shift turns a symbol into the one above it, so use letters as
  `hint_characters` with `shift`.

**What happens after**

- Hints opened with `--repeat`, or without an `--action`, open again. Any other
  session ends and runs its `--on-exit`.
- A step that leaves hints ends the session early. Leaving with `idle` still
  runs `--on-exit`. Opening another mode does not.
- Until the steps are done, Neru ignores the labels you type. Bindings such as
  `Escape` still work.

**Keys that clash**

A modifier from this table with a letter from `hint_characters` is now part of a
label. Neru refuses a binding on the same keys, because it could never run. It
checks `[hints.hotkeys]` and `[hotkeys]`, also for single apps. With the
defaults:

- `shift` clashes with `Shift+L`.
- `cmd+shift` on macOS and `ctrl+shift` on Windows clash with the keys that open
  grid and scroll.

Move the key, or take the letter out of `hint_characters`. A modifier that is
not in the table works as a normal binding.

### Auto-refresh options

Hints label what was on screen when they opened. With this on, Neru looks again
when the app changes, such as when a page finishes loading or a menu opens.

```toml
[hints.auto_refresh]
enabled = true
```

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `false` | Look again when the app changes, while hints are open |

**What makes Neru look again:**

- a change that the app reports
- a switch to another app, and on Windows and Linux also to another window of
  the same app
- a menu that opens or closes
- Mission Control that opens or closes
- a scroll that Neru does

Text that changes, such as a clock, does not count. On Linux some Qt apps report
less, see [Platform support](platform-support.md#hints-that-do-not-update).

**When it scans.** Once the app has reported no change for 150 ms, or every 2
seconds if the changes never stop. Web pages often keep drawing after that, so Neru checks up to
three more times in about a second, and stops when nothing changed. It does not
scan while you type a label or a search, and if it finds nothing, hints stay
open.

**What it misses.** A later change that the app does not report, such as a
button that Safari adds to a page. Run `action refresh_hints` to look again
yourself.

### Hints default hotkeys

```toml
[hints.hotkeys] # plus the shared defaults under Per-mode hotkeys
"/" = "action search_hints"
"Backspace" = "action backspace"
"Tab" = "action cycle_hint"
"Shift+Tab" = "action cycle_hint --backward"
```

### Hints per-app config

Settings for one app, in `[[hints.app_configs]]`. How an entry is applied is
under [Per-app hotkey overrides](#per-app-hotkey-overrides).

| Field | Type | Description |
| --- | --- | --- |
| `bundle_id` | string | The app, see [App identity](#app-identity-across-platforms-bundle_id) |
| `strategy` | string | `"axtree"`, `"vision"`, `"contour"` or `"segment"` |
| `capture_scope` | string | `"window"`, `"screen"` or `"focused_screen"` |
| `label_direction` | string | `"normal"` or `"reverse"` |
| `additional_clickable_roles` | array | More [roles](#clickable-roles) that get a hint in this app |
| `ignore_clickable_check` | bool | As in [`[hints]`](#hints-options), for this app |
| `visible_check_enabled` | bool | As in [`[hints]`](#hints-options), for this app |
| `hotkeys` | map | [Keys](#per-app-hotkey-overrides) for this app |
| `select_with` | map | Entries that replace the [`select_with`](#select-with-modifiers) ones for the same modifiers. `"__disabled__"` removes one |

### Segment options

In `[hints.segment]`, for the `segment` strategy.

```toml
[hints.segment]
targets = "phrases"
```

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `targets` | string | `"words"` | What gets a hint besides buttons, fields, icons and pictures |

| `targets` | Text gets |
| --- | --- |
| `"words"` | A hint on every word, so you can reach every link. Many hints where there is much text |
| `"phrases"` | One hint for words of the same color next to each other. Fewer hints |
| `"controls"` | No hints |

### Vision

Fine tuning for the `vision` strategy, in `[hints.vision]`. Most people never
need it.

Neru reads these only when `vision` runs, from the config or from `--strategy`.
It always refuses a file that turns off both `detect_text` and
`detect_rectangles`.

| Option                             | Type  | Default | Description                                                                   |
| ---------------------------------- | ----- | ------- | ----------------------------------------------------------------------------- |
| `detect_text`                      | bool  | `true`  | Enable text detection                                                         |
| `detect_rectangles`                | bool  | `true`  | Enable rectangle detection                                                    |
| `request_timeout_ms`               | int   | `5000`  | Timeout for one analysis request (one OCR pass), in ms                        |
| `minimum_confidence`               | float | `0.0`   | Minimum confidence (0.0 to 1.0) for keeping an observation                    |
| `merge_iou_threshold`              | float | `0.5`   | Intersection-over-Union overlap at which boxes merge                          |
| `rectangle_max_candidates`         | int   | `100`   | Maximum rectangle candidates to evaluate                                      |
| `rectangle_min_size`               | float | `0.07`  | Minimum rectangle size as a fraction of the captured region's shorter side (`0.07` is 7%) |
| `rectangle_min_aspect`             | float | `0.3`   | Minimum rectangle aspect ratio (width/height)                                 |
| `rectangle_max_aspect`             | float | `10.0`  | Maximum rectangle aspect ratio (width/height)                                 |
| `button_min_confidence`            | float | `0.3`   | Minimum confidence for classifying a rectangle as a button                    |
| `button_min_aspect`                | float | `0.8`   | Minimum aspect ratio for buttons                                              |
| `button_max_aspect`                | float | `8.0`   | Maximum aspect ratio for buttons                                              |
| `button_icon_max_size`             | int   | `48`    | Maximum width/height in pixels for square buttons or icons                    |
| `link_min_aspect`                  | float | `5.0`   | Minimum aspect ratio for text links                                           |
| `link_max_height`                  | int   | `120`   | Maximum height in pixels for text links                                       |
| `link_min_width`                   | int   | `50`    | Minimum width in pixels for text links                                        |
| `image_min_size`                   | int   | `48`    | Minimum width/height in pixels for images                                     |
| `checkbox_max_size`                | int   | `32`    | Maximum width/height in pixels for checkboxes                                 |
| `generic_clickable_min_confidence` | float | `0.5`   | Minimum confidence for generic clickable elements                             |

### Contour options

Fine tuning for the `contour` strategy, in `[hints.contour]`. The defaults are
those of wl-kbptr. Most people never need to change them.

- **Faint outlines are missed:** lower the two edge thresholds.
- **Large things such as notifications are missed:** raise the two maximum
  sizes.

Sizes are in logical pixels, which are points on a Retina display. The edge
thresholds say how strong a change in brightness has to be, as a Sobel gradient
on a picture with 256 grays, at most 1530.

| Option                | Type  | Default | Description                                                                             |
| --------------------- | ----- | ------- | --------------------------------------------------------------------------------------- |
| `request_timeout_ms`  | int   | `2000`  | Time budget for one pass. A pass over budget returns no targets                         |
| `edge_low_threshold`  | int   | `70`    | Canny low threshold, which extends an edge. Must be at most the high value              |
| `edge_high_threshold` | int   | `220`   | Canny high threshold, which starts an edge. Lower finds fainter outlines                |
| `min_target_width`    | float | `7.0`   | Blobs this wide or narrower are noise                                                   |
| `min_target_height`   | float | `3.0`   | Blobs this tall or shorter are noise                                                    |
| `max_target_width`    | float | `650.0` | Blobs this wide or wider are layout containers                                          |
| `max_target_height`   | float | `160.0` | Blobs this tall or taller are layout containers                                         |
| `flat_line_height`    | float | `6.0`   | Nested strokes no taller than this are dropped (hamburger lines, underlines)            |
| `container_height`    | float | `50.0`  | A blob this tall holding button-sized children is a card and is dropped for them        |
| `same_center_slack`   | float | `8.0`   | A nested blob whose center is this close to its parent's duplicates the parent          |
| `square_icon_size`    | float | `40.0`  | A roughly square parent smaller than this keeps its box and drops its inner detail      |
| `square_icon_slack`   | float | `5.0`   | How far from square (width minus height) that parent may be                             |

## [grid]

Grid covers the screen with labeled cells. How to use it is under
[`neru grid`](cli.md#neru-grid).

```toml
[grid]
characters = "asdfghjkl"
capture_scope = "window"
```

### Grid options

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `true` | Turn grid on or off |
| `capture_scope` | string | `"screen"` | What the grid covers, see [Capture scope](#capture-scope) |
| `characters` | string | `"abcdefghijklmnpqrstuvwxyz"` | The letters labels are made of. Cannot be empty or have non-ASCII |
| `max_label_length` | int | `4` | Most letters in a label, 2 to 4. Fewer letters means larger cells |
| `row_labels` | string | `""` | Letters for the rows. Empty uses `characters` |
| `col_labels` | string | `""` | Letters for the columns. Empty uses `characters` |
| `sublayer_keys` | string | `"abcdefghijklmnpqrstuvwxyz"` | Keys for the small 3×3 grid inside a cell, the first 9 are used. Empty uses `characters`. Cannot have non-ASCII |
| `hide_unmatched` | bool | `true` | Hide cells that no longer match what you typed |
| `prewarm_enabled` | bool | `true` | Work out the grid when Neru starts, so it opens faster. macOS only |
| `enable_gc` | bool | `false` | Free memory now and then. Needs a daemon restart |
| `live_match_update` | bool | `true` | Does nothing. Neru always highlights cells as you type |

**Letters Neru accepts.** It refuses a file with an empty `characters`, or with
non-ASCII in `characters` or `sublayer_keys`. These load, with a warning from
`neru config validate`:

- a single letter, a repeat (`aA` counts), a space or a control character in
  `characters`, `row_labels` or `col_labels`
- non-ASCII in `row_labels` or `col_labels`

Neru then leaves the repeats out. With fewer than two different letters,
`characters` goes back to the default. Too few row or column labels give a
smaller grid. An empty `row_labels` or `col_labels` takes its letters from
`characters`, so the warning names that one. A repeat in `sublayer_keys` gives
no warning, and nine letters with a repeat leave one cell without a key.

### Grid UI

In `[grid.ui]`.

| Option                     | Type   | Default | Description                                                                                                                |
| -------------------------- | ------ | ------- | -------------------------------------------------------------------------------------------------------------------------- |
| `font_size`                | int    | `10`    | Largest label size in points. Labels shrink, at one size for the whole grid, to fit small cells, and never hide          |
| `font_family`              | string | `""`    | Font family. Accepts [generic aliases](#fonts), and empty means the platform's sans family |
| `border_width`             | int    | `1`     | Border width in pixels                                                                                                     |
| `background_color`         | color  | derived | Cell background                                                                                                            |
| `text_color`               | color  | derived | Label text                                                                                                                 |
| `matched_text_color`       | color  | derived | Typed prefix of a matched cell's label                                                                                    |
| `matched_background_color` | color  | derived | Matched cell background                                                                                                    |
| `matched_border_color`     | color  | derived | Matched cell border                                                                                                        |
| `border_color`             | color  | derived | Default cell border                                                                                                        |

### Grid default hotkeys

```toml
[grid.hotkeys]  # plus the shared defaults under Per-mode hotkeys
"`"         = "toggle-cursor-follow-selection"
"Space"     = "action reset"
"Backspace" = "action backspace"
```

### Grid per-app config

| Field           | Type   | Description                                           |
| --------------- | ------ | ----------------------------------------------------- |
| `bundle_id`     | string | App bundle ID                                         |
| `capture_scope` | string | `screen`, `window` or `focused_screen` for this app   |
| `hotkeys`       | map    | [per-app hotkey overrides](#per-app-hotkey-overrides) |

## [recursive_grid]

Recursive grid splits the screen into a few cells, then splits the one you pick
again. How to use it is under
[`neru recursive_grid`](cli.md#neru-recursive_grid).

```toml
[recursive_grid]
grid_cols = 2
grid_rows = 2
keys = "uijk" # one key per cell
```

### Recursive grid options

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `true` | Turn the mode on or off |
| `grid_cols` | int | `3` | Columns, at least 1. There have to be at least 2 cells |
| `grid_rows` | int | `3` | Rows, at least 1. There have to be at least 2 cells |
| `keys` | string | `"rtyfghvbn"` | One key for each cell, row by row. The number has to match |
| `capture_scope` | string | `"screen"` | What the first level covers, see [Capture scope](#capture-scope) |
| `max_depth` | int | `10` | Most levels, at least 1 |
| `min_size_width` | int | `1` | Smallest cell width, in points (scaled with the display on Windows and X11) |
| `min_size_height` | int | `1` | Smallest cell height, in points (scaled with the display on Windows and X11) |
| `layers` | array | `[]` | Another layout for some levels, see [Layers](#layers) |

#### Layers

Each level can have its own columns, rows and keys:

```toml
[recursive_grid]
layers = [
  { depth = 0, grid_cols = 2, grid_rows = 2, keys = "crtn" },
  { depth = 1, grid_cols = 3, grid_rows = 3, keys = "gcrhtnmwv" },
]
```

A level without an entry uses the settings above. An entry has to set all three,
under the same rules, or Neru refuses the file.

| Field       | Type   | Default  | Description                              |
| ----------- | ------ | -------- | ---------------------------------------- |
| `depth`     | int    | `0`      | Depth to override, counted from 0        |
| `grid_cols` | int    | required | Columns at this depth                    |
| `grid_rows` | int    | required | Rows at this depth                       |
| `keys`      | string | required | Selection keys, one per cell at this depth |

### Recursive grid animation

In `[recursive_grid.animation]`.

| Option        | Type | Default | Description                                                |
| ------------- | ---- | ------- | ---------------------------------------------------------- |
| `enabled`     | bool | `true`  | Native depth transitions on supported platforms            |
| `duration_ms` | int  | `50`    | Transition duration, in ms. 0 draws the next depth at once |

### Recursive grid UI

In `[recursive_grid.ui]`.

Labels get smaller as cells do, all at one size. They shrink so that a cell
stays at least `label_autohide_multiplier` times the font size, and disappear
below `min_font_size`. Set `min_font_size` to the same value as `font_size` to
keep one size. The preview of the next level's keys follows the same rule, with
its own size and multiplier.

| Option                                | Type   | Default | Description                                                                  |
| ------------------------------------- | ------ | ------- | ---------------------------------------------------------------------------- |
| `font_size`                           | int    | `10`    | Largest label size                                                           |
| `font_family`                         | string | `""`    | Font family. Accepts [generic aliases](#fonts), and empty means the platform's sans family |
| `line_width`                          | int    | `1`     | Grid line width                                                              |
| `line_color`                          | color  | derived | Grid line color                                                              |
| `secondary_line_color`                | color  | none    | Color of a second line beside each grid line. Black next to white shows on any background. Unset draws no second line |
| `highlight_color`                     | color  | derived | Selected cell highlight                                                      |
| `text_color`                          | color  | derived | Label text                                                                   |
| `label_background`                    | bool   | `false` | Background behind labels                                                     |
| `label_background_color`              | color  | derived | Label background                                                             |
| `label_background_padding_x`          | int    | `-1`    | Horizontal label padding, `-1` for automatic                                         |
| `label_background_padding_y`          | int    | `-1`    | Vertical label padding, `-1` for automatic                                           |
| `label_background_border_radius`      | int    | `-1`    | Label corner radius, `-1` for automatic                                              |
| `label_background_border_width`       | int    | `1`     | Label border width                                                           |
| `label_char`                          | string | `""`    | Override all cell labels with a single character, such as `·`. Empty uses the key |
| `min_font_size`                       | int    | `6`     | Smallest size a label or the sub-key preview shrinks to before it hides      |
| `label_autohide_multiplier`           | float  | `1.5`   | Shrink the label so each cell stays at least the font size times this, `0` turns it off      |
| `sub_key_preview`                     | bool   | `false` | Show a mini-grid of the next level's keys inside each cell                   |
| `sub_key_preview_font_size`           | int    | `8`     | Sub-key preview font size                                                    |
| `sub_key_preview_autohide_multiplier` | float  | `1.5`   | The same requirement for the preview, measured against one sub-cell          |
| `sub_key_preview_text_color`          | color  | derived | Sub-key preview text color                                                   |
| `sub_key_preview_label_char`          | string | `""`    | Override sub-key labels with a single character, such as `·`. Empty uses the key  |

### Recursive grid default hotkeys

```toml
[recursive_grid.hotkeys]  # plus the shared defaults under Per-mode hotkeys
"`"         = "toggle-cursor-follow-selection"
"Space"     = "action reset"
"Backspace" = "action backspace"
```

### Recursive grid per-app config

`[[recursive_grid.app_configs]]` takes `bundle_id`, `capture_scope` and
[`hotkeys`](#per-app-hotkey-overrides), as in [grid](#grid).

## [bisect]

Bisect cuts the screen in half with each key. How to use it is under
[`neru bisect`](cli.md#neru-bisect).

```toml
[bisect]
capture_scope = "window"
```

### Bisect options

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `true` | Turn the mode on or off |
| `capture_scope` | string | `"screen"` | What you start with, see [Capture scope](#capture-scope) |

### Bisect default hotkeys

The quadrant cells show whichever single-character keys are bound to the
quadrant cuts.

```toml
[bisect.hotkeys]  # plus the shared defaults under Per-mode hotkeys
"`"         = "toggle-cursor-follow-selection"
"h"         = "action bisect --direction=left"
"j"         = "action bisect --direction=down"
"k"         = "action bisect --direction=up"
"l"         = "action bisect --direction=right"
"y"         = "action bisect --direction=up_left"
"u"         = "action bisect --direction=up_right"
"b"         = "action bisect --direction=down_left"
"n"         = "action bisect --direction=down_right"
"Space"     = "action reset"
"Backspace" = "action backspace"
```

### Bisect animation

In `[bisect.animation]`.

| Option        | Type | Default | Description                                              |
| ------------- | ---- | ------- | -------------------------------------------------------- |
| `enabled`     | bool | `true`  | Native transition between cuts on supported platforms    |
| `duration_ms` | int  | `50`    | Transition duration, in ms. 0 draws the next cut at once |

### Bisect UI

`[bisect.ui]` takes the same options and defaults as
[`[recursive_grid.ui]`](#recursive-grid-ui). `label_char` sets the four quadrant
labels, and `label_autohide_multiplier` and `min_font_size` shrink and then hide
them. The `sub_key_preview*` options are accepted and do nothing.

### Bisect per-app config

`[[bisect.app_configs]]` takes `bundle_id`, `capture_scope` and
[`hotkeys`](#per-app-hotkey-overrides), as in [grid](#grid).

## [vim]

Vim mode puts a vim cursor in the text on screen. How to use it is under
[`neru vim`](cli.md#neru-vim).

```toml
[vim]
capture_scope = "screen"

[vim.ui]
cursor_color = "#FF8800AA"

[vim.keymaps.normal]
"<Space>j" = "<Plug>(jump)"

[vim.hotkeys]
"Ctrl+c" = "idle"
```

### Vim options

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `true` | Turn the mode on or off |
| `capture_scope` | string | `"window"` | What vim reads, see [Capture scope](#capture-scope) |

### Vim UI

In `[vim.ui]`.

| Option                    | Type   | Default | Description                                                                                                  |
| ------------------------- | ------ | ------- | ------------------------------------------------------------------------------------------------------------ |
| `font_size`               | int    | `13`    | Status bar and notice font size                                                                              |
| `font_family`             | string | `""`    | Status bar and notice font. Accepts [generic aliases](#fonts), and empty means a monospaced face             |
| `cursor_color`            | color  | derived | Bar down the cursor's left edge. The cursor's fill is this color at about a third of its alpha. Also the fill of the cursor's character in the lens |
| `selection_color`         | color  | derived | Fill of the visual selection                                                                                 |
| `match_color`             | color  | derived | Underline of each search match, and outline of the one under the cursor                                      |
| `container_color`         | color  | derived | Outline of the container the cursor is in, and at a third of its opacity of the block around it. A fully transparent color hides both |
| `status_background_color` | color  | derived | Background of the status bar                                                                                 |
| `status_text_color`       | color  | derived | Text of the status bar, and of the mode chip while vim waits on input                                        |

- Jump labels and the lens look like hint labels, with the font, colors, border
  and padding of [`[hints.ui]`](#hints-ui). The notice while vim waits has their
  colors, border and corners, in the font above.
- The mode name in the status bar is `theme.accent` in normal mode and
  `theme.accent_alt` in visual mode, with text in `theme.on_accent_alt`. While
  vim waits for a command, a jump, a motion or typing, it is an outline in the
  hint border color.

### Vim keymaps

`[vim.keymaps.normal]` and `[vim.keymaps.visual]` change what a key does inside
vim, like vim's `nnoremap` and `xnoremap`. Both start empty.

```toml
[vim.keymaps.normal]
"H" = "^"
"L" = "$"
"<Space>j" = "<Plug>(jump)"
"s" = "<Nop>"
"S" = "<Plug>(read-screen)<Plug>(jump)"

[vim.keymaps.visual]
"H" = "^"
```

**How to write a mapping**

- Both sides use vim's names, such as `"<Space>j"`, `"<C-j>"` or `"<CR>"`.
  Letter case counts, so `H` and `h` are different keys. Write `<lt>` for a
  literal `<`.
- On the right are vim's built-in keys, or vim mode's own commands as
  `<Plug>(name)`, from the table below.
- The right side is not mapped again. `"<Space>j" = "s"` runs vim's built-in
  `s`, which changes a character, and not the jump.
- You can put up to eight commands in a row, as `S` does above.
- `"<Nop>"` makes a key do nothing.

**How it behaves**

- Your mapping replaces the default one for that key.
- A key that also starts a longer mapping waits one second for the rest, then
  runs as typed.
- Mappings work in normal and visual mode. They do not work on the `:` line,
  after an operator such as `d`, after `f` or `r`, during an `s` jump, or while
  you type into the app after `i`.
- [`[vim.hotkeys]`](#vim-hotkeys) comes first. A key bound there never gets
  here.

**Escape.** `"<Esc>" = "<Nop>"` in `[vim.keymaps.normal]` stops `Escape` from
leaving vim mode. It still cancels what you started, and `:q` leaves. Neru
refuses any other mapping of it.

**What Neru refuses.** One bad mapping refuses the whole file:

- keys vim mode does not read, such as `<Del>` and `<S-Left>`
- a name vim does not know, such as `<M-j>`
- a `<Plug>` name that is not in the table
- the same keys written twice, such as `"<Space>j"` and `"<space>j"`

#### Vim mode's own commands

| Command                     | Mapped by default to | Does                                                              |
| --------------------------- | -------------------- | ----------------------------------------------------------------- |
| `<Plug>(jump)`              | `s`                  | Start a jump                                                      |
| `<Plug>(read-screen)`       | `<C-l>`              | Read the screen again                                             |
| `<Plug>(left-click)`        | `<CR>`, `gc`         | Click at the cursor. A count clicks that many times, up to three |
| `<Plug>(right-click)`       | `gr`                 | Right click at the cursor, with a count as above                 |
| `<Plug>(middle-click)`      | `gm`                 | Middle click at the cursor, with a count as above                |
| `<Plug>(move-mouse)`        | `gh`                 | Move the real cursor to the vim cursor                            |
| `<Plug>(scroll-line-down)`  | `<C-e>`              | Scroll the app down two lines                                     |
| `<Plug>(scroll-line-up)`    | `<C-y>`              | Scroll the app up two lines                                       |
| `<Plug>(scroll-half-down)`  | `<C-d>`              | Scroll the app down half the region read                          |
| `<Plug>(scroll-half-up)`    | `<C-u>`              | Scroll the app up half the region read                            |
| `<Plug>(scroll-page-down)`  | `<C-f>`              | Scroll the app down most of the region read                       |
| `<Plug>(scroll-page-up)`    | `<C-b>`              | Scroll the app up most of the region read                         |
| `<Plug>(scroll-left)`       | `zh`                 | Scroll the app left eight characters, or the count                |
| `<Plug>(scroll-right)`      | `zl`                 | Scroll the app right eight characters, or the count               |
| `<Plug>(scroll-half-left)`  | `zH`                 | Scroll the app left half the width read                           |
| `<Plug>(scroll-half-right)` | `zL`                 | Scroll the app right half the width read                          |
| `<Plug>(center-line)`       | `zz`                 | Scroll the app until the cursor's line is in the middle. `zz` runs vim's own `zz` first, so a count picks the line |
| `<Plug>(next-icon)`         | `]i`                 | Move to the next icon                                             |
| `<Plug>(prev-icon)`         | `[i`                 | Move to the previous icon                                         |

Visual mode maps `<CR>` to `gs`, the drag operator.

### Vim hotkeys

`[vim.hotkeys]` starts empty, because vim uses every key. A key you bind here
runs its step, and vim does not see it.

- **`Escape`** bound here no longer leaves visual mode either. To keep that and
  only stop it from leaving vim mode, map it to `<Nop>` in
  [`[vim.keymaps.normal]`](#vim-keymaps).
- **A sequence such as `"jk"`** takes over its first key, so `j` alone no longer
  moves.
- **While you type into the app**, these keys type as usual.

The rest works as in [Per-mode hotkeys](#per-mode-hotkeys).

### Vim per-app config

`[[vim.app_configs]]` takes `bundle_id`, `capture_scope` and
[`hotkeys`](#per-app-hotkey-overrides), as in [grid](#grid).

## [scroll]

How far each scroll key goes.

```toml
[scroll]
scroll_step = 80
invert_scroll = true
```

### Scroll options

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `scroll_step` | int | `50` | Pixels for one line, as with `j` and `k`. At least 1 |
| `scroll_step_half` | int | `500` | Pixels for half a page, as with `d` and `u`. At least 1 |
| `scroll_step_full` | int | `1000000` | Pixels for a jump to the top or bottom. At least 1 |
| `invert_scroll` | bool | `false` | Scroll the other way. For tools such as Mos that reverse Neru's scrolling |

Linux and Windows scroll in whole notches of the mouse wheel, at least one. A
notch counts as 120 px on Linux and 100 px on Windows. So a `scroll_step` of up
to 179 on Linux, or 149 on Windows, scrolls one notch.

### Scroll default hotkeys

```toml
[scroll.hotkeys]  # plus the shared defaults under Per-mode hotkeys
"k"       = "action scroll_up"
"j"       = "action scroll_down"
"h"       = "action scroll_left"
"l"       = "action scroll_right"
"gg"      = "action go_top"
"Shift+G" = "action go_bottom"
"u"       = "action page_up"
"PageUp"  = "action page_up"
"d"       = "action page_down"
"PageDown"= "action page_down"
```

### Scroll per-app config

| Field              | Type   | Description                                           |
| ------------------ | ------ | ----------------------------------------------------- |
| `bundle_id`        | string | App bundle ID                                         |
| `scroll_step`      | int    | `scroll_step` for this app                            |
| `scroll_step_half` | int    | `scroll_step_half` for this app                       |
| `scroll_step_full` | int    | `scroll_step_full` for this app                       |
| `hotkeys`          | map    | [per-app hotkey overrides](#per-app-hotkey-overrides) |

## [monitor_select]

Shows a label on each display. Type it, and the cursor moves there. Displays are
ordered from top to bottom, then from left to right.

```toml
[monitor_select]
enabled = true
characters = "asdf"
```

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `false` | Turn the mode on or off |
| `characters` | string | `"123456789"` | The characters used as labels, at least 2 |

### Monitor select UI

In `[monitor_select.ui]`.

| Option                 | Type   | Default | Description                                                                                  |
| ---------------------- | ------ | ------- | -------------------------------------------------------------------------------------------- |
| `font_size`            | int    | `96`    | Largest badge label size. It shrinks to fit the badge, which is capped at 80% of the monitor |
| `font_family`          | string | `""`    | Badge label font family. Accepts [generic aliases](#fonts), and empty means sans             |
| `subtitle_font_size`   | int    | `18`    | Largest monitor name size. It shrinks so a long name fits the badge                          |
| `subtitle_font_family` | string | `""`    | Subtitle font family. Accepts [generic aliases](#fonts), and empty uses the label's          |
| `border_radius`        | int    | `-1`    | Badge corner radius, `-1` for automatic                                                      |
| `padding_x`            | int    | `-1`    | Horizontal padding, `-1` for automatic                                                       |
| `padding_y`            | int    | `-1`    | Vertical padding, `-1` for automatic                                                         |
| `border_width`         | int    | `1`     | Badge border width                                                                           |
| `background_color`     | color  | derived | Badge fill color                                                                             |
| `text_color`           | color  | derived | Label text color                                                                             |
| `matched_text_color`   | color  | derived | Partially-typed label text color                                                             |
| `border_color`         | color  | derived | Badge border color                                                                           |
| `backdrop_color`       | color  | derived | Per-monitor overlay backdrop tint, black at 20% opacity in light and 40% in dark             |
| `subtitle_text_color`  | color  | derived | Subtitle text color                                                                          |

### Monitor select default hotkeys

`monitor_select` does not ship the shared defaults under
[Per-mode hotkeys](#per-mode-hotkeys), only this one:

```toml
[monitor_select.hotkeys]
"Escape" = "idle"
```

## [virtual_pointer]

How the pointer looks that Neru draws itself. You see it in two places: where a
mode points while the real cursor stays put, and on macOS in place of the cursor
after [`hide_cursor`](cli.md#action-names).

```toml
[virtual_pointer.ui]
char = "+"
font_size = 12
```

### Virtual pointer UI

| Option        | Type   | Default | Description                                                                                                                |
| ------------- | ------ | ------- | -------------------------------------------------------------------------------------------------------------------------- |
| `char`        | string | `"●"`   | Character to display, exactly one                                                                                          |
| `font_size`   | int    | `8`     | Font size in points                                                                                                        |
| `font_family` | string | `""`    | Font family. Accepts [generic aliases](#fonts), and empty means the platform's sans family |
| `text_color`  | color  | derived | Character color                                                                                                            |

## [mouse_action_indicator]

Draws a mark where a click lands, for screen shares and recordings. It works on
every system, though the animation can take slightly longer on one than on
another.

```toml
[mouse_action_indicator]
enabled = true
actions = ["left_click", "right_click"]

[mouse_action_indicator.ui]
shape = "square"
```

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `false` | Turn the mark on or off |
| `actions` | string[] | every click, press, release and toggle | The [mouse button actions](cli.md#action-names) that draw it |

### Mouse action indicator UI

| Option             | Type   | Default    | Description          |
| ------------------ | ------ | ---------- | -------------------- |
| `size`             | int    | `36`       | Diameter in points, at least 1 |
| `border_width`     | int    | `2`        | Border width         |
| `background_color` | color  | derived    | Fill color           |
| `border_color`     | color  | derived    | Stroke color         |
| `shape`            | string | `"circle"` | `circle` or `square` |

### Mouse action indicator animation

| Option          | Type   | Default      | Description                                    |
| --------------- | ------ | ------------ | ---------------------------------------------- |
| `duration_ms`   | int    | `260`        | Animation duration, in ms, at least 1          |
| `start_scale`   | float  | `0.55`       | Starting scale                                 |
| `end_scale`     | float  | `1.35`       | Ending scale                                   |
| `start_opacity` | float  | `0.85`       | Starting opacity, 0 to 1                       |
| `end_opacity`   | float  | `0.0`        | Ending opacity, 0 to 1                         |
| `easing`        | string | `"ease_out"` | `linear`, `ease_in`, `ease_out`, `ease_in_out` |

On macOS, the mark fades and does not grow while Reduce Motion is on in System
Settings.

## [mode_indicator]

A small label next to the cursor that names the open mode.

```toml
[mode_indicator.hints]
enabled = true
text = "H"
```

### Per-mode

Each of `scroll`, `hints`, `grid`, `recursive_grid`, `bisect`, `monitor_select`
and `vim` has its own `[mode_indicator.<mode>]` table.

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | on for `scroll` only | Show the label in this mode |
| `text` | string | the mode's name, such as `Recursive Grid` | What it says |
| `background_color` | color | derived | Background in this mode. Unset uses the one in `[mode_indicator.ui]` |
| `text_color` | color | derived | Text in this mode. Unset uses the one in `[mode_indicator.ui]` |
| `border_color` | color | derived | Border in this mode. Unset uses the one in `[mode_indicator.ui]` |

### Mode indicator UI

In `[mode_indicator.ui]`, for every mode.

| Option               | Type   | Default | Description                                                                                                                |
| -------------------- | ------ | ------- | -------------------------------------------------------------------------------------------------------------------------- |
| `font_size`          | int    | `10`    | Font size                                                                                                                  |
| `font_family`        | string | `""`    | Font family. Accepts [generic aliases](#fonts), and empty means the platform's sans family |
| `background_color`   | color  | derived | Background with alpha                                                                                                      |
| `text_color`         | color  | derived | Text color                                                                                                                 |
| `border_color`       | color  | derived | Border color                                                                                                               |
| `border_width`       | int    | `1`     | Border width                                                                                                               |
| `padding_x`          | int    | `-1`    | Horizontal padding, `-1` for automatic                                                                                             |
| `padding_y`          | int    | `-1`    | Vertical padding, `-1` for automatic                                                                                               |
| `border_radius`      | int    | `-1`    | Corner radius, `-1` for automatic                                                                                                  |
| `indicator_x_offset` | int    | `20`    | X offset from cursor, positive to the right                                                                                    |
| `indicator_y_offset` | int    | `20`    | Y offset from cursor, positive downward                                                                                     |

The label stays on the display the cursor is on.

## [sticky_modifiers]

Tap a modifier inside a mode, and Neru holds it for what you do next, such as a
Shift+click.

```toml
[sticky_modifiers]
tap_max_duration = 200
```

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `true` | Turn sticky modifiers on or off |
| `tap_max_duration` | int | `300` | Longest press that still counts as a tap, in ms. With `0` any press counts |

### Sticky modifiers UI

`[sticky_modifiers.ui]` takes the same options and defaults as
[`[mode_indicator.ui]`](#mode-indicator-ui), except that `indicator_x_offset` is
`-40`, left of the cursor.

On Linux it draws `❖⇧⌥⌃`. If you see boxes, set `font_family` to a font that has
them.

## [smooth_cursor]

Lets you follow the cursor with your eyes. It travels to its target, where it
would otherwise appear at once. Off by default.

```toml
[smooth_cursor]
move_mouse_enabled = true
max_duration = 150
```

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `move_mouse_enabled` | bool | `false` | Turn it on or off |
| `max_duration` | int | `200` | Longest time for one move, in ms |
| `duration_per_pixel` | float | `0.1` | Time for each point of distance, in ms. A longer way takes longer |
| `steps` | int | `10` | Steps in the animation, at least 1 |
| `relative_movement_duration` | int | `50` | Time for one `move_mouse_relative`, in ms, at least 10 |

The arrow keys use `move_mouse_relative`. Each press takes the same time, so a
larger step moves faster. A press during the animation adds to it, so no
distance is lost while you hold a key, also with [acceleration](#acceleration).

## [smooth_scroll]

Scrolls in small steps and not in one jump. Off by default.

```toml
[smooth_scroll]
enabled = true
```

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `false` | Turn it on or off |
| `max_duration` | int | `180` | Longest time for one scroll, in ms |
| `duration_per_pixel` | float | `1.0` | Time for each pixel of distance, in ms |
| `steps` | int | `20` | Steps in the animation, at least 1 |

- **Linux and Windows** animate in whole wheel notches, so a short scroll has
  nothing to animate. See Platform support for
  [Linux](platform-support.md#scrolling-moves-in-whole-notches-on-linux) and
  [Windows](platform-support.md#scrolling-moves-in-whole-notches-on-windows).
- **While you hold a key** with [`[held_repeat]`](#held_repeat), nothing is
  lost. Each repeat adds what the one before had not scrolled yet, to within a
  notch on Linux and Windows.
- **Another modifier** stops the scroll that is running, and the rest of it is
  dropped.

## [held_repeat]

What happens while you hold a key. Scrolling and moving between elements repeat,
and the cursor glides. Off by default.

```toml
[held_repeat]
enabled = true
accel_enabled = true
```

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `false` | Turn repeating and gliding on or off |
| `initial_delay_ms` | int | `50` | Wait before repeating starts, in ms. The first repeat comes one `interval_ms` later |
| `interval_ms` | int | `50` | Time between repeats, in ms, at least 1 |
| `accel_enabled` | bool | `false` | Glide faster the longer you hold |
| `accel_ramp_ms` | int | `500` | Time until full speed, in ms |
| `accel_max_multiplier` | float | `4.0` | Full speed, as a multiple of the normal one, 1 to 100 |
| `accel_targets` | string[] | `["move_mouse_relative"]` | What speeds up. Only `move_mouse_relative` is allowed |

**What repeats:** scroll and page actions, `move_cell` and `snap`. A repeat that
comes while the last one still runs is dropped, and nothing queues up. So a slow
binding repeats as fast as it can finish. A held `snap --direction` looks at the
screen again for each element.

### Glide

Hold a key whose only step is `move_mouse_relative`, such as an arrow, and the
cursor glides. A tap still moves one step.

- **Speed** is the length of the step for each `interval_ms`. 10 points every 50
  ms is 200 points a second. `--dx 30 --dy 40` is a step of 50 points.
- **Start and stop.** It starts at once, without `initial_delay_ms`, takes about
  120 ms to get up to speed, and stops when you let go.
- **Two keys** move diagonally, at the same speed. The larger step sets it, and
  opposite keys cancel. A second key bends the path over the same 120 ms.
- **Displays and clicks.** It crosses from one display to the next, and a click
  lands where the cursor is at that moment.

### Acceleration

With `accel_enabled = true`, a glide gets faster until `accel_ramp_ms`, when it
is `accel_max_multiplier` times as fast. With the defaults and a step of 10,
that is about 500 points a second after 250 ms, and 800 after 500 ms.

- Neru refuses an empty `accel_targets` while `accel_enabled = true`, and any
  other name in it.
- It needs `enabled = true` too. Without that it does nothing, and
  `neru config validate` warns.

## [systray]

The icon in the menu bar or the system tray.

```toml
[systray]
enabled = false
```

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `enabled` | bool | `true` | Show the icon |

Restart the daemon after a change. `neru config reload` is not enough. On
Windows, notifications need the icon, see
[Platform support](platform-support.md#notifications-need-the-tray-icon).

## [logging]

Neru logs to the console. For a problem you want to report, also write a file:

```toml
[logging]
log_level = "debug"
disable_file_logging = false
```

Where the file is, is under
[Log file locations](../guide/troubleshooting.md#log-file-locations).

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `log_level` | string | `"info"` | How much to log: `debug`, `info`, `warn` or `error` |
| `disable_file_logging` | bool | `true` | Set to `false` to also write a file, as JSON |
| `log_file` | string | `""` | Where to write it. Empty uses the usual place |
| `max_file_size` | int | `10` | Start a new file at this size, in MB |
| `max_backups` | int | `5` | How many old files to keep |
| `max_age` | int | `30` | How many days to keep them |

Restart the daemon after a change here. `neru config reload` is not enough.

| Level | What it adds |
| --- | --- |
| `error` | Something failed |
| `warn` | Something went wrong and Neru worked around it |
| `info` | Starting (with the path of the config), stopping, reloads, and modes that open and close |
| `debug` | Each key, how hints are made, drawing, and commands that arrive |

No level logs what you type, keys Neru types for you, the output of `exec`, or
the values in your config.
