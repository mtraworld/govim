---
name: neru-add-platform-feature
description: "Implement or stub a Neru capability for one OS or backend: port, file slot, stub, capability matrix, contract test. Use when a change touches internal/adapter/platform or a build-tagged file."
---

# Platform work in Neru

A good change goes in an existing file slot and crosses the boundary through a
port. It returns `CodeNotSupported` wherever it is unimplemented, and the
capability matrix lists it as unimplemented there.

## Before writing code

1. Read `internal/adapter/platform/AGENTS.md`. It is the one home for the
   rules this skill follows: the One Rule, file slots, the factory and Linux's
   runtime compositor axis, loud stubs, capability honesty, coordinates, and
   generated Wayland bindings. Also read the `darwin/` or `linux/` guide for
   the native boundary you touch.
2. Read `internal/adapter/platform/profile.go`. It is the source of truth for
   each subsystem's backend family, primary-modifier expectations, and whether
   a backend needs CGO. CGO is decided **per backend**, not per OS.
3. Read the port you're implementing in `internal/ports/`. If the capability
   has no port yet, define the interface there first and add a mock in
   `internal/ports/mocks`.

## Tests

- Unit tests with port mocks stay platform-neutral.
- Real-OS behavior goes in `*_integration_<os>_test.go` tagged
  `//go:build integration && <os>`.
- Contract tests check `CodeNotSupported` per subsystem, not per stub. Update
  the subsystem's existing one if there is one. Write a new one when a caller
  could read the stub's `nil` as success, so that a later "implementation"
  that silently does nothing fails a test.
  `internal/adapter/platform/AGENTS.md` names the ones that exist.
- On Linux, `cd test/desktop && niwa check <machine>` uses Neru on a real
  desktop. Run it for each desktop you touched.

## Docs (same change, not a follow-up)

`docs/contributing/porting.md` has the ownership table ("Documentation
Checklist"), and each fact has exactly one home. Capability status goes in
`docs/reference/platform-support.md`. The API or protocol behind it goes in
`docs/contributing/platform-internals.md`. Neither goes in
`docs/contributing/architecture.md` (shape only).
Linux setup details go in `docs/guide/linux.md` / `docs/guide/linux-desktops.md`.

## Completion

Done when all four hold:

- `just build-linux` and `just build-windows` pass for each target you touched,
  since build tags hide breakage from a host-only build. `just check-cross` is
  not enough alone, because it vets with CGO off.
- The capability matrix, the stub and the contract test agree on what works.
- The `platform-boundary-reviewer` agent has no open finding on the diff.
- The pre-commit gate from the root `AGENTS.md` passes. Name every platform you
  could not run the change on, so a maintainer can.
