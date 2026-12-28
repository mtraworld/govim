# Security policy

## Supported versions

Only the **latest release** gets security fixes. They are not back-ported to
older versions.

## Reporting a vulnerability

**Do not open a public GitHub issue for a vulnerability.** Report it privately in
one of these ways:

1. **GitHub Security Advisories (preferred).** Open
   [Report a vulnerability](https://github.com/y3owk1n/neru/security/advisories/new).
   Only maintainers can see the advisory it creates.
2. **Direct contact.** If you cannot use the advisory form, reach
   [@y3owk1n](https://github.com/y3owk1n) on GitHub.

Include:

- what the vulnerability is and what an attacker gains from it
- steps to reproduce it, or a proof of concept
- the versions affected
- a fix, if you have one

You get a reply within **48 hours**, and a fix or a mitigation plan within
**7 days** once the vulnerability is confirmed. The release notes credit you
unless you ask to stay anonymous.

## Security model

This section says what Neru can access and who can control it, which decides what
counts as a vulnerability.

### Permissions

Neru reads the names, roles and positions of on-screen elements, watches the
keyboard for its hotkeys and modes, and sends mouse and key events. What the
system asks you to allow for that depends on the platform:

- **macOS:** the Accessibility permission. Vim mode and the screen-reading hint
  strategies also need Screen Recording.
- **Linux:** on Wayland, the `input` group and a writable `/dev/uinput`, plus
  your desktop's consent for remote control and screen sharing where it asks. The
  `input` group lets every program you run read the keyboard, not only Neru. X11
  needs nothing.
- **Windows:** nothing.

Neru uses this access only for keyboard navigation and the commands you bind. It
does not store or log what you type, the text of elements, or the text it reads
from the screen. On Linux it keeps your desktop's consent as tokens in
`~/.local/state/neru/`, readable only by you.

### No network access

Neru makes no network connections. It has no telemetry, crash reports or update
check. The CLI and the daemon talk over a **Unix domain socket** on macOS and
Linux, and a **named pipe** on Windows.

### IPC

Only the user who runs the daemon can reach its endpoint:

- The socket has mode `0600` inside a `0700` directory that user owns.
- The named pipe has that user's SID in its name, and a security descriptor that
  names only that SID.
- On macOS and Linux the daemon also reads the connecting process's uid from the
  kernel and serves only its own user.

The paths are in [IPC protocol](docs/reference/ipc.md#endpoint).

### Who can drive Neru

The endpoint refuses other users. It does not refuse other programs you run. Any
process running as you can send the daemon any command and use Neru's permissions
through it. For example, `neru query hints` returns the titles of the elements in
the focused window, `neru run` runs `exec` steps, and the action commands click
anywhere on screen.

That process could also edit your `config.toml` and bind an `exec` step, so
restricting single commands would protect nothing. Your user account is the
boundary. Run only programs you trust.

### Native code

Neru calls macOS APIs through Objective-C in `internal/adapter/platform/darwin/`,
and Linux display and input libraries through C in
`internal/adapter/platform/linux/`. Memory errors, such as a buffer overflow or a
use after free, are most likely there.

## Scope

**In scope:**

- privilege escalation through the permissions Neru holds
- another user running commands through the daemon
- memory errors in the native code
- information disclosure, such as element text in a log
- a dependency vulnerability with a realistic way to exploit it

**Out of scope:**

- an attack that needs root or administrator access first
- a process already running as you that drives Neru, see
  [Who can drive Neru](#who-can-drive-neru)
- denial of service against the local daemon, which you can restart
- vulnerabilities in the operating system or its accessibility API
- social engineering
