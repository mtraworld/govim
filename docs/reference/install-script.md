# Install script reference

Every flag of the install script, the files it writes, and how to remove them by
hand. To install Neru, see [Installation](../guide/installation.md).

## Flags

| bash                        | PowerShell        | Env            | Effect                                                              |
| :-------------------------- | :---------------- | :------------- | :------------------------------------------------------------------ |
| `--channel stable\|nightly` | `-Channel`        | `NERU_CHANNEL` | Release channel. Default: the installed one, else stable            |
| `--version vX.Y.Z`          | `-Version`        | `NERU_VERSION` | Pin a stable release (implies stable)                               |
| `--from DIR`                | `-From`           | `NERU_FROM`    | Install a local `just dist` tree instead of downloading. `just install` uses this |
| `--bin-dir DIR`             |                   | `NERU_BIN_DIR` | Where `neru` goes. Default `/usr/local/bin` (macOS), `~/.local/bin` (Linux) |
| `--app-dir DIR`             |                   | `NERU_APP_DIR` | macOS: where `Neru.app` goes. Default `/Applications`               |
| `--no-service`              | `-NoService`      |                | Never register or start the login service                           |
| `--no-completions`          | `-NoCompletions`  |                | Skip shell completions                                              |
| `--no-man`                  |                   |                | Skip man pages                                                      |
| `--force`                   | `-Force`          |                | Reinstall the same version                                          |
| `--uninstall`               | `-Uninstall`      |                | Remove everything a previous run installed. Config is kept          |
| `--purge`                   | `-Purge`          |                | With uninstall, also delete config, data and logs (each confirmed)  |
| `-y`, `--yes`               | `-Yes`            | `NERU_YES=1`   | Accept every prompt. Required when no terminal is attached          |

## What it installs

| Platform | Binary and app | Man pages | Completions | Login service |
| :------- | :------------- | :-------- | :---------- | :------------ |
| macOS    | `Neru.app` in `/Applications`, `neru` symlinked into `/usr/local/bin` | `/usr/local/share/man/man1` | bash, zsh and fish, whichever you have | launchd agent |
| Linux    | `~/.local/bin/neru` | `~/.local/share/man/man1` | per-user bash, zsh and fish paths | systemd user service |
| Windows  | `%LOCALAPPDATA%\Programs\neru\neru.exe`, added to your user PATH, plus a Start Menu shortcut | none | PowerShell profile | Task Scheduler logon task |

- **macOS:** it asks for sudo only when a target directory is not writable.
- **Linux:** it runs the downloaded binary once first. If a library is
  missing, it lists the names, points at [Linux setup](../guide/linux.md), and stops
  without changing anything. It offers the `input` group that Wayland
  keyboard capture needs.
- **Windows:** it offers to set the `RemoteSigned` execution policy for your
  user, since PowerShell loads no profile under `Restricted`. Decline and it
  skips completion.
- **zsh:** it writes `~/.zsh/completions/_neru` and prints the `fpath` line
  `~/.zshrc` needs.
- **Any:** it stops a registered login service while it replaces the binary.
- **Homebrew or Nix:** on macOS and Linux it refuses to run over either one, and
  says how to update that install instead.

## Remove by hand

`--uninstall --purge` does most of this for you, see
[Uninstallation](../guide/installation.md#uninstallation). On Linux it leaves the
GNOME extension, the udev rule and the `input` group. Use these commands for
those, when you placed the files yourself, or when the script cannot run.

### macOS

```bash
neru services uninstall
rm -rf /Applications/Neru.app
sudo rm -f /usr/local/bin/neru
rm -f ~/.config/fish/completions/neru.fish ~/.zsh/completions/_neru \
      ~/.local/share/bash-completion/completions/neru
sudo rm -f /usr/local/share/man/man1/neru*.1
rm -rf ~/.config/neru ~/Library/Application\ Support/neru ~/Library/Logs/neru
```

### Linux

```bash
neru services uninstall
rm -f ~/.local/bin/neru
rm -f ~/.local/share/bash-completion/completions/neru ~/.zsh/completions/_neru \
      ~/.config/fish/completions/neru.fish
rm -f ~/.local/share/man/man1/neru*.1
rm -rf ~/.config/neru ~/.local/share/neru ~/.local/state/neru
rm -rf ~/.local/share/gnome-shell/extensions/neru@y3owk1n.github.io

# only if nothing else needs them
sudo rm -f /etc/udev/rules.d/99-neru-uinput.rules
sudo gpasswd -d "$USER" input
```

To remove the systemd unit by hand, find its path in
[Systemd user service](../guide/linux.md#systemd-user-service).

### Windows

```powershell
neru services uninstall
Stop-Process -Name neru -Force -ErrorAction SilentlyContinue
Remove-Item "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Neru.lnk"
Remove-Item "$env:LOCALAPPDATA\Programs\neru" -Recurse
Remove-Item "$env:APPDATA\neru" -Recurse
Remove-Item "$env:LOCALAPPDATA\neru" -Recurse -ErrorAction SilentlyContinue
```

In the file `$PROFILE.CurrentUserAllHosts` names, delete the line
`# neru shell completion (managed by install.ps1)` and the one after it.

Remove the PATH entry under *Edit environment variables for your account* in
Settings, or use `just uninstall`. Avoid `setx`, which truncates the value at
1024 characters and flattens other tools' `%VAR%` entries.
