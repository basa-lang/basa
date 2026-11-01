# 0001. Indonesian keywords and English types

- Status: Accepted
- Date: 2026-10-31

## Context

Basa needs an identity that helps an Indonesian beginner start, while keeping a path to mainstream languages. A fully translated language adds a second vocabulary that a user must unlearn. A fully English language loses the local identity.

## Decision

- Keywords and built-in names are Indonesian.
- Type names are English: `number`, `string`, `boolean`, and `list`.
- Operators, symbols, and blocks follow the common C-family form.
- Identifiers are free and can use any Unicode letters.
- Every call uses parentheses.
- The only aliases are `&&`, `||`, `!`, `true`, `false`, and `print`.
- User-facing errors use formal Indonesian.

## Consequences

A user learns about 24 core words and one set of C-family symbols. The type names and operators carry over to other languages. English readers can read the type names and the code structure, but they cannot read the Indonesian keywords without a reference.

The alias rule stays small. `if` and `else` are not aliases. A future English keyword alias needs a new decision and a compatibility review.

## Links

- [../design.md](../design.md) sections 2, 3, and 4
- [../grammar.ebnf](../grammar.ebnf)
