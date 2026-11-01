# Embedding Basa

This document explains how a host program (the program that embeds Basa) can run Basa today and how the planned Go API will work. It also explains the isolation boundary. Basa is not a sandbox.

## 1. Status

Version 0.1.0 has no public Go API. The packages under `internal/` are private to this module. See [architecture.md](architecture.md) section 9 for the package boundary. A host program can run Basa in two ways:

1. Run the `basa` binary as a subprocess. This is the supported path today.
2. Wait for the planned `pkg/basa` package. This package is not available in version 0.1.0.

A browser host can use a future WASM build. No WASM build exists today.

## 2. Subprocess integration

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

## 3. Isolation boundary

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

## 4. Planned Go API

The planned package is `pkg/basa`. It is experimental until implementation version 1.0. The shape below is a plan. It is not available in version 0.1.0.

| Type or function | Role |
|---|---|
| `Config` | Holds IO, step limit, and deadline for one engine |
| `Engine` | Stateful runner. Global state persists across `Run` calls. |
| `NewEngine` | Creates an engine from a `Config` |
| `Compile` | Parses and analyzes source and returns a reusable `Program` |
| `Run` | Runs a `Program` on an engine or through a stateless helper |
| `Result` | Holds the value, output, and error information |
| `Value` | Opaque public value. Host code can inspect it through methods, not fields. |

The internal interpreter already exposes `SetStepLimit` and `SetDeadline`. The public API will expose equivalent controls when it lands:

- A step limit for statements, loop iterations, and `tanyaAngka` retries.
- A cooperative deadline for wall-clock safety.
- A bounded IO adapter.
- An error type that maps to the documented kinds and exit codes.

The `Value` type will be opaque so the project can add map and record values later without breaking the API.

A stateful engine is suitable for a REPL or a long-lived service that runs trusted programs. A stateless helper is suitable for one-shot execution. Neither mode is a sandbox.

## 5. Integration checklist

1. Build a release binary or pin a known commit.
2. Pass the source path as an argument, not through a shell string.
3. Bound stdin, stdout, and stderr.
4. Capture stdout and stderr separately.
5. Read the exit code with `errors.As` and `*exec.ExitError`. Map code 1 to a program error and code 2 to a host or usage error.
6. Set a process timeout. Do not rely on the interpreter deadline from the CLI.
7. Set an OS memory limit and a process count limit.
8. Restrict the working directory, user, and network.
9. Log the exit code and a bounded error excerpt. Do not log secrets or full user input.
10. Treat the source, the output, and the diagnostics as untrusted data.

## 6. Browser and WASM

A browser host needs a WASM build of the interpreter. The build does not exist yet. A browser host must:

- Run the interpreter inside the browser sandbox.
- Keep the language IO adapter in memory.
- Prevent direct host file or network access.
- Apply a step limit and a deadline.
- Treat the source and output as untrusted data.

The Go compiler can target `js/wasm` and `wasip1/wasm`. The project will need a separate build target, a test matrix, and a documented memory model before it ships a WASM build.

## 7. Related documents

- [design.md](design.md) for the language contract.
- [architecture.md](architecture.md) for the internal pipeline.
- [../SECURITY.md](../SECURITY.md) for the reporting policy and security scope.
- [testing.md](testing.md) for the test levels that an embedding must reuse.
