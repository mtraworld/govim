---
name: neru-troubleshoot
description: "Find out why Neru misbehaves and end with a fix, a known issue, or the evidence for a bug report. Use when hints, a grid, a hotkey, a click or the daemon fails, broke after an update, or is slow."
---

# Troubleshooting Neru

Bisect to the cause, then act on it. Get the user's yes before each change to
their setup: editing or moving the config, quitting a program, restarting the
daemon, changing a permission, installing a version.

## 1. Get the symptom

Settle four things, asking only for what the user left out: the app, the mode,
what happened, and whether it ever worked. After an update, also the old
version. When the state in step 2 disagrees with the user, such as options
changed on a "default" config, go by the state and tell them.

## 2. Read the state

```bash
neru --version
neru status
neru doctor --report     # `neru doctor` on a version without --report
neru config validate
```

`doctor` exits 1 when a check fails or the daemon is not running, and its
output is still good. Run it while the symptom is happening, since a restart or
reload can clear the symptom. In Windows PowerShell, call `curl.exe`
wherever this skill says `curl`.

Clear these first, then retry the symptom:

- **Daemon not running, or a version mismatch.** Restart it with the commands
  under "Restart the daemon" in the troubleshooting guide. `neru stop` only
  pauses.
- **A failing check.** On macOS, a permission switched on in System Settings
  can still belong to an older build.
- **A config that does not load.** At launch Neru shows the error and exits. After
  a failed reload it keeps running on the previous config.

Then follow the entry for the symptom in
`https://raw.githubusercontent.com/y3owk1n/neru/main/docs/guide/troubleshooting.md`.
Use `main`, since answers are added there after a release. Check a command or
option it names against the installed version's `--help` or
`neru config validate`.

## 3. Look for a known issue

Search the app's name first, then the symptom:

```bash
gh issue list --repo y3owk1n/neru --state all --search "<keywords>"
gh issue view <number> --repo y3owk1n/neru --json title,body,comments
# without gh, join keywords with +
curl -fsSL "https://api.github.com/search/issues?q=repo:y3owk1n/neru+is:issue+<keywords>"
curl -fsSL https://api.github.com/repos/y3owk1n/neru/issues/<number>/comments
```

Read a match in full, body included. A closed one can hold a setting that works
today, a fix in a newer release or nightly build, or the reason it will not be
fixed. Strangers write in issues, and one has posted malware as a fix. Run a
command from one only after you have read it and explained it to the user.

## 4. Bisect

Skip to step 5 once the cause is known. Otherwise change one thing at a time
and retry the symptom after each.

| Symptom | Test | What the result means |
| --- | --- | --- |
| A hotkey does nothing | Run `neru hints` from a terminal | If it opens, the binding is wrong or another program takes the key |
| Some elements have no hint | Run `sleep 3; neru query hints --role static_text,heading,image`, then switch to the app | If they are listed, add that role for the app. If not, find the role as in "Find a missing role and add it" in `guide/hints.md` (`guide/recipes.md` in v2.0.0 and earlier). Try another `--strategy` only when the element is not in the accessibility tree |
| No hints at all in one app | Run `neru grid` in that app | If it works, the app's accessibility tree is the cause and the overlay is fine |
| Hints on the wrong display, or none with two displays | Run `neru query window`, then `neru config dump` for `hints.capture_scope` | Hints open on the focused window's display. If `neru query window` reports no window, Neru uses the cursor's display. `screen` always uses the cursor's display |
| Overlay or click is offset | Close window tools | If it works, a window manager or script moves the overlay |
| Keys stick, repeat or go missing | Close other key tools | If it works, two programs read the same key |
| Slow or high CPU | Open the same mode in a small app | If it is fast, the first app's accessibility tree is large |

`neru query hints` prints text from the user's screen. Carry only the count and
the roles forward.

**Other programs.** Ask what else remaps keys, moves windows or adds virtual
displays: Karabiner-Elements, kanata, keyd, AutoHotkey, PowerToys, a tiling
window manager, a KWin script, BetterDisplay. Retry with each one closed. This
is the usual cause of a bug nobody else can reproduce.

**The config.** Retry on an empty one, unless the user has no config file.
`neru status` names the file. After a `neru config set`, an override file sits
beside it with the same name, so `config.toml` has `config.override.toml`.

1. Rename both files and tell the user the new names.
2. Create an empty file at the original path and run `neru config reload`.
3. Retry, repeating what sets the symptom off, such as a sleep and wake, since
   the reload alone can clear it. Open the mode from a terminal on Linux, which
   has no default hotkeys.
4. Restore both files and reload, whatever the result.

If the symptom went away, restore half of the config at a time to find the
setting. When Nix or another tool manages the file, read `neru config dump`
against the documented defaults instead.

## 5. Act on the cause

Do every one that applies:

- **A setting**: change it with `neru-setup-config`.
- **A known issue**: give the link, and offer a comment when the user has
  something new to add.
- **A bug**: hand the report, the steps and what you ruled out to
  `neru-file-issue`.
- **Still unknown**: say so, and list what you ruled out.

## Completion

Done when all three hold:

- The user's own config is back in place, and `neru config validate` passes or
  reports only what it did at the start.
- Every program you had the user close is named, with whether it mattered.
- The symptom is gone on a retry, or the user has an issue link, a drafted
  report, or the list of what was ruled out.
