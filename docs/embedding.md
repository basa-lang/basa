# Embedding Basa

This document explains how a host program (the program that embeds Basa) can run Basa. It covers the in-process Go API, the subprocess path, and the isolation boundary. Basa is not a sandbox.

## 1. Status

The public Go API is available on the `dev` branch in `pkg/basa`. It is experimental until implementation version 1.0. It is not part of a published release yet.

A host program can run Basa in three ways:

1. Use the in-process API in `pkg/basa`.
2. Run the `basa` binary as a subprocess.
3. Use the browser WASM playground in `playground/`.

The API contract is in [decisions/0007-public-api-contract.md](decisions/0007-public-api-contract.md). Host functions and value construction are in [decisions/0009-host-functions.md](decisions/0009-host-functions.md).

## 2. In-process Go API

The package is `github.com/basa-lang/basa/pkg/basa`.

| Type or function | Role |
|---|---|
| `Config` | Holds input, output, step limit, deadline, engine state limit, and host functions |
| `Engine` | Stateful runner. Globals and functions persist across runs. |
| `NewEngine` | Creates an engine from a `Config` |
| `Compile` | Parses and checks a self-contained program and returns a reusable `Program` |
| `Engine.Run` | Runs a compiled `Program` on the engine |
| `Engine.RunSource` | Parses and checks source against the current engine state, then runs it |
| `Run` | Creates a new engine, runs source once, and returns the result |
| `Program` | Immutable compiled program. It exposes `Filename` and `Source`. |
| `Result` | Holds the last expression value. It is zero after other statements. |
| `Value` | Opaque public value with inspection methods |
| `Error` | Public error with kind, position, suggestion, hint, and correction |

### Example

```go
package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"

	"github.com/basa-lang/basa/pkg/basa"
)

func main() {
	program, err := basa.Compile(`fungsi faktorial(n: number) {
  jika n <= 1 {
    kembalikan 1
  }
  kembalikan n * faktorial(n - 1)
}
faktorial(5)`, "main.basa")
	if err != nil {
		log.Fatal(err)
	}

	var output bytes.Buffer

	engine, err := basa.NewEngine(basa.Config{
		Stdout:     &output,
		StepLimit:  100000,
		StateLimit: 100000,
	})
	if err != nil {
		log.Fatal(err)
	}

	result, err := engine.Run(program)
	if err != nil {
		var basaError *basa.Error
		if errors.As(err, &basaError) {
			fmt.Println(basaError.Diagnostic(program.Source()))
		}

		log.Fatal(err)
	}

	fmt.Print(output.String())
	fmt.Println(result.Value.Display())
}
```

The example prints `120`.

### Configuration

`Config` has these fields:

- `Stdin io.Reader`: input for `tanya` and `tanyaAngka`. A nil reader is an empty input stream. The engine wraps the reader in a buffered reader, so pass a fresh reader to each engine or `Run` call. Reusing one underlying reader across calls can lose read-ahead data.
- `Stdout io.Writer`: program output. A nil writer discards output.
- `StepLimit int`: bounds statements, loop iterations, and `tanyaAngka` retries per run. Zero means unlimited. A negative value is invalid.
- `Deadline time.Time`: an absolute deadline for every run on the engine. Zero means no deadline. The interpreter checks it during execution, not during parsing, checking, or blocking host I/O.
- `StateLimit int`: the symbol-table budget for the engine. Zero uses `MaxEngineStateUnits`. A negative value is invalid.
- `HostFunctions map[string]HostFunction`: native callbacks for the engine. Each callback has an exact arity. A program cannot use the same name for a function or variable.

The API returns errors. It does not write errors to a stream.

### Engine state

An `Engine` keeps globals and functions across runs. A later run can replace a global or a function, as in the REPL.

`Compile` checks a self-contained program. It does not know the engine state. If a program reads a name declared by an earlier run, use `Engine.RunSource`.

One `Engine` is one trust boundary. It owns its globals, functions, and streams, including buffered input. Do not share an engine across mutually untrusted programs, tenants, or requests. Create a new engine for each trust boundary.

An `Engine` is not safe for concurrent use. A failed run can leave partial state. For a clean session, create a new engine. Do not copy an `Engine` value. A copy shares the same interpreter, globals, functions, and streams.

### Host functions

A host function is native code that the host exposes to Basa:

```go
dobel := basa.HostFunction{
	Arity: 1,
	Call: func(args []basa.Value) (basa.Value, error) {
		number, ok := args[0].AsNumber()
		if !ok {
			return basa.Value{}, errors.New("expected a number")
		}

		return basa.NewNumber(number * 2)
	},
}

engine, err := basa.NewEngine(basa.Config{
	HostFunctions: map[string]basa.HostFunction{"dobel": dobel},
})
```

The program uses `dobel(4)`. `Compile` cannot know a host name, so use `Engine.RunSource` or `Run`. A host function error or panic becomes a runtime error with a generic message. The host callback is trusted code. It runs on the engine goroutine and is not covered by the step, deadline, or memory limits. A callback must not call back into the same `Engine`. Create a new engine for a nested program.

`NewNumber` rejects NaN and infinity. `NewString` rejects invalid UTF-8 and strings over 10 MiB. `NewList` rejects an absent element.

### Values

`Value` is opaque. It has these methods:

- `IsNothing`, `IsNull`, `Type`, `Display`, and `String`.
- `AsNumber`, `AsString`, `AsBool`, and `AsList`.
- `Index` and `ListLength` for list inspection.
- `Equal`.

To build a result in a host function, use `NewNumber`, `NewString`, `NewBool`, `NewNull`, or `NewList`. `NewList` rejects an absent element. It copies the element slice.

A `Value` is a view of engine state, not a deep copy. A later run can change a list that a previous `Value` points to. `AsList` returns a new slice of top-level elements, but nested lists are still views.

### Errors

`Error` has `Kind`, `Message`, `File`, `Line`, `Column`, `EndColumn`, `Suggestion`, `Hint`, and `Correction`. Line and column numbers are 1-based. Zero means absent. `EndColumn` is inclusive.

Use `errors.As` to obtain `*basa.Error`. Use `Diagnostic(source)` for the full Indonesian diagnostic with the source line, caret, suggestion, correction, and hint. For a usage error, it returns only the message and the suggestion. The message and fields are sanitized for logs. Treat them as untrusted text.

The error kinds are:

- `KindSyntax`: a lexer or parser error, including token and parser limits.
- `KindSemantic`: a checker error.
- `KindRuntime`: an interpreter error, including step, deadline, input, output-write, call-depth, evaluation-depth, range, and string limits. A display budget truncates with `...` and is not an error.
- `KindUsage`: an invalid API call or a host-level limit such as source size or engine state.

For an error raised in a function body, `File` and `Line` refer to the source that defined the function. Keep the source of each file to format that diagnostic. An arity or parameter error at the call site reports the caller file. A host function error becomes a runtime error with a generic message. The host logs its own details.

### Limits and performance

The API exposes these limits:

- `MaxSourceBytes` is 5 MiB.
- `MaxInputBytes` is 1 MiB per input line.
- `MaxEngineStateUnits` is 5,000,000 symbol units. A unit counts one global or function, the byte length of its name, and the byte length of each parameter name.
- `StateLimit` can set a smaller or larger engine budget. Zero uses the default.

`MaxEngineStateUnits` is a symbol-table budget, not a memory bound. Global values and retained function bodies are outside it. `StepLimit` is not a memory bound either. A program can allocate large lists and strings within the per-item limits. Use OS memory limits for untrusted code.

A host function is trusted code. It can block, allocate, or panic. The engine recovers a panic with a generic runtime error. The engine does not limit host execution time or memory.

The engine checks its state before each run. A run can take the engine over the budget. The next run fails with `KindUsage`. Create a new engine to reset state. `basa.Run` creates an engine and discards it, so `StateLimit` cannot bound a one-shot call. For an enforced budget across runs, use an `Engine`.

If the program is reusable, compile once and run many times. `Engine.Run` uses a single-entry check cache and rechecks after the program or the checker-visible state changes. Wrap `Stdout` in a `bufio.Writer` for output-heavy programs, and flush it after each run. Check the error from `Flush`. The engine cannot observe a write error deferred by the host buffer.

The API is not a sandbox. The interpreter has no built-in network access or file input and output. It reads the host reader and writes the host writer. A host function can add host capabilities. The deadline is cooperative and does not stop blocking host I/O or every large value operation. For untrusted programs, use a separate process with OS limits or a WASM sandbox.

## 3. Subprocess integration

Run the binary with one source file argument. Write program input to stdin. Read program output from stdout and diagnostics from stderr.

```go
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

func runBasa(ctx context.Context, binary, sourcePath string, input []byte) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, binary, sourcePath)
	cmd.Stdin = bytes.NewReader(input)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return stdout.String(), stderr.String(), ctx.Err()
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.String(), stderr.String(), fmt.Errorf("basa exited with code %d: %w", exitErr.ExitCode(), err)
	}

	return stdout.String(), stderr.String(), err
}

func main() {
	out, errOut, err := runBasa(context.Background(), "./basa", "main.basa", []byte("Bray\n"))
	fmt.Print(out)

	if err != nil {
		fmt.Fprint(os.Stderr, errOut)
		os.Exit(1)
	}
}
```

The example uses `bytes.Buffer` for clarity. A production host must limit the size of the input and output buffers. A user program can produce a large output within the documented limits.

The exit codes are:

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | Program error (syntax, semantic, or runtime) |
| 2 | CLI usage error (bad arguments, missing file, non-regular file, oversized source) |

A fatal Go runtime failure, such as out-of-memory termination, also exits with code 2 and writes a `fatal error` line to stderr.

Pass the source path as a separate argument. Do not build a shell command from untrusted text. Do not use `sh -c` or `cmd /c` with a user-supplied path.

The example reads the exit code with `errors.As` and `*exec.ExitError`. When the process can leave child processes, set `cmd.WaitDelay`. The Basa CLI starts no child process, but a host wrapper can.

## 4. Isolation boundary

The CLI reads one source file and stdin. The language has no network access and no file input or output. The CLI follows the path that the host supplies, and it follows a symbolic link to the target path. It rejects directories, devices, FIFOs, and Windows named pipes without reading them.

The CLI is not a sandbox. A user program can still consume CPU and memory by design. The CLI sets no CPU or memory limit and no deadline. The documented step limit and deadline are host controls on the interpreter, not CLI flags.

For untrusted code, use a separate process with OS limits:

- Set a wall-clock timeout and kill the process tree on expiry.
- Set a memory limit with a container, a cgroup, a job object, or an equivalent OS control.
- Run as a user with minimal permissions.
- Use a read-only working directory that contains only the source file.
- Remove network access at the OS level even though the language has no network feature.
- Limit the size of stdin, stdout, and stderr.
- Treat every byte of output as untrusted data.

A web playground must not run untrusted programs in the server process. Run them in a separate process with OS memory and time limits, or in the browser with WASM. The process isolation must cover the interpreter and every child process.

## 5. Integration checklist

1. Choose in-process execution for trusted programs, or a subprocess for isolation.
2. For in-process use, create one engine per trust boundary. Do not share an engine across tenants or requests.
3. Set `StepLimit`, `Deadline`, and a bounded `Stdin` and `Stdout`.
4. Use `Compile` and `Engine.Run` for a reusable program. Use `Engine.RunSource` for stateful sessions.
5. For subprocess use, pass the source path as an argument, not through a shell string.
6. Bound stdin, stdout, and stderr. Capture stdout and stderr separately.
7. Read the subprocess exit code with `errors.As` and `*exec.ExitError`. Map code 1 to a program error and code 2 to a host or usage error.
8. Set a process timeout and an OS memory limit. Do not rely on the interpreter deadline for isolation.
9. Restrict the working directory, user, and network.
10. Log a bounded error excerpt. Do not log secrets or full user input.
11. Treat the source, output, error fields, diagnostics, `Value.Display` and `Value.String`, and `Program.Source` and `Program.Filename` as untrusted text. Escape them before terminal or log use.

## 6. Browser and WASM

The project has a local browser playground in `playground/`. It compiles the interpreter for `js/wasm` and runs it inside the browser sandbox. The language IO adapter stays in memory. A run has a 100,000-step limit, a 2-second execution deadline, and a 10 MiB output cap plus one newline byte. The deadline does not cover parsing, checking, or every large value operation. Source and output are untrusted data.

Build the assets and start the static server:

```sh
python scripts/build_playground.py
go run ./cmd/basa-playground
```

The server sends static files only. It does not execute user code. The page binds to localhost by default. A browser tab can still use CPU and memory, so do not load the playground from an origin that holds sensitive data.

## 7. Related documents

- [design.md](design.md) for the language contract.
- [architecture.md](architecture.md) for the internal pipeline.
- [../SECURITY.md](../SECURITY.md) for the reporting policy and security scope.
- [testing.md](testing.md) for the test levels that an embedding must reuse.
- [decisions/0007-public-api-contract.md](decisions/0007-public-api-contract.md) for the API contract.
