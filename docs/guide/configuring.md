# Configuring Neru

Neru reads one TOML file. Any option the file leaves out keeps its built-in
default, so write only what you want to change. The short version:

1. Run `neru config init` once to create the file.
2. Edit it. Copy from [Recipes](recipes.md), or look an option up in the
   [configuration reference](../reference/configuration.md).
3. Run `neru config validate`, then `neru config reload`.

## Create the file

```bash
neru config init
```

This writes `config.toml` with each option at its default value, in
`~/.config/neru/` on macOS and Linux and in `%APPDATA%\neru\` on Windows. If
`XDG_CONFIG_HOME` is set, it goes in `neru/` there instead. You can delete the
lines you do not change.

To open the file on macOS, run `open -t ~/.config/neru/config.toml`.

You can also start from an empty file, since a small one is enough. This one makes hints click as soon as you type a label,
and changes the letters they use:

```toml
[hotkeys]
"Primary+Shift+Space" = "hints --action left_click"

[hints]
hint_characters = "asdfjkl"
```

A table such as `[hotkeys]`, and a key in it, may each appear only once. In the
full file, change the line that is there instead of adding a second one.

On Linux the `[hotkeys]` table in the new file is commented out. See
[Bind your first hotkey](getting-started.md#bind-your-first-hotkey). The flags
are under [`neru config init`](../reference/cli.md#neru-config-init).

The file starts with a `#:schema` line. Editors with Taplo or the Even Better
TOML extension use it to complete keys and flag mistakes. See
[Editor support](../reference/configuration.md#editor-support).

## Apply your changes

> [!IMPORTANT]
> Neru does not watch the file. Edits take effect only after a reload.

After editing it:

```bash
neru config validate   # check the file, no daemon needed
neru config reload     # apply it to the running daemon
```

Besides errors, `neru config validate` prints warnings for unknown keys and
options that do nothing on this platform. The file still loads with them, and a
reload only writes them to the log. If you started Neru with `-c PATH`, pass the
same `-c PATH` to `validate`.

A reload rebuilds hotkeys, overlays and services, and closes an open mode. If
the file has an error, the reload fails and Neru keeps the previous config. At
launch, an error stops Neru instead. It shows the error, prints it to stderr,
and exits.

Options read only at startup, such as `[logging]` and `[systray] enabled`,
take effect after you [restart the daemon](troubleshooting.md#restart-the-daemon).

## Change one value without editing the file

`neru config set` changes one value on the running daemon right away, and
`neru config reset` undoes it.

```bash
neru config set hints.hint_characters "qwerty"
neru config set scroll.scroll_step 25
neru config reset scroll.scroll_step
```

Set values that only make sense together, such as a grid's size and keys,
with `--no-reload`, then apply them with one reload at the end:

```bash
neru config set --no-reload recursive_grid.grid_cols 3
neru config set --no-reload recursive_grid.grid_rows 3
neru config set --no-reload recursive_grid.keys "gcrhtnmwv"
neru config reload
```

`neru config dump` prints the running config as nested JSON. The command
below lists the dotted path of each value in it. A list or a per-theme color
counts as one value:

```bash
neru config dump | jq -r 'def p: if type == "object" and (.light | type) != "string"
  then to_entries[] | [.key] + (.value | p) else [] end; p | join(".")'
```

- Only single values can be set: strings, numbers, booleans, colors and string
  lists. Setting a list replaces it rather than adding to it.
- Edit hotkey tables and `app_configs` in the file itself.
- `config set` and `config reset` also work as hotkey steps, so one key can
  switch a setting. See [Recipes](recipes.md#switch-grid-layouts-with-one-key).

## Where Neru looks for the file

At launch Neru uses the first of these that exists:

1. `$XDG_CONFIG_HOME/neru/config.toml` when `XDG_CONFIG_HOME` is set, on any
   platform, otherwise `%APPDATA%\neru\config.toml` on Windows
2. `~/.config/neru/config.toml`, so a dotfiles config works on Windows as-is
3. `~/.neru.toml`
4. `neru.toml` in the current directory
5. `config.toml` in the current directory

`neru launch -c /path/to/config.toml` skips the search. Neru reads a file
outside this list, such as one written with `neru config init -c PATH`, only
when you pass the same `-c` to `neru launch`. The login service runs plain
`neru launch`, so it reads only this list.

`neru status --json | jq -r .config` shows which file the running daemon read.

## How the layers combine

Each layer overrides the one before it:

1. Built-in defaults for your platform.
2. `config.toml`, the file you edit.
3. The override file, which holds all your `neru config set` changes. It sits
   next to your config and takes its name, so `config.toml` gets
   `config.override.toml`.

To drop all `neru config set` changes, delete the override file and run
`neru config reload`.

<a id="next-steps"></a>
Next, copy something from [Recipes](recipes.md). Read
[How bindings work](../concepts/bindings.md) before you write your own hotkey
tables.
