# 0004. Documentation structure

- Status: Accepted
- Date: 2026-11-01
- Amended by: [0011](0011-charter-and-governance.md), which adds `docs/charter.md` and `docs/governance.md` as policy owners

## Context

The project had many Markdown files in the root. Some files mixed language design, engineering, testing, and history. Two public files were Indonesian, while the project wanted one documentation language for a wider audience. A new reader and an AI agent had no clear entry point.

## Decision

- The root keeps only standard project files: `README.md`, `AGENTS.md`, `CHANGELOG.md`, `SECURITY.md`, and `LICENSE`.
- `README.md` is the public cover for humans and AI. It gives the identity, the status, the quick start, and links.
- `AGENTS.md` holds the operating rules and is the knowledge base entry point. It holds the rules, the invariants, the source-of-truth map, and links.
- `docs/` holds the detailed knowledge base. Each file has one purpose.
- `docs/design.md` owns language semantics.
- `docs/grammar.ebnf` owns syntax.
- `docs/architecture.md` owns the implementation structure.
- `docs/engineering.md` owns workflow, branches, and release.
- `docs/testing.md` owns test levels and evidence.
- `docs/roadmap.md` owns future direction.
- `docs/embedding.md` owns host integration.
- `docs/decisions/` owns decision records.
- Public documentation is English and follows the simple English rules.
- `catatan/` stays local, Indonesian, and ignored by Git.
- Do not copy normative text between files. Link to the owner.

## Consequences

A reader has one entry point and a clear path. A writer must update the owner file and the links in the same change. A duplicated fact can drift, so the project forbids duplication.

The README code block remains the first `basa` block because the conformance suite reads it. A change to that block must update the test expectation.

## Links

- [../../README.md](../../README.md)
- [../../AGENTS.md](../../AGENTS.md)
- [../README.md](../README.md)
