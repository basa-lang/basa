# 0008. List element replacement

- Status: Accepted
- Date: 2026-11-03

## Context

Version 1.0 left P10 open. A program could add an element with `tambah`, but replacing one element required building a new list. That workaround copies the whole list and obscures the intent.

Version 1.0 has no public release. The project can add an additive feature before the first release without breaking a valid existing program. A source that called the unknown `ganti` method before is not a valid version 1.0 program.

## Decision

Version 1.1 adds one list method:

```basa
nilai.ganti(indeks, nilai_baru)
```

- `indeks` must be a finite integer from 0 to the last index.
- A negative, fractional, or out-of-range index is a runtime error.
- An empty list has no index to replace.
- The method changes the list in place and returns no value.
- The cycle rule from `tambah` applies. The new value must not be the list itself or contain the list.
- Direct index assignment (`nilai[indeks] = x`) stays out of the language.
- `ganti` stays available as a normal identifier. A version 1.0 program that uses `ganti` as a variable or function name keeps its behavior.

The grammar already supports this form through the generic method call.

## Consequences

Valid version 1.0 programs keep their behavior. A source that called the unknown `ganti` method before now succeeds. The checker and interpreter gain one explicit, checked mutation path. Direct index assignment remains a larger grammar and checker change, so it stays deferred.

The language specification moves to version 1.1. The implementation version remains 0.1.0 until a release.

## Links

- [../design.md](../design.md) section 7.14, section 11, and section 12
- [../grammar.ebnf](../grammar.ebnf)
- [../roadmap.md](../roadmap.md) section 7
