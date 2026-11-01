# Changelog

This file documents all notable changes to this project. The project uses semantic versioning for the implementation and a separate version for the language specification.

## Unreleased

- Updated GitHub Actions to the Node 24 releases: checkout v7.0.1, setup-go v7.0.0, upload-artifact v7.0.2, download-artifact v8.0.2, and attest-build-provenance v4.2.2.
- Disabled the unused Go module cache in the CI and release workflows.
- Documented the branch protection limitation for private repositories on the GitHub Free plan.
- Reorganized the public documentation into `docs/` and rewrote it in simple English.
- Added design, architecture, engineering, testing, roadmap, embedding, and decision records.
- Moved the normative grammar to `docs/grammar.ebnf`.
- Rewrote `README.md` as the public cover and `AGENTS.md` as the operating handbook and knowledge base entry point. Updated every documentation path reference.
- Defined the branch strategy for `main`, `dev`, `staging`, temporary work branches, and hotfixes.
- Added `.markdownlint-cli2.jsonc` and `scripts/check_docs_links.py` for local documentation checks.
- Added a specification errata section. Marked version 0.1.0 as internal and not published.
- Clarified the public API status, REPL session work accounting, safe-integer conversion exceptions, deadline coverage, and release verification steps.
- Added `-v`, `-h`, and `basa --` to the CLI help and tests.
- Preserved valid top-level strings in `teks`, interpolation, and `tampilkan`. The display budget now applies only to list expansion. A 2,097,152-character string round-trips exactly.
- Added a depth budget that expressions and blocks share. A recursive function with deeply nested blocks now fails with a runtime error, not a fatal stack overflow.
- Propagated stdout write failures as runtime errors with exit code 1, including version, help, file execution, and the REPL.
- Rejected integer literals and integer-shaped conversion inputs above 2^53-1 instead of rounding them silently.
- Removed the per-call `[]rune` allocation from `panjang` on strings larger than 1 MiB.
- Added an optional `SetStepLimit` host guard and a bounded interpreter fuzz target.
- Added GitHub Actions CI for Linux and Windows, formatting, vetting, the full suite, and short fuzz runs.
- Fixed modulo to follow Python for fractional and large operands.
- Made the checker reject statically known null/list/boolean operands even when the other operand has no static type.
- Accepted empty descending ranges and valid one-element ranges above 2^53-1 without unsafe integer conversion.
- Bounded `tanyaAngka` retries with `SetStepLimit`.
- Removed full-string quoting and `[]rune` copies from list display, and made large-string indexing allocation-free.
- Made error carets account for escaped tabs and control characters. Fixed long-line spans, empty trailing lines, and BOM alignment. Avoided splitting the whole source to display one line.
- Rejected double BOMs, fixed the EOF backslash diagnostic, and made REPL diagnostics session-absolute with correct source lines.
- Made REPL line and buffer limits count content without trailing LF or CRLF terminators. Added a per-entry line cap and reported unterminated strings immediately. Kept the REPL explicitly line-oriented.
- Made sure that the opened file handle is a regular file, so FIFOs, devices, and Windows named pipes are rejected. Opened Unix sources in non-blocking mode.
- Ignored SIGPIPE on Unix so closed pipes use the documented exit-1 error path.
- Sanitized recovered panic output and removed the dead internal-error helper.
- Added range and diagnostic fuzz targets and expanded the interpreter fuzz input.
- Pinned CI actions. Added Dependabot, Go 1.22 and stable matrices, shuffle and cross-build checks, a SIGPIPE check, and a tag-triggered release workflow.
- Hardened releases with an exact Go version, normal and shuffled test gates, a version-injection smoke test, and per-target archives that contain `LICENSE` and `README.md`.
- Releases produce `BUILDINFO.txt`, `SHA256SUMS`, and build provenance attestations.
- The verify and build jobs have read-only permission for contents. Attestations use OIDC scope. A separate publish job has write scope.
- The workflow supports `--verify-tag`, prerelease handling, concurrency control, and draft-first updates for an existing release.
- Fixed the 2^63 singleton-range conversion that wrapped on amd64 and risked an infinite loop on arm64/wasm.
- Added `salin` to static type inference so list operands are rejected by the checker.
- Reported invalid UTF-8 at the first invalid byte's real line/column.
- Removed the parser-per-line REPL reparse and the session newline padding. Long REPL sessions and continuation input are linear again.
- Added a bound on diagnostic source retention, cached symbol snapshots, and a session work cap. The cap stops unbounded symbol copying for each submission.
- Normalized bare CR in REPL source, rejected double BOMs consistently, and improved EOF/incomplete diagnostics.
- Fixed display-width accounting for astral control characters, unsafe unquoted-text corrections, and global type changes within one REPL entry.
- Documented the 1 MiB `tanya` cap, made range-size errors exact, and distinguished input read errors from EOF.
- Made sure that the tool produced a valid "Maksud Anda" correction before showing it. Reported `tambah` as a reserved method name rather than a keyword.
- Made Windows release ZIPs recursive with binary, LICENSE, README, and example assertions. Removed a SIGPIPE-prone tar and grep pipeline, ignored Python bytecode, and documented portable checksum verification.
- Hardened release reruns with a stable artifact name and overwrite.
- The verify matrix now includes the pinned 1.27.3 toolchain. The release runs `govulncheck` on stable and pinned Go.
- The release makes sure that the remote tag matches and that the files match `SHA256SUMS` before publish.
- Accounted symbol-name bytes in the REPL session work limit, raised the cap to 5,000,000, and zeroed evicted diagnostic sources.
- Fixed session-absolute line accounting in the REPL for blank lines and for overlong, buffer-limit, and line-cap discards, including bare-CR and CRLF terminators.
- Added cooperative `SetDeadline` checks at Run start, every expression and statement, and expensive display, copy, and range loops, with a check before a conversion.
- Made integral `+`, `-`, and `*` results above 2^53-1 runtime errors instead of silent rounding.
- Documented that call depth 1000 is a hard ceiling with an effective recursion limit that can be lower.
- Added `govulncheck` to CI and release verification.

## 0.1.0 - internal, not published (2026-10-31)

- Added the first Go reference implementation of Basa: lexer, parser, semantic checker, tree-walking interpreter, CLI, and REPL.
- Added the Basa version 1.0 language specification (now in `docs/design.md`) and the normative grammar (now in `docs/grammar.ebnf`).
- Added the conformance suite, example programs, and the Turing machine simulator.
- Added resource limits for source size, token count, parser depth, call depth, range size, REPL line length, and REPL buffer length.
- Added UTF-8 validation, BOM handling, cycle detection for lists, safe index validation, diagnostic sanitization, and error redaction.
- Added `README.md`, `AGENTS.md`, `SECURITY.md`, and the Apache 2.0 license.
- Hardened deep list equality and copying, lexer token limits, REPL line and buffer limits, static checks for built-in arguments, diagnostic truncation, Unicode sanitization, and grammar fidelity.
- Removed the archived TypeScript prototype after Go parity.
- Added a fuzz target for the lexer, parser, and checker.
- Improved syntax diagnostics with span-aware carets, corrected code under "Maksud Anda", rule hints under "Petunjuk", and formal Indonesian wording.
- Added a global evaluation-depth guard, lazy range iteration, materialized-range, string, and display caps, a string-index cache, CRLF stdin handling, and non-finite arithmetic errors. Lowered the Go requirement to 1.22.
