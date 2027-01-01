# Linux setup

What a Linux machine needs before Neru runs. X11 needs only the libraries.
Wayland also needs two device permissions. Per-desktop notes are in
[Linux desktops](linux-desktops.md).

## Supported desktops

Neru picks a backend once at startup from `XDG_CURRENT_DESKTOP`,
`WAYLAND_DISPLAY` and `DISPLAY`. The `Platform` line of `neru status` names it,
as in `linux/wayland-kde`. A Wayland session takes `wayland-wlroots` when
`XDG_CURRENT_DESKTOP` is unset, names a compositor in the first row, or contains
`wlroots`, as labwc's `labwc:wlroots` does.

| Desktop                                                                            | Backend           | Status                                                     |
| ---------------------------------------------------------------------------------- | ----------------- | ---------------------------------------------------------- |
| Sway, Hyprland, niri, Umbriel, River, Wayfire, labwc, mango, scroll, Budgie 10.10 or later | `wayland-wlroots` | Supported                                                  |
| Other wlroots compositors (dwl, cage, SwayFX, ...)                                 | `wayland-wlroots` | [If it has the protocols](linux-desktops.md#wlroots-compositors) |
| KDE Plasma (Wayland)                                                               | `wayland-kde`     | [Supported](linux-desktops.md#kde-plasma-wayland)          |
| COSMIC (Wayland)                                                                   | `wayland-cosmic`  | [Supported](linux-desktops.md#cosmic-wayland)              |
| GNOME (Wayland)                                                                    | `wayland-gnome`   | [Supported with Xwayland and an extension](linux-desktops.md#gnome-wayland) |
| X11: XOrg, i3, GNOME on X11, other window managers                                 | `x11`             | Supported                                                  |
| Cinnamon or Pantheon on Wayland, Weston, Mir shells, any other                     | `wayland-other`   | Not supported, the daemon refuses to start                 |

## Setup steps

1. Install the [runtime libraries](#runtime-libraries) for your distribution.
   On X11, you are done.
2. **Wayland:** join the `input` group, so Neru can read the keyboard and run
   its own `[hotkeys]`:

   ```bash
   sudo usermod -aG input "$USER"
   ```

3. **Wayland:** make `/dev/uinput` writable, so Neru can re-emit keys and
   scroll:

   ```bash
   echo 'KERNEL=="uinput", GROUP="input", MODE="0660"' | sudo tee /etc/udev/rules.d/99-neru-uinput.rules
   sudo udevadm control --reload && sudo udevadm trigger
   ```

4. **Log out and back in**, or reboot. Group membership does not change
   until you do. Then check that `id` lists `input`, and that
   `ls -l /dev/uinput` shows group `input` and mode `crw-rw----`. If
   `/dev/uinput` is missing, run `sudo modprobe uinput`.
5. Run `neru doctor`. All rows should be healthy.

The install script offers step 2 for you. If you skip steps 2 and 3, Neru
still runs with fewer features, except on GNOME, where modes need both. See
[Running without the permissions](#running-without-the-permissions).

## Runtime libraries

The binary links these dynamically. If one is missing, the daemon stops
before any Neru code runs. The install script lists each missing library
first. On apt, dnf and pacman it also prints the command that finds the
package.

- **pipewire** handles screen capture on KDE, COSMIC and GNOME.
- **libei** and **liboeffis** inject input on KDE, COSMIC and GNOME.
- **cairo**, **fontconfig**, **xkbcommon**, the Wayland client library and
  `libX11`, `libXtst`, `libXrandr`, `libXrender`, `libXext`, `libXfixes` draw
  overlays and talk to the display server.
- **libXi** is optional and only used on X11. Without it, a modifier you let go
  of during a smooth scroll can stay pressed.
- **DejaVu fonts** are the overlay fonts when `font_family` is unset. They
  include the sticky modifier symbols `❖⇧⌥⌃`.

[`copy_text`](../reference/cli.md#neru-action-copy_text) also needs a
clipboard tool. Install `wl-copy` (package `wl-clipboard`) on Wayland, or
`xclip` or `xsel` on X11. Only that action uses it, so it is optional.

### Debian / Ubuntu

```bash
sudo apt-get install -y \
  libei1 liboeffis1 libpipewire-0.3-0 libcairo2 libfontconfig1 \
  libxkbcommon0 libwayland-client0 \
  libx11-6 libxtst6 libxrandr2 libxrender1 libxext6 libxfixes3 \
  fonts-dejavu-core
```

These are the names on Ubuntu 24.04 and Debian 13. If a release names one
differently, find it with `apt-file search <library>` after
`sudo apt-file update`.

### Fedora

```bash
sudo dnf install -y \
  libei liboeffis pipewire-libs cairo fontconfig \
  libxkbcommon libwayland-client \
  libX11 libXtst libXrandr libXrender libXext libXfixes \
  dejavu-sans-fonts dejavu-serif-fonts dejavu-sans-mono-fonts
```

### Arch Linux

```bash
sudo pacman -S --needed \
  cairo wayland libx11 libxtst libxrandr libxrender libxext libxfixes \
  libxkbcommon libei fontconfig libpipewire ttf-dejavu
```

On KDE, COSMIC and GNOME, approve
[screen sharing](linux-desktops.md#screen-sharing-consent) once, the first time
Neru needs a screen capture.

## Wayland keyboard capture permissions

On Wayland, Neru grabs every keyboard with `EVIOCGRAB` and re-emits keys
through its uinput keyboard, `neru-keyboard-proxy`. A mode captures keys the
instant it opens. A hotkey chord never reaches the focused app. Between
modes, keys pass straight through. This needs [steps 2 and 3](#setup-steps).

The `input` group can read every keyboard on the system. If that is too broad,
use a tighter distro `udev` or ACL setup.

At startup Neru logs `Evdev keyboard proxy running`. Its `forwarding` field is
true when `/dev/uinput` is writable too.

### Key remappers

Neru works with kanata, keyd, xremap, KMonad and input-remapper. Start, restart
or quit them in any order. Neru leaves a keyboard the remapper holds to it, and
reads the remapper's output keyboard instead.

Some remappers take every keyboard they find, Neru's too. Exclude those:

- **kanata**, in `defcfg`. Or list your own keyboards in
  `linux-dev-names-include`.

  ```lisp
  (defcfg
    linux-dev-names-exclude ("neru-keyboard-proxy" "neru-pointer-proxy" "neru-keyboard")
  )
  ```

- **keyd**, when `[ids]` has `*`:

  ```ini
  [ids]
  *
  -1234:567a
  -1234:567b
  -1234:5679
  ```

- **xremap**, on its command line, unless you already pick keyboards with
  `--device`:

  ```bash
  xremap --watch=device --ignore neru-keyboard-proxy --ignore neru-pointer-proxy \
    --ignore neru-keyboard config.yml
  ```

KMonad and input-remapper only take the keyboards you name.

KMonad tries to take the keyboard only once, and that usually fails when Neru
started first. KMonad's systemd service tries again. If you start KMonad by hand
and it quits, start it again within five seconds.

What to expect:

- If a remapper grabs a Neru device anyway, Neru releases every keyboard and
  logs why. Mode key capture stays off until the daemon restarts.
- Write Neru hotkeys as the keys the remapper emits.
- Start the remapper outside a mode. Neru keeps the keyboards until the mode
  closes, and most remappers try only once.
- When a remapper starts or quits, or you plug in a keyboard while one runs,
  Neru leaves the keyboards free for five seconds. Hotkeys work in that time,
  and the focused app sees them too.
- Neru needs about 10 ms to let go of a keyboard when a remapper starts. A
  letter typed in that time can lose its Shift. A Neru hotkey held on that
  keyboard ends. So does a mouse drag, if the mouse button is on that keyboard.
- A remapper output device that also moves the pointer is re-emitted through
  `neru-pointer-proxy`.

### Other effects of holding the keyboards

- Neru never grabs a keyboard that reports touch or pen position axes, such as
  a built-in trackpad on the same node. A volume knob does not count.
- Per-device compositor settings, such as a Sway or Hyprland `input` block or a
  KDE per-device layout, apply to `neru-keyboard-proxy` while the daemon runs.
- A laptop touchpad stops pausing while you type.
  [Mark the proxy as built in](#the-touchpad-stays-active-while-typing) to
  restore it.
- With sticky modifiers on, a modifier tapped alone in a mode turns sticky and
  never reaches the compositor as a tap. A compositor bind on a bare modifier,
  such as a Hyprland `bindr` on Super, does not fire inside a mode. Set
  `[sticky_modifiers] enabled = false` to keep it.

## Wayland scroll injection permissions

On Hyprland, Neru scrolls through a virtual wheel on `/dev/uinput`, because
Chromium and Electron apps there ignore a scroll sent through the compositor.
On KDE it uses the same wheel for most scrolls, because Firefox scrolls too far
otherwise. Elsewhere it scrolls through the compositor.

Most distros make `/dev/uinput` root-only. The udev rule in
[step 3](#setup-steps) opens it to the `input` group. The same device lets the
keyboard proxy re-emit keys and gives `neru action feed` its fast path. Restart
the daemon after adding the rule.

## Running without the permissions

Without the `input` group, Neru's `[hotkeys]` do nothing on Wayland. Bind
`neru hints` and the other modes in your compositor instead. See
[Global hotkeys on Wayland](linux-desktops.md#global-hotkeys-on-wayland).

Without a writable `/dev/uinput`:

- Modes capture keys through the overlay's keyboard focus, so a hotkey chord
  also reaches the focused app. On GNOME the overlay cannot take that focus, so
  modes get no keys.
- On Hyprland, scrolling goes through the compositor instead, which Chromium
  and Electron apps there ignore. `neru doctor` reports this under `scroll`.
- On KDE, Firefox scrolls 1.5 times as far.
- Modified clicks may degrade, and `general.passthrough_unbounded_keys` does
  nothing.

## Systemd user service

`neru services install` writes `neru.service` to
`$XDG_CONFIG_HOME/systemd/user` (default `~/.config/systemd/user`), enables it
at login, and starts it. `ExecStart` is the resolved path of the binary you ran,
so after moving it, run `neru services uninstall` and then
`neru services install` again. Other subcommands are in the
[CLI reference](../reference/cli.md#neru-services).

The unit is anchored on `graphical-session.target` and needs your session's
display variables. Desktop environments such as KDE Plasma and wrappers such as
`uwsm` export them. A bare compositor started from a TTY has to do this itself.
systemd refuses to start `graphical-session.target` by name, so write a target
that starts it:

```ini
# ~/.config/systemd/user/sway-session.target
[Unit]
Description=Sway session
BindsTo=graphical-session.target
Wants=graphical-session-pre.target
After=graphical-session-pre.target
```

Then start it from the compositor's config:

```sway
# ~/.config/sway/config
exec dbus-update-activation-environment --systemd \
  WAYLAND_DISPLAY DISPLAY SWAYSOCK XDG_CURRENT_DESKTOP XDG_SESSION_TYPE && \
  systemctl --user start sway-session.target
```

Keep it as one `exec`. Sway does not wait for one `exec` before it runs the next,
so a separate line could start Neru before the variables are set.

In place of `SWAYSOCK`, Hyprland uses `HYPRLAND_INSTANCE_SIGNATURE`, niri uses
`NIRI_SOCKET` and Umbriel uses `UMBRIEL_SOCKET`. scroll needs both `SWAYSOCK`
and `SCROLLSOCK`. If the service does not start,
check `systemctl --user status neru.service` and
`systemctl --user is-active graphical-session.target`. If the target stays
inactive, run `neru launch` from your compositor's autostart instead.

- **oku's service.** `oku-neru.service` uses the same target, so the setup above
  applies to it too. See [oku](installation.md#oku).
- **Other init systems.** On runit, OpenRC or s6, `neru services` reports that
  it is not supported. Run `neru launch` from your session instead.
- **A unit Neru did not write.** Neru manages only units starting with
  ``# Installed by `neru services install` ``. `install` and `uninstall` refuse
  any other `neru.service`, such as one from Nix or your distribution. To
  switch from a unit you wrote, run
  `systemctl --user disable --now neru.service`, delete its file, run
  `systemctl --user daemon-reload`, then `neru services install`. To switch from
  a packaged one, remove the package that ships it.
- **Relocated `$XDG_CONFIG_HOME`.** Set it in your session, not only a shell
  rc, because the user manager fixes its unit search path at login.
  `neru services install` refuses a directory outside that path.

## Known limitations

Hint coverage, alerts and the other limits Linux shares with Windows are in
[Platform support](../reference/platform-support.md#notes), and the ones only
Linux has under [Known gaps](../reference/platform-support.md#known-gaps).

## Troubleshooting

General problems are in [Troubleshooting](troubleshooting.md).

### "neru could not detect a Linux display server"

Neither `WAYLAND_DISPLAY` nor `DISPLAY` is set, for example on a bare TTY. When
the error comes from the systemd service, see
[Systemd user service](#systemd-user-service).

### "neru does not recognize this Wayland compositor"

`XDG_CURRENT_DESKTOP` resolved to `wayland-other`. Check it against
[Supported desktops](#supported-desktops) and
[Checking compositor protocols](linux-desktops.md#checking-compositor-protocols).

### "failed to connect to Wayland compositor"

Check `echo $WAYLAND_DISPLAY`, and check that `wayland-info` (package
`wayland-utils`) connects.

### "Wayland evdev capture unavailable; falling back to overlay keyboard focus"

Add your user to the `input` group, log out and back in, and confirm with `id`.
See [Wayland keyboard capture permissions](#wayland-keyboard-capture-permissions).

### "Keyboard capture unavailable: /dev/uinput is not writable"

Modes fall back to the overlay's keyboard focus, which GNOME does not allow. Add
the udev rule from [step 3](#setup-steps) and restart the daemon.

### The touchpad stays active while typing

libinput pauses a laptop touchpad only for keys from a keyboard it counts as
built in. On Wayland your keys reach libinput through `neru-keyboard-proxy`,
which is virtual and so counts as external. Mark the proxy as built in with a
libinput quirk:

```bash
sudo mkdir -p /etc/libinput
sudo tee -a /etc/libinput/local-overrides.quirks <<'EOF'
[Neru keyboard proxy]
MatchUdevType=keyboard
MatchName=neru-keyboard-proxy
AttrKeyboardIntegration=internal
EOF
```

libinput reads the file only at startup, so log out and back in. Keys from an
external keyboard pass through the same proxy, so they pause the touchpad too.

### Sticky modifier indicator shows `[][][][]`

The font lacks the modifier glyphs. Set `[sticky_modifiers.ui].font_family` to
a family that `fc-list : family` lists and that renders `❖⇧⌥⌃`. An unknown
family falls back to DejaVu Sans.
