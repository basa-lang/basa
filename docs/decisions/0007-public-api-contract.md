# 0007. Public Go API contract

- Status: Accepted
- Date: 2026-11-02

## Context

A Go host needs to compile and run Basa programs in process. The packages under `internal/` are private, so the host cannot import them. The CLI as a subprocess works, but it adds process startup, file handling, and stream copying. The API must expose the interpreter without exposing internal packages, and it must keep safety controls available to the host.

The API is experimental until implementation version 1.0. A later version can add host functions, map values, and deeper value inspection without breaking this contract.

## Decision

The public package is `pkg/basa`.

### Configuration

```go
type Config struct {
	Stdin     io.Reader
	Stdout    io.Writer
	StepLimit int
	Deadline  time.Time
}
```

- A nil `Stdin` is an empty input stream.
- A nil `Stdout` discards program output.
- A zero or positive `StepLimit` bounds statements, loop iterations, and `tanyaAngka` retries per run. A negative value is invalid.
- A zero `Deadline` means no deadline. A nonzero deadline is absolute and applies to every run on that engine.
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
- `Compile` parses and checks a self-contained program. It does not know the engine state.
- `RunSource` parses and checks against the current engine state. It is the entry point for a session where a later program uses names declared by an earlier program.
- `Run` re-checks a compiled program against the current engine state before it runs.
- `Program` is immutable and safe to reuse across engines. It exposes `Filename()` and `Source()`.
- `Run` creates a new engine for one source and returns its result.

### Result and values

```go
type Result struct {
	Value Value
}
```

`Result.Value` is the value of the last top-level expression, or a zero `Value` for a statement that produces no value.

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

- `Error()` returns `Message`.
- `Diagnostic(source string) string` returns the full Indonesian diagnostic, including the source line and caret when the error has an internal diagnostic.
- Callers can use `errors.As` with `*basa.Error`.

### Resource limits

- `MaxSourceBytes` is 5 MiB.
- `MaxInputBytes` is 1 MiB per input line.
- `MaxEngineStateUnits` is 5,000,000 symbol units. A unit counts one global or function, the byte length of its name, and the byte length of each parameter name.
- The engine checks its state before each run. A run that pushes the engine over the limit is allowed to finish. The next run fails with a usage error. The host can create a new engine to reset state.

### Concurrency

- A `Program` is safe to run on multiple engines at the same time.
- An `Engine` is not safe for concurrent use.
- A `Value` is not safe for concurrent use with the engine that owns it.

### Security boundary

The API is not a sandbox. It has no network access and no file input or output. It writes to the host-provided writer and reads from the host-provided reader. It returns errors instead of printing them. Untrusted programs still need a separate process with OS limits or a WASM sandbox.

## Consequences

The host can compile once and run many times. A stateful engine supports a REPL or a session. A stateless helper keeps one-shot calls short. The opaque `Value` allows map and record values in a later version without breaking the API.

The API needs external tests, benchmarks, fuzz coverage, and documentation before release. Host functions and deeper value inspection are later work.

## Links

- [../embedding.md](../embedding.md)
- [../architecture.md](../architecture.md) section 9
- [../design.md](../design.md) section 10
- [../../SECURITY.md](../../SECURITY.md)
