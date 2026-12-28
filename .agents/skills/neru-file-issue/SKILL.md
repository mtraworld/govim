---
name: neru-file-issue
description: "Draft and file a Neru bug report or feature request that fills the repo's issue form. Use when asked to report, open, file, or draft a GitHub issue for Neru."
---

# Filing an issue in Neru

Works for users and contributors, with or without a checkout.

## 1. Check that it belongs in an issue

Search open and closed issues, and discussions for a feature idea. On a match,
offer a comment there instead.

```bash
gh issue list --repo y3owk1n/neru --state all --search "<keywords>"
# without gh, join keywords with +
curl -fsSL "https://api.github.com/search/issues?q=repo:y3owk1n/neru+is:issue+<keywords>"
```

- Questions and config help go in
  [Discussions](https://github.com/y3owk1n/neru/discussions).
- A capability `neru doctor` reports as `stub` is a known gap, listed in
  `docs/reference/platform-support.md`.
- A bug nobody has tried without other keyboard and window tools, or on an
  empty config, goes through `neru-troubleshoot` first.

## 2. Read the form

```bash
base=https://raw.githubusercontent.com/y3owk1n/neru/main/.github/ISSUE_TEMPLATE
curl -fsSL "$base/bug_report.yml"        # or feature_request.yml
```

Read it from `main` even in a checkout, since GitHub shows that version. It
names every field, its `id`, and which are required.

## 3. Draft

Take every value from the user's machine or their own words, and ask for the
rest. What the form does not say:

- **Neru version**: the first line of `neru --version`.
- **OS version**: `sw_vers`, `winver`, or the distribution and compositor.
- **What happened**: what the user saw. A theory goes under additional context,
  marked as one.
- **Doctor output**: `neru doctor --report`, good even when it exits 1. A
  version without it has only `neru doctor`, so replace the user name in its
  paths and the account ID after `neru-` in the Windows pipe name.
- **Config**: only the sections involved, with macro contents and `exec`
  commands removed.
- **Problem or use case**, in a feature request: the need, not the mechanism.
  The maintainer judges the request by this field.
- **Contribution**: ticked only when the user offers a PR.
- **Title**: a plain sentence, with no commit prefix and no trailing period.

Show the user the whole draft, checked for names, paths and text from their
screen. It posts in public under their account, so wait for their yes.

## 4. File

```bash
gh api repos/y3owk1n/neru --jq .permissions.triage
```

**`true`: use `gh`.** It skips the form, so write each field as a `###` heading
with the form's label, in the form's order. Fence a field that has `render`, and
write each checkbox as `- [x]` or `- [ ]`. Set the labels yourself:

```bash
gh issue create --repo y3owk1n/neru --title "<title>" --label bug --body-file <draft>
```

Use `bug` or `enhancement`, a `platform: *` label or `cross-platform`, the
matching `area: *`, and `stub implementation` for replacing a
`CodeNotSupported` stub. `gh label list --repo y3owk1n/neru` lists them all.

**Anything else, or no `gh`: use a prefilled form.** Setting labels needs triage
access, and the form sets them for everyone. Put each text field in the link
under its `id`, percent-encoded:

```
https://github.com/y3owk1n/neru/issues/new?template=bug_report.yml&title=...&version=...&what-happened=...
```

Open or print the link, and say what to pick in each dropdown and checkbox. The
user submits it. GitHub refuses a very long link, so above about 6000
characters leave out `doctor` and `config` and give those to the user to paste.

## Completion

Done when every required field of the form has a real value, the user approved
the draft, and either `gh issue view <number>` shows it with its labels or the
user has the prefilled link and their dropdown choices.
