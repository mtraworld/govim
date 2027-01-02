# Platform support

Every mode works on macOS, Windows and Linux, and one config file works on all
three. This page lists what differs, and what you can do about it.

Find your system in the table, and follow a link where there is a limit. The
limits are also listed together under [macOS](#macos), [Windows](#windows) and
[Linux](#linux).

## Capability matrix

✅ works. ⚠️ works, with the limit the link explains. ❌ does not work.

| | macOS | Windows | Linux |
| --- | --- | --- | --- |
| Grid, recursive grid, bisect, scroll mode, monitor select | ✅ | ✅ | ✅ |
| Vim mode | ✅ | ✅ | ⚠️ [Wayland](#vim-mode-on-wayland) |
| Hints that ask the app (`axtree`) | ✅ | ⚠️ [Some missing](#hints-can-miss-things-on-windows) | ⚠️ [Depends on the app](#hints-depend-on-the-app) |
| Hints that read the screen (`vision`, `contour`, `segment`) | ✅ | ✅ | ⚠️ [Labels blink](#reading-the-screen-hides-the-labels-for-a-moment) |
| Hints on the menu bar, Dock and other system parts | ✅ | ❌ | ❌ |
| Hint search | ✅ | ✅ | ✅ |
| Copy a hint's text (`copy_text`) | ✅ | ✅ | ⚠️ [Needs a tool](#copying-text-needs-a-clipboard-tool) |
| Click, drag, click with a modifier | ✅ | ⚠️ [Not in administrator apps](#apps-that-run-as-administrator) | ⚠️ [Wayland](#permissions-on-wayland) |
| Smooth cursor, held-key glide | ✅ | ✅ | ✅ |
| Scrolling and smooth scroll | ✅ | ⚠️ [Whole notches](#scrolling-moves-in-whole-notches-on-windows) | ⚠️ [Whole notches](#scrolling-moves-in-whole-notches-on-linux) |
| Global hotkeys | ✅ | ✅ | ⚠️ [Wayland](#permissions-on-wayland) |
| Pass unbound shortcuts to the app while a mode is open | ✅ | ✅ | ⚠️ [Wayland only](#desktops-compared) |
| Sticky modifiers, `action feed` | ✅ | ✅ | ✅ |
| Settings per app | ✅ | ✅ | ⚠️ [GNOME](#desktops-compared) |
| Tray icon | ✅ | ✅ | ✅ |
| Notifications and alerts | ✅ | ⚠️ [Need the tray icon](#notifications-need-the-tray-icon) | ⚠️ [Need a daemon](#notifications-need-a-notification-daemon) |
| Start at login (`neru services`) | ✅ | ✅ | ⚠️ [Needs systemd](#starting-at-login-needs-systemd) |
| Hide Neru from a screen share | ✅ | ⚠️ [Windows 10 2004](#hiding-neru-from-a-screen-share-on-windows) | ❌ |
| Hide the mouse cursor | ✅ | ❌ | ❌ |

## Platform status

| System | Status | `Primary` is | Installs as |
| --- | --- | --- | --- |
| macOS 14 or later | Stable | `Cmd` | `Neru.app`, signed without an Apple developer account |
| Windows 10 or later | Stable | `Ctrl` | One program file |
| Linux, X11 and [these Wayland desktops](../guide/linux.md#supported-desktops) | Stable | `Ctrl` | One program file |

**Stable** means every mode works and is ready for daily use. A bug on one
system gets the same priority as a bug on another.

## macOS

<a id="notes"></a>

### Keys that never fire

A hotkey with `Insert` or `F21` to `F24` loads without an error and never fires,
because macOS has no code for those keys. The config accepts them so that you can
share one file between systems.

### Typing with `action feed` uses a US layout

`neru action feed` presses the key that types the character on a US keyboard. On
a French AZERTY layout, `1` then types `&`. Windows and Linux use your own layout.

### Hint search looks deeper

Hint search also finds text inside an element, such as the labels in a list row.
Windows and Linux search only the element's own title, description and value.

## Windows

### Apps that run as administrator

While such an app has focus, a hotkey still opens a mode and the cursor still
moves. But the mode gets no keys, and every click, scroll and typed key is
dropped. Windows blocks input from a normal program to one with more rights.

To use Neru there, run Neru as administrator too. That gives a program that sees
every key you press full rights on your computer, and Windows asks you each time
you start it by hand. The sign-in screen and the administrator prompt stay out of
reach either way.

### Hints can miss things on Windows

Windows describes each app in two levels of detail, and Neru reads the shorter
one. An element that an app lists only in the longer one (UI Automation's raw
view) gets no hint. Use a strategy that reads the screen for that app, see
[Better hints](../guide/hints.md).

### Scrolling moves in whole notches on Windows

Neru scrolls like a mouse wheel, one notch at a time. A notch counts as 100 px in
`scroll_step`, which is rounded to whole notches, with at least one. Your mouse
settings decide how many lines a notch moves. Smooth scroll also steps by
notches, so a scroll of one notch does not animate.

`go_top` and `go_bottom` can stop early in long content:

- One scroll moves at most 436,800 px.
- Firefox, Notepad and Explorer move at most one page per wheel event.
- Lists in WPF apps move one step.

### Notifications need the tray icon

Notifications come from the tray icon. With `systray.enabled = false` they report
that they are not supported. Alerts are normal windows and always work.

### Hiding Neru from a screen share on Windows

This needs Windows 10 version 2004 or later. Windows then leaves Neru out of
screenshots and recordings too, not only screen shares. On older versions the
overlay stays visible to others.

### Reading the screen before Windows 10 version 2004

Older versions of Windows include Neru's own labels when it reads the screen. So
with `vision`, `contour` and `segment`:

- A hints refresh takes the labels off first.
- [`neru action snap`](cli.md#neru-action-snap) refuses with `ERR_NOT_SUPPORTED`
  while a mode is open.
- `copy_text` fails on a hint that `contour` or `segment` found.

### Windows on ARM

Everything works. Overlays are drawn by the processor and not the graphics card.

## Linux

### Desktops compared

What you get depends on your desktop. `neru status` names the one Neru found.

| | X11 | Sway, Hyprland, niri and other wlroots desktops | KDE Plasma, COSMIC | GNOME |
| --- | --- | --- | --- | --- |
| Setup | None | [Two permissions](#permissions-on-wayland) | [Two permissions](#permissions-on-wayland) | [Two permissions](#permissions-on-wayland), and the [extension](../guide/linux-desktops.md#the-extension) |
| Modes without those permissions | ✅ | ✅ Fewer features | ✅ Fewer features | ❌ |
| Pass unbound shortcuts to the app | ❌ | ✅ | ✅ | ✅ |
| Settings per app | ✅ | ✅ | ✅ | With the extension |
| Hints line up in every app | ⚠️ [Not GTK 4](#hints-in-the-wrong-place) | ⚠️ [Depends on the compositor](#hints-in-the-wrong-place) | ✅ | With the extension |
| Asks before Neru reads the screen | No | No | [Once](../guide/linux-desktops.md#screen-sharing-consent) | [Once](../guide/linux-desktops.md#screen-sharing-consent) |

### Versions you need on Linux

Some things need a recent version of your desktop:

| Desktop | Version | What it is for |
| --- | --- | --- |
| niri | 26.12 or later | Hints that line up in tiled windows, and `--capture-scope window` there. Before that, only floating and fullscreen windows work |
| Hyprland | 0.55 or later | Uses `hyprland.lua`. Older versions use `hyprland.conf`, so [bindings](../guide/linux-desktops.md#compositor-bindings) are written differently |
| Hyprland | 0.57 or later | Starts the login service without [extra setup](../guide/linux.md#systemd-user-service) |
| GNOME Shell | 45 to 50 | The Neru extension. Tested on 50 |
| KDE Plasma | 6 | Everything |
| COSMIC | `xdg-desktop-portal-cosmic` 1.7 or later | Moving the cursor, clicking and scrolling |
| Budgie | 10.10 or later | Everything on Wayland |
| River | 0.3, now called river-classic | The version Neru is tested on. River 0.4 and later has no `riverctl`, so bind keys in your window manager |

### Permissions on Wayland

Two permissions make Wayland work like the other systems. Both are in
[Linux setup](../guide/linux.md#setup-steps):

- **The `input` group** lets Neru read its global hotkeys. Without it, bind the
  modes in your [compositor](../guide/linux-desktops.md#compositor-bindings).
- **A writable `/dev/uinput`** lets Neru send keys. Clicks with a modifier, edits
  in vim mode and passing shortcuts to the app need it. On KDE, scrolling needs it
  too, and without it Firefox scrolls 1.5 times as far.

On KDE, a click with a modifier also needs the keyboard in the
[Remote Control](../guide/linux-desktops.md#kde-plasma-wayland) request. What each
missing permission costs is under
[Running without the permissions](../guide/linux.md#running-without-the-permissions).

### Hints depend on the app

Each app decides what it reports to Neru, over the accessibility service AT-SPI.

- **Chrome, Chromium and Electron apps** report nothing until you start them with
  `--force-renderer-accessibility`.
- **Apps that list too little** work better with a strategy that reads the screen,
  see [Better hints](../guide/hints.md), or with a grid mode.
- **GTK 3 apps** give elements no identifier, so `identifier` is empty in
  `neru query hints`.
- **Covered elements** are left out only when something in the same window covers
  them. In GTK 4 apps they stay, because those apps cannot answer the question.
  This is what `hints.visible_check_enabled` does on Linux.

### Hints in the wrong place

Some apps report positions inside their own window. Neru then needs to know where
the window is, and not every compositor reports it.

- **Sway, scroll, Hyprland, Umbriel, and niri 26.12 or later** report it, and hints
  line up.
- **niri before 26.12** reports it only for floating and fullscreen windows.
- **River, Wayfire, labwc, mango and Budgie** do not. Hints are offset unless the
  window starts at the top left corner of its monitor.
- **GTK 4 apps** report no position at all where Neru does not know the window's,
  and always on X11. Their hints pile up in the top left corner.

Where the position is unknown, `--capture-scope window` covers the whole monitor.
There is more under
[wlroots compositors](../guide/linux-desktops.md#wlroots-compositors).

### Hints that do not update

`hints.auto_refresh` redraws hints when the app reports a change. Some do not:

- Qt file lists, such as the one in Dolphin, do not report files that come and go.
- Some Qt panels report only the first time they open.
- A switch between two windows counts only when one process owns both.

On niri, Sway, scroll, Hyprland and X11, Neru knows which process has the focused
window. On other Wayland desktops, when an app runs twice and both windows have
the same title, hints can read the wrong one or not appear.

### Scrolling moves in whole notches on Linux

Neru scrolls like a mouse wheel, one notch at a time. A notch counts as 120 px in
`scroll_step`, which is rounded to whole notches, with at least one. In practice a
notch moves Firefox by 132 px and a GTK 4 editor by about five lines. Smooth
scroll also steps by notches, so a scroll of one notch does not animate.

`go_bottom` stops after 1000 notches on X11, and on Hyprland with smooth scroll
off. In Firefox and Chromium that is about 114,000 px, so only an extremely long
page is affected.

### Reading the screen hides the labels for a moment

No Linux desktop can leave one window out of a screen capture. So when Neru reads
the screen while a mode is open, it takes its labels off for at least one frame
and puts them back. You see this with `vision`, `contour` and `segment`, on a
hints refresh and on `neru action snap`. The click indicator stays in the picture.

For the same reason, Neru always shows in a screen share.
`general.hide_overlay_in_screen_share` and `neru toggle-screen-share` do nothing
on Linux.

### Vim mode on Wayland

Edits need [both permissions](#permissions-on-wayland). Without them, vim mode
refuses an edit and says why in its status line, and `neru action feed` is refused
while a mode is open.

Where the compositor does not tell Neru the
[window's position](#hints-in-the-wrong-place), vim mode reads the whole screen and
not only the window. On niri before 26.12, float the window to avoid that.

### Copying text needs a clipboard tool

Install `wl-clipboard` on Wayland, or `xclip` or `xsel` on X11. Without one,
`neru action copy_text` fails with `ERR_NOT_SUPPORTED`, and a copy from hints mode
copies nothing and logs a warning. Neru looks for the tool each time, so you do not
need to restart it.

### Notifications need a notification daemon

KDE, GNOME and most desktops have one. On a plain compositor, install one such as
mako or dunst. Alerts also arrive as notifications on Linux. Without a daemon both
report that they are not supported, and the two startup alerts go to stderr.

### Starting at login needs systemd

`neru services` does not work on runit, OpenRC or s6. Run `neru launch` when your
session starts.

### Typing with `action feed` on Linux

Neru types with your keyboard layout. X11 uses the active one. Wayland uses the
first one with Latin letters, because Wayland tells only the focused window which one is
active. A character that needs AltGr goes to the key a US keyboard has in that
place. On wlroots desktops without a writable `/dev/uinput`, every character does.

### Clicks that your compositor keeps

An app never gets a click that your compositor uses itself. Umbriel moves a window
on Super+click, so `left_click --modifier cmd` does not reach the app there.

### Builds without CGO

The released program has everything. If you build Neru yourself with
`CGO_ENABLED=0`, it cannot move the cursor, click, scroll, read keys, draw or run
`vision`, and it says so once at startup.

## On every system

### How `vision` finds things

Two parts read the same picture. yomi, which is built into Neru, reads the words,
and the `contour` detector finds button shapes. `vision` uses the detector's
default limits and not your `[hints.contour]`. A shape always counts as certain, so
the `*_confidence` options never remove one. Neru does not log or store the text it
reads.

### Copying text from the screen

`copy_text` on a hint found by `vision` copies the words `vision` read. `contour`
and `segment` read no words, so Neru reads the text inside the hint when you copy.
For that, the hints must still be open, and `copy_text` must be the first step that
runs.

### Searching in another script

Hint search reads the keys you press, so an input method does not see them. To
find text in another script, type how it sounds in Latin letters. `shenzhen` finds
深圳 and `boris` finds Борис. Japanese kanji match by their Chinese reading.

### The name of Neru's windows

Every overlay window is called `neru-overlay`. Use that name to keep it out of a
tiling layout or a screenshot tool.

| System | Where the name is |
| --- | --- |
| macOS | The panel's title |
| Windows | The window class |
| X11 | `WM_CLASS` and the window name |
| Wayland | The layer-shell namespace |

## Platform exclusives

Only macOS has these, because Windows and Linux give a program no good way to do
them:

- **Hints on parts of the system**, such as the menu bar, the Dock and
  Notification Center.
- **Hiding the mouse cursor** and drawing another one in its place. X11 could do
  it too, but Wayland cannot, and Neru does not add it for X11 alone.
- **Noticing a password field** that blocks other programs from reading keys.
  Windows and Linux do not have such a state.

## Settings that do nothing on some systems

<a id="platform-support-per-word"></a>

Your config still loads when it has one of these, so you can share one file. Neru
warns once when it loads, and `neru doctor` lists them under `platform_support`.

<!-- BEGIN GENERATED PLATFORM SUPPORT: edit the platform_support.go declarations, then run `just gensupportref` -->

| Setting | macOS | Linux | Windows | Why |
| ---- | --- | --- | --- | --- |
| `general.hide_overlay_in_screen_share`, `hooks.on_screen_share_hide` | ✅ | ❌ | ✅ | only macOS and Windows can keep a window out of a screen share |
| `hints.include_menubar_hints`, `hints.additional_menubar_hints_targets`, `hints.include_dock_hints`, `hints.include_nc_hints`, `hints.include_stage_manager_hints`, `hints.include_pip_hints`, `hints.include_screen_capture_hints` | ✅ | ❌ | ❌ | it is for a part of the macOS desktop, such as the menu bar or the Dock |
| `hints.detect_mission_control`, `hooks.on_mission_control_activated`, `hooks.on_mission_control_deactivated` | ✅ | ❌ | ❌ | Mission Control is part of macOS, so there is nothing to detect elsewhere |
| `grid.prewarm_enabled` | ✅ | ❌ | ❌ | only macOS draws the grid ahead of time. The others draw it when it opens |
| `hide_cursor` (action), `show_cursor` (action) | ✅ | ❌ | ❌ | Windows and Wayland do not let a program hide the cursor over other apps |

<!-- END GENERATED PLATFORM SUPPORT -->

## Known gaps

These are missing in Neru and could still improve. Every other limit on this page
comes from the system or the desktop.

- **Linux:** scrolling moves in
  [whole notches](#scrolling-moves-in-whole-notches-on-linux).
- **Windows:** scrolling moves in
  [whole notches](#scrolling-moves-in-whole-notches-on-windows).
- **macOS:** `Insert` and `F21` to `F24` [never fire](#keys-that-never-fire).
