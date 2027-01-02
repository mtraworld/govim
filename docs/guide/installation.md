# Installation

Install Neru with one command, then go on to
[Getting started](getting-started.md). It runs on macOS, Windows and Linux. Which
versions and desktops is in
[Platform support](../reference/platform-support.md#platform-status).

## Install script

The recommended way on all platforms. Open Terminal, or PowerShell on Windows,
and paste the line for your system.

```bash
# macOS and Linux
curl -fsSL https://raw.githubusercontent.com/y3owk1n/neru/main/scripts/install.sh | bash
```

```powershell
# Windows
irm https://raw.githubusercontent.com/y3owk1n/neru/main/scripts/install.ps1 | iex
```

It installs the `neru` command, `Neru.app` on macOS, man pages and shell
completions. It then asks whether Neru should start at login. Each download is
checked against its published `.sha256` file.

> [!NOTE]
> On Linux, install the [runtime libraries](linux.md#runtime-libraries)
> first. The script checks for them and stops with a list if any are missing.

<a id="install-script-reference"></a><a id="flags"></a><a id="what-it-installs"></a>
To change where files go or skip a part, see the
[install script reference](../reference/install-script.md).

## Homebrew

macOS only.

```bash
brew install --cask y3owk1n/tap/neru            # stable
brew install --cask y3owk1n/tap/neru-nightly    # nightly
```

The two cannot be installed side by side, so uninstall one first. Report tap
problems at [y3owk1n/homebrew-tap](https://github.com/y3owk1n/homebrew-tap).

## Other ways to install

- <a id="oku"></a>[oku](install-other.md#oku), on all platforms
- <a id="nix"></a><a id="module-options"></a><a id="nix-notes"></a>[Nix](install-other.md#nix),
  with modules for nix-darwin, NixOS and home-manager
- <a id="prebuilt-binaries"></a>[Prebuilt binaries](install-other.md#prebuilt-binaries),
  to unpack a zip yourself
- <a id="from-source"></a>[From source](install-other.md#from-source)

<a id="shell-completions"></a>
Prebuilt binaries come without tab completion, and so does the prebuilt Nix
package on Linux. To add it, see
[Shell completions](install-other.md#shell-completions).
<a id="set-up-with-an-agent"></a>To have a coding agent set up your config, see
[Use an AI agent](ai-agents.md).

## Login service

The install script offers to start Neru at login. To add it later:

```bash
neru services install
```

What it registers on each platform, and when it refuses, is under
[`neru services`](../reference/cli.md#neru-services).

On Sway, Hyprland or another compositor you start yourself, the service also
needs a [session target](linux.md#systemd-user-service). Without it, Neru does
not start at login.

## Update Neru

| Installed with | Update with |
| :------------- | :---------- |
| Install script | Run the same command again |
| Homebrew | `brew upgrade --cask`, with `--greedy` for nightly |
| oku | `oku update neru` |
| Nix | `nix flake update neru`, then rebuild |

After an update, macOS may ask for Neru's permissions again. See
[Permissions](troubleshooting.md#permissions).

### Channels and versions

The default is the latest **stable** release. **Nightly** is rebuilt from
each commit on `main` that passes CI. A rerun stays on the installed channel, and
the script asks before it switches channels.

```bash
curl -fsSL https://raw.githubusercontent.com/y3owk1n/neru/main/scripts/install.sh | bash -s -- --channel nightly
curl -fsSL https://raw.githubusercontent.com/y3owk1n/neru/main/scripts/install.sh | bash -s -- --version v1.52.0
```

```powershell
# flags need a script block. NERU_CHANNEL, NERU_VERSION and NERU_YES work with plain `irm | iex`
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/y3owk1n/neru/main/scripts/install.ps1))) -Channel nightly
```

## Uninstallation

<a id="install-script-1"></a>
If you used the install script, run it with `--uninstall`:

```bash
curl -fsSL https://raw.githubusercontent.com/y3owk1n/neru/main/scripts/install.sh | bash -s -- --uninstall
```

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/y3owk1n/neru/main/scripts/install.ps1))) -Uninstall
```

Your config, data and logs stay. To delete those too, add `--purge`, or `-Purge`
on Windows. It asks before each directory:

```bash
curl -fsSL https://raw.githubusercontent.com/y3owk1n/neru/main/scripts/install.sh | bash -s -- --uninstall --purge
```

On Linux, the script leaves your `input` group membership, since other
tools may need it. It also leaves the GNOME extension and the udev rule you
added. [Remove by hand](../reference/install-script.md#linux) has the commands.

### Homebrew, Nix and oku

- **Homebrew:** `brew uninstall --cask y3owk1n/tap/neru`, or `neru-nightly`. Add
  `--zap` to delete your config, data and logs too.
- **Nix:** remove the module or package from your configuration and rebuild.
- **oku:** `oku remove -g neru`, which also stops the service and deletes
  `Neru.app` from `~/Applications`.
- **From source:** `just uninstall` in the checkout. It takes the same `-y` and
  `--purge`.

After any of these on macOS, Neru's permission entries stay in **System Settings >
Privacy & Security**. They are in the
[list for your macOS version](getting-started.md#macos), and under Screen
Recording if you allowed that. Remove them there.

<a id="manual"></a>
To delete the files yourself, see
[Remove by hand](../reference/install-script.md#remove-by-hand).
