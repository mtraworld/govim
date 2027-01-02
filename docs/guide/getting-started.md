# Getting started

From a fresh install to your first click without the mouse. If Neru is not
installed yet, start with [Installation](installation.md).

1. [Start the daemon](#start-the-daemon)
2. [Grant permissions](#grant-permissions)
3. [Bind your first hotkey](#bind-your-first-hotkey), on Linux only
4. [Try it](#try-it)

## Start the daemon

Neru runs in the background and waits for its hotkeys. Skip this step if the
installer already started it.

- **macOS:** open `Neru.app`.
- **Windows:** open Neru from the Start Menu.
- **Linux:** run `neru launch` in a terminal. It keeps running there until you
  quit Neru, so use a second terminal for other commands.

`neru launch` works on macOS and Windows too. To check that Neru is running, run
`neru status`.

On first launch, Neru asks whether to create a config file. Neru works without
one, so you can choose **Use Defaults (No Config)** on macOS or **No** on Windows,
and create it later. Until you answer, `neru status` says that Neru is not
running. Linux shows a notification instead and starts right away.

## Grant permissions

### macOS

**Accessibility** lets Neru read your keys, find buttons and click. Neru asks for
it at launch and starts by itself once you allow it. Open **System Settings >
Privacy & Security**, then:

| macOS | Where to allow Neru |
| :---- | :------------------ |
| 26 and earlier | **Accessibility** |
| 27.0 to 27.2 | **Device Control and Data Access** |
| 27.3 and later | **System & App Protection Override** |

On macOS 27.3 and later, macOS shows no prompt of its own:

1. Click **Open System Settings** in Neru's alert. It opens the right list.
2. Click **+** and pick Neru under **Recently Requested**.
3. Click **Override System Protections** and allow it. Do not use **Choose
   Apps**, the default button. It limits Neru to the apps you pick, and Neru
   treats that as not granted.

**Screen Recording** can wait. Only vim mode and the
[hint strategies that read the screen](hints.md#change-how-neru-finds-elements)
need it, in hints or in `neru action snap`, and Neru asks the first time you use one. Click **Request Permission**,
then **Open System Settings**, and turn on Neru in the list. Neru restarts by
itself once you allow it.

If a permission does not take after an upgrade, see
[Troubleshooting](troubleshooting.md#permissions).

### Linux

On X11 there is nothing to grant. On Wayland, Neru needs the `input` group and
a udev rule. Follow [Linux setup](linux.md) first, then come back here.

### Windows

There is nothing to grant. To click in apps that run as administrator, Neru has
to run as administrator too, see
[Platform support](../reference/platform-support.md#apps-that-run-as-administrator).

To check the permissions on any platform, run `neru doctor`.

## Bind your first hotkey

### macOS and Windows

Nothing to do. Neru comes with these hotkeys:

| Mode | macOS | Windows |
| :--- | :---- | :------ |
| Hints | `Cmd+Shift+Space` | `Ctrl+Shift+Space` |
| Recursive grid | `Cmd+Shift+C` | `Ctrl+Shift+C` |
| Bisect | `Cmd+Shift+B` | `Ctrl+Shift+B` |
| Grid | `Cmd+Shift+G` | `Ctrl+Shift+G` |
| Scroll | `Cmd+Shift+S` | `Ctrl+Shift+S` |

In a config file the first key is written `Primary`, as in
`"Primary+Shift+Space" = "hints"`. It means `Cmd` on macOS and `Ctrl` on Windows
and Linux. Vim mode, monitor select and modes you declare yourself
have no hotkey until you bind one.

### Linux

> [!NOTE]
> **Linux ships no global hotkeys**, so none collide with terminal shortcuts
> such as `Ctrl+Shift+C`. Bind your own before you can use Neru.

1. Create a config file with `neru config init`.
2. Open `~/.config/neru/config.toml` and find the commented-out `[hotkeys]`
   table. Uncomment it and replace its `Primary+Shift` keys with your own, for
   example:

   ```toml
   [hotkeys]
   "Ctrl+Alt+Space" = "hints"
   "Ctrl+Alt+C" = "recursive_grid"
   "Ctrl+Alt+S" = "scroll"
   ```

   Keep one `[hotkeys]` table, since a second one makes the file fail to parse.
3. Run `neru config reload`.

On Wayland without the `input` group, `[hotkeys]` do nothing. Bind `neru hints`
and the other modes in your compositor instead, see
[Global hotkeys on Wayland](linux-desktops.md#global-hotkeys-on-wayland).

## Try it

1. Click into any app, such as your browser.
2. Press the hints hotkey. A short label appears on each thing you can click.
3. Type a label. The cursor moves there, and fresh labels appear.
4. Press `Shift+L` to click.
5. Press `Escape` to leave.

No labels? See [Troubleshooting](troubleshooting.md#hints-and-grids).

<a id="write-a-config-file"></a>
## Where to go next

- **Learn the other modes.** [Using Neru](using-neru.md) takes about ten
  minutes.
- **Click as soon as you type a label.** Most people want this. It is the first
  of the [recipes](recipes.md#click-as-soon-as-a-hint-is-typed).
- **Change keys, colors or anything else.** Start with
  [Configuring Neru](configuring.md).
