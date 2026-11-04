# Security policy

## Supported versions

The current implementation version is 0.1.0. The project has no public release yet. Reports apply to the current `main` and `dev` branches. The public Go API is on `dev` and is experimental. After the first public release, security fixes apply to the latest stable release.

## Reporting a vulnerability

Do not open a public issue for a security problem. Use the private security advisory feature on GitHub. Include:

- A minimal reproduction.
- The affected version or commit.
- The observed behavior and the expected behavior.
- The platform details.

Maintainers will acknowledge the report, investigate it, and coordinate disclosure. The project owner acts as security responder during bootstrap. Do not publish details before a fix or a mitigation is available.

## Scope

Basa is a local command-line interpreter and an in-process Go API. The attack surface is:

- Source input to the lexer and parser.
- Semantic analysis and runtime evaluation of untrusted programs.
- The REPL, including multiline buffering and input handling.
- CLI file handling, including path resolution and file type checks.
- The public Go API, including the IO adapter, engine state, host functions, and public errors.
- The browser WASM playground and its static file server.
- Error formatting and diagnostic output.

The language has no network access and no file input or output. The CLI reads one source file and stdin. The in-process API reads the host reader and writes the host writer. The interpreter is not a sandbox.

A web playground must not execute untrusted programs in the server process. Run them in a separate process with OS memory and time limits, or in the browser with WASM. User programs can consume CPU and memory by design. If you embed the CLI or the in-process API in a service, apply external limits.

Do not give an untrusted program an endless input stream. `tanyaAngka` has no built-in retry cap, so it can loop until EOF or a host step limit. The CLI sets no step limit.

The implementation limits the size, depth, and display of input and values. The limits cover source, tokens, parser depth, call depth, evaluation depth, ranges, strings, list display, REPL lines and buffers, REPL session work, and `tanya` input. The implementation also limits integer literals, integer-shaped conversions, and integral `+`, `-`, and `*` results to the safe range. Fractional and exponent forms can be larger. The complete list is in [docs/design.md](docs/design.md) section 8.

The public Go API also enforces a 5 MiB source limit, a 1 MiB input line limit, and a symbol-table budget. It stops reading after an overlong input line and leaves the rest of the stream unread. Create a new engine after that error. The symbol-table budget is not a memory bound. Global values and retained function bodies are outside it.

The CLI makes sure that the opened file handle is a regular file. It rejects non-regular files, including FIFOs (named pipes on Unix) and Windows named pipes. Some Windows pipe paths fail during stat or open before a handle exists.

The lexer strips one leading BOM. It rejects a second BOM or invalid UTF-8 as a syntax error with exit code 1.

A failed stdout write stops execution with a runtime error and a non-zero exit code. On Unix, the CLI ignores SIGPIPE so a closed pipe follows that path. The CLI sanitizes recovered panics and never prints a panic value or a Go stack trace. Runtime error messages redact string and list values. Diagnostic output sanitizes control characters.

Public error fields are sanitized, but treat all diagnostics as untrusted text. Runtime messages can include numbers and host I/O error text. The full diagnostic is not HTML-safe.

The public Go API in `pkg/basa` exposes `Config.StepLimit`, `Config.Deadline`, `Config.StateLimit`, and `Config.HostFunctions`. A host function is trusted host code. It runs on the engine goroutine and is not covered by the language limits. A host callback must not call back into the same engine. A host callback error or panic becomes a runtime error with a generic message. The CLI sets none of them. The API is not a sandbox. An `Engine` owns its globals, functions, and streams, including buffered input, for its lifetime. Do not share one engine across mutually untrusted programs, tenants, or requests, and do not copy an `Engine` value. The engine wraps `Config.Stdin` in a buffered reader. Pass a fresh reader to each engine or `Run` call. `StateLimit` cannot bound the one-shot `Run` helper, which creates and discards its engine.

The deadline is cooperative and does not cover parsing, checking, blocking host I/O, or every large value operation. `MaxEngineStateUnits` and `StateLimit` are symbol-table budgets, not memory bounds. `StepLimit` is not a memory bound. A program can allocate large values within the per-item limits. Neither control replaces process or WASM isolation.

The browser playground runs the interpreter in browser WASM. Its local server sends static files only and does not execute user code. A run has a 100,000-step limit, a 2-second execution deadline, and a 10 MiB output cap plus one newline byte. The deadline does not cover parsing, checking, or every large value operation. A browser tab can still use memory for large values. Do not load the playground from an origin that holds sensitive data.

A fatal Go runtime failure, including out-of-memory termination, is outside interpreter control. The failure exits with code 2 and writes a `fatal error` line to stderr.

CI tests Go 1.22 and the current stable toolchain on Linux and Windows. It runs the shuffled suites and cross-builds the documented targets. It tests closed-pipe behavior, runs pinned `govulncheck` version 1.9.0, and fuzzes the front end, interpreter, ranges, diagnostics, and public API. The project pins actions to commit SHAs, CI jobs use read-only token permissions, and Dependabot tracks updates.

Tagged releases use a read-only validation matrix and a build job. The build job has read-only permission for contents and OIDC and attestation permissions. The build uses pinned Go 1.27.3 and packages every documented target with the license. It records build metadata and checksums. A separate publish job receives `contents: write` only to publish through the GitHub CLI.

Checksums are integrity checks. Authenticity comes from the attestation and the repository release page.

## Out of scope

- A vulnerability in the Go toolchain or the operating system.
- A denial of service from an intentionally expensive user program that the owner runs through the CLI directly.
- A path that the user supplies deliberately. The CLI reads exactly the requested path and is not a sandbox.

## Related documents

- [docs/design.md](docs/design.md) section 8 for the resource limits.
- [docs/architecture.md](docs/architecture.md) section 6 for the enforcement points.
- [docs/embedding.md](docs/embedding.md) for host integration and isolation.
- [docs/decisions/0007-public-api-contract.md](docs/decisions/0007-public-api-contract.md) for the API contract.
- [docs/engineering.md](docs/engineering.md) section 8 for the release process.
