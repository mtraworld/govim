---
name: neru-build-integration
description: "Build a tool on Neru's CLI, IPC socket, or Go client, against the installed version. Use when a Neru user wants a script, status bar, launcher or program that reads Neru's state or drives it."
---

# Building on Neru

Every command a hotkey runs is also a `neru` command and an IPC request. A
tool can do anything a binding can, read what Neru sees, and follow what it
does. The work has three parts:

- pick the right interface
- confirm the user's Neru has it
- write to the documented contract, not to what one run happened to print

The interfaces grow between releases, so check before writing code.

## Pick the interface

The table in `guide/integrations.md` maps what the user wants to the
interface that does it. Fetch it as shown in "Read the contract" below, and
choose from that table. A socket client also needs `reference/ipc.md` for the
protocol, and a Go program needs `go doc` on the module. Both need
`reference/cli.md` for what each command's fields mean.

Prefer the CLI for a script. It handles the endpoint, the timeout and the
error codes, and a shell tool needs nothing else. Use the socket or the Go
client for a long-running program, or for one that would otherwise start a
process per update.

## Check the installed version has it

Start with `neru agent-guide`, which describes the installed build.
`neru describe --json` and `neru schema ipc` then give its full vocabulary and
wire shapes offline. All three exist since v1.63.0.

When the binary and the docs disagree, the binary is right. Check each command
and flag the plan uses against its `--help`, and prefer `--help` to a man page,
which can belong to another install.

If the plan needs something the binary lacks, say what is missing and where it
exists: a later release, the nightly channel, or a build of `main`. Then stop,
or offer what this version can do and name the difference. Polling
`neru status --json` can stand in for `neru watch`, for example, but it wakes on
every tick and not only on a change.

For the Go client, get the module at the release tag, or `@main` for a nightly
or source build, then read its API:

```bash
go get github.com/y3owk1n/neru/v2/client@<ref>
go doc -all github.com/y3owk1n/neru/v2/client
```

`ERR_VERSION_MISMATCH` has two causes. From the CLI, the `neru` binary and the
running daemon are different builds, usually after an upgrade, and restarting
the daemon fixes it. From the Go client or a script that sends `protocol`, the
daemon speaks an older protocol. Upgrade Neru, or build against an older client.

## Read the contract at the installed version

`neru agent-guide` prints a link to the docs of the installed version, as
`https://github.com/y3owk1n/neru/blob/<ref>/docs/README.md`. Fetch a page from
`https://raw.githubusercontent.com/y3owk1n/neru/<ref>/docs/<page>`. A release
older than v1.63.0 has no `agent-guide`, so use the tag `neru --version`
prints, or `main` when it is not of the form `v1.2.3`. Before v1.57.0 the pages
had other names, listed in `docs/` at that tag.

Read `guide/integrations.md`, then `reference/ipc.md` and `reference/cli.md`
as the interface needs. A 404 means the release is older than the page. Read it
at `main` instead, and tell the user that anything it describes beyond what
`--help` lists is newer than their install.

Take the wire shapes, endpoint paths and response codes from the IPC reference,
and link to it from the code where a comment is needed.

## Look at real output first

Run the command the tool will depend on and look at what comes back before
writing a parser:

```bash
neru status --json
neru query hints --json | head -c 2000
neru watch --event mode_enter,mode_exit   # change modes, then Ctrl-C
```

For a socket client, look at the raw reply too. `neru doctor --json` reports
the endpoint under `ipc_endpoint.path`:

```bash
sock=$(neru doctor --json | python3 -c 'import json,sys; print(json.load(sys.stdin)["ipc_endpoint"]["path"])')
python3 -c 'import socket,sys; s=socket.socket(socket.AF_UNIX); s.connect(sys.argv[1]); s.sendall(b"{\"action\":\"status\",\"protocol\":1}"); print(s.makefile().readline())' "$sock"
```

Anything that reads the focused window reports the terminal when run from
one. That includes `query hints`, `query app` and one-shot programs built on
them. Run it as `sleep 3; neru query hints --json` and switch to the target
app. Give a one-shot tool the same delay.

When the user asks for something the output does not carry, such as an app's
display name where Neru reports a bundle id, say so and offer what is there.
Do not guess at a field.

## Follow the documented guarantees

The Rules in `neru agent-guide` apply to every tool: branch on error codes,
ignore unknown keys, use labels at once, keep screen text private. Beyond them:

- **No daemon, or paused.** Show each as a state of the tool. A CLI script tells
  a missing daemon from a refusal with `ipc_endpoint.reachable` in
  `neru doctor --json`. The Go client returns `ErrNoDaemon` for the first and a
  `*client.Error` with a `Code` for the second. The IPC reference lists which
  commands work while paused.
- **Transport failures**, such as a broken connection, are neither. Report them
  as they are.
- **Labels.** Select one by opening hints with the same flags and typing it with
  `neru action feed --mode`.
- **Watch.** Read the `reason` on `mode_exit` before showing a mode, or the
  display flashes idle on every switch. The stream ends when the daemon exits,
  so ask the user whether the tool should then exit or reconnect.
- **Output.** Flush after every line when another program reads it line by line.

## Run it

Run the finished tool against the user's daemon and show it working. For
example, the bar updates when a mode opens, or the click hits its target. A
one-shot tool works when its output matches the CLI's for the same query.
macOS has no `timeout` command, so limit a test run some other way, such as
a time limit inside the tool or a `kill` after it.

Then check the two states it will meet:

- **Paused.** Read `enabled` from `neru status --json` first. Run
  `neru stop`, confirm the tool shows Neru as paused, then run `neru start`
  only if Neru was enabled before, so the test leaves it as it found it.
- **No daemon.** On macOS and Linux, run the tool with both
  `XDG_RUNTIME_DIR` and `TMPDIR` set to an empty, short directory, such
  as one from `mktemp -d /tmp/nr.XXXXXX`. Nothing listens there, so the tool
  sees no daemon while the real daemon keeps running. A socket client
  with a path option can use a path that does not exist instead.
  On Windows, ask the user to quit Neru from its tray icon, then relaunch it
  with `neru launch`.

## Routing

- Hooks, hotkeys, macros, declared modes and any other config work go to
  `neru-setup-config`.
- What a command does goes to `neru-ask`. Neru itself misbehaving goes to
  `neru-troubleshoot`.
- A missing interface the tool needs is a feature request for
  `neru-file-issue`.

## Completion

Done when the tool has run against the live daemon and done its job, it shows
a paused Neru and a missing daemon as states, and Neru is left running or
paused as it was found. A Go program also passes `go vet`. Report any of these
you could not run.
