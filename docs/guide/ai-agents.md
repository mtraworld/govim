# Use an AI agent

A coding agent such as Claude Code, Codex or Cursor can set up Neru, answer
questions about it, or build a tool on it. Give it Neru's skills, or one line in
its instructions file.

## Install the skills

```bash
npx skills add y3owk1n/neru --skill neru-ask --skill neru-setup-config --skill neru-troubleshoot --skill neru-file-issue --skill neru-build-integration
```

Add `-g` to install them for all projects. None of them needs a checkout of
Neru.

| Ask the agent to | Skill it uses |
| :--------------- | :------------ |
| Explain what Neru can do, and which command or option does it | `neru-ask` |
| Write, check and apply your config | `neru-setup-config` |
| Find out why something does not work | `neru-troubleshoot` |
| Turn a bug or an idea into a filled-in issue form for you to submit | `neru-file-issue` |
| Build a script or program on Neru's CLI, IPC socket or Go client | `neru-build-integration` |

## Without the skills

`neru agent-guide` prints a short guide written for the build you have. Point
the agent at it with one line in its instructions file, such as
`~/.claude/CLAUDE.md` or `AGENTS.md`:

```markdown
- Before doing anything with Neru, run `neru agent-guide` and follow it.
```

## With a chat assistant

An assistant that cannot run commands can read the guide too. Copy the output,
such as with `neru agent-guide | pbcopy` on macOS, and paste it in with your
question.
