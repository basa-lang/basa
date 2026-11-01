# Security policy

## Supported versions

The current development line is 0.1.x. The project has no public release yet. Reports apply to the current `main` branch. After the first release, security fixes apply to the latest release.

## Reporting a vulnerability

Do not open a public issue for a security problem. Use the private security advisory feature on GitHub. Include:

- A minimal reproduction.
- The affected version or commit.
- The observed behavior and the expected behavior.
- The platform details.

Maintainers will acknowledge the report, investigate it, and coordinate disclosure. Do not publish details before a fix or a mitigation is available.

## Scope

Basa is a local command-line interpreter. The attack surface is:

- Source input to the lexer and parser.
- Semantic analysis and runtime evaluation of untrusted programs.
- The REPL, including multiline buffering and input handling.
- CLI file handling, including path resolution and file type checks.
- Error formatting and diagnostic output.

The language has no network access and no file input or output. The CLI reads one source file and stdin. The interpreter is not a sandbox.

A future web playground must not execute untrusted programs in the server process. Run them in a separate process with OS memory and time limits, or in the browser with WASM. User programs can consume CPU and memory by design. If you embed the CLI in a service, apply external limits.

Do not give an untrusted program an endless input stream. `tanyaAngka` has no built-in retry cap, so it can loop until EOF or a host step limit. The CLI sets no step limit.

The implementation limits the size, depth, and display of input and values. The limits cover source, tokens, parser depth, call depth, evaluation depth, ranges, strings, list display, REPL lines and buffers, REPL session work, and `tanya` input. The implementation also limits integer literals, integer-shaped conversions, and integral `+`, `-`, and `*` results to the safe range. Fractional and exponent forms can be larger. The complete list is in [docs/design.md](docs/design.md) section 8.

The CLI makes sure that the opened file handle is a regular file. It rejects non-regular files, including FIFOs (named pipes on Unix) and Windows named pipes. Some Windows pipe paths fail during stat or open before a handle exists.

The lexer strips one leading BOM. It rejects a second BOM or invalid UTF-8 as a syntax error with exit code 1.

A failed stdout write stops execution with a runtime error and a non-zero exit code. On Unix, the CLI ignores SIGPIPE so a closed pipe follows that path. The CLI sanitizes recovered panics and never prints a panic value or a Go stack trace. Runtime error messages redact string and list values. Diagnostic output sanitizes control characters.

The internal interpreter has optional step and deadline controls for callers in this repository. A host cannot import them in version 0.1.0. The public API is planned and is not available in version 0.1.0. The CLI sets neither control. See [docs/design.md](docs/design.md) section 8 for the behavior and the limits. Neither control replaces process or WASM isolation.

A fatal Go runtime failure, including out-of-memory termination, is outside interpreter control. The failure exits with code 2 and writes a `fatal error` line to stderr.

CI tests Go 1.22 and the current stable toolchain on Linux and Windows. It runs the shuffled suites and cross-builds the documented targets. It tests closed-pipe behavior, runs pinned `govulncheck` version 1.9.0, and fuzzes the front end, interpreter, ranges, and diagnostics. The project pins actions to commit SHAs, CI jobs use read-only token permissions, and Dependabot tracks updates.

Tagged releases use a read-only verify matrix and a build job. The build job has read-only permission for contents and OIDC and attestation permissions. The build uses pinned Go 1.27.3 and packages every documented target with the license. It records build metadata and checksums. A separate publish job receives `contents: write` only to publish through the GitHub CLI.

Checksums are integrity checks. Authenticity comes from the attestation and the repository release page.

## Out of scope

- A vulnerability in the Go toolchain or the operating system.
- A denial of service caused by an intentionally expensive user program when the owner runs the CLI directly.
- A path that the user supplies deliberately. The CLI reads exactly the requested path and is not a sandbox.

## Related documents

- [docs/design.md](docs/design.md) section 8 for the resource limits.
- [docs/architecture.md](docs/architecture.md) section 6 for the enforcement points.
- [docs/embedding.md](docs/embedding.md) for host isolation.
- [docs/engineering.md](docs/engineering.md) section 8 for the release process.
