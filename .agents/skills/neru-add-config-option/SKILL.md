---
name: neru-add-config-option
description: "Add, rename or remove a Neru config.toml option through every link: schema, defaults, platform column, validation, example, docs. Use when a change touches a key in the TOML schema."
---

# Adding a config option to Neru

`internal/config/AGENTS.md` is the contract. It says what each link is, which
test fails without it, and which option shapes no test covers. Read it first.
This skill gives the order to work in.

## 1. Decide whether it should exist

An option is accepted only when no single default is right for everyone. If a
better default would do, change the default. If the need is unclear, say so
before you write code.

## 2. The five links every option has

Numbered as in the guide.

1. **Struct field** in `config.go`, inside its feature's sub-struct.
2. **Shared default** in `config_defaults.go`, assigned by name, with a comment
   that says what a zero value means.
3. **Example line** in `configs/default-config.toml`, which is the file users
   copy. Comment it out when there is no default. The three `*-only-config.toml`
   examples are partial, so touch one only when it shows that section. Every
   other file in `configs/` is someone's working file.
4. **Reference row** in `docs/reference/configuration.md`.
5. **Platform column** in `platform_support.go`. A column narrower than all
   three needs a note in words a user can read, since the load warning and
   `neru doctor` print it.

Then regenerate what is built from them:

```bash
just genschema
just gensupportref
```

## 3. The four links some options need

Go through each and decide:

- Does one platform need another default? **Platform override.**
- Can a user write a wrong value? **Validator**, called from
  `ValidateWithWarnings`. A string with fixed words gets an allowlist.
- Does the daemon run on a value other than the one written? **Derivation
  helper.**
- Does it only make sense beside another option? **Cross-field rule**, sent out
  as a warning.

## 4. Hot reload

Check that `neru config set <key> <value>` reaches the field, and that a reload
applies it. Say in the reference row when it needs a restart.

## 5. Tests

Cover the validator with the default, one accepted value and one rejected value,
in a table beside it. Cover a platform difference by hand, since no guardrail
sees one.

## Completion

Done when all three hold:

- `just test-foundation` passes. It runs every guardrail the guide names.
- The option has its row in `docs/reference/configuration.md`, which no test
  checks, and you have answered all four questions in step 3.
- The pre-commit gate from the root `AGENTS.md` passes.
