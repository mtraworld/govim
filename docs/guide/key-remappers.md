# Key remappers

Using Neru next to a tool that changes what your keys do, such as kanata,
keyd or AutoHotkey.

Write Neru's hotkeys and mode keys as the keys the remapper sends. If you map
`caps` to `esc`, bind `Escape`.

To trigger Neru from such a tool instead of Neru's own hotkeys, see
[Drive Neru from another hotkey daemon](scripting.md#drive-neru-from-another-hotkey-daemon).

## macOS and Windows

kanata works with no setup on both, and so do AutoHotkey and PowerToys on
Windows. Start order does not matter.

## Linux with Wayland

Neru works with kanata, keyd, xremap, KMonad and input-remapper. Start, restart
or quit them in any order. When a remapper holds
a keyboard, Neru leaves that one alone and reads the keys the remapper sends.

Some remappers take every keyboard they find, Neru's too. Exclude Neru's
devices from those:

- **kanata**, in `defcfg`. Or list your own keyboards in
  `linux-dev-names-include`.

  ```lisp
  (defcfg
    linux-dev-names-exclude ("neru-keyboard-proxy" "neru-pointer-proxy" "neru-keyboard")
  )
  ```

- **keyd**, when `[ids]` has `*`. The three lines are the ids of Neru's
  devices, so copy them as they are, then run `sudo keyd reload`:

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

### What to expect

- If a remapper grabs a Neru device anyway, Neru releases every keyboard and
  logs why. Mode key capture stays off until the daemon restarts.
- Start the remapper outside a mode. Neru keeps the keyboards until the mode
  closes, and most remappers try only once.
- When a remapper starts or quits, or you plug in a keyboard while one runs,
  Neru leaves the keyboards free for five seconds. Hotkeys work in that time,
  and the focused app sees them too.
- Neru needs about 10 ms to let go of a keyboard when a remapper starts. A
  letter typed in that time can lose its Shift. A Neru hotkey held on that
  keyboard ends. So does a mouse drag, if the mouse button is on that keyboard.
- If the remapper's own device also moves the pointer, its movement passes
  through Neru's `neru-pointer-proxy`. You need to do nothing for that.
