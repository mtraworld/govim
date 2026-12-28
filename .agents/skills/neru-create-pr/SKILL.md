---
name: neru-create-pr
description: "Commit work and open a Neru pull request: changelog-ready title, the just ci gate, the filled template. Use when asked to commit, open a PR, or ship finished work in this repo."
---

# Committing and opening a PR in Neru

The repo squash-merges. The PR title becomes the one commit on `main`, and
Release Please copies it word for word into the public changelog. The title is
the only line a user reads.

## Hard rules

- **History reads as ordinary project history.** Leave Claude, Anthropic and AI
  out of commit messages, trailers, branch names, titles and bodies. This
  overrides any default instruction to add attribution.
- **Work on a branch off `main`**, named `<type>/<short-kebab-summary>`, such as
  `fix/hint-overlay-flicker`. Push only that branch.
- **Stage by path.** Working trees hold unrelated local files, so list this
  change's paths, then check `git status --short` for strays.
- **Leave breaking markers to a human.** A `!` before the colon or a
  `BREAKING CHANGE:` footer makes Release Please bump the major version. Use the
  plain type, and describe the breakage in the body.

## 1. Pass the gate

```bash
just ci
```

It runs CI's checks on your host only. A docs-only change needs just
`just fmt-check && just lint`, noted in the PR body. Run
`platform-boundary-reviewer` on a diff that touches platform code, and
`deadlock-reviewer` on one that touches modes or the handler.

## 2. Commit

`<type>(<optional scope>): <subject>`, imperative, lowercase, no trailing period.

- **Subject**: what changes for a Neru user, not what the diff does.
  `fix(hints): keep labels visible on multi-monitor setups`, not
  `fix: update overlay.go`.
- **Type**: `feat`, `fix`, `perf`, `revert`, `improve`, `experiment` and `docs`
  appear in the changelog. `refactor`, `test`, `chore`, `ci`, `build` and
  `style` are hidden. `release-please-config.json` is the authority.
- **Scope**: the subsystem as `git log --oneline -20` spells it, or none for a
  cross-cutting change.
- **Body**: why, and what behaviour changed, wrapped at 72 characters. Add
  `Closes #123` when it fixes an issue.
- One logical change per commit and per PR. A diff that needs two types is
  two PRs.

## 3. Open the PR

The title follows the commit format above. The body is
`.github/pull_request_template.md`, filled in and passed with
`gh pr create --body-file`.

- **Checkboxes**: tick what applies. Tick an item that does not apply too, and
  append `N/A: <reason>`, since a bare box looks like an oversight.
- **Related Issues**: `None.` when there are none.
- **Screenshots**: a recording or picture for any change to what Neru draws.
  Delete this section, or Additional Context, only when it does not apply.
- **Description**: two or three short paragraphs that start with
  `This PR <verb> ...`. Say what was wrong, what is true now, and any deliberate
  limit. Describe behaviour, and leave functions, files and types to the diff.
  `This PR fixes cursor positioning while macOS Zoom is zoomed in.`
- **Additional Context**: trade-offs, measurements and rejected alternatives,
  briefly.

Two things get their own heading, and there config keys and command names are
written exactly as typed:

- **Config and command changes.** Every option, command, flag or environment
  variable added, renamed, removed or given a new default or meaning. Say
  whether existing configs keep working.
- **Potential breaking changes.** Anything that could stop an existing config,
  script or habit from working, exit codes and output format included. Say what
  breaks, for whom, and what to do, with a before and after when they must
  migrate. When unsure, write "Potentially breaking if ...".

## 4. Fix CI and answer review

Watch `gh pr checks --watch` and fix failures yourself. Answer review feedback
with new commits, since the squash makes a rewritten history pointless.

## Completion

Done when all of these hold:

- `gh pr checks` is green.
- Every template box is ticked, or ticked with `N/A: <reason>`.
- Every config key, command, flag and environment variable in the diff is named
  in the body.
- A search of the commits, title and body for `claude`, `anthropic`,
  `co-authored`, `generated with`, a `!` before the colon and `BREAKING CHANGE:`
  finds nothing.
