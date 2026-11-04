# 0007. Public Go API contract

- Status: Accepted
- Date: 2026-11-02
- Supersedes: [0006](0006-public-go-api.md)
- Extended by: [0009](0009-host-functions.md)

## Context

A Go host needs to compile and run Basa programs in process. The packages under `internal/` are private, so the host cannot import them. The CLI as a subprocess works, but it adds process startup, file handling, and stream copying. The API must expose the interpreter without exposing internal packages, and it must keep safety controls available to the host.

The API is experimental until implementation version 1.0. Host functions and value construction are documented in [0009](0009-host-functions.md). Map values remain later work.

## Decision

The public package is `pkg/basa`.

### Configuration

```go
type Config struct {
	Stdin      io.Reader
	Stdout     io.Writer
	StepLimit  int
	Deadline   time.Time
	StateLimit int
}
```

This record is extended by [0009](0009-host-functions.md). `Config.HostFunctions` is defined there.

- A nil `Stdin` is an empty input stream.
- A nil `Stdout` discards program output.
- A positive `StepLimit` bounds statements, loop iterations, and `tanyaAngka` retries per run. Zero means unlimited. A negative value is invalid.
- A zero `Deadline` means no deadline. A nonzero deadline is absolute and applies to every run on that engine. The interpreter checks it during execution, not during parsing, checking, or blocking host I/O. It does not stop every large value operation.
- `StateLimit` is the engine symbol-table budget. Zero uses `MaxEngineStateUnits`. A negative value is invalid.
- `Stderr` is not part of the configuration. The API returns errors to the caller.

### Engine and programs

```go
func NewEngine(config Config) (*Engine, error)
func (e *Engine) Run(program *Program) (Result, error)
func (e *Engine) RunSource(source, filename string) (Result, error)
func Compile(source, filename string) (*Program, error)
func Run(source, filename string, config Config) (Result, error)
```

- `Engine` keeps global variables and functions across runs.
- A later run can replace a global or a function, as in the REPL.
- One `Engine` is one trust boundary. It owns its globals, functions, and streams, including buffered input. Do not share an engine across mutually untrusted programs, tenants, or requests. Do not copy an `Engine` value. A copy shares the same interpreter, state, and streams.
- The engine wraps `Config.Stdin` in a buffered reader. Pass a fresh reader to each engine or `Run` call. Reusing one underlying reader can lose read-ahead data.
- `Compile` parses and checks a self-contained program. It does not know the engine state.
- `RunSource` parses and checks against the current engine state. It is the entry point for a session where a later program uses names declared by an earlier program.
- `Run` re-checks a compiled program against the current engine state before it runs. A successful check is cached until the checker-visible state changes or a `RunSource` call clears the compiled-program cache. A `RunSource` call clears it after a parse or check failure too.
- `Program` is immutable and safe to reuse across engines. It exposes `Filename()` and `Source()`.
- `Run` creates a new engine for one source and returns its result.
- A failed run can leave partial state. Create a new engine for a clean session.

### Result and values

```go
type Result struct {
	Value Value
}
```

`Result.Value` is the value of the last top-level statement for an expression. It is a zero `Value` for any other statement.

`Value` is opaque. It exposes:

- `IsNothing() bool`
- `IsNull() bool`
- `Type() string`
- `Display() string`
- `String() string`
- `AsNumber() (float64, bool)`
- `AsString() (string, bool)`
- `AsBool() (bool, bool)`
- `AsList() ([]Value, bool)`
- `Equal(other Value) bool`

This record is extended by [0009](0009-host-functions.md). `Value.Index`, `Value.ListLength`, and the value constructors are defined there.

`AsList` returns a new slice of top-level elements. It is not a deep copy. A `Value` is a view of engine state, not an isolated snapshot.

### Errors

```go
type Kind string

const (
	KindSyntax   Kind = "syntax"
	KindSemantic Kind = "semantic"
	KindRuntime  Kind = "runtime"
	KindUsage    Kind = "usage"
)

type Error struct {
	Kind       Kind
	Message    string
	File       string
	Line       int
	Column     int
	EndColumn  int
	Suggestion string
	Hint       string
	Correction string
}
```

- `Error()` returns the sanitized `Message`.
- `File`, `Message`, `Suggestion`, `Hint`, and `Correction` are sanitized for logs. Treat them as untrusted text.
- Line and column numbers are 1-based. Zero means absent. `EndColumn` is inclusive.
- For an internal diagnostic, `Diagnostic(source string) string` returns the full Indonesian diagnostic with the source line and caret. For a usage error, it returns the message and the suggestion.
- Callers can use `errors.As` with `*basa.Error`.
- The kinds are syntax, semantic, runtime, and usage.
- Syntax covers lexer and parser errors.
- Semantic covers checker errors.
- Runtime covers interpreter errors and in-run limits.
- Usage covers invalid API calls, source size, and engine state.
- For an error raised in a function body, `File` and `Line` refer to the source that defined the function. The host must keep the source of each file to format that diagnostic. An arity or parameter error at the call site reports the caller file.

### Resource limits

- `MaxSourceBytes` is 5 MiB.
- `MaxInputBytes` is 1 MiB per input line. An overlong line returns a bounded sentinel and stops reading the stream without draining it. Create a new engine after an input limit error.
- `MaxEngineStateUnits` is the default 5,000,000 symbol units. A unit counts one global or function, the byte length of its name, and the byte length of each parameter name.
- `StateLimit` can set a different engine budget. A run that pushes the engine over the limit is allowed to finish. The next run fails with a usage error. The host must create a new engine to reset state. The one-shot `Run` helper creates and discards an engine, so `StateLimit` cannot bound a single `Run` call.
- `MaxEngineStateUnits` and `StateLimit` are symbol-table budgets, not memory bounds. Global values and retained function bodies are outside them. `StepLimit` is not a memory bound either.
- The interpreter has per-item range, string, display, call-depth, and evaluation-depth limits. A single expression can still allocate a large value within those limits. Use OS memory limits for untrusted code.

### Concurrency

- A `Program` is safe to run on multiple engines at the same time.
- An `Engine` is not safe for concurrent use.
- A `Value` is a view of engine state. It is not safe for concurrent use with the engine that owns it.

### Security boundary

The API is not a sandbox. It has no network access and no file input or output. It writes to the host-provided writer and reads from the host-provided reader. It returns errors instead of printing them. Untrusted programs still need a separate process with OS limits or a WASM sandbox.

The deadline is cooperative. It does not cover parsing, checking, blocking host I/O, or every large value operation. The step limit and the state budget do not bound memory. The host must set OS memory and time limits and must isolate each trust boundary.

## Consequences

The host can compile once and run many times. A stateful engine supports a REPL or a session. A stateless helper keeps one-shot calls short. The opaque `Value` allows map and record values in a later version without breaking the API.

The API has external tests, benchmarks, fuzz coverage, and documentation on the `dev` branch. Host functions and value construction are documented in [0009](0009-host-functions.md).

## Links

- [../embedding.md](../embedding.md)
- [../architecture.md](../architecture.md) section 9
- [../design.md](../design.md) section 10
- [../../SECURITY.md](../../SECURITY.md)
