# 0003. Frozen version 1.0 specification

- Status: Accepted
- Date: 2026-10-31
- P10: Implemented in version 1.1 by [0008](0008-list-element-replacement.md)

## Context

A language that changes its semantics without a version rule cannot support stable programs or future frameworks. The project needed a fixed point for the name, the command, the file extension, and the core semantics.

## Decision

- The language name is Basa.
- The command is `basa`.
- The source file extension is `.basa`.
- The project organization is `basa-lang`.
- The project froze the language specification at version 1.0 on 2026-10-31.
- A new feature must add behavior without breaking an existing program.
- Removing behavior, changing semantics, or breaking an existing program requires a major specification version and a new decision record.
- The implementation version is separate from the specification version.

## Consequences

Existing programs keep their meaning. Additive features can appear in a minor release. If a valid program can observe a limit change, the change is semantic. The project can ship implementation fixes without changing the language version.

The deferred decisions P6, P8, P9, and P10 were open in version 1.0. P10 is implemented in version 1.1 by [0008](0008-list-element-replacement.md).

## Links

- [../design.md](../design.md) sections 1, 10, 11, and 12
- [../roadmap.md](../roadmap.md) section 7
