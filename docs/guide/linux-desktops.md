# Linux desktops

What each Linux desktop needs on top of [Linux setup](linux.md), and the
issues specific to it. Find your desktop below.

## KDE Plasma (Wayland)

Supported on Plasma 6.

### Setup

1. Make sure `xdg-desktop-portal` and `xdg-desktop-portal-kde` run in your
   session.
2. Start Neru. A "Remote Control" prompt appears.
3. Tick **Enable keyboard**, then allow.
4. Bind your modes. See [Global hotkeys on Wayland](#global-hotkeys-on-wayland).

> [!WARNING]
> If you allow without ticking **Enable keyboard**, modified clicks and sticky
> modifiers are refused. `neru action feed` still works when `/dev/uinput` is
> writable, and is refused otherwise. See
> [the fix](#key-feeding-unavailable-the-remotedesktop-portal-session-did-not-grant-a-keyboard-device).

Neru keeps the grant in `remote-desktop.<desktop>.token` under
`$XDG_STATE_HOME/neru/`, by default `~/.local/state/neru/`. `<desktop>` is the
backend in the `Platform` line of `neru status`, such as `wayland-kde`.

Each desktop has a separate grant, so switching between them does not prompt
again. To see the prompt again, delete that file or revoke the permission in
System Settings.

### Screen-sharing consent

The `vision`, `contour` and `segment` hint strategies read the screen. The first
time one needs a frame, KDE shows a source picker. Pick each screen Neru may read.
Hints on an unshared screen fail. Neru asks for monitors only, without the
pointer.

Neru keeps this grant in `screen-cast.<desktop>.token` in the same directory.
Delete that file, or revoke it in **System Settings > Apps & Window Management >
Application Permissions**, to see the picker again.

### "could not establish a libei input session via the RemoteDesktop portal"

Approve the consent prompt before it times out. If you denied it, revoke and
re-grant it in System Settings, and check the portal services run. After a
revoke, Neru drops its stale token and prompts again.

### "key feeding unavailable: the RemoteDesktop portal session did not grant a keyboard device"

The grant is missing the keyboard. Clear it, restart the daemon, and tick
**Enable keyboard** in the new prompt. To clear it:

- **Plasma 6.5 or later:** in **System Settings > Applications > Remote
  Desktop**, remove any saved `neru` permission.
- **Plasma 6.3 or later, from a terminal:**
  `flatpak permission-remove kde-authorized remote-desktop ""`. This clears
  KDE's portal permissions for every host app, flatpak or not.

A writable `/dev/uinput` also clears this error, since key feeding then needs
no grant. See [Linux setup](linux.md#setup-steps).

## COSMIC (Wayland)

Supported on cosmic-comp. Pointer input needs `xdg-desktop-portal-cosmic` 1.7
or later.

### Setup

1. Check `xdg-desktop-portal-cosmic` is 1.7 or later. On an older one the
   daemon starts, but every pointer action fails and names the missing portal.
2. Start Neru and approve the prompts, as on
   [KDE](#kde-plasma-wayland), including
   [screen-sharing consent](#screen-sharing-consent).
3. Bind your modes. See [Global hotkeys on Wayland](#global-hotkeys-on-wayland).

## wlroots compositors

Which compositors take this backend, and how Neru tells, is under
[Supported desktops](linux.md#supported-desktops). One not listed there works
if it has the protocols under
[Checking compositor protocols](#checking-compositor-protocols).

### Setup

Nothing beyond [Linux setup](linux.md#setup-steps), including its `input` group
and `/dev/uinput` rule. What breaks without them is in
[Running without the permissions](linux.md#running-without-the-permissions).
Next, [bind your first hotkey](getting-started.md#linux-1).

### Hints in native apps are offset

Hints read window positions from the compositor.

- **Sway, scroll, Hyprland, niri, Umbriel:** the compositor reports positions,
  so hints line up.
- **niri before 26.12:** it reports no position for tiled windows
  ([niri#2381](https://github.com/niri-wm/niri/issues/2381)), so hints there are
  offset. Floating and fullscreen windows are fine. Update to 26.12 or later to
  fix it.
- **River, Wayfire, labwc, mango, Budgie:** Neru can read which monitor a
  window is on, but not where on it. Hints in native apps line up when the
  window starts at the monitor's top left corner, and are offset otherwise. On
  Wayfire, add `foreign-toplevel` to `plugins` in `wayfire.ini`. Without it Neru
  finds no hints on a second monitor.

On River, Wayfire, labwc, mango and Budgie, `--capture-scope window` covers the
window's whole monitor, as `focused_screen` does, and logs a warning. This
applies to grid modes, `vision`, `contour` and `segment` alike. niri before
26.12 does the same for tiled windows. Without `foreign-toplevel` on Wayfire,
both scopes use the display under the cursor, and with several displays Neru
shows one notification. `neru query window` and `move_mouse --window` refuse.
Grid modes with the default screen scope are not affected. See also
[Hints in the wrong place](../reference/platform-support.md#hints-in-the-wrong-place).

## X11 sessions

`[hotkeys]` work with no compositor binding or device permission. What
X11 cannot do is under
[Desktops compared](../reference/platform-support.md#desktops-compared).

## GNOME (Wayland)

Supported with Xwayland and the Neru GNOME Shell extension. Tested on GNOME
Shell 50. The extension declares GNOME Shell 45 to 50, and the older versions
are untested.

### Setup

1. Make sure Xwayland is enabled. The daemon refuses to start without
   `DISPLAY`, because its overlay is an Xwayland window.
2. Follow [Linux setup](linux.md#setup-steps). On GNOME the `input` group and a
   writable `/dev/uinput` are both required, since keyboard capture has no
   fallback.
3. Start Neru. It installs and enables its extension, and warns once.
4. **Log out and back in**, so GNOME Shell loads the extension.
5. Approve the input and screen-sharing prompts, as on
   [KDE](#screen-sharing-consent). GNOME grants the keyboard with the pointer,
   so there is no box to tick.

Until you log back in, modes work, but per-app config does not apply, hints in
native apps are offset, and `neru doctor` reports `app_watcher` as a stub.

### The extension

The extension `neru@y3owk1n.github.io` tells Neru which window has focus, its
app id, title and position. It reads only the focused window, and neither logs
nor stores anything. Neru installs it in
`$XDG_DATA_HOME/gnome-shell/extensions/neru@y3owk1n.github.io/`. Neru rewrites
it only when a release changes it. If you disable it, Neru does not re-enable
it.

## Global hotkeys on Wayland

Bind modes in one of two ways:

| | Neru's `[hotkeys]` | Compositor keybindings |
| --- | --- | --- |
| Needs | The `input` group, see [Linux setup](linux.md#setup-steps) | Nothing |
| The focused app sees the chord | No, if `/dev/uinput` is writable | No |
| Works while a mode is open | Yes | No |

With `[hotkeys]`, the daemon logs
`Wayland global hotkeys enabled via evdev; config keybindings are active` at
startup, or a warning naming the `input` group.

### Compositor bindings

These use the full path of the binary. A compositor often does not have
`~/.local/bin` on its `PATH`, and a key bound to plain `neru hints` then does
nothing. If you installed Neru another way, `command -v neru` prints its path.

Sway, and i3 on X11:

```sway
# ~/.config/sway/config or ~/.config/i3/config
bindsym $mod+Shift+h exec ~/.local/bin/neru hints
bindsym $mod+Shift+g exec ~/.local/bin/neru grid
bindsym $mod+Shift+s exec ~/.local/bin/neru scroll
```

Hyprland 0.55 and later:

```lua
-- ~/.config/hypr/hyprland.lua
local neru = os.getenv("HOME") .. "/.local/bin/neru "
hl.bind("SUPER + SHIFT + H", hl.dsp.exec_cmd(neru .. "hints"))
hl.bind("SUPER + SHIFT + G", hl.dsp.exec_cmd(neru .. "grid"))
hl.bind("SUPER + SHIFT + S", hl.dsp.exec_cmd(neru .. "scroll"))
```

Hyprland 0.54 and earlier:

```hyprlang
# ~/.config/hypr/hyprland.conf
bind = SUPER SHIFT, H, exec, ~/.local/bin/neru hints
bind = SUPER SHIFT, G, exec, ~/.local/bin/neru grid
bind = SUPER SHIFT, S, exec, ~/.local/bin/neru scroll
```

niri:

```kdl
// ~/.config/niri/config.kdl, inside the binds block you already have
Mod+Shift+H { spawn-sh "$HOME/.local/bin/neru hints"; }
Mod+Shift+G { spawn-sh "$HOME/.local/bin/neru grid"; }
Mod+Shift+S { spawn-sh "$HOME/.local/bin/neru scroll"; }
```

River 0.3, also called river-classic:

```bash
# ~/.config/river/init
riverctl map normal Super+Shift H spawn "$HOME/.local/bin/neru hints"
riverctl map normal Super+Shift G spawn "$HOME/.local/bin/neru grid"
riverctl map normal Super+Shift S spawn "$HOME/.local/bin/neru scroll"
```

labwc:

```xml
<!-- ~/.config/labwc/rc.xml, inside <keyboard> -->
<keybind key="W-S-h">
  <action name="Execute" command="~/.local/bin/neru hints" />
</keybind>
```

On KDE Plasma, add them in **System Settings > Keyboard > Shortcuts** with
**Add New > Command or Script**, such as `/home/<you>/.local/bin/neru hints`.

On GNOME, use **Settings > Keyboard > View and Customize Shortcuts > Custom
Shortcuts** with the same full path. Modes still need the `input` group there.

## Checking compositor protocols

Run this inside the graphical session:

```bash
wayland-info | grep -E 'zwlr_layer_shell|zwlr_virtual_pointer|zwp_virtual_keyboard|zwlr_screencopy|fake_input|xdg_output'
```

A wlroots compositor needs `zwlr_layer_shell_v1` and
`zwlr_virtual_pointer_v1`. Neru refuses to start on a compositor it does not
recognize. To help add support for one, see the
[porting guide](../contributing/porting.md#organize-by-mechanism-not-by-desktop).
Which protocols each supported desktop has is in
[platform internals](../contributing/platform-internals.md#wayland-desktops).
