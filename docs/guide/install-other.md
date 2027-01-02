# Other ways to install

For when the [install script](installation.md) or Homebrew does not suit you.
Each of these installs the same Neru.

| Use | When |
| :-- | :--- |
| [oku](#oku) | You manage your tools with oku, on any platform |
| [Nix](#nix) | You use nix-darwin, NixOS or home-manager |
| [Prebuilt binaries](#prebuilt-binaries) | You want to unpack a zip and place the files yourself |
| [From source](#from-source) | You want to change Neru, or your machine has no release build |

## oku

[oku](https://github.com/y3owk1n/oku) installs Neru from the repo's
`oku.pkg.toml` on macOS, Linux and Windows. It takes the release zip for your
machine, checks it against the release's build attestation and `.sha256`
file, and adds man pages and shell completions. It installs stable releases
only.

> [!NOTE]
> On Linux, install the [runtime libraries](linux.md#runtime-libraries)
> first. oku runs `neru` once to write the completions, and the install fails
> if a library is missing.

```bash
oku add -g github:y3owk1n/neru --service   # with the login service
```

`-g` adds it to your global list. Inside a project directory oku installs
only the program and skips `Neru.app` and the service. To keep it in your
`oku.toml` instead:

```toml
[packages]
neru = { ref = "github:y3owk1n/neru", service = true }
```

- **macOS:** oku copies `Neru.app` to `~/Applications`, and `neru` on your
  `PATH` runs that copy, so the CLI and the daemon share its Accessibility and
  Screen Recording permissions. macOS may ask for them again after an update.
- **Login service:** `--service` registers the daemon with launchd on macOS,
  Task Scheduler on Windows and a systemd user unit on Linux. `oku service`
  controls it, such as `oku service status neru`.
- **Login service on Linux:** needs oku 0.18.0 or later. oku's unit starts
  and stops with your graphical session, like the one `neru services install`
  writes, so the same [session setup](linux.md#systemd-user-service) applies.
  With an older oku, leave out `--service` and use
  [`neru services install`](installation.md#login-service).
- **With `neru services install` on Linux:** its unit points at the build in
  oku's store, so after `oku update neru` run `neru services uninstall` and
  `neru services install` again.
- **One service only:** use oku's service or `neru services install`, not
  both. `neru services install` does not see oku's service.
- **From source:** `oku add -g github:y3owk1n/neru --from-source` builds the
  release tag with Go, which oku installs. It writes `from_source = true` to
  your list, so updates build from source too. A Linux machine with musl libc
  has no release zip and always builds. The build needs what
  [From source](#from-source) lists, and oku names any missing part.
- **Latest main:** `oku add -g github:y3owk1n/neru#neru-main` builds the
  newest commit of `main` instead of a release, and needs the same tools. Its
  version is the date and commit, such as `2026.10.09-a73243f`.
  `oku update neru` takes the newest commit. Remove the release
  package first, because both install `neru`. Add `--service` to keep Neru starting at
  login.
- **Updating:** `oku update neru`.

## Nix

The flake provides modules for nix-darwin, NixOS and home-manager, and an
overlay with two packages:

- `pkgs.neru`: the release zip for your system (default).
- `pkgs.neru-source`: built from the flake's source.

Add the input `inputs.neru.url = "github:y3owk1n/neru";` to `flake.nix`,
then the overlay and one module:

```nix
modules = [
  { nixpkgs.overlays = [ neru.overlays.default ]; }
  neru.darwinModules.default        # or neru.nixosModules.default, neru.homeManagerModules.default
  {
    services.neru.enable = true;
    services.neru.settings = {
      hotkeys = {
        "Primary+Shift+Space" = "hints --action left_click";
        "Primary+Shift+G" = "grid --action left_click";
      };
    };
  }
];
```

### Module options

Shared by all three modules. Set only one of `settings`, `config` and
`configFile`, or the build fails.

| Option                          | Default                     | Description                                              |
| :------------------------------ | :-------------------------- | :------------------------------------------------------- |
| `services.neru.enable`          | `false`                     | Install Neru and its login service                       |
| `services.neru.package`         | `pkgs.neru`                 | Package to use. `pkgs.neru-source` builds from source    |
| `services.neru.settings`        | `{}`                        | Config as a Nix attribute set, written out as TOML       |
| `services.neru.config`          | `configs/default-config.toml` | Config as an inline TOML string                        |
| `services.neru.configFile`      | `null`                      | Path to an existing `config.toml`                        |
| `services.neru.extraEnvironment`| `{}`                        | Extra environment for the service. Merged over a default `PATH` with the Nix binary directories. Setting `PATH` replaces it |

Service options per module:

| Module       | Options                                                                               | Service |
| :----------- | :------------------------------------------------------------------------------------ | :------ |
| nix-darwin   | `launchd.enable` (`true`), `launchd.keepAlive` (`true`)                               | launchd user agent, `RunAtLoad` |
| NixOS        | `systemd.restart` (`"on-failure"`), `systemd.restartSec` (`5`)                        | systemd user service on `graphical-session.target` |
| home-manager | `launchd.enable`, `launchd.keepAlive` on macOS. `systemd.enable` (`true`), `systemd.restart`, `systemd.restartSec` on Linux | Same as above, and writes `~/.config/neru/config.toml` |

> [!WARNING]
> With no config set, the modules use `configs/default-config.toml` as is.
> It binds `Primary+Shift+...` hotkeys even on Linux. There `Primary` is
> `Ctrl`, and `Ctrl+Shift+C` shadows your terminal's copy. On Linux, set your
> own `hotkeys`, or an empty table to leave binding to your compositor.

- **Which hotkeys you get:** with no config set, `Primary+Shift` with `Space`
  (hints), `G` (grid), `C` (recursive grid), `B` (bisect) and `S` (scroll). With
  `settings` on Linux, only the ones you write.
- **Changing the config:** edit it in your Nix configuration and rebuild. The
  nix-darwin and NixOS services do not read the file `neru config init` writes.
- **NixOS on Wayland:** the module does not set up the
  [device permissions](linux.md#setup-steps). Add them to your configuration
  instead of running those commands, then log out and back in:

  ```nix
  {
    users.users.you.extraGroups = [ "input" ];
    boot.kernelModules = [ "uinput" ];
    services.udev.extraRules = ''
      KERNEL=="uinput", GROUP="input", MODE="0660"
    '';
  }
  ```

### Nix notes

- **Package only:** to manage the service yourself, skip the module and add
  `pkgs.neru` to `environment.systemPackages` (nix-darwin or NixOS, with the
  overlay), or `neru.packages.${system}.default` to `home.packages`
  (home-manager, no overlay). Use `.source` to build from source.
- **Completions:** `pkgs.neru` installs bash, zsh and fish completions on macOS
  only. On Linux, add them with [Shell completions](#shell-completions), or use
  `pkgs.neru-source`, which installs them on both.
- **Updating:** run `nix flake update neru`, then rebuild.
- **Older Go in nixpkgs:** `pkgs.neru-source` needs Go 1.27, which nixpkgs
  26.05 and unstable provide. Neru's code uses Go 1.27 language features, so an
  older Go cannot build it. On an older nixpkgs, use the prebuilt `pkgs.neru`.
- **Codesigning `pkgs.neru-source` on macOS:** `pkgs.neru` is pre-signed.
  `pkgs.neru-source` has only the Go linker's signature, without the hardened
  runtime entitlements. Sign it after activation with the bundled
  `Contents/Resources/Neru.entitlements`. For nix-darwin:

  ```nix
  {
    system.activationScripts.postActivation.text = ''
      app="/Applications/Nix Apps/Neru.app"
      if [ -e "$app" ]; then
        /usr/bin/codesign --force --sign - \
          --entitlements "$app/Contents/Resources/Neru.entitlements" \
          --options runtime --timestamp=none "$app"
      fi
    '';
  }
  ```

  For home-manager, run the same command from
  `home.activation.signNeru = lib.hm.dag.entryAfter [ "copyApps" ] '' ... ''`
  with `app="$HOME/Applications/Home Manager Apps/Neru.app"`.

## Prebuilt binaries

Download `neru-<os>-<arch>.zip` from
[GitHub Releases](https://github.com/y3owk1n/neru/releases/latest). `<os>` is
`darwin`, `linux` or `windows`, and `<arch>` is `arm64` (Apple Silicon, ARM64)
or `amd64` (Intel, x86_64). Each archive has a `.sha256` file. Releases from
v1.51.0 on also include a build provenance attestation:

```bash
gh attestation verify neru-darwin-arm64.zip --repo y3owk1n/neru
```

Unpack `neru`, or `Neru.app` on macOS, anywhere you like. A manual install has
no completions or login service. Add them with
[Shell completions](#shell-completions) and [Login service](installation.md#login-service),
or run the install script with `--from DIR` on the unpacked tree.

## From source

| Platform | Needs                                                                                               |
| :------- | :-------------------------------------------------------------------------------------------------- |
| All      | Go 1.27+ and [just](https://github.com/casey/just)                                                  |
| macOS    | Xcode Command Line Tools (`xcode-select --install`) for the Objective-C bridge                      |
| Linux    | A C compiler and the `-dev`/`-devel` packages the CGO build links against, which `just linux-deps` installs on apt, dnf and pacman. See [Build dependencies](../contributing/development.md#build-dependencies) |
| Windows  | Git for Windows, whose `sh` runs the `just` recipes. The build has CGO off, so no C compiler        |

`just install` builds Neru into `build/dist/` and runs the install script on
that tree, so a source install puts files in the same places as a release.

```bash
git clone https://github.com/y3owk1n/neru.git && cd neru
just install      # asks before the login service and other optional steps
just install -y   # accept every prompt
```

On Windows, run it from Git Bash. `just install` runs `scripts/install.ps1`
there, so use the PowerShell flag spelling (`-Yes`, `-NoService`). A source
build reports a git describe version, so the script treats it as a `source`
install. It asks before a release replaces a source install, and before a source
install replaces a release. Other build options are in the
[Development guide](../contributing/development.md).

## Shell completions

The install script, `just install`, oku and most of the Nix packages write
completions for you. Otherwise run `neru completion`:

```bash
mkdir -p ~/.local/share/bash-completion/completions ~/.zsh/completions ~/.config/fish/completions
neru completion bash > ~/.local/share/bash-completion/completions/neru
neru completion zsh  > ~/.zsh/completions/_neru     # needs ~/.zsh/completions on your fpath
neru completion fish > ~/.config/fish/completions/neru.fish
```

```powershell
neru completion powershell | Out-String | Invoke-Expression   # add to your $PROFILE to keep it
```

Next, go to [Getting started](getting-started.md).
