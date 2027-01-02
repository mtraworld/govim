# CLI reference

Every `neru` command and flag. The same content ships as man pages
(`man neru`). To drive Neru from scripts, see [Scripting](../guide/scripting.md).

Start the daemon once with `neru launch`. Most other commands send it one request
and print the reply.

## I want to

| I want to | Run |
| --- | --- |
| Start Neru | [`neru launch`](#neru-launch) |
| Start Neru at every login | [`neru services install`](#neru-services) |
| Pause and resume Neru | [`neru stop`](#neru-stop), [`neru start`](#neru-start) |
| Open a mode | [`neru hints`](#neru-hints), [`neru grid`](#neru-grid) or [another mode](#navigation-modes) |
| See which flags a mode takes | [Mode flag reference](#mode-flag-reference) |
| Close the open mode | [`neru idle`](#neru-idle) |
| Click at the cursor | [`neru action left_click`](#neru-action-left_click-right_click-middle_click) |
| Move the cursor | [`neru action move_mouse`](#neru-action-move_mouse), [`neru action snap`](#neru-action-snap) |
| Scroll at the cursor | [`neru action scroll_down`](#neru-action-scroll_up-scroll_down-scroll_left-scroll_right) |
| Type keys into the app | [`neru action feed`](#neru-action-feed) |
| Run several steps in order | [`neru run`](#neru-run) |
| Know which mode is open | [`neru status`](#neru-status) |
| Follow what Neru does, as it happens | [`neru watch`](#neru-watch) |
| List what is on the screen | [`neru query`](#neru-query) |
| Find out why Neru does not work | [`neru doctor`](#neru-doctor) |
| Create, check or reload the config | [Configuration commands](#configuration-commands) |
| Change one option right now | [`neru config set`](#neru-config-set) |
| Find the name of a role | [`neru roles`](#neru-roles) |

## How every command works

In the command lines below, `<value>` is required, `[--flag]` is optional, `a|b`
is a choice, and `[<key>...]` can be repeated. Every command also takes `-h` or
`--help`.

These run without a daemon: `launch`, `doctor`, `roles`, `describe`, `schema`,
`agent-guide`, `services`, `docs`, `completion`, `config init` and
`config validate`.

A command that does nothing on your platform says so and exits non-zero. The
flags and actions this applies to are under
[Platform support per word](platform-support.md#platform-support-per-word).

### Global flags

| Flag        | Shorthand | Type   | Default | Description                                |
| ----------- | --------- | ------ | ------- | ------------------------------------------ |
| `--config`  | `-c`      | string | `""`    | The config file to use.                    |
| `--timeout` |           | int    | `10`    | Seconds to wait for the daemon's reply.    |

`--config` replaces the places Neru
[looks for the file](../guide/configuring.md#where-neru-looks-for-the-file).

`neru --version`, or `neru -v`, prints the version, git commit and build date.
It works on `neru` itself, not after a subcommand.

### Errors and exit status

Every command exits 0 on success and 1 on any failure. Errors go to stderr.

When the daemon refuses a request, the error line ends with its
[response code](ipc.md#response-codes), as in `(code: ERR_NOT_RUNNING)`. The exit
status is the same for every failure, so a script should read that code. An error
with no code comes from the CLI itself, such as when no daemon is running or a
flag is unknown.

With `--json`, a command prints one JSON object on stdout and nothing else there.

## Daemon lifecycle

### neru launch

```
neru launch [-c <path>] [--timeout <seconds>]
```

Start the daemon. It reads your keys, draws the overlays and answers the other
commands. It runs in the foreground until it quits. It takes only the
[global flags](#global-flags).

With a daemon already running, it prints `Neru is already running` and exits 0.

### neru stop

```
neru stop
```

Pause Neru. It closes the open mode, opens no other and draws nothing. The daemon
keeps running and keeps its socket open.

Until `neru start`, the mode commands, `action`, `run` and `macro` fail with
`ERR_NOT_RUNNING`. The commands that still work are in the
[IPC Commands table](ipc.md#commands).

Errors: `ERR_NOT_RUNNING` when Neru is already stopped.

### neru start

```
neru start
```

Resume after `neru stop`.

Errors: `ERR_ALREADY_RUNNING` when Neru is not stopped.

### neru idle

```
neru idle
```

Close the open mode. With no mode open, it does nothing. It takes no flags or
arguments, and refuses anything written after it.

### neru services

```
neru services install|uninstall|start|stop|restart
neru services status [--json]
```

Start Neru at login, and manage that service. If a package manager such as Nix,
Homebrew or home-manager manages the service, use that tool instead.

| Subcommand  | What it does |
| ----------- | ------------ |
| `install`   | Writes the service definition, enables it for login and starts it. |
| `uninstall` | Disables the service and removes the definition. |
| `stop`      | Stops the service and disables it, so it stays stopped across logins until `start`. |
| `start`     | Enables the service again and starts it. |
| `restart`   | Restarts the service. After `stop` it refuses, and says to run `start`. |
| `status`    | Prints whether the service is installed and running. |

| Flag     | Type | Default | Description |
| -------- | ---- | ------- | ----------- |
| `--json` | bool | `false` | `status` only. Print the answer as one JSON object. |

With no service installed, `start`, `stop` and `restart` fail and say to run
`install`. `status` reports it and does not fail. A failed `install` removes the
definition it wrote.

| Platform | What Neru installs |
| -------- | ------------------ |
| macOS    | A launchd plist in `~/Library/LaunchAgents` |
| Linux    | A [systemd user unit](../guide/linux.md#systemd-user-service) |
| Windows  | The Task Scheduler task `\Neru`, with a logon trigger |

- **macOS.** `install` refuses if a plist exists, so run `uninstall` first. `stop`
  runs `launchctl disable` and `bootout`, and `restart` runs
  `launchctl kickstart -k`. `status` reads the agent's launchd state, which is
  running, loaded but not running, or stopped. Where its output goes is under
  [Log file locations](../guide/troubleshooting.md#log-file-locations).
- **Windows.** The task runs `neru launch` as you, with an interactive token and
  without admin rights. It restarts on failure and has no time limit. `stop` works
  like `schtasks /Change /DISABLE` followed by `schtasks /End`. `status` reads the
  task state, which is running, ready, queued or stopped.
- **Linux and Windows.** Every subcommand but `status` refuses to touch a unit or
  task Neru did not write.

`neru services status --json` exits 0 whatever the service is doing. Every
key is stable.

| Key               | Type   | Description |
| ----------------- | ------ | ----------- |
| `supported`       | bool   | Whether this machine has the service manager Neru drives. `false` on Linux without systemd. |
| `installed`       | bool   | Whether the service is installed. |
| `running`         | bool   | Whether the daemon the service starts is running. |
| `starts_at_login` | bool   | Whether the service starts Neru at login. `neru services stop` turns it off. |
| `message`         | string | The line `neru services status` prints without `--json`. |
| `error`           | string | Why the state could not be read, empty when it was. When set, the booleans say nothing. |

## Navigation modes

Each of these opens a mode. The flags work the same typed after `neru`, in a
[hotkey binding](configuration.md#hotkeys), or over the [IPC socket](ipc.md).

| Mode | Use it to |
| --- | --- |
| [`neru hints`](#neru-hints) | Pick a button, link or field by its label |
| [`neru grid`](#neru-grid) | Pick any point by typing a cell's label |
| [`neru recursive_grid`](#neru-recursive_grid) | Pick any point by zooming in, one key at a time |
| [`neru bisect`](#neru-bisect) | Pick any point by cutting the screen in halves |
| [`neru scroll`](#neru-scroll) | Scroll with vim-style keys |
| [`neru vim`](#neru-vim) | Move over the text on screen with vim's keys |
| [`neru monitor_select`](#neru-monitor_select) | Jump to another display |
| [`neru mode`](#neru-mode) | Open a mode you declared yourself |

### neru hints

```
neru hints [flags]
```

Label what you can click in the focused window. Type a label to select it.

```bash
neru hints                                        # show the labels
neru hints --action left_click                    # click the one you type
neru hints --action left_click --repeat           # and show them again after it
neru hints --role button --text submit            # only buttons whose text has "submit"
neru hints --strategy vision                      # read the screen instead of asking the app
```

Which elements an app exposes depends on the app and the platform. See
[Platform support](platform-support.md#hints-depend-on-the-app). Where an app
exposes little, use the `vision` strategy. To list what hints would label without
the overlay, use [`neru query hints`](#neru-query).

#### Supplying your own targets

When no strategy finds what you need to click, another tool can supply the
targets. `--targets` takes JSON in the shape
[`neru query hints --json`](#neru-query) prints, and hints mode labels those
targets in place of a scan. From the command line, `--targets -` reads the JSON
from stdin.

```bash
neru query hints --json | jq '.hints |= map(select(.width > 20))' \
  | neru hints --targets - --action left_click
```

- Send at least one target. Each needs `x`, `y`, and a positive `width` and
  `height`, in the coordinates `move_mouse` takes.
- `role`, `title`, `description` and `value` are optional. Other keys, such as a
  query's `label`, are ignored.
- Hints show on one display. That is the active one, or the one with the most
  targets when none is centered on it. Targets on other displays are dropped.
- A target has no accessibility handle, so every action works at its
  coordinates, as it does on what the `vision` strategy finds.
- `--targets` refuses `--role`, `--text`, `--strategy`, `--capture-scope`,
  `--split-word` and `--repeat`. Filter the targets before sending them.
- A screen change or a monitor move exits hints mode, because Neru cannot scan
  the targets again.
- The [request size cap](ipc.md#request) holds several hundred targets.

### neru grid

```
neru grid [flags]
```

Cover the screen with a grid of labeled cells. Type a label, and a 3x3 subgrid
opens in that cell. Size, labels and appearance are under
[`[grid]`](configuration.md#grid).

```bash
neru grid --capture-scope window                  # only over the focused window
neru grid --action left_click --on-exit 'exec notify-send clicked'
```

[`move_cell`](#neru-action-move_cell) moves the open subgrid to a neighbouring
cell.

### neru recursive_grid

```
neru recursive_grid [flags]
```

Divide the screen into a few cells. Each key zooms into one, until you reach the
point. Depth and layout are under
[`[recursive_grid]`](configuration.md#recursive_grid).

```bash
neru recursive_grid --zoom-to-depth 3 --action left_click
```

- Backspace goes back one level. [`move_cell`](#neru-action-move_cell) moves
  sideways at the current depth.
- `--zoom-to-depth` zooms in at the cursor as the mode opens. It stops early at the
  minimum cell size or maximum depth.
- The CLI also accepts `neru recursive-grid`. Over IPC and in bindings the name
  is `recursive_grid` only.

### neru bisect

```
neru bisect [flags]
```

Cut the screen down by halves or quadrants until the cursor is on the target.
Each key keeps one part and moves the cursor to its center. The quadrant keys show
in the region's four cells.

```bash
neru bisect --capture-scope window                # start from the focused window
neru bisect --cursor-selection-mode hold          # move a pointer stand-in, not the cursor
```

Backspace undoes the last cut, and Space starts over. Keys and the default scope
are under [`[bisect]`](configuration.md#bisect), appearance under `[bisect.ui]`
and `[bisect.animation]`.

### neru scroll

```
neru scroll [flags]
```

Scroll at the cursor with vim-style keys. The keys are the
[`[scroll.hotkeys]` defaults](configuration.md#scroll) plus the
[keys every mode shares](configuration.md#per-mode-hotkeys). Step sizes are under
[`[scroll]`](configuration.md#scroll).

### neru monitor_select

```
neru monitor_select [flags]
```

Show a labeled panel on every other display. Type a label to move the cursor
there, or press `Escape` to cancel.

- The mode is off by default. Set `monitor_select.enabled = true` first, or it
  fails with `ERR_MODE_DISABLED`.
- With only one display, the command succeeds and opens nothing.
- Labels come from `monitor_select.characters`, default `123456789`.

### neru vim

```
neru vim [flags]
```

Read the text in the focused window, or the whole screen with
`--capture-scope screen`, and move a cursor over it with vim's keys. Motions,
counts, text objects, search, registers, macros and `.` work as in vim. The
scope and appearance are under [`[vim]`](configuration.md#vim).

Keys such as `s`, `gc` and `Ctrl+D` are mappings. Move them or turn them off under
[`[vim.keymaps]`](configuration.md#vim-keymaps).

#### Click and drag in vim mode

| Keys | Does |
| :--- | :--- |
| `Return`, `gc` | Left click the character under the cursor |
| `gr`, `gm` | Right click, or middle click |
| `gh`, `:movemouse` | Move the real cursor to the character, without a click |
| `gs` + motion, or `Return` in visual mode | Drag across the text so the app selects it, then leave |
| `:leftclick`, `:rightclick`, `:middleclick` + optional number | Click that many times, as in `:leftclick 2` |
| `:leftdown`, `:leftup`, `:rightdown`, `:rightup`, `:middledown`, `:middleup` | Press or release the button at the cursor |

- A count clicks that many times, up to three. So `2gc`, or `2` then `Return`,
  double clicks. `:leftclick` and the others click once by default.
- After a click, vim mode stays open and reads the screen again.
- `gh` is for a session opened with `--cursor-selection-mode hold`. The cursor
  glides when `smooth_cursor.move_mouse_enabled` is on, and motions after it leave
  the real cursor where it is.
- `gs` works on text that cannot be edited.
- A motion between `:leftdown` and `:leftup` drags. Leaving the mode releases a
  button still held.

#### Move in vim mode

| Keys | Does |
| :--- | :--- |
| `s` + characters + label | Jump to a place on the screen |
| `]i`, `[i` | Move to the next or the previous icon, with a count to skip |
| `Ctrl+W` + `h`, `j`, `k`, `l` | Move to the container left, below, above or right |
| `Ctrl+W` + `w`, `W` | Move to the next or the previous container |
| `zz` | Scroll the app until the cursor's line is in the middle of the region read |
| `Ctrl+D`, `Ctrl+U`, `Ctrl+F`, `Ctrl+B`, `Ctrl+E`, `Ctrl+Y` | Scroll the app up or down |
| `zh`, `zl`, `zH`, `zL` | Scroll the app left or right |
| `Ctrl+L` | Read the screen again, keeping registers, macros and the last search |
| `Escape` | Cancel what is pending, then leave |
| `Ctrl+C` | Cancel what is pending and stay |
| `:q` | Leave |

- **`j` and `k`** go to the character straight below or above, in any font. They do
  not count characters. A `Ctrl+V` block takes the characters between its corners
  on screen, so it shows as a rectangle. A gap between two words is one space, so
  `h` and `l` cross it in one step.
- **`s`** takes any number of characters to find. Then type a match's label to jump
  there, or `Return` for the nearest. `Backspace` takes back a character. A label is
  never the character after a match, so typing more of the text never jumps.
- **`Ctrl+W`** with `h`, `j`, `k` or `l` stays within the block the cursor is in
  until that block ends.
- **Scrolling** starts at once. The overlay stays up while the page moves, and the
  status bar says `reading…`. Vim mode reads the screen once the page stops, so a
  run of scrolls reads only the screen it ends on. `j` and `k` past the edge scroll
  too.
- **A key pressed before that read ends**, if it acts on the text, reads the screen
  first. When that read finds nothing, vim mode drops the key with a notice.
- **`zh` and `zl`** scroll eight characters, or the count with one. `zH` and `zL`
  scroll half the width read. `zz` with a count centers line n of the text read.
- **`Escape`** can be kept from leaving, see
  [`[vim.keymaps]`](configuration.md#vim-keymaps).

#### Edit and copy in vim mode

| Keys | Does |
| :--- | :--- |
| `i`, `a`, `I`, `A`, `o`, `O` | Click the app's caret into place, then type into the app until `Escape` |
| `c`, `d`, `x`, `r`, `J` and the rest | Select the text, then erase it or type over it |
| `y` + motion | Copy the text as read, without touching the app |
| `p`, `P` | Click into place and type the register's text |
| `u`, `Ctrl+R` | The app's own undo and redo |
| `.` | Repeat the last change |
| `ic`, `ac` | The container's text, or with the blank line after it, as in `yic` |
| `:s` | Replace, as in vim |
| `Tab`, `Shift+Tab` | On the `:` line, go through the commands that start with the name typed |

Vim mode makes each edit in the app under the cursor. It clicks the caret into
place, selects with Shift+Right and types, then reads the screen again.

- **Copying.** The copied text flashes and the status bar says how much. Vim mode
  never touches the clipboard.
- **`p` and `P`** leave out the `□` icons in a register.
- **Undo and redo** take a count, up to eight times.
- **`.`** repeats a change typed into the app with what was typed.
- **A count on `ic`** takes the block around the container. `yic` copies a card, and
  `y2ic` copies the column the card is in.
- **`:s`** highlights each place it would change while you type it, and the status
  bar counts them. The changes on one line take one click. Across lines, it waits
  for the screen to show each changed line before it clicks the next. When the
  screen does not show it within a second, it stops and says what it left in the
  status bar.
- **`Tab`** lists the commands in the status bar. After the last, the name you typed
  comes back.

#### What vim mode sees

yomi, built into Neru, reads the text on every platform. It finds each line's
script, so it reads Chinese, Japanese, Korean, Thai, Russian, Arabic and the
Indic scripts, among others, with no language to set. It also reads the
pronunciations in a dictionary, such as /ˈskedʒuːl/, and many Arabic words with
vowel signs, such as شكرًا.

**Icons.** Vim mode opens on one read of the screen's text. A second pass then
finds icons and pictures with no text, such as an icon-only button. It puts a `□`
where each one is, so `w`, `j` and `s` reach it and `Return` clicks it. The
status bar says `reading…` until it finishes. A yank leaves the `□` out. The
box beside the cursor shows the word under it as read.

**Containers.** Vim mode groups the words of a column, a sidebar or a card into a
container. It uses the gaps between words, the color behind them and the borders
between them, such as a card's edge or an input's outline. Each container is laid
out as a separate block, so `j`, `k`, `w` and search stay inside the one you are
reading. Vim mode outlines the container the cursor is in.

Containers nest. They are cut apart at the gaps that run all the way across the
screen, so a card sits in a column and the column in the page. The block around
the cursor's container has a fainter outline.

**Wide characters.** One such as 中 takes two columns. A character the app moves
over in one step, such as a Thai consonant with its vowel sign, is one character to
vim.

#### Limits of vim mode

- **Marks do not work.** Every scroll and edit reads the screen again, and a mark
  would point at other text. For the same reason a read of the screen ends visual
  mode, as when `j` past the last line scrolls the app.
- **Counts** in one command, such as both in `99d99j`, multiply to at most 9999.
  Vim mode drops a digit past that.
- **One command** changes at most 64 places and sends the app at most 2000 keys.
  That is a Shift+Right for each character it selects and a key for each it types.
- **Only text a key can type.** Vim mode types every edit key by key. It refuses an
  edit whose text has a character no key types, such as a letter outside ASCII, and
  the status bar says why.
- **No input method.** Typing into the app sends each key again, so an input
  method's composition does not work there.
- **Arabic and Hebrew** are read and moved over, but laid out left to right, so an
  edit in them selects the wrong text.
- **Text that cannot be edited.** `i` over it sends the keys to the app as
  shortcuts.
- **Titles and toolbars** are read as text too. An edit there, such as `A` on the
  title line, renames or types into them.
- **The app's selection** changes with a drag and with every edit.

### neru mode

```
neru mode <name> [flags]
```

Open a mode declared under [`[modes.<name>]`](configuration.md#modes). It
captures the keyboard, shows its indicator, and handles keys from its
`[modes.<name>.hotkeys]` table. `Escape` returns to idle unless the table
rebinds it.

The only flag is `--toggle`. An undeclared name is refused with
`ERR_INVALID_INPUT`. In a binding the step is `"mode <name>"`.

### Mode flag reference

A mode refuses a flag not listed for it. A repeated flag replaces its earlier
value unless its entry says it can be repeated. `--action` may be positional, as
in `hints left_click`.

- **`--action`** takes the mouse-button [action names](#action-names) or
  `move_mouse`, and in hints also `copy_text`.
- **`--on-exit`** steps form one [action sequence](#neru-run).
  `hints --action move_mouse --on-exit scroll` opens scroll mode on the hint you
  pick.
- **`--role`** takes the [`neru roles`](#neru-roles) vocabulary.
- **A flag left out** takes its config value. `--strategy` takes
  [`hints.strategy`](configuration.md#hints), and `--label-direction` takes
  `hints.label_direction`, see
  [Choosing a label direction](configuration.md#choosing-a-label-direction).
  `--cursor-selection-mode` defaults to `follow`.

<!-- BEGIN GENERATED MODE FLAGS: edit internal/domain/modecmd, then run `just genflagref` -->

| Mode | Flags it takes |
| ---- | ---- |
| [`hints`](#neru-hints) | [`--action`](#--action), [`--modifier`](#--modifier), [`--on-exit`](#--on-exit), [`--repeat`](#--repeat), [`--toggle`](#--toggle), [`--search`](#--search), [`--hide-on-empty-search`](#--hide-on-empty-search), [`--confirm-on-label`](#--confirm-on-label), [`--exit-on-unmatched`](#--exit-on-unmatched), [`--role`](#--role), [`--text`](#--text), [`--strategy`](#--strategy), [`--capture-scope`](#--capture-scope), [`--label-direction`](#--label-direction), [`--targets`](#--targets), [`--split-word`](#--split-word), [`--cursor-selection-mode`](#--cursor-selection-mode) |
| [`grid`](#neru-grid) | [`--action`](#--action), [`--modifier`](#--modifier), [`--on-exit`](#--on-exit), [`--repeat`](#--repeat), [`--toggle`](#--toggle), [`--capture-scope`](#--capture-scope), [`--no-subgrid`](#--no-subgrid), [`--cursor-selection-mode`](#--cursor-selection-mode) |
| [`recursive_grid`](#neru-recursive_grid) | [`--action`](#--action), [`--modifier`](#--modifier), [`--on-exit`](#--on-exit), [`--repeat`](#--repeat), [`--toggle`](#--toggle), [`--capture-scope`](#--capture-scope), [`--zoom-to-depth`](#--zoom-to-depth), [`--cursor-selection-mode`](#--cursor-selection-mode) |
| [`bisect`](#neru-bisect) | [`--toggle`](#--toggle), [`--capture-scope`](#--capture-scope), [`--cursor-selection-mode`](#--cursor-selection-mode) |
| [`scroll`](#neru-scroll) | [`--toggle`](#--toggle) |
| [`monitor_select`](#neru-monitor_select) | [`--toggle`](#--toggle) |
| [`mode`](#neru-mode) | [`--toggle`](#--toggle) |
| [`vim`](#neru-vim) | [`--toggle`](#--toggle), [`--capture-scope`](#--capture-scope), [`--cursor-selection-mode`](#--cursor-selection-mode) |

#### `--action`

Shorthand `-a`. Takes a value. Modes: `hints` · `grid` · `recursive_grid`.

Action to run on the selection: left_click, right_click, middle_click, left_mouse_down, left_mouse_up, right_mouse_down, right_mouse_up, middle_mouse_down, middle_mouse_up, left_mouse_toggle, right_mouse_toggle, middle_mouse_toggle, move_mouse. move_mouse only leaves the cursor there. Chain with commas, as in left_click,left_click. In hints, copy_text copies the hint's text instead, and takes no chain.

#### `--modifier`

Takes a value. Modes: `hints` · `grid` · `recursive_grid`.

Modifiers to hold during the action, comma-separated: cmd, super, meta, shift, alt, option, ctrl. Needs --action.

#### `--on-exit`

Takes a value, and can be repeated. Modes: `hints` · `grid` · `recursive_grid`.

Step to run after the action, written as in a hotkey binding. Repeat for more steps. Needs --action and refuses --repeat. Does not run if the mode is canceled. Exec steps see the selection as NERU_X, NERU_Y, NERU_MODE and NERU_ACTION.

#### `--repeat`

Shorthand `-r`. Takes no value. Modes: `hints` · `grid` · `recursive_grid`.

Reopen the mode after the action runs. Needs --action.

#### `--toggle`

Shorthand `-t`. Takes no value. Modes: `hints` · `grid` · `recursive_grid` · `bisect` · `scroll` · `monitor_select` · `mode` · `vim`.

Open the mode, or leave it if it is already open.

#### `--search`

Shorthand `-s`. Takes no value. Modes: `hints`.

Open with the hint search field showing.

#### `--hide-on-empty-search`

Takes no value. Modes: `hints`.

Hide every hint until the search has text. Needs --search.

#### `--confirm-on-label`

Takes no value. Modes: `hints`.

Confirm the search as soon as a label typed after the search text leaves one match, without Return.

#### `--exit-on-unmatched`

Takes no value. Modes: `hints`.

Exit when a key matches no hint.

#### `--role`

Takes a value, and can be repeated. Modes: `hints`.

Only hint these roles, comma-separated, such as button,link (see 'neru roles'). Repeat to add more.

#### `--text`

Takes a value, and can be repeated. Modes: `hints`.

Only hint elements whose text contains one of these, comma-separated and case-insensitive. Repeat to add more. The contour and segment strategies read no text, so nothing in the window matches there.

#### `--strategy`

Takes a value. Modes: `hints`.

How hints find elements: axtree (accessibility tree), vision (OCR), contour (shape detection) or segment (controls and labels from pixels). A comma-separated list cycles, moving to the next value each time the command runs while the mode is open, as in --strategy=axtree,vision. With --toggle, running the command on the last value leaves the mode instead of wrapping.

#### `--capture-scope`

Takes a value. Modes: `hints` · `grid` · `recursive_grid` · `bisect` · `vim`.

Region to work in: window (the focused window), screen (the whole screen the cursor is on) or focused_screen (the whole screen the focused window is on). A comma-separated list cycles, moving to the next value each time the command runs while the mode is open, as in --capture-scope=window,screen. With --toggle, running the command on the last value leaves the mode instead of wrapping.

#### `--label-direction`

Takes a value. Modes: `hints`.

Label order: normal (shorter labels first) or reverse (spread across the alphabet).

#### `--targets`

Takes a value. Modes: `hints`.

Label these targets instead of scanning, as JSON in the shape 'neru query hints --json' prints. Refuses the flags that decide what a scan collects, and --repeat.

#### `--split-word`

Takes no value. Modes: `hints`.

Hint each word of detected text separately. Needs the vision strategy.

#### `--no-subgrid`

Takes no value. Modes: `grid`.

Select a cell's center as soon as its label is typed, without opening the subgrid.

#### `--zoom-to-depth`

Takes a value. Modes: `recursive_grid`.

Open recursive grid already zoomed to this depth at the cursor.

#### `--cursor-selection-mode`

Takes a value. Modes: `hints` · `grid` · `recursive_grid` · `bisect` · `vim`.

Whether the real cursor follows the selection (follow) or stays put (hold).

<!-- END GENERATED MODE FLAGS -->

#### Cycling through a list

`--strategy` and `--capture-scope` take a list. Each press of the same hotkey then
moves to the next value:

- The value in use may come from the config.
- The list wraps, and falls back to its first entry if it does not name the
  value in use.
- With `--toggle`, a press while the mode is on the last entry closes it
  instead of wrapping. `hints --strategy axtree,contour --toggle` opens on
  `axtree`, steps to `contour`, then closes.
- Each value may appear once.
- Only one flag per command may take a list.
- `--split-word` refuses a `--strategy` list.

### What a mode command answers

A mode command succeeds once the daemon accepts it. That does not mean the mode
opened. For example, `--toggle` on the open mode leaves it, and `monitor_select`
with one display opens nothing. Both still succeed. To confirm a mode opened, read
`mode` from [`neru status --json`](#neru-status), or wait for the `mode_enter` line
of `neru watch --event mode_enter`.

| Error | When |
| --- | --- |
| `ERR_MODE_DISABLED` | The config sets `enabled = false` for the mode. Hints, grid, recursive_grid, bisect, monitor_select and vim have that option. |
| `ERR_NOT_RUNNING` | Neru is paused by `neru stop`. |
| `ERR_INVALID_INPUT` | The mode refuses a flag. The CLI refuses it before sending, with no code, and the daemon answers this one. |

## Actions

```
neru action <subcommand> [flags]
```

Do one thing with the mouse or keyboard, without opening a mode. A subcommand
refuses any flag not listed in its section.

```bash
neru action left_click                      # click where the cursor is
neru action move_mouse --center             # go to the middle of the screen
neru action scroll_down                     # scroll one step
```

### Targeting

With a mode open, an action that needs a point uses the mode's selection when there
is one. Otherwise it uses the cursor. Two flags choose for you:

| Flag          | Type | Default | Description                                                  |
| ------------- | ---- | ------- | ------------------------------------------------------------ |
| `--selection` | bool | `false` | Target the active mode selection.                            |
| `--bare`      | bool | `false` | Target the cursor position even when a mode selection exists. |

[`move_mouse`](#neru-action-move_mouse) with no flags needs a selection.

### Action names

These names work as a mode `--action`, in a hotkey binding, or after
`neru action`.

| Category | Names                                                                                             |
| -------- | ------------------------------------------------------------------------------------------------- |
| Click    | `left_click`, `right_click`, `middle_click`                                                        |
| Press    | `left_mouse_down`, `right_mouse_down`, `middle_mouse_down`                                          |
| Release  | `left_mouse_up`, `right_mouse_up`, `middle_mouse_up`                                                |
| Toggle   | `left_mouse_toggle`, `right_mouse_toggle`, `middle_mouse_toggle`                                    |
| Movement | `move_mouse`, `move_mouse_relative`, `move_monitor`, `snap`                                         |
| Scroll   | `scroll_up`, `scroll_down`, `scroll_left`, `scroll_right`, `page_up`, `page_down`, `go_top`, `go_bottom`, `scroll` |
| Mode     | `reset`, `backspace`, `move_cell`, `bisect`, `cycle_hint`, `refresh_hints`, `raise_hints`, `session_action`, `copy_text`, `search_hints`, `wait_for_mode_exit` |
| Cursor   | `save_cursor_pos`, `restore_cursor_pos`, `hide_cursor`, `show_cursor`                               |
| Keys     | `feed`                                                                                              |
| Timing   | `sleep`                                                                                            |

Three names have no `neru action` subcommand:

- **`search_hints`** opens the hint search field in hints mode. Bind it as
  `"action search_hints"` in a mode's `[hotkeys]`, or run it through `neru run` or
  `neru macro`. `search_hints --confirm-on-label` turns on the hints flag of the
  same name for that one search.
- **`scroll`** takes no flags. For one-shot scrolling use the directional names.
- **`sleep`** works in [sequences only](#action-sleep).

#### Which actions a mode's `--action` takes

- It accepts the click, press, release and toggle names, and `move_mouse`. A mode
  refuses every other name with `ERR_INVALID_INPUT`.
- Hints also accepts [`copy_text`](#neru-action-copy_text) alone, without a chain or
  `--modifier`.
- `move_mouse` leaves the cursor on the selection and presses nothing. So a mode
  refuses `--modifier` when every action in the chain is `move_mouse`. A chain with
  a button keeps it, as in `move_mouse,left_click --modifier cmd`.

### neru action left_click, right_click, middle_click

```
neru action left_click|right_click|middle_click
            [--modifier <mods>] [--selection] [--bare] [--state down|up] [--toggle]
```

Click a mouse button, or press or release it.

```bash
neru action left_click                # click
neru action left_click,left_click     # double-click
neru action left_click --modifier cmd # click with Cmd held
neru action left_click --toggle       # press and hold, run again to release
```

| Flag         | Type   | Default | Description                                                    |
| ------------ | ------ | ------- | -------------------------------------------------------------- |
| `--modifier` | string |         | Hold these modifiers during the click, comma-separated.        |
| `--state`    | string |         | `down` presses and holds, `up` releases. Without it, a full click. |
| `--toggle`   | bool   | `false` | Release the button if held, press and hold it otherwise.       |
| `--selection`, `--bare` | bool | `false` | See [Targeting](#targeting).                    |

- **Modifiers** are `primary`, `cmd`, `shift`, `alt` and `ctrl`. `super` and `meta`
  mean `cmd`, and `option` means `alt`.
- **Held buttons.** Neru releases them when it returns to idle, scrolls or clicks. A
  left click ends a left drag at its target. If Neru cannot release the button it is
  about to click, it skips the click and reports an error.
- **`--state` and `--toggle`** cannot be combined, and only these three subcommands
  accept them.
- **A comma chain** takes `--modifier`, `--selection` and `--bare` when every action
  in it does.

Neither a chain nor a mode `--action` takes `--state` or `--toggle`. Use the action
name instead:

| Instead of | Write |
| --- | --- |
| `<button>_click --state down` | `<button>_mouse_down` |
| `<button>_click --state up` | `<button>_mouse_up` |
| `<button>_click --toggle` | `<button>_mouse_toggle` |

### neru action move_mouse

```
neru action move_mouse [--x <px>] [--y <px>] [--center] [--window] [--selection] [--bare]
```

Move the cursor to an absolute position.

```bash
neru action move_mouse --x 400 --y 300
neru action move_mouse --window                   # middle of the focused window
neru action move_mouse --center --x 50 --y -30    # 50 right and 30 up of the middle
```

| Flag          | Type | Default | Description                                                     |
| ------------- | ---- | ------- | --------------------------------------------------------------- |
| `--x`, `--y`  | int  | `0`     | Coordinates in pixels, both required. With `--center` or `--window`, an optional offset. |
| `--center`    | bool | `false` | Target the center of the active screen.                         |
| `--window`    | bool | `false` | Target the center of the focused window.                        |
| `--selection`, `--bare` | bool | `false` | See [Targeting](#targeting).                       |

`--selection` cannot be combined with the other targets.

### neru action move_mouse_relative

```
neru action move_mouse_relative --dx <points> --dy <points>
```

Move the cursor by a distance from where it is.

```bash
neru action move_mouse_relative --dx 20 --dy 0    # 20 points right
```

| Flag   | Type | Default | Description                                  |
| ------ | ---- | ------- | -------------------------------------------- |
| `--dx` | int  |         | Required. Points to move. Positive moves right. |
| `--dy` | int  |         | Required. Points to move. Positive moves down.  |

The distance is in points, as macOS measures them. On a scaled Windows or X11
display a point is more than one pixel, so the cursor travels as far on every
platform. `move_mouse --x --y` stays in the platform's own pixels, offsets from
`--center` and `--window` included.

### neru action move_monitor

```
neru action move_monitor [--name <name>] [--previous]
```

Move the cursor to the next display.

```bash
neru action move_monitor                  # the next display
neru action move_monitor --name "DP-1"    # a display by name
```

| Flag         | Type   | Default | Description                                         |
| ------------ | ------ | ------- | --------------------------------------------------- |
| `--name`     | string |         | Target a display by name, in any letter case.       |
| `--previous` | bool   | `false` | Cycle to the previous display instead.              |

- `--name` and `--previous` cannot be combined.
- **Order.** Displays go top to bottom, then left to right, as in
  [`monitor_select`](configuration.md#monitor_select).
- **With a mode open,** its overlay follows the cursor. The next display is counted
  from the one the overlay is on.
- **Names.** [`neru query displays`](#neru-query) lists them, and each is unique. A
  display with no name is `monitor-N`, where N is its place in that list, counting
  from 1. Displays that share a name get a suffix. That is the device name on
  Windows, as in `Generic PnP Monitor (DISPLAY5)`, and a count elsewhere, as in
  `DELL U2720Q (2)`.

Errors: `ERR_ACTION_FAILED` with one display connected. An unknown name fails with
the list of available names.

### neru action snap

```
neru action snap [--direction <dir>] [--role <roles>] [--text <terms>]
                 [--strategy <name>] [--bare] [--json]
```

Move the cursor onto the nearest element hints would label, without drawing labels
or opening a mode. With `--direction`, move onto the next one that way. It prints
the cursor's new position and the element's role.

```bash
neru action snap                          # the nearest button, link or field
neru action snap --direction right        # the next one to the right
neru action snap --text save              # the nearest one whose text has "save"
```

| Flag          | Type   | Default | Description                                                        |
| ------------- | ------ | ------- | ------------------------------------------------------------------ |
| `--direction` | string |         | Step to the next element `left`, `right`, `up` or `down`.          |
| `--role`      | string |         | Only snap to these roles, comma-separated. Repeatable.             |
| `--text`      | string |         | Only snap to elements whose text contains one of these, comma-separated. Repeatable. |
| `--strategy`  | string |         | `axtree`, `vision`, `contour` or `segment`. One value, not a list. |
| `--bare`      | bool   | `false` | Ignore the mode's region and search the active screen from the cursor. |
| `--json`      | bool   | `false` | Print the answer as one JSON object.                               |

- `--role` takes roles as hints `--role` does.
- `--text` looks in an element's title, description and value.
- `--strategy` defaults to the one hints would use for the focused app.

#### Where snap looks

- **With no mode open,** it searches the active screen from the cursor.
- **In a mode that has not narrowed anything yet,** it searches the display the mode
  is on.
- **In a narrowed mode,** it searches that region from the selection. That is once
  grid has a subgrid open, recursive_grid has zoomed in or bisect has cut. The
  mode's selection moves with the cursor, as with `move_mouse`, and the mode stays
  open. The next click then aims at the element's exact point, not at wherever the
  system last reported the cursor.

The cursor goes to the center of the part of the element inside the region. It moves
the way `move_mouse` does under
[`[smooth_cursor]`](configuration.md#smooth_cursor). A [`select`](#neru-watch) event
with the action `snap` reports where.

#### Which element snap picks

**Without `--direction`**

- The element containing the starting point wins, the smallest first, so a button
  beats the row it sits in. Otherwise the nearest one wins.
- Vertical distance counts more than horizontal, so an element in the same row beats
  a slightly nearer one in the next row. The weight is the region's width over its
  height, kept between one and three.
- Running it again stays on the same element.
- An element that holds others, such as a row, a list or a web page's container, wins
  only when nothing smaller is in range. In a zoomed cell it covers, its center is the
  cell's center, where the selection already is.

**With `--direction`**

- It steps from the element under the cursor to the next one that way. An element
  counts only when its center lies past the current element's edge.
- An element around the cursor, such as the toolbar the button sits in, never
  counts. From an element that holds others, such as a toolbar's empty space, it
  steps from the cursor itself.
- It keeps to the same row or column over a nearer element beside it. The gap across
  the direction costs more than the gap along it, much more for left and right.
- Under [`[held_repeat]`](configuration.md#held_repeat) a held key keeps walking.

#### When snap fails

| Error | When |
| --- | --- |
| `ERR_ACTION_FAILED` | It found nothing. The cursor stays where it was. |
| `ERR_CHAIN_BAIL` | You left the mode, pressed a mode key or ran a cursor action such as `move_mouse_relative` in the mode while it scanned. |
| `ERR_NOT_SUPPORTED` | A mode is open, the strategy is `vision`, `contour` or `segment`, and a capture here would include Neru's overlay. `axtree` works everywhere. |

- **After finding nothing,** the rest of a binding still runs. In
  `["action snap", "action left_click"]` inside a grid mode the click goes to the
  grid's selection, so a grid keeps working when detection finds nothing. Write
  `action snap --bail-on-error` to stop instead, as
  [Failure policy](#failure-policy) describes.
- **`ERR_CHAIN_BAIL`** stops the binding, whether or not snap found anything, since
  you aimed the rest of it at a target you have left.
- **The overlay limit** is explained in
  [Platform support](platform-support.md#reading-the-screen-before-windows-10-version-2004).

#### What snap prints as JSON

`--json` prints the `action_snap` object of the [IPC schema](ipc.md#schemas).

```json
{"x":120,"y":120,"role":"ax:AXButton","source":"axtree","bounds":{"x":100,"y":100,"width":40,"height":40}}
```

### neru action scroll_up, scroll_down, scroll_left, scroll_right

```
neru action scroll_up|scroll_down|scroll_left|scroll_right
            [--modifier <mods>] [--steps <px>] [--selection] [--bare]
```

Scroll one step in a direction.

```bash
neru action scroll_down
neru action scroll_down --steps 300     # 300 pixels
neru action scroll_up --modifier ctrl   # zoom in
```

| Flag          | Type   | Default              | Description                                    |
| ------------- | ------ | -------------------- | ---------------------------------------------- |
| `--modifier`  | string |                      | Hold these modifiers during the scroll, comma-separated. |
| `--steps`     | int    | `scroll.scroll_step` | Scroll amount in pixels.                       |
| `--selection`, `--bare` | bool | `false`    | See [Targeting](#targeting).                   |

- **Modifiers** are the ones a
  [click](#neru-action-left_click-right_click-middle_click) takes. Most applications
  read a modified scroll as zoom. Backend support is in the
  [capability matrix](platform-support.md#capability-matrix).
- **In a binding,** the bound key's own modifiers are not added. So
  `"Ctrl+K" = "action scroll_up"` scrolls plain.

### neru action page_up, page_down, go_top, go_bottom

```
neru action page_up|page_down|go_top|go_bottom [--modifier <mods>] [--selection] [--bare]
```

Scroll by a page, or to the top or bottom. The flags are those of `scroll_up`,
without `--steps`.

| Action | Scrolls this many pixels |
| --- | --- |
| `page_up`, `page_down` | `scroll.scroll_step_half` |
| `go_top`, `go_bottom` | `scroll.scroll_step_full`, a million by default |

With `--modifier ctrl`, `go_top` and `go_bottom` send a million pixels of zoom.

### neru action feed

```
neru action feed [--mode] <key> [<key>...]
```

Send keystrokes to the focused application. Chords use `+`.

```bash
neru action feed Cmd+Shift+P
neru action feed h i return
neru action feed --mode a        # type "a" into the open Neru mode
```

| Flag     | Type | Default | Description                                                     |
| -------- | ---- | ------- | --------------------------------------------------------------- |
| `--mode` | bool | `false` | Route the keys through Neru's active mode instead of the OS.    |

| Keys | Names |
| --- | --- |
| Characters | `a` to `z`, `0` to `9`, and symbols such as `=`, `-`, `[`, `]` |
| Editing | `space`, `return`, `escape`, `tab`, `delete`, and `insert` on Linux and Windows |
| Movement | `left`, `right`, `up`, `down`, `pageup`, `pagedown`, `home`, `end` |
| Function keys | `f1` to `f20`, and `f21` to `f24` on Linux and Windows |
| Modifiers | `cmd` (also `win` or `super`), `shift`, `alt`, `ctrl`, and sided ones such as `LeftCmd` and `RightShift` |

On Linux and Windows a character is typed with your keyboard layout. See
[Platform support](platform-support.md#typing-with-action-feed-on-linux).

### neru action copy_text

```
neru action copy_text
```

Copy the text of the hint most recently selected to the clipboard. As the hints
mode's `--action`, it copies the hint you type without clicking it:

```toml
[hotkeys]
"Primary+Shift+Y" = "hints --action copy_text"

[hints.select_with]
"ctrl+alt" = ["action copy_text", "idle"]
```

It also works as a step in a
[`[hints.select_with]`](configuration.md#select-with-modifiers) entry, as above, or in
a binding's `--on-exit`. To use the text in a command, copy it first and read the
clipboard, as in `["action copy_text", 'exec say "$(pbpaste)"']`.

- **Which text.** It copies the hint's value, such as a field's contents. Without a
  value it copies the title, such as a button's or link's name, and then the
  description. For a hint found by reading the screen, with the `vision`, `contour` or
  `segment` strategy, it copies the text recognized there. See
  [Platform support](platform-support.md#copying-text-from-the-screen).
- **Passwords.** It never copies a password field's text.
- **Linux** needs a clipboard tool, listed in
  [Linux setup](../guide/linux.md#runtime-libraries).

| Error | When |
| --- | --- |
| `ERR_INVALID_INPUT` | No hint has been selected since a mode last opened. |
| `ERR_ACTION_FAILED` | The hint has no text. |
| `ERR_NOT_SUPPORTED` | Linux has no clipboard tool. The error names the tools. |

As the mode's `--action`, a copy that fails closes hints as canceled and runs no
`--on-exit`. With `--repeat`, Neru skips a hint with no text and keeps hints open.

### neru action move_cell

```
neru action move_cell --direction left|right|up|down [--count <n>]
```

Slide the active mode's selection to a neighbouring cell on the same layer.

```bash
neru action move_cell --direction right
```

| Flag          | Type   | Default | Description                                     |
| ------------- | ------ | ------- | ----------------------------------------------- |
| `--direction` | string |         | Required. `left`, `right`, `up` or `down`.      |
| `--count`     | int    | `1`     | Cells to move, at least 1.                      |

- **In recursive_grid,** the region moves at the current depth and crosses into the
  neighbouring parent at its edge. Once the grid has bottomed out at `max_depth` or
  `min_size_*`, the final cell moves.
- **In grid,** an open subgrid moves. Before a subgrid opens, nothing happens.
- **Hints, scroll and idle** ignore the action.
- **At the screen edge** movement stops, applying as many steps as fit.
- **Held keys** slide with [`[held_repeat]`](configuration.md#held_repeat) enabled. It
  is off by default.

### neru action bisect

```
neru action bisect --direction left|right|up|down|up_left|up_right|down_left|down_right [--count <n>]
```

Keep a half or a quadrant of the region in [bisect mode](#neru-bisect), and
move the cursor to its center. Outside bisect mode the action does nothing.

```bash
neru action bisect --direction up_left --count 2
```

| Flag          | Type   | Default | Description                                     |
| ------------- | ------ | ------- | ----------------------------------------------- |
| `--direction` | string |         | Required. One of the eight cuts. A hyphen may replace the underscore. |
| `--count`     | int    | `1`     | Repeat the cut as one press, at least 1.        |

- A cut on an axis already two pixels wide is refused. A count that would go
  below two pixels applies only the cuts that fit.
- One backspace undoes a whole counted press.
- A repeated cut reaches the outer slices only. `left --count 2` keeps the left
  quarter, and the quarter from 25% to 50% is `left` then `right`.

### neru action cycle_hint

```
neru action cycle_hint [--backward]
```

Move the hint selection without acting on it. Hints mode only.

| Flag         | Type | Default | Description                     |
| ------------ | ---- | ------- | ------------------------------- |
| `--backward` | bool | `false` | Cycle to the previous hint.     |

### neru action refresh_hints

```
neru action refresh_hints
```

Scan again and redraw the labels, with the flags the hints session was opened with.
Hints mode only.

```toml
[hints.hotkeys]
"Ctrl+R" = "action refresh_hints"
```

- It keeps the filters, the action, the `--on-exit` steps and the `--strategy` or
  `--capture-scope` value in use. Running the activation command again is different. That
  moves a cycle to its next value, or exits with `--toggle`.
- It refuses a session opened with `--targets`, since there is nothing to rescan.
- If the rescan finds nothing, hints mode exits and the command fails.

### neru action raise_hints

```
neru action raise_hints
```

Draw the labels that other labels cover on top, so you can read them. Hints mode
only. No key runs it by default.

```toml
[hints.hotkeys]
"Space" = "action raise_hints"
```

- Where several labels overlap, run it again to raise the next ones. If no label is
  covered, it does nothing.
- The labels keep their letters and positions, and the cursor does not move.
- Raised labels stay on top while you type. A rescan puts the labels back in their
  usual order.

### neru action session_action

```
neru action session_action
```

Run the action the hints session was opened with, at the selection. Hints mode only.
Use it as a step in a [`[hints.select_with]`](configuration.md#select-with-modifiers)
entry. The entry runs once the cursor is on the selected hint, so it can do what the
session does and then something more.

```toml
[hints.select_with]
ctrl = ["action session_action", "idle"]
```

- It holds the session's `--modifier` and any sticky modifiers.
- The mode stays open.
- In a session opened without `--action` it does nothing.

### neru action wait_for_mode_exit

```
neru action wait_for_mode_exit [--bail]
```

Hold a [sequence](#neru-run) until the current mode exits.

| Flag     | Type | Default | Description |
| -------- | ---- | ------- | ----------- |
| `--bail` | bool | `false` | Abort the chain with `ERR_CHAIN_BAIL` if the mode exits with no selection. |

Errors: `ERR_ACTION_FAILED` after five minutes, when it gives up.

### neru action reset, backspace

```
neru action reset
neru action backspace
```

`reset` clears the mode's input. `backspace` deletes hints or grid input,
closes a grid subgrid, or goes back a level in recursive_grid.

### neru action save_cursor_pos, restore_cursor_pos, hide_cursor, show_cursor

```
neru action save_cursor_pos [--slot <name>]
neru action restore_cursor_pos [--slot <name>]
neru action hide_cursor
neru action show_cursor
```

Save, restore, hide or show the cursor. `hide_cursor` and `show_cursor` are
macOS only, and Linux and Windows refuse them with `ERR_NOT_SUPPORTED`.

| Flag     | Type   | Default   | Description                              |
| -------- | ------ | --------- | ---------------------------------------- |
| `--slot` | string | `default` | Named slot to save into or restore from. |

#### Cursor slots

A slot holds one saved position. Give a macro a separate slot so it does not
overwrite the caller's saved position.

```toml
[macros]
peek = ["action save_cursor_pos --slot peek", "action move_mouse --x 0 --y 0",
        "action left_click", "action restore_cursor_pos --slot peek"]
```

- A slot name starts with a letter, then letters, digits, underscores and
  dashes.
- Restoring consumes the slot. A second restore succeeds and moves nothing.
- `neru status --json` reports occupied slots under `saved_cursor_slots`.

### action sleep

```
"action sleep <duration>"
```

Pause between the steps of a [sequence](../concepts/bindings.md#sequences), such as a
hotkey array or `neru run`.

```toml
[hotkeys]
"Return" = ["action left_click", "action sleep 500ms", "hints"]
```

- `<duration>` is seconds as a plain number (`0.2`), or takes a unit such as `ms`, `s`
  or `m`.
- There is no `neru action sleep`.
- `sleep` must be a separate step. Config validation refuses it in a comma chain such
  as `action left_click,sleep`.

## Sequences

### neru run

```
neru run [--stop-on-error] <step> [step...]
```

Run several steps in order in one call. Each step is written as in a hotkey binding:
an action, a mode, `exec <command>`, or `macro <name> [arg...]` from
[`[macros]`](configuration.md#macros).

```bash
neru run "action left_click" "action sleep 0.2" "action scroll_down"
neru run "action save_cursor_pos" "hints --action left_click" \
         "action wait_for_mode_exit --bail" "action restore_cursor_pos"
```

| Flag              | Type | Default | Description                                                              |
| ----------------- | ---- | ------- | ------------------------------------------------------------------------ |
| `--stop-on-error` | bool | `false` | End at the first failing step, as if every step carried `--bail-on-error`. |

The same executor runs hotkey arrays and `--on-exit`, so these rules hold there too:

- **Failing steps.** Neru reports a failing step and still runs the rest. To stop
  instead, see [Failure policy](#failure-policy).
- **Nesting.** A sequence may start another sequence, up to five levels deep. Neru
  refuses one nested deeper with `ERR_INVALID_INPUT` before any of its steps run. The
  sequence that started it counts that as one failed step.
- **`exec`.** Neru stops an `exec` command after 30 seconds.

A `neru run` with sleeps or `wait_for_mode_exit` can outlast the 10-second IPC timeout.
Raise it with `--timeout`, or bind the sequence to a hotkey, which runs with no caller
waiting.

| Error | When |
| --- | --- |
| `ERR_ACTION_FAILED` | A step failed. The error names the first failure. |
| `ERR_CHAIN_BAIL` | `action wait_for_mode_exit --bail` ended the sequence after a canceled mode. |
| `ERR_INVALID_INPUT` | A request over IPC has no steps left once the daemon drops the blank ones. The CLI refuses a blank step itself. |

#### Failure policy

End a step with `--bail-on-error` to stop the sequence if that step fails. It works in
hotkey arrays, `--on-exit` and `neru run`.

```toml
[hints.hotkeys]
"Shift+L" = ["action left_click --bail-on-error", "idle"]
```

- It must be the last word of the step. The daemon removes it before running the step.
- Text that only looks like the directive, as in
  `exec sh -c "echo --bail-on-error"`, passes through to the shell.
- A nested `run` or `macro` keeps its policy inside, and its failure
  counts as one failed step to the caller.
- The error names the step that stopped the sequence, and says whether later
  steps ran.

### neru macro

```
neru macro <name> [arg...]
```

Run a named sequence from [`[macros]`](configuration.md#macros), as a binding's
`macro <name>` step would.

```bash
neru macro say_it "hello there"
```

Arguments fill `$1`, `$2` and so on, and their count must match the highest
placeholder. Each shell argument passes through unchanged, so `"hello there"` needs no
extra quoting. Raise `--timeout` for long macros.

Errors: those of [`neru run`](#neru-run), and `ERR_INVALID_INPUT` for an unknown macro
or a wrong argument count.

## State and diagnostics

### neru status

```
neru status [--json]
```

Print whether Neru is running and which mode is open.

```bash
neru status
neru status --json | jq -r .mode
```

| Flag     | Type | Default | Description                          |
| -------- | ---- | ------- | ------------------------------------ |
| `--json` | bool | `false` | Print the state as one JSON object.  |

Without `--json` it prints these lines:

- `Status` is `running`, or `stopped` after `neru stop`.
- `Mode` is `idle`, `hints`, `grid`, `recursive_grid`, `bisect`, `scroll`,
  `monitor_select`, `vim`, or the name of the open
  [declared mode](configuration.md#modes).
- `Config`, `Platform` and the adapter profile.
- The runtime toggles, as `yes` or `no`. `Cursor follows selection` appears only while
  it has a value.

#### Status JSON keys

| Key                         | Type   | Description                                              |
| --------------------------- | ------ | -------------------------------------------------------- |
| `enabled`                   | bool   | `false` after `neru stop`, `true` after `neru start`.    |
| `mode`                      | string | The active mode, same values as `Mode`.                  |
| `vim_state`                 | string | What vim mode is doing. Only while `mode` is `vim`.      |
| `config`                    | string | Path of the config file in use, or `using default config` without one. |
| `hints_enabled`, `grid_enabled`, `recursive_grid_enabled`, `bisect_enabled` | bool | Whether each mode is enabled in the config. |
| `scroll_inverted`           | bool   | Set by [`toggle-scroll-invert`](#neru-toggle-scroll-invert). |
| `hidden_for_screen_share`   | bool   | `true` while [`toggle-screen-share`](#neru-toggle-screen-share) hides the overlay. |
| `cursor_follow_selection`   | bool or null | Set by [`toggle-cursor-follow-selection`](#neru-toggle-cursor-follow-selection). |
| `saved_cursor_slots`        | object | The occupied [cursor slots](#cursor-slots), each `{"x": …, "y": …}`. Empty when none are saved. |
| `sticky_modifiers`          | string | The sticky modifiers held, such as `cmd,shift`. Empty when none is. |
| `held_mouse_buttons`        | string | The mouse buttons Neru holds, such as `left,middle`. Empty when none is. |
| `capabilities`              | object | Per-subsystem support on this platform, as `neru doctor` reports it. |
| `profile`                   | object | Which adapter serves each subsystem, and whether it needs CGO. |

- **`vim_state`** is one of `normal`, `insert`, `replace`, `visual`, `visual_line`,
  `visual_block`, `command` or `jump`. It stays `normal` while an operator such as `d`
  waits for its motion.
- **`hidden_for_screen_share`** is always `false` on Linux, where nothing hides the
  overlay.
- **`cursor_follow_selection`** is `null` unless hints, grid, recursive_grid, bisect or
  vim is active. Test for `null` before reading it as a boolean.
- **`held_mouse_buttons`** lists the buttons in the order `left`, `right`, `middle`. It
  leaves out buttons you press on a real mouse.
- **Stable keys.** Every key except `capabilities` and `profile` is stable. Those two
  gain entries as subsystems are added, so read only the keys you need.

### neru watch

```
neru watch [--event <name>[,<name>...]]
```

Print the status, then one line of JSON for each thing Neru does, as it happens. It runs
until the daemon exits.

```bash
neru watch
neru watch --event mode_enter,mode_exit
```

```json
{"seq":0,"event":"snapshot","status":{"enabled":true,"mode":"idle"}}
{"seq":1,"event":"mode_enter","mode":"hints"}
{"seq":2,"event":"mode_exit","mode":"hints","reason":"completed"}
{"seq":3,"event":"config_reload","ok":false}
```

| Flag      | Type   | Default | Description |
| --------- | ------ | ------- | ----------- |
| `--event` | string | none    | Print only these events, comma-separated. Repeat to add more. Snapshots always print. |

The events are the ones [`[hooks]`](configuration.md#hooks) runs on, named without the
`on_` prefix. The hook `on_mode_enter` runs on the event `mode_enter`.

The `snapshot` line comes first, with `status` holding the object
[`neru status --json`](#neru-status) prints (shortened above). Every line after it is an
event, except when the reader falls behind. Then the daemon replaces the events it
missed with a fresh `snapshot` that has a `dropped` count. Treat each snapshot as the
whole state and each event as a change to it.

A snapshot leaves out which application is in front and whether Mission Control is open.
[`neru query app`](#neru-query-app) reports the application. Nothing but the two events
reports Mission Control.

#### Watch JSON keys

Every key is stable.

| Key         | Present on                     | Value                                                                 |
| ----------- | ------------------------------ | --------------------------------------------------------------------- |
| `seq`       | every line                     | Rises by one with each event.                                         |
| `event`     | every line                     | `snapshot`, or the event, such as `mode_enter`                        |
| `status`    | `snapshot`                     | The `neru status --json` object                                       |
| `mode`      | `mode_enter`, `mode_exit`, `vim_state_change`, `cursor_follow_selection`, `select` | The mode, named as `neru status` names it    |
| `vim_state` | `mode_enter` for vim, `vim_state_change` | Vim mode's state now, one of the values [`neru status`](#neru-status) lists |
| `cursor_follow_selection` | `mode_enter` for a mode that has it, `cursor_follow_selection` | Whether the cursor follows the selection now, `true` or `false` |
| `reason`    | `mode_exit`                    | `completed`, `switched` or `canceled`, as `NERU_REASON` has them      |
| `action`    | `select`, and `mode_exit` when `completed` | The action the selection ran, such as `left_click`        |
| `bundle_id` | `app_focus`                    | The application, as [`bundle_id`](configuration.md#app-identity-across-platforms-bundle_id) names it |
| `ok`        | `config_reload`                | `true` or `false`                                                     |
| `config_key` | `config_set`                  | The option set, such as `hints.ui.font_size`                          |
| `on`        | `scroll_invert`, `screen_share_hide` | The state switched to, as `scroll_inverted` and `hidden_for_screen_share` report it |
| `slot`      | `cursor_save`, `cursor_restore` | The [cursor slot](#cursor-slots)                                     |
| `x`, `y`    | `cursor_save`, `select`        | The position saved, or the point selected or snapped to               |
| `modifiers` | `sticky_modifiers`             | The set held now, as `sticky_modifiers` reports it                    |
| `held_mouse_buttons` | `held_mouse_buttons`  | The set held now, as `held_mouse_buttons` reports it                  |
| `monitor`   | `monitor_move`                 | The display moved to, as `move_monitor --name` takes it               |
| `dropped`   | a snapshot after missed events | How many events this snapshot replaces                                |

- **`seq`** on a snapshot is the `seq` of the last event it includes. With `--event`, it
  skips the events left out.
- **`vim_state`** reports only the last state when a key or mapping passes through
  several.
- **`reason`** is `switched` only when the next mode's `mode_enter` follows. A switch
  whose next mode fails to open, such as hints finding nothing to label, reports
  `canceled`.
- **`config_key`** is the option's name only. [`neru config dump`](#neru-config-dump)
  prints its value. `neru config set --no-reload` sends no event, and
  `neru config reset` sends `config_reload`.
- **`action`** is `snap` for a [snap](#neru-action-snap). It is absent when the selection
  ran none, such as for a binding with no `--action`.
- **`dropped`** counts only the events named with `--event`. The rest can never fill the
  reader's buffer.

#### Watch limits and errors

- The daemon disconnects a reader once a line has waited 5 seconds to send.
- At most 16 watches can be open at once.
- The command also runs while Neru is stopped, and exits 0 when the daemon exits.
- `--timeout` applies only to connecting. It does not limit the stream.

Errors: `ERR_INVALID_INPUT` for an unknown event name, `ERR_BUSY` when 16 watches are
open.

### neru query

```
neru query displays|cursor|window|app [--json]
neru query hints [--role ...] [--text ...] [--strategy ...] [--capture-scope ...] [--label-direction ...] [--split-word] [--json]
```

Print what the daemon sees right now.

| Command | Prints |
| --- | --- |
| [`neru query displays`](#neru-query-displays) | Every connected display |
| [`neru query cursor`](#neru-query-cursor) | Where the cursor is |
| [`neru query window`](#neru-query-window) | The focused window's position and size |
| [`neru query app`](#neru-query-app) | The focused application |
| [`neru query hints`](#neru-query-hints) | What hints mode would label |

| Flag     | Type | Default | Description |
| -------- | ---- | ------- | ----------- |
| `--json` | bool | `false` | Print the answer as one JSON object. |

Positions and sizes use the coordinates [`move_mouse`](#neru-action-move_mouse) takes,
with a global top-left origin and Y growing down. Every query but `query hints` works
while Neru is stopped. Every JSON key is stable.

Errors: `ERR_NOT_SUPPORTED` when the platform cannot answer the query, and
`ERR_ACTION_FAILED` when it tried and failed.

#### neru query displays

List every connected display, in the order the platform enumerates them.

```json
{"displays":[{"name":"Built-in Retina Display","x":0,"y":0,"width":1512,"height":982,"scale":1}]}
```

| Key                         | Type   | Description                                                      |
| --------------------------- | ------ | ---------------------------------------------------------------- |
| `name`                      | string | The name [`move_monitor --name`](#neru-action-move_monitor) takes, unique among the displays. |
| `x`, `y`, `width`, `height` | int    | The display's bounds.                                            |
| `scale`                     | number | Physical pixels per apparent unit.                               |

`scale` is the display's DPI scale on Windows and X11. It is `1` on macOS and Wayland,
whose bounds are already logical.

#### neru query cursor

Print the cursor position and the display holding it.

```json
{"x":812,"y":440,"display":"Built-in Retina Display","display_index":0}
```

| Key             | Type        | Description                                                       |
| --------------- | ----------- | ----------------------------------------------------------------- |
| `x`, `y`        | int         | The cursor position.                                              |
| `display`       | string or null | The display's name, as `query displays` lists it. `null` when no display holds the cursor. |
| `display_index` | int or null | The display's position in the `query displays` list.              |

Where Neru caches the position, as on Wayland, it refreshes it first. If the refresh
fails, the query fails with `ERR_ACTION_FAILED`.

#### neru query window

Print the focused window's bounds.

```json
{"x":0,"y":25,"width":1440,"height":875}
```

| Key                         | Type | Description             |
| --------------------------- | ---- | ----------------------- |
| `x`, `y`, `width`, `height` | int  | The window's bounds.    |

When no window has focus, such as when the desktop does, it prints
`No window has focus`, and with `--json` it prints `null`.

A Wayland compositor that exposes no window geometry fails it with `ERR_NOT_SUPPORTED`.
GNOME needs the
[Neru GNOME Shell extension](../guide/linux-desktops.md#gnome-wayland).

#### neru query app

Print the focused application. Run from a terminal, it reports the terminal, so give
yourself time to switch:

```bash
sleep 3; neru query app
```

```json
{"bundle_id":"com.apple.Safari"}
```

| Key         | Type   | Description |
| ----------- | ------ | ----------- |
| `bundle_id` | string | The exact string to write in [`[[app_configs]]`](configuration.md#app-identity-across-platforms-bundle_id). |

It is read from the same source per-app config matches against. GNOME needs the Neru
GNOME Shell extension here too.

#### neru query hints

List the elements hints mode would label in the focused window, without drawing the
overlay or opening the mode. Like `query app`, it reports the terminal when run from
one.

```bash
sleep 3; neru query hints
```

```json
{"hints":[{"label":"A","role":"ax:AXButton","title":"","description":"Back","value":"","source":"axtree","identifier":"back-button","focused":false,"x":100,"y":38,"width":44,"height":52}]}
```

It takes the `hints` flags that decide which elements it collects, and
`--label-direction`, which decides their labels. Each works as in the
[mode flag reference](#mode-flag-reference).

| Flag                | Type                | Default                 | Description |
| ------------------- | ------------------- | ----------------------- | ----------- |
| `--role`            | string, repeatable  | none                    | Only these roles. |
| `--text`            | string, repeatable  | none                    | Only elements whose text contains one of these. |
| `--strategy`        | string              | `hints.strategy`        | How to find elements. One value, not a list. |
| `--capture-scope`   | string              | `hints.capture_scope`   | Region `vision`, `contour` and `segment` scan. One value, not a list. |
| `--split-word`      | bool                | `false`                 | One element per word of detected text. Needs `vision`. |
| `--label-direction` | string              | `hints.label_direction` | Label order. |

`contour` and `segment` read no text, so with `--text` nothing in the window matches.

| Key                         | Type   | Description                                                     |
| --------------------------- | ------ | --------------------------------------------------------------- |
| `label`                     | string | The label `neru hints` with the same flags would draw on the element now. |
| `role`                      | string | The native role, spelled as `--role` takes it, such as `ax:AXButton`. |
| `title`, `description`, `value` | string | The element's text, empty when it has none. `--text` matches any of the three. |
| `source`                    | string | What found the element: `axtree`, `vision`, `contour` or `segment`, as `--strategy` names them. |
| `identifier`                | string | The ID the app's developer gave the element. Empty when the app set none. |
| `focused`                   | bool   | Whether the element has keyboard focus. |
| `x`, `y`, `width`, `height` | int    | The element's bounds.                                           |

- **`source`** decides how an action reaches the element. On an `axtree` element it can
  use the accessibility handle. On the others it acts at the coordinates.
- **`identifier`** is an `AXIdentifier`, a UI Automation `AutomationId` or an AT-SPI
  `AccessibleId`. It does not change with the element's text or language, so it is the
  steadiest way to find one element.
- **`identifier` and `focused`** come from the accessibility tree. An element with
  another `source` reports `""` and `false`.

Unlike the other queries, it fails with `ERR_NOT_RUNNING` while Neru is stopped, because
the `vision`, `contour` and `segment` strategies capture the screen. When one of those
scans fails, the query fails with its error. Hints mode would open on what else it found.

#### Select an element by its label

1. Run `neru query hints` with the flags you need, and read the label.
2. Start hints mode with exactly the same flags, plus `--action`.
3. Type the label into the mode with `neru action feed --mode`, one key per
   character, before the screen changes.

```sh
label=$(neru query hints --text Save --json | jq -r '.hints[0].label')
neru hints --text Save --action left_click
neru action feed --mode $(echo "$label" | fold -w1)
```

Neru assigns labels afresh on every scan, after the flags filter the elements. A label
stays valid only while the screen does not change, and only for `neru hints` given the
same `--role`, `--text`, `--strategy`, `--capture-scope`, `--split-word` and
`--label-direction`.

### neru doctor

```
neru doctor [--json | --report]
```

Check the config, the connection to the daemon, each component, and what this platform
supports. Run it first when something does not work.

```bash
neru doctor
neru doctor --report        # a summary to paste into a bug report
```

| Flag       | Type | Default | Description                                  |
| ---------- | ---- | ------- | -------------------------------------------- |
| `--json`   | bool | `false` | Print every check as one JSON object.        |
| `--report` | bool | `false` | Print a summary to paste into a bug report.  |

It exits non-zero in these cases:

- The config fails to load, or selects no role that applies here.
- The daemon reports an unhealthy component.
- No daemon is running. A daemon paused by `neru stop` still responds and does not fail
  the check.

What it prints:

- **Platform capabilities** come from the
  [capability matrix](platform-support.md#capability-matrix). With no daemon running, it
  prints the ones this platform declares. The daemon reports the live ones, which can
  differ on Linux by compositor.
- **`platform_support`** lists the options, actions and mode flags your config writes
  that do nothing on this platform, with the reason for each. These never fail the check.
  The full set is in
  [Platform support per word](platform-support.md#platform-support-per-word).
- **`Overlay backend`** names the renderer in use, with the daemon running. On Windows it
  tells DirectComposition + Direct2D from the GDI fallback and says why the fallback was
  taken.
- **A daemon that is still starting,** or waits for a permission in an alert, is reported
  as such.

#### Doctor report

`--report` prints a Markdown list with the Neru and OS versions, the displays, the checks
that fail and the options you changed.

- It shows the value of an option only when that is a number, a bool or one of Neru's own
  words.
- Hotkeys, macros, hooks and per-app tables show only how many are set.
- Display names are left out, and your home directory is written as `~`.
- The layout can change, so scripts should read `--json`.

#### Doctor JSON keys

| Key                | Type           | Description |
| ------------------ | -------------- | ----------- |
| `healthy`          | bool           | `false` exactly when the command exits non-zero. |
| `config`           | object         | The config file checked. |
| `clickable_roles`  | object         | How `hints.clickable_roles` resolves here. |
| `platform_support` | object or null | The settings that do nothing here. |
| `ipc_endpoint`     | object         | Where the daemon listens. |
| `daemon`           | object or null | The [`health`](ipc.md#commands) reply's data. `null` when the daemon does not answer. |

- **`config`** has `path`, empty for the built-in defaults, and `error`, which says why
  the file failed to load and is empty when it loaded.
- **`clickable_roles`** has four keys. `entries` counts the entries written, `native` the
  native roles they select, and `ignored` the entries for other platforms. `usable` is
  `false` when no role applies.
- **`platform_support`** has `inert`, a list of `{"written": …, "note": …}`, one for each
  setting. It is `null` when the config failed to load, or when Neru declares no platform
  support for this OS.
- **`ipc_endpoint`** has `path`, empty when Neru cannot determine it for this user, and
  `reachable`, which is whether the daemon answers there.

Every key is stable except the contents of `daemon`, which follow the `health` reply. The
object leaves out the declared capabilities printed while no daemon is running. The exit
status is the same with `--json` and `--report` as without.

## Configuration commands

Every option is in [Configuration](configuration.md).

### neru config init

```
neru config init [-f] [-c <path>]
```

Write a default config file.

| Flag       | Shorthand | Type   | Default | Description                 |
| ---------- | --------- | ------ | ------- | --------------------------- |
| `--force`  | `-f`      | bool   | `false` | Overwrite an existing file. |
| `--config` | `-c`      | string | `""`    | Write to this path.         |

### neru config validate

```
neru config validate [-c <path>]
```

Check a config file for syntax errors and invalid values, including the mode flags in
your bindings. With no config file it succeeds, but a missing `-c` path fails.

A setting that loads but will not take effect is a warning, and the command still
succeeds. Examples are `grid --search` and a clickable role this platform has no name
for. [Global hotkeys](configuration.md#global-hotkeys) lists which mistakes warn and
which refuse the file.

```
Configuration is valid, with warnings:

  hotkeys.Primary+Shift+G: grid does not accept --search

These settings load but will not take effect. Change each one as its line says.
```

### neru config reload

```
neru config reload
```

Reload the config from disk, and exit any open mode. Some settings, such as
`systray.enabled`, need a daemon restart.

### neru config set

```
neru config set [--no-reload] <key> <value>
```

Change one option on the running daemon. The change applies at once, exits any open mode,
and is saved to the [override file](../guide/configuring.md#how-the-layers-combine).

```bash
neru config set hints.strategy vision
neru config set hints.clickable_roles "button,link"
```

`<key>` is a dotted TOML path, such as `hints.strategy`. `neru config dump` prints the
whole configuration as nested JSON, where each path is a chain of keys.

| Flag          | Type | Default | Description                                                         |
| ------------- | ---- | ------- | ------------------------------------------------------------------- |
| `--no-reload` | bool | `false` | Skip hotkey re-registration and mode exit.                          |

With `--no-reload`, run `neru config reload` after the last of several dependent changes,
as shown in
[Configuring Neru](../guide/configuring.md#change-one-value-without-editing-the-file).

| Kind of value | Write |
| --- | --- |
| String | `"asdfghjkl"` |
| Integer, float | `14`, `0.5` |
| Boolean | `true` |
| Color | `"#FF0000AA"` or `{"light":"#000","dark":"#FFF"}` |
| Array | `"button,link"` or `'["button","link"]'` |
| One step, such as a hook | `'exec echo a,b'` |
| Several steps | `'["exec echo a,b", "idle"]'` |

Neru does not split a list of steps at commas, because a step can contain one.

The CLI checks the key and the value before it sends them, so a bad one fails with the
field's type and no response code.

Errors: `ERR_INVALID_INPUT` when the value would make the whole config invalid,
such as a grid size that no longer fits its keys. `ERR_ACTION_FAILED` when the
daemon cannot save the change.

### neru config reset

```
neru config reset [--no-reload] <key>
```

Undo `neru config set` for one key. It removes the key from the override file and reloads,
so the option goes back to your config file or the built-in default. To remove every
override at once, see
[How the layers combine](../guide/configuring.md#how-the-layers-combine).

| Flag          | Type | Default | Description |
| ------------- | ---- | ------- | ----------- |
| `--no-reload` | bool | `false` | Skip the reload. Run `neru config reload` after the last of several resets. |

Errors: `ERR_INVALID_INPUT` for an unknown key, `ERR_ACTION_FAILED` when the
override file cannot be changed or the reload fails.

### neru config dump

```
neru config dump
```

Print the configuration the daemon runs on as JSON, under the key names
`config.toml` uses. It is your file, its overrides and the defaults, merged.
The output matches the [config schema](configuration.md#editor-support).

## Runtime toggles

Each of these switches one thing on or off without changing your config.

```bash
neru toggle-scroll-invert               # flip it
neru toggle-scroll-invert --state on    # turn it on, whatever it was
```

| Flag      | Type   | Default  | Description |
| --------- | ------ | -------- | ----------- |
| `--state` | string | `toggle` | `on` or `off` sets the state whatever it was, and `toggle` flips it. |

- **How long they last.** `toggle-scroll-invert` and `toggle-screen-share` last until the
  daemon restarts or the config reloads, including after `neru config set`. They work
  while Neru is stopped. `toggle-cursor-follow-selection` lasts as long as the open mode.
- **In scripts,** use `on` or `off`, and read the result from `neru status --json`. The
  CLI prints the reply as a line of text. Over IPC the reply also has the new state in
  `data`, whose keys are in the [IPC Commands table](ipc.md#commands).

Errors: a `--state` value other than these three fails. The CLI refuses it
before sending, and the daemon returns `ERR_INVALID_INPUT`.

### neru toggle-scroll-invert

```
neru toggle-scroll-invert [--state on|off|toggle]
```

Invert the scroll direction, overriding `scroll.invert_scroll`. Also in the
systray menu. Reported as `scroll_inverted`.

### neru toggle-cursor-follow-selection

```
neru toggle-cursor-follow-selection [--state on|off|toggle]
```

Toggle whether the real cursor follows the selection in the open hints, grid,
recursive_grid, bisect or vim session. Reported as `cursor_follow_selection`.

Errors: `ERR_INVALID_INPUT` in any other mode, idle included, even with `--state`.

### neru toggle-screen-share

```
neru toggle-screen-share [--state on|off|toggle]
```

Hide overlays from screen sharing while keeping them visible on your screen.
`--state on` hides, matching `hidden_for_screen_share`.

- **macOS.** Neru uses the deprecated `NSWindow.sharingType` API, which newer versions
  limit:

  | macOS version  | Behavior                              |
  | -------------- | -------------------------------------- |
  | 14 and older   | Reliable                               |
  | 15.0 to 15.3   | Partially effective                    |
  | 15.4 and newer | Limited to ScreenCaptureKit-based apps |

- **Windows.** The limits are in
  [Platform support](platform-support.md#hiding-neru-from-a-screen-share-on-windows).
- **Linux.** The command fails with `ERR_NOT_SUPPORTED` and changes nothing.

## Utilities

### neru roles

```
neru roles [--explain] [--json] [-c <path>]
```

List the roles accepted by `hints.clickable_roles` and `neru hints --role`, and how each
resolves on this platform.

```bash
neru roles
neru roles --explain        # what your own config selects here
```

| Flag        | Type | Default | Description                                            |
| ----------- | ---- | ------- | ------------------------------------------------------ |
| `--explain` | bool | `false` | Resolve the loaded config entry by entry.              |
| `--json`    | bool | `false` | Print the answer as one JSON object.                   |

`--explain` shows each entry's native roles and which entries do not apply here.

A role is a semantic name such as `button`, or a native role with a prefix. Entries
prefixed for another platform are ignored, so one config serves several machines.

| Prefix   | Platform              | Example                    |
| -------- | --------------------- | -------------------------- |
| `ax:`    | macOS Accessibility   | `ax:AXDisclosureTriangle`  |
| `atspi:` | Linux AT-SPI          | `atspi:page tab list`      |
| `uia:`   | Windows UI Automation | `uia:Custom`               |

#### Roles JSON keys

Every key is stable. With `--json`:

| Key          | Type   | Description |
| ------------ | ------ | ----------- |
| `platform`   | string | The OS the roles resolve on: `darwin`, `linux` or `windows`. |
| `vocabulary` | string | The native vocabulary here: `ax`, `atspi` or `uia`. Empty with no accessibility backend. |
| `roles`      | array  | One object per semantic role. |

Each object in `roles` has these:

- `semantic` is the role's name.
- `native` lists its native roles here.
- `subrole` is `true` when macOS reports those names as an element's subrole.

With `--explain --json`:

| Key        | Type   | Description |
| ---------- | ------ | ----------- |
| `platform` | string | As above. |
| `config`   | string | Path of the config file resolved, empty for the built-in defaults. |
| `entries`  | array  | One object per `hints.clickable_roles` entry, in order. |
| `native`   | array  | Every native role the entries select, once each. |

Each object in `entries` has these:

- `entry` is the entry as written.
- `vocabulary` is its prefix, empty for a semantic name.
- `native` lists the native roles it adds here.
- `ignored` says why it adds none, and is empty when it applies.

### neru describe

```
neru describe [--json]
```

List every mode, mode flag, action, config option, event and hook variable this build
reads, with the platforms each one does something on. It describes the binary, so it
needs no daemon and no config.

```bash
neru describe --json | jq -r '.actions[] | select(.here) | .name'
```

| Flag     | Type | Default | Description                    |
| -------- | ---- | ------- | ------------------------------ |
| `--json` | bool | `false` | Print the whole description as one JSON object. |

Without `--json` it prints the counts and each word that does nothing on this platform,
with the reason.

#### Describe JSON keys

`describe` in the [IPC schema](ipc.md#schemas) defines this object. The IPC command
`describe` returns the same one.

| Key          | Type    | Description |
| ------------ | ------- | ----------- |
| `version`    | string  | The build's version, as `neru --version` prints it. |
| `protocol`   | integer | The IPC protocol version of this build. |
| `platform`   | string  | `darwin`, `linux` or `windows`, empty on a build Neru declares nothing about. |
| `modes`      | array   | Every built-in mode, named as `neru status` and `NERU_MODE` name it. |
| `mode_flags` | array   | One object per [mode flag](#mode-flag-reference). |
| `actions`    | array   | One object per [action name](#action-names). |
| `options`    | array   | One object per config key, as its full TOML path. |
| `events`     | array   | One object per event, as [`neru watch`](#neru-watch) names it. |
| `variables`  | array   | One object per hook variable, with its `name` and the `value` it holds. |

- **`modes`** leaves out the modes you declared. Those are in the config.
- **`mode_flags`** has `name`, `short`, `shape` (`presence`, `value` or `list`), the
  `modes` that take it, and `usage`.
- **`actions`** has `modes`, the modes whose `--action` can run it. It is empty for an
  action that runs only on its own.
- **`options`** leaves out types and defaults. Those are in
  [`neru schema config`](#neru-schema).
- **`events`** has the `hook` that runs on it, a `description`, and the `variables` its
  hook sees.

Every object in `mode_flags`, `actions`, `options` and `events` also has these
keys:

- `platforms` lists the platforms it does something on.
- `here` says whether it does something on this machine.
- `note` says why `platforms` is short, and is empty when it is not.

`mode_flags` and `options` also have `values`, listing each value that works
on fewer platforms than the word itself. The text of `usage`, `description`,
`value` and `note` may change in any release.

### neru schema

```
neru schema ipc|config
```

Print the [IPC schema](ipc.md#schemas) (`ipc`) or the
[config schema](configuration.md#editor-support) (`config`) of this build,
the same file the repository publishes for its version. It needs no daemon and
fetches nothing.

### neru agent-guide

```
neru agent-guide
```

Print a short guide for an AI agent or a program that drives Neru. It says how to learn
what this build accepts, read its state, drive it and change its config, and the rules a
tool built on it follows. It names this build's version, protocol and docs, so an agent
can read it instead of docs for another release. It needs no daemon.

### neru completion

```
neru completion bash|zsh|fish|powershell
```

Print a completion script for the shell. Where to put it is in
[Shell completions](../guide/install-other.md#shell-completions). It needs no
daemon.

### neru docs

```
neru docs config|cli
```

Open the configuration reference (`config`, or its alias `configuration`) or
this page (`cli`) with the desktop's default handler. URLs point at the tag of
the installed version, or `main` for development builds.
