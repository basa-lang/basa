# 0002. Go reference implementation

- Status: Accepted
- Date: 2026-10-31

## Context

The project needs a reference implementation that is stable, memory-safe, easy to distribute, and easy for a new contributor to read. The first prototype used TypeScript. The project removed it after the Go implementation reached the same behavior.

## Decision

- The project writes the reference implementation in Go 1.22 or newer.
- It uses the Go standard library only.
- It is a tree-walking interpreter.
- It builds one native binary for each target.
- It has no external runtime, no package manager, and no cgo requirement.
- The internal packages are private. A public API will live in `pkg/basa`.

## Consequences

The binary needs no external runtime, so a host can copy one file. The project has no third-party dependency to audit. Go's memory safety removes a class of low-level bugs. The tree-walking design is simple to change, but it is slower than a bytecode virtual machine. A bytecode compiler is a later option.

The project writes its own tooling because it has no dependency ecosystem. Release builds need a pinned Go toolchain and a cross-build matrix.

## Links

- [../architecture.md](../architecture.md) sections 1, 2, and 11
- [../engineering.md](../engineering.md) sections 7 and 8
