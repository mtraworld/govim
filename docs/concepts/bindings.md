# How bindings work

A binding is one line in `config.toml`, with a key on the left and what Neru does
on the right. This page builds one up in four steps. After that it covers
everything you can put on the right, and which binding answers when two use the
same key.

Key names, modifiers and the default tables are in the
[configuration reference](../reference/configuration.md#hotkeys).

## Build one up

### One key opens a mode

```toml
[hotkeys]
"Primary+Shift+Space" = "hints"
```

Press the key and the labels appear. Type one, and the cursor moves there. macOS
and Windows have this binding from the start. On Linux you add it yourself.

The right side is what you would type after `neru` in a terminal. So
`neru hints` does the same, and you can try a command there before you bind it.

### One key does more

A command takes flags, and a key can run several commands in order. Write them as
an array:

```toml
[hotkeys]
"Primary+Shift+Space" = [
    "action save_cursor_pos",
    "hints --action left_click --on-exit 'action restore_cursor_pos'",
]
```

Now Neru saves where the cursor is and shows the labels. When you type one, it
clicks there and puts the cursor back. Each entry is a [step](#what-a-step-can-be),
and the whole array is a [sequence](#sequences).

### A key for one mode

A key under `[hints.hotkeys]` works only while the labels show. This one looks
for things to click again, for when the page has changed:

```toml
[hints.hotkeys]
"Ctrl+R" = "action refresh_hints"
```

Each mode has a table like this, and comes with keys of its own, such as `Escape`
to leave. In your browser, `Ctrl+R` still does what it always did, until you open
hints.

### A different key in one app

Visual Studio Code uses `Primary+Shift+Space` itself. To leave the key to that app,
turn the binding off there:

```toml
[[app_configs]]
bundle_id = "com.microsoft.VSCode"
hotkeys = { "Primary+Shift+Space" = "__disabled__" }
```

`bundle_id` names the app, and each system names apps in its own way. This is the
name on macOS. To find yours, run `sleep 3; neru query app` and switch to the app before the three
seconds are up.

## Where bindings live

The example used three tables. There is a fourth for keys that differ per app
inside a mode:

| Table                                       | Answers keys                                                                     |
| ------------------------------------------- | -------------------------------------------------------------------------------- |
| `[hotkeys]`                                 | While idle. Inside a mode, for Ctrl/Alt/Cmd chords and F1 to F24 the mode does not bind itself |
| `[<mode>.hotkeys]`                          | While that mode is open                                                          |
| `[[app_configs]]`, `[[<mode>.app_configs]]` | While the named app is focused, merged over the table they override              |

Mode tables also accept multi-key sequences such as `gg`, with 500 ms allowed
between keys.

## What a step can be

A binding's value is one step, or an array of steps. Each step is one of:

- a mode command, such as `hints` or `grid --toggle`
- `idle`, which leaves the current mode
- `action <name>`, from the [action names](../reference/cli.md#action-names)
- `macro <name> [args...]`, from
  [`[macros]`](../reference/configuration.md#macros)
- `mode <name>`, for a mode declared under
  [`[modes]`](../reference/configuration.md#modes)
- a `config` command such as `config set`, as on the
  [command line](../reference/cli.md#configuration-commands)
- a runtime toggle: `toggle-cursor-follow-selection`, `toggle-scroll-invert`
  or `toggle-screen-share`
- `run <step>...`, a nested sequence
- `exec <command>`, which runs a shell command through
  [`general.shell`](../reference/configuration.md#general), such as
  `"Primary+T" = "exec open -a Terminal"`. The next step waits for the shell to
  exit. After 30 seconds Neru kills the shell, and the step fails. Neru discards
  what the command prints. On macOS and Linux, end the command with `&` to leave
  it running in the background.

Apart from `exec`, each step is the command you would type after `neru` in a
shell, with the same flags, so you can try a binding from a terminal first.

## Sequences

An array of steps is a sequence:

```toml
[hotkeys]
"Primary+Shift+D" = ["hints", "exec echo 'hints activated'"]
"PageUp"          = ["action go_top", "action page_down"]
```

A hotkey binding, a
[macro](../reference/configuration.md#macros), a mode's `--on-exit` steps, a
[hook](../reference/configuration.md#hooks) and
[`neru run`](../reference/cli.md#neru-run) all run sequences the same way.

- Neru logs a failed step and runs the next one.
- End a step with `--bail-on-error`, as its last word, to stop the sequence
  there if that step fails. See
  [Failure policy](../reference/cli.md#failure-policy).
- `action wait_for_mode_exit` pauses until the current mode exits. With
  `--bail`, the sequence stops if the mode was canceled, such as with
  `Escape`.
- A sequence can start another, through `run` or a macro. The nested one
  counts as one step to its caller. The depth limit is under
  [`neru run`](../reference/cli.md#neru-run).

## Per-app overrides

An `app_configs` entry changes bindings while one app has focus.
`[[app_configs]]` overrides `[hotkeys]`, and `[[hints.app_configs]]` overrides
`[hints.hotkeys]`, and so on for each mode. The syntax is in
[Per-app hotkey overrides](../reference/configuration.md#per-app-hotkey-overrides).

The entry's keys are added to the base table and win over it, and
`"__disabled__"` removes one. Unlike `[hotkeys]` over the defaults, an empty
entry clears nothing, and a new key for a mode keeps its old one.

`bundle_id` means a different thing on each platform. See
[App identity](../reference/configuration.md#app-identity-across-platforms-bundle_id).

## Mistakes are caught at load

Neru checks all bindings and macros when the config loads. A mistyped command,
action name, macro name or mode flag fails `neru config validate`, so you find
out before you press the key.

| In a binding                                                                            | Result                                             |
| --------------------------------------------------------------------------------------- | -------------------------------------------------- |
| A flag no mode has (`hints --serach`), or a value no flag takes (`--strategy=nonsense`) | Refused. `neru launch` shows the error and exits, and `neru config reload` keeps the previous config |
| A flag the named mode does not accept (`grid --search`)                                 | Loads, and `neru config validate` warns            |
| A flag whose partner is missing (`hints --repeat` with no `--action`)                   | Loads, and `neru config validate` warns            |

A key whose binding loaded with a warning refuses that step when pressed, with
the same message the CLI gives.

These are checked only when the step runs:

- the flags of an `action` step, such as `action left_click --bial-on-error`
- the arguments of `config` and `toggle-*` steps
- the flags of steps nested in a `run` or `--on-exit`, and of macro steps with a
  `$1` placeholder

## Which binding wins

Most of the time you do not need this. It matters when the same key is in two
tables, or when a key you bound does nothing inside a mode.

While idle, Neru uses `[hotkeys]`, merged with the focused app's
`[[app_configs]]` entry.

Inside a mode, Neru checks in this order:

1. A sticky modifier tap.
2. The mode's table, `[<mode>.hotkeys]` merged with `[[<mode>.app_configs]]`.
3. For a Ctrl, Alt or Cmd chord, or F1 to F24 with or without Shift, `[hotkeys]`.
4. For `Escape` with modifiers held, such as `Shift+Escape` after `Shift+I`,
   the binding for `Escape`. With `passthrough_unbounded_keys` on, an unbound
   Ctrl, Alt or Cmd chord goes to the app before this step.
5. The mode's own keys, such as hint labels or grid keys.

So a mode binding beats a global binding for the same chord. For example,
`"Cmd+Shift+F" = "recursive_grid"` in `[hints.hotkeys]` replaces a global
`"Cmd+Shift+F" = "hints"` while hints are open.

The fallback to `[hotkeys]` lets a global
`"Super+;" = "recursive_grid --toggle"` also close the mode from inside it.
So does a global `"F13" = "hints --toggle"`, since a function key types
nothing. Other bare keys and Shift-only chords never fall back, because they
are labels and grid keys. In a mode table, `"__disabled__"` gives the chord
back to the global binding and does not silence it.

Neru rebuilds the merged tables when a mode opens, when the focused app
changes, and when the config is reloaded. Switching apps while a mode is open
applies the new app's overrides from your next key.
