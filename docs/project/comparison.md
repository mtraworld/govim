# Neru and similar tools

Many tools move and click the mouse from the keyboard. This page says what each
one does, what it costs and which systems it runs on, so you can pick the one
that fits you.

This page is part of Neru's docs, so it is not neutral. The facts come from each
project's own site or README, read on 2 January 2027. If something is wrong or out
of date, please [correct it](#correct-this-page).

## Which one to pick

| If you want | Look at |
| --- | --- |
| The same keys on macOS, Windows and Linux | Neru, Mouseless or mousemaster |
| A Mac app with a settings window | Homerow or Mouseless |
| A free and open source tool | Neru, hints, wl-kbptr, Scoot, and others marked MIT, BSD or GPL below |
| Key remapping as well | mousemaster, or Neru with a [key remapper](../guide/key-remappers.md) |
| Window tiling as well | KeySteer, or Neru with a window manager |
| Labels in the browser only | [Vimium](#browser-extensions) or another extension |
| To install nothing | The [tools in your system](#built-into-your-system) |

## Ways to reach a target

The tools differ most in how you tell them where to click.

| Way | How it works | Works best in |
| --- | --- | --- |
| Labels on buttons | Each button and link gets letters. Type them to click it. | Apps that report their buttons |
| Labels from the screen image | The same, but the tool finds the buttons in a picture of the screen. | Apps that report nothing |
| Search | Type the text of the button. | Buttons whose name you know |
| Grid | The screen is split into cells. Type a cell, then a smaller one. | Any app, canvas or game |
| Steering | Hold a key to move the cursor. | Small corrections |

Neru has all five. [Using Neru](../guide/using-neru.md) shows each mode.

## Neru

Neru is free, MIT licensed, and runs on macOS, Windows and Linux. It has hints,
search, three kinds of grid, scrolling and vim keys for text on screen. Every
hotkey is also a shell command.

It may not be for you if:

- You want to click through settings. Neru is set up in a
  [text file](../guide/configuring.md).
- Your system is older than
  [the versions Neru needs](../reference/platform-support.md#platform-status).
- You want one app that also remaps keys or tiles windows. Neru does neither.
- You use Linux and want it to work with no setup. You
  [bind the hotkeys yourself](../guide/linux.md).

What is limited on each system is in
[Platform support](../reference/platform-support.md).

## Homerow

[Homerow](https://www.homerow.app/) labels the buttons and links of Mac apps, lets
you search them by text, and scrolls with `H`, `J`, `K` and `L`. Version 3 can
also find buttons in a picture of the screen. It needs macOS 13. You pay once, and
can try it for free with a reminder after every 50 uses.

Pick Homerow if you only use a Mac and want a settings window. Pick Neru if you
also use Windows or Linux, want a grid for apps without labels, or want your setup
in a file. Homerow's site does not mention a grid, a config file or a command
line.

## Mouseless

[Mouseless](https://mouseless.click/) puts a grid on the screen. You type a cell and
then a key inside it. It also steers the cursor, drags and scrolls. It runs on
macOS, Windows and Linux. It has a 14-day trial, then a subscription or a lifetime
license.

Since version 1.1 it can also label buttons, as a beta. Its docs say that this does
not work yet on KDE, Sway, Hyprland or niri.

Pick Mouseless if a grid is all you need and you want a settings window. Pick Neru
if you want it free, or want labels on those Linux desktops.

There is also a free Linux tool called
[mouseless](https://github.com/jbensmann/mouseless), which is a different project.

## warpd

[warpd](https://github.com/rvaiya/warpd) is MIT licensed, and inspired several
other tools on this page. It has labels spread over the screen, a grid that splits
in four, and steering with `H`, `J`, `K` and `L`. It runs on X11, macOS and
Wayland desktops based on wlroots, but not on GNOME with Wayland. Its last
release, a test version for Windows, is from April 2023.

If you come from warpd, Neru's [recursive grid](../guide/using-neru.md#recursive-grid)
is close to its grid mode, and [grid](../guide/using-neru.md#grid) is close to its
hint mode. Neru's hints sit on the buttons themselves.

## mousemaster

[mousemaster](https://github.com/petoncle/mousemaster) runs on Windows, macOS and
Linux. It has labels, grids and a vim mode, and it remaps keys too. It comes with
ready-made configs, and one of them copies Neru's keys. Its source is on GitHub,
without a license file. On macOS it needs Karabiner-Elements and runs as root.

Pick mousemaster if you want to remap keys in the same tool.

## Vimac and Shortcat

[Vimac](https://github.com/nchudleigh/vimac) is free and open source, but it is no
longer developed. Its README sends you to Homerow, its successor.

[Shortcat](https://shortcat.app/) lets you type the name of a button to click it.
Its latest version, 0.12.2, is from July 2025. In Neru, press `/` in hints to
[search the same way](../guide/using-neru.md#hints).

## More tools for macOS

| Tool | What it does | Price and license |
| --- | --- | --- |
| [Wooshy](https://wooshy.app) | Type a button's text to click it, in any app, the Dock and the menu bar. Needs macOS 15.6. | Subscription. Without one, it stops working at times. |
| [Superkey](https://superkey.app/) | Finds text on screen and clicks it. Adds a hyper key. Needs macOS 14. | Paid, 20-day trial |
| [Scoot](https://github.com/mjrusso/scoot) | Labels on buttons, a grid, and arrow keys to move the cursor. Needs macOS 12. | Free, BSD |
| [Mousio](https://wangchujiang.com/mousio/) | Steering and a grid. A second app, Mousio Hint, adds labels. | Not open source |
| [kindaVim](https://kindavim.app) | Vim keys in text fields, lists and menus. It does not move the mouse. | Subscription. Without one, it is off in the morning. |
| [Glyphlow](https://github.com/blindFS/Glyphlow) | Selects and copies text, and runs actions on it. | Free, MIT |
| [Flash](https://github.com/aymericbeaumet/flash) | Labels and a grid, plus a launcher, a status bar and window tiling. Needs macOS 13. | Free, MIT |
| [VimiumNative](https://github.com/abilkhan024/vimium-native) | Labels, search, a grid and scrolling. | Free, MIT |
| [Keyfari](https://github.com/hodgekou/keyfari) | Labels, search and scrolling. Needs macOS 14. Has a preview for Windows. | Free, GPL |
| [Keyway](https://github.com/Njuhobby/keyway) | Labels from the app or the screen image, scrolling, dragging and moving windows. Needs macOS 13. | Free, AGPL |
| [JUMP](https://github.com/alvaldes/jump) | Labels, search and scrolling. Needs macOS 26. | Free, GPL |
| [Hinto](https://github.com/yhao3/hinto) | Labels and scrolling. Needs macOS 13. | Free, MIT |

## More tools for Windows

| Tool | What it does | Price and license |
| --- | --- | --- |
| [Neverclick](https://www.neverclick.com/) | Labels from the screen image, text selection and dragging. You set it up in a window. | Free, source not published |
| [KeySteer](https://github.com/dccif/KeySteer) | Labels, search, grids and steering, plus window tiling. Also runs on macOS. | Free, GPL |
| [Fluent Search](https://fluentsearch.net/) | A launcher. Its Screen Search puts labels on buttons, and can read text on screen. | Source not published |
| [Hunt and Peck](https://github.com/zsims/hunt-and-peck) | Labels on buttons. Last release in February 2023. | Free, no license file |
| [keynavish](https://github.com/lesderid/keynavish) | keynav for Windows. Splits the screen in halves, and reads the same config. | Free, GPL |
| [TPMouse](https://github.com/EsportToys/TPMouse) | Steering with inertia, and a grid. Last release in August 2023. | Free, GPL |
| [win-vind](https://github.com/pit-ray/win-vind) | Vim keys for Windows. No longer developed. | Free, MIT |
| [Mouseable](https://github.com/wirekang/mouseable) | Steering. No longer developed. | Free, MIT |

## More tools for Linux

| Tool | What it does | Runs on | License |
| --- | --- | --- | --- |
| [hints](https://github.com/AlfredoSequeida/hints) | Labels on buttons, dragging and scrolling. | X11, GNOME, KDE, Sway, Hyprland | GPL |
| [wl-kbptr](https://github.com/moverest/wl-kbptr) | A grid, halves, and labels from the screen image. | Sway, Hyprland, niri and other wlroots desktops. Not GNOME. | GPL |
| [keynav](https://github.com/jordansissel/keynav) | Splits the screen in halves until you reach the target. | X11 only | Open source |
| [mouseless](https://github.com/jbensmann/mouseless) | Steering, scrolling and key remapping. | X11 and Wayland | MIT |
| [Stochos](https://github.com/museslabs/stochos) | A grid of letters with a smaller grid inside. | X11, wlroots desktops, macOS | GPL |
| [Hyprwarp](https://github.com/bluedeep/hyprwarp) | A grid of labels, then steering and scrolling. | wlroots desktops. Not GNOME or KDE. | MIT |
| [mousefree](https://github.com/swaits/mousefree) | A grid of two-key cells, dragging and scrolling. | wlroots desktops, US keyboard | MIT |
| [nomouse](https://github.com/yuyudhan/nomouse) | Labels, search and scrolling. | X11, Sway, Hyprland, macOS, Windows | Apache 2.0 or MIT |

If you come from keynav, Neru's [bisect](../guide/using-neru.md#bisect) also cuts
the screen in half with each key. Neru has it on Wayland too.

## Browser extensions

[Vimium](https://github.com/philc/vimium),
[Vimium C](https://github.com/gdh1995/vimium-c),
[Surfingkeys](https://github.com/brookhong/Surfingkeys),
[Tridactyl](https://github.com/tridactyl/tridactyl) for Firefox and
[Vimari](https://github.com/televator-apps/vimari) for Safari label the links of a
web page. They are free and open source.

An extension can do more with a web page than a desktop tool. It opens links in new
tabs, goes back in your history and searches your bookmarks. It works only inside
the page. Neru also works in the toolbar, in other apps and on the desktop.

You can use both. To keep `F` for the extension, leave Neru on its own hotkeys.

## Built into your system

| System | Tool | What it does |
| --- | --- | --- |
| macOS | [Full Keyboard Access](https://support.apple.com/guide/mac-help/navigate-your-mac-using-full-keyboard-access-mchlc06d1059/mac) | `Tab` moves from one control to the next, and `Tab` with `F` searches them. |
| macOS | [Mouse Keys](https://support.apple.com/guide/mac-help/control-the-pointer-using-mouse-keys-mh27469/mac) | The number pad moves the cursor. Without one, the keys around `K` do. You cannot type while it is on. |
| Windows | [Mouse Keys](https://support.microsoft.com/windows/9e0c72c8-b882-7918-8e7b-391fd62adf33) | The number pad moves the cursor, clicks and drags. |
| Windows | [PowerToys](https://learn.microsoft.com/en-us/windows/powertoys/mouse-utilities) | Its Gliding cursor places the cursor with guide lines and one key. A free download from Microsoft. |

## Correct this page

Open a PR that changes `docs/project/comparison.md`, or
[an issue](https://github.com/y3owk1n/neru/issues) if you prefer. Link to the page
that shows the fact. If you make one of these tools, you are welcome to
change how it is described.

To add a tool, it must move or click the mouse from the keyboard, and people must
be able to download it today.
