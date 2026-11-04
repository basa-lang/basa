# Roadmap

This document describes the direction of Basa. It lists the work that comes next, the reason for the order, and the decisions that are still open. It is a plan, not a promise. A feature enters the language only after a design decision, an implementation, tests, and review.

## 1. Direction

Basa is a base language for learning programming. The current focus is the language itself: its semantics, its safety, its implementation, and its documentation. Frameworks come later. A framework built on an unstable language can make a design mistake hard to correct.

The order is:

1. Make the foundation complete and trustworthy.
2. Add the language features that users need most.
3. Add tooling that helps users write and run programs.
4. Add frameworks and an ecosystem.

## 2. Principles

- Compatibility first. A new feature must not break a valid existing program.
- One decision at a time. A large feature needs a design record before code.
- Security by design. A feature that reads files, loads code, or uses the network needs a threat model first.
- Test before release. A feature is not done until its failure modes are tested.
- Small implementation. Prefer the smallest change that solves the problem.
- No speculative feature. A feature needs a user need, not a guess.

## 3. Phase 0: foundation

| Work | Status | Notes |
|---|---|---|
| Documentation knowledge base | Done | Root files, `docs/` structure, and decision records |
| Charter and governance | Approved | Purpose, priority order, feature budget, proposal process, security response, and maintainer rules |
| Public Go API | Implemented on `dev`, not released | `pkg/basa` with config, engine, compile, run, host functions, opaque values, errors, tests, and fuzzing |
| Test levels and CI expansion | Done for the current scope | Public API tests, fuzzing, markdownlint, link checks, and race with cgo run in CI. Staticcheck and gosec are still planned. |
| Branch strategy | Defined | `main`, `dev`, `staging`, and temporary work branches |
| Release hardening | Done in the Unreleased section | Checksums, attestations, pinned toolchain, draft-first publish. SBOM, signed artifacts, and a reproducible build are goals for the first public release. |

The public API is experimental until implementation version 1.0. It is implemented on the development branch. It covers the stateful engine, the stateless helper, `Compile`, `Program`, `Result`, host functions, the opaque `Value`, public errors, and limits. See [embedding.md](embedding.md) for the API.

## 4. Phase 1: language core

These features are proposed. `ganti` is implemented. The rest are not. The order reflects dependency and user value. Each feature needs its own design record.

| Order | Feature | Reason | Main risk |
|---|---|---|---|
| 1 | List element replacement | A list that cannot change an element forces a full rebuild for each change. `ganti` is implemented in 1.1. Direct index assignment stays out. | Changes the mutation model and the checker rules. This is decision P10. See [design.md](design.md) section 12. |
| 2 | More list and string methods | Users need methods to remove, insert, sort, search, split, and join values | Method dispatch, reserved names, and return types |
| 3 | `map` type | Key and value data is a basic need | Key equality, hash rules, and deterministic iteration order. This is decision P8. See [design.md](design.md) section 12. |
| 4 | Records or structs | Named fields make data easier to read and inspect | Type system extension and field access rules |
| 5 | Modules and imports | A program needs to grow beyond one file | Path resolution, cycles, and isolation |
| 6 | File input and output | Programs need to read and write data | A model of the resources that a program can access, and a sandbox policy, are required first |
| 7 | Error handling | A program needs a way to recover from a failure | A choice between result values and exceptions changes control flow |
| 8 | Nested functions and closures | Reusable local behavior and callbacks | Environment capture and memory limits |
| 9 | Bytecode compiler and virtual machine | Better speed and a path to a smaller runtime | Large rewrite, only after the semantics are stable |

User evidence can change the order. A feature that adds a security boundary, such as file I/O, waits for a threat model and a security review.

## 5. Phase 2: tooling

| Work | Reason | Notes |
|---|---|---|
| Web playground | Let users try Basa without installation | Local browser WASM playground is in `playground/`. The server sends static files only. |
| Formatter | Keep a consistent style | Needs a stable syntax tree and a style decision |
| Linter | Catch common mistakes | Needs a rule set and false-positive testing |
| Editor syntax highlighting | Make the language easier to read | A grammar file for common editors |
| Indonesian learner guide | Help a beginner with limited English | Companion guide for the core concepts, examples, and exercises |
| Source-to-source compiler to Python | Offer a bridge for users who move beyond Basa | Reuses the lexer, parser, and checker |

The playground is not a server-side interpreter. User programs can consume CPU and memory by design. The playground must use process isolation with OS memory and time limits, or a browser sandbox. See [embedding.md](embedding.md) section 4.

## 6. Phase 3: ecosystem and frameworks

Frameworks start only after the language, the tooling, and the security model are stable. A framework needs a stable module system, a standard library, and a release process for packages.

Possible directions:

- A standard library for strings, lists, maps, files, and time.
- A package format and a registry with signed packages.
- Web, data, and command-line frameworks.
- Editor and build tool integration.

No framework work starts until Phase 1 and Phase 2 have a stable base.

## 7. Deferred decisions

| ID | Decision | Current status |
|---|---|---|
| P6 | English keyword aliases other than `print` | Deferred until a real need appears. This is a compatibility decision. |
| P8 | `map` type and object-oriented programming with `kelas` | Deferred until the implementation is stable. Methods for built-in types can come first. |
| P9 | `bulat(x, n)` | Deferred until the rounding semantics are decided. |
| P10 | List element replacement | Implemented as `ganti(index, value)` in version 1.1. Direct index assignment stays out. |

## 8. Proposing a change

A new feature follows this path:

1. Write a short problem statement. Name the user need and the current workaround.
2. Write a design record in [docs/decisions/](decisions/README.md). The record states the options, the trade-offs, and the compatibility impact.
3. If the syntax changes, update [docs/grammar.ebnf](grammar.ebnf).
4. Update [docs/design.md](design.md) with the semantics and the limits.
5. Implement the smallest coherent change.
6. Add tests for success, failure, and boundary cases.
7. Run the full suite and the relevant fuzz targets.
8. Request code review.
9. When the feature touches input, files, limits, or executable content, request a security review.
10. Add a changelog entry.

A feature that cannot meet these steps stays out of the language.

## 9. Status summary

| Area | State |
|---|---|
| Language specification | Version 1.1, no public release yet |
| Reference implementation | Version 0.1.0, tree-walking interpreter |
| Documentation | Knowledge base is complete. Markdown lint and link checks run in CI. |
| Public API | Implemented on the development branch, not released |
| Test and CI expansion | Current scope complete |
| Language features | Version 1.1 is deliberately small. Phase 1 lists the next work. |
| Frameworks | Not started. They wait for a stable language and ecosystem. |
