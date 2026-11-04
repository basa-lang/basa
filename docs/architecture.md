# Architecture

This document describes the reference implementation of Basa. It covers the pipeline, the packages, the data flow, the error flow, and the points where the implementation enforces a limit. [design.md](design.md) defines the language. [grammar.ebnf](grammar.ebnf) defines the syntax.

## 1. Constraints

The implementation follows these constraints:

- It uses the Go standard library only.
- It builds one native binary for each target. The binary has no external runtime.
- A program that does not call a host function is deterministic for the same source, input, and limits. A deadline can stop at a different point.
- The language has no network access and cannot read or write files. See [../SECURITY.md](../SECURITY.md) for the boundary.
- The interpreter is single-threaded and starts no goroutines.
- Each interpreter instance owns its own global scope. There is no shared mutable state between instances.
- Packages under `internal/` are private to this module. The public Go API lives in `pkg/basa` on the `dev` branch.

## 2. Pipeline

```text
source -> lexer -> tokens -> parser -> AST -> checker -> AST -> interpreter -> output
```

| Stage | Package | Input | Output | Responsibility |
|---|---|---|---|---|
| CLI input | `cmd/basa` | File path or stdin | Source text | Make sure that the path, the file handle, and the size are valid. |
| Lexer | `internal/lexer` | Source text | Tokens | Reject invalid UTF-8, strip one leading BOM, remove comments and whitespace, enforce the string escape rules, decode numbers, and enforce the token limit. |
| Parser | `internal/parser` | Tokens | AST (abstract syntax tree) | Apply the grammar, decode string parts, handle interpolation, enforce precedence and associativity, and enforce the nesting limit. |
| Checker | `internal/checker` | AST | Accepted AST or a semantic error | Resolve names, scopes, reserved names, arity, annotations, `global`, `kembalikan`, `lanjut`, and `berhenti`. Reject statically known type errors. |
| Interpreter | `internal/interpreter` | AST | Values, output, or a runtime error | Execute statements and expressions. Own scopes, calls, loops, built-ins, input, and runtime limits. |

Supporting packages:

| Package | Responsibility |
|---|---|
| `internal/ast` | Defines the syntax tree nodes and source positions. |
| `internal/value` | Defines runtime values, display, equality, copying, type names, number parsing, and value limits. |
| `internal/basaerr` | Defines the single error type and the diagnostic formatter. |
| `internal/builtins` | Defines the built-in names and arities shared by the checker and the interpreter. |
| `pkg/basa` | Public in-process API. It wraps the pipeline and exposes configuration, host functions, programs, results, values, errors, and engine state. |

## 3. Package map

```text
.
├── cmd/basa/                  CLI, REPL, file handling, signals, exit codes
├── internal/
│   ├── ast/                   Syntax tree and positions
│   ├── basaerr/               Error type and diagnostic formatting
│   ├── builtins/              Built-in names and arities
│   ├── checker/               Semantic analysis
│   ├── interpreter/           Tree-walking execution
│   ├── lexer/                 Source to tokens
│   ├── parser/                Tokens to AST
│   └── value/                 Runtime values and value limits
├── cmd/basa-playground/       Local static server for the playground
├── examples/                  Runnable Basa programs
├── pkg/basa/                  Public in-process API
├── playground/                Browser WASM playground
├── scripts/                   Release, docs, and playground build helpers
├── tests/                     Conformance and fuzz tests, and testdata
├── docs/                      Knowledge base
└── .github/                   CI, release workflow, and Dependabot
```

The `internal/` path is a Go rule. A package under `internal/` is importable only by code in this module. The rule keeps the implementation private. The supported host API is `pkg/basa`.

## 4. Data flow and state

The CLI reads one source file or one REPL submission, then calls the same pipeline. The stages do not share mutable state. The lexer returns tokens. The parser returns an AST. The checker returns an error or accepts the AST. The interpreter runs the AST.

The interpreter owns:

- The global scope.
- The call stack.
- The depth counter that expressions and blocks share.
- The optional step counter and deadline.
- The optional string rune cache and rune-count cache. Both share one 4 MiB source-text budget and one 64-entry budget.

Runtime values are `float64`, `string`, `bool`, `value.NullType`, `*value.List`, and the internal `value.NothingType` marker for a procedure call. A string is immutable. A list uses reference semantics. `salin` returns a deep copy.

The REPL creates one interpreter and keeps it alive for the session. Each submission runs through the lexer, parser, checker, and interpreter. The checker receives the current global types and the current function names. The REPL allows a global redeclaration and a function replacement so a user can correct an earlier entry.

The `pkg/basa` API uses the same pipeline. `Compile` runs the lexer, parser, and a state-free checker pass. `Engine.RunSource` clears the compiled-program cache on entry and checks against the current engine state. `Engine.Run` keeps a single-entry check cache. It rechecks on the first run, on a different compiled `Program` identity, and after the checker-visible state changes. The engine tracks its symbol-table units in constant time. It also skips re-registering the exact same syntax tree, such as a repeated `Engine.Run` of one `Program`.

## 5. Error flow

The lexer, parser, checker, interpreter, and CLI all use `*basaerr.Error`. The type records a kind, a message, a line, and a column. It also records an optional end column, a suggestion, a hint, a correction, and a file name.

The kinds are:

| Kind | Source | Typical exit code |
|---|---|---|
| `Syntax` | Lexer or parser | 1 |
| `Semantic` | Checker | 1 |
| `Runtime` | Interpreter | 1 |
| `Usage` | CLI argument, file handling, or a REPL limit | 2 for the CLI, 1 for the REPL |

The session-work limit ends the session immediately with exit code 1. The line, buffer, and entry limits discard the pending submission and continue the session. The final exit code is 1. If the rest of an overlong line exceeds the CLI drain budget, the CLI discards the remaining stream and ends the session. The kind describes the error category. The process that receives the error decides the exit code.

`basaerr.Format` renders an error against the current source. `basaerr.FormatAt` renders an error against a local source line while keeping a session-absolute header line. The formatter adds the source line, a caret, the suggestion, the correction under `Maksud Anda:`, and the hint under `Petunjuk:`.

The CLI writes program output to stdout and errors to stderr. A failed stdout write becomes a runtime error with exit code 1. The `stdio` type keeps the first write error and the first read error. The interpreter reads them through optional interfaces.

A recovered panic becomes a sanitized internal-error message. The CLI never prints a panic value or a Go stack trace.

## 6. Resource limits and enforcement points

The limits use MiB (mebibytes). One MiB is 1,048,576 bytes.

| Limit | Enforced in | Mechanism |
|---|---|---|
| Source size 5 MiB | `cmd/basa` and `pkg/basa` | `maxSourceBytes` in the CLI and `MaxSourceBytes` in the API. |
| Token count 200,000 | `internal/lexer` and `internal/parser` | `lexer.MaxTokens` and `parser.maxTokens`. |
| Parser nesting 512 | `internal/parser` | `maxDepth`. |
| Call depth 1000 | `internal/interpreter` | `maxCallDepth`. |
| Shared evaluation and block depth 10,000 | `internal/interpreter` | `maxEvalDepth`, charged by expressions and blocks. |
| Lazy range 10,000,000 | `internal/interpreter` | `maxRangeElements`. |
| Materialized range 1,000,000 | `internal/interpreter` | `maxMaterializedRange`. |
| String length 10 MiB | `internal/interpreter` | `value.MaxStringBytes`, enforced on interpolation and string concatenation. |
| List display 1,000,000 runes | `internal/value` | `MaxDisplayRunes`. |
| List display and copy depth 1000 | `internal/value` | `MaxValueDepth`. |
| Safe integer 2^53-1 | `internal/lexer`, `internal/value`, and `internal/interpreter` | `MaxSafeInteger` and explicit result checks. |
| `tanya` input 1 MiB | `internal/interpreter` and `pkg/basa` | `MaxInputBytes` in the interpreter and the bounded API reader. |
| REPL line content 1 MiB | `cmd/basa` | `maxLineBytes`. |
| REPL buffer content 1 MiB | `cmd/basa` | `maxReplBufferBytes`. |
| REPL entry 10,000 logical lines | `cmd/basa` | `maxReplLines`. |
| REPL session work 5,000,000 symbol units | `cmd/basa` | `maxReplWork`. |
| Diagnostic source retention 8 MiB or 10,000 entries | `cmd/basa` | `maxReplSourceBytes` and `maxReplSourceEntries`. |
| Engine state budget | `pkg/basa` | `Config.StateLimit` or `MaxEngineStateUnits`, checked against `interpreter.StateUnits` before each run. |
| Step limit | `internal/interpreter` and `pkg/basa` | `Config.StepLimit` and the internal `SetStepLimit`, enforced by statements, loop iterations, and `tanyaAngka` retries. |
| Deadline | `internal/interpreter` and `pkg/basa` | `Config.Deadline` and the internal `SetDeadline`, enforced by `enterDepth`, `tick`, expensive display, copy, and range loops, and before a conversion. |

The limit table in [design.md](design.md) is the normative list for language users. The step, deadline, and engine state controls are exposed through the public API. They are not a sandbox and do not bound memory.

## 7. CLI and REPL

The CLI accepts these forms:

```text
basa <berkas.basa>   run a program
basa                 start the REPL
basa --              start the REPL
basa -- <berkas>     run a file whose name starts with -
basa --versi, -v     print the version
basa --bantuan, -h   print usage
```

The CLI maps a success to exit code 0, a program error to 1, and a CLI usage error to 2. A REPL limit error exits 1.

File handling has these steps:

1. Call `os.Stat`. Reject a missing path or a path that is not a regular file.
2. Reject a file larger than 5 MiB.
3. Open the file with the platform-specific `openSourceFile`. On Unix, the open uses `O_NONBLOCK` and clears it after the open so a FIFO does not hang.
4. Call `file.Stat`. Reject a handle that is not a regular file, including a device, a FIFO, or a Windows named pipe.
5. Read at most 5 MiB plus one byte. Reject an oversized result.

The lexer strips one leading BOM. It rejects a second BOM and invalid UTF-8 as syntax errors with exit code 1.

On Unix, `signal_unix.go` ignores SIGPIPE. A closed output pipe then reaches the normal write-error path.

The REPL reads logical lines, tracks open delimiters, and runs one balanced submission at a time. A logical line ends with LF, CRLF, or CR. It keeps an absolute line counter, a bounded list of submission sources for diagnostics, and a session work counter. A blank line and a discarded line still advance the absolute line number. A line that is too long, a buffer that is too large, or an entry above the line cap causes a discard.

## 8. Concurrency and determinism

The interpreter uses no goroutines and no shared mutable state across instances. Two interpreters can run in separate goroutines without sharing a scope, a cache, or a limit counter.

The language has no clock, random source, network, or file input. A program that does not call a host function produces the same output and exit code for the same source and input. A host-set deadline is an external control. A run that hits the deadline can stop at a different point, so the deadline is not part of the language's deterministic result.

## 9. Public API

The public API is `pkg/basa` on the `dev` branch. It is experimental until implementation version 1.0 and is not part of a published release yet. See [embedding.md](embedding.md) and [decisions/0007-public-api-contract.md](decisions/0007-public-api-contract.md).

The API provides:

- `Config` with input, output, step limit, deadline, and engine state limit.
- A stateful `Engine` for repeated runs.
- `Compile` and a reusable `Program`.
- `Engine.Run` and `Engine.RunSource`.
- A stateless `Run` helper.
- A `Result` with an opaque `Value`.
- Host functions with an explicit arity and callback.
- A public `Error` with kind, position, suggestion, hint, and correction.

`pkg/basa` wraps the same lexer, parser, checker, and interpreter. It enforces the source size, input line, step, deadline, and engine state limits. Host callbacks are trusted code outside those limits. It returns errors instead of printing them.

A `Program` is immutable and safe to reuse across engines. An `Engine` is not safe for concurrent use. One engine is one trust boundary: it owns its globals, functions, and streams, including buffered input. Two engines share no mutable state unless the host passes a `Value` from one engine to the other.

The engine state budget counts globals, functions, names, and parameter names. It is a symbol-table budget, not a memory bound. Global values and retained function bodies are outside it. The deadline is cooperative and does not cover parsing, checking, blocking host I/O, or every large value operation.

The API is not a sandbox. Untrusted programs need a separate process with OS limits or a WASM sandbox.

## 10. Extending the pipeline

A syntax change follows this order:

1. Update `grammar.ebnf`.
2. Update `design.md`.
3. Add or change the token in `internal/lexer`.
4. Add or change the parser rule and AST node.
5. Add checker rules.
6. Add interpreter behavior.
7. Add conformance and regression tests.
8. If a package, a limit, or a flow changes, update `docs/architecture.md`.
9. Run formatting, vetting, and the full test suite.
10. Request code review.
11. When the change touches input, limits, file handling, or error output, request a security review.

A new built-in follows a shorter path:

1. Add the name and arity to `internal/builtins`.
2. Add static analysis rules in `internal/checker`.
3. Add runtime behavior in `internal/interpreter`.
4. Add tests for success, wrong type, wrong arity, and null.
5. Update `design.md` and the changelog.

## 11. Trade-offs

The tree-walking interpreter is small and easy to change. It is slower than a bytecode virtual machine. The project accepts this trade-off for version 0.x.

One number type keeps the language small. The safe-integer rule prevents silent rounding above 2^53-1 while fractional and exponent forms stay available.

Immutable strings and reference lists are predictable. `ganti` adds one checked mutation path without a general index assignment. Decision 0008 records the choice. P10 is implemented in version 1.1.

Top-level functions only keep name resolution and hoisting simple. The language has no closures.

The rule that uses only the standard library keeps the build reproducible and the attack surface small. It also means the project must write its own tooling.

The CLI is not a sandbox. Isolation belongs to the host process or the browser. The playground runs the interpreter in browser WASM. Its local server sends static files only.

## 12. Known gaps

The language gaps are in [design.md](design.md) section 11. The public API is on the `dev` branch and is not in a published release yet. It has host functions and list inspection, but no function values or deep host mutation API. This implementation has no bytecode compiler or virtual machine. CI runs the race detector on Linux with cgo and builds the browser WASM playground.
