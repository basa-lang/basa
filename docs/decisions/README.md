# Decision records

This directory records the decisions that shape Basa. A decision record explains the context, the choice, and the consequences. It is a short history, not a second specification.

## When to write a record

Write a record for a decision that:

- Changes the language, the grammar, or a user-visible limit.
- Changes the public API or the release process.
- Adds a security boundary or removes one.
- Chooses between two designs with long-term cost.
- Sets a project rule that future work must follow.

## Format

Each file uses this structure:

```markdown
# NNNN. Title

- Status: Proposed, Accepted, Superseded, or Rejected
- Date: YYYY-MM-DD

## Context

Why the decision was needed.

## Decision

What the project will do.

## Consequences

What becomes easier, what becomes harder, and what must follow.

## Links

Related documents.
```

Use a four-digit number and a short kebab-case title, for example `0007-file-capability-model.md`.

An accepted record is immutable, except for its status, a supersession note, and a link repair. To change a decision, add a new record and mark the old one as superseded.

## Index

| Record | Title | Status | Date |
|---|---|---|---|
| [0001](0001-language-identity.md) | Indonesian keywords and English types | Accepted | 2026-10-31 |
| [0002](0002-go-reference-implementation.md) | Go reference implementation | Accepted | 2026-10-31 |
| [0003](0003-frozen-v1-specification.md) | Frozen version 1.0 specification | Accepted. P10 implemented by 0008 | 2026-10-31 |
| [0004](0004-documentation-structure.md) | Documentation structure | Accepted. Amended by 0011 | 2026-11-01 |
| [0005](0005-branch-strategy.md) | Branch strategy | Accepted | 2026-11-01 |
| [0006](0006-public-go-api.md) | Public Go API | Superseded by 0007 | 2026-11-01 |
| [0007](0007-public-api-contract.md) | Public Go API contract | Accepted | 2026-11-02 |
| [0008](0008-list-element-replacement.md) | List element replacement | Accepted | 2026-11-03 |
| [0009](0009-host-functions.md) | Host functions and value construction | Accepted | 2026-11-03 |
| [0010](0010-browser-playground.md) | Browser playground boundary | Accepted | 2026-11-03 |
| [0011](0011-charter-and-governance.md) | Charter and governance | Accepted | 2026-11-04 |
