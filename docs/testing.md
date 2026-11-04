# Testing strategy

This document explains how the project tests Basa. It covers the test levels, the commands, the CI matrix, the evidence rules, and the known gaps. [engineering.md](engineering.md) explains the development workflow. [architecture.md](architecture.md) explains where each limit is enforced.

## 1. Principles

- A test must prove behavior, not an implementation detail.
- Every behavior change needs a test. Every bug fix needs a regression test.
- A test must compare exact output, the error kind, and a stable part of the message.
- Do not disable, weaken, or skip a failing test to make a suite green.
- A pass is valid only after you ran the command and saw the output.
- A fuzz pass is evidence against a panic. It is not proof of correctness.
- A coverage number is a signal, not a completion gate.

## 2. Test levels

| Level | Purpose | Main command | Runs in CI |
|---|---|---|---|
| Smoke | Prove that the binary builds and starts | Build, `--versi`, one example | Release only |
| Syntax and grammar | Prove that the parser follows `grammar.ebnf` | Conformance tests and `FuzzLexerParserChecker` | Yes |
| Unit | Test one package in isolation | `go test ./internal/...` | Yes, through `go test ./...` |
| Conformance | Prove the language contract | `go test ./tests` | Yes |
| Regression | Prevent a fixed bug from returning | Targeted tests in the same packages | Yes |
| CLI and REPL | Prove arguments, exit codes, streams, and session state | `go test ./cmd/basa` | Yes |
| File and encoding | Prove UTF-8, BOM, line endings, and file type rejection | `cmd/basa` tests | Yes |
| Resource and security | Prove that limits hold and error output hides string and list values | Conformance and CLI tests | Yes |
| Fuzz | Search for panics and hangs | Five fuzz targets | Yes, short runs |
| Static analysis | Find suspicious code and known vulnerabilities | `gofmt`, `go vet`, `govulncheck` | Yes |
| Cross-platform build | Prove that every documented target compiles | Five `go build` commands | Yes on Linux |
| Race | Find data races | `go test -race ./...` | Yes, Linux CI with cgo |
| Performance | Measure time and memory on known cases | `go test -bench=. ./pkg/basa` | No |
| Public API | Prove the public Go API | `go test ./pkg/basa` and `FuzzPublicAPI` | Yes |
| Playground | Prove the WASM build and static server | `go test ./cmd/basa-playground`, WASM build, manual browser run | Build and server tests yes |
| Documentation | Examine Markdown structure and links | `markdownlint` and `scripts/check_docs_links.py` | Yes |
| Release verification | Prove the tag, artifacts, and metadata | `release.yml` | On a tag |

### 2.1 Where test files live

A Go test file ends in `_test.go`. The `go build` command ignores these files. Only `go test` runs them. They are not part of the binary, the release archives, or the public package API.

In Go, a name that starts with a capital letter is exported. A name that starts with a lowercase letter is unexported. Code in another package can use only exported names.

The package clause sets which names a test file can use. A file with `package basa` can use unexported names. A file with `package basa_test` uses only exported names. The file name does not set this. The `pkg/basa` directory has both kinds of file.

If a test needs unexported names, put it in the package directory. Most unit, regression, and white-box tests do this. A white-box test reads internal state. For example, `internal/interpreter/interpreter_test.go` tests the unexported rune cache.

If a test checks behavior across packages through exported names, put it in `tests/`. The conformance suite and the fuzz targets are there. The `tests/` package can import the `internal/` packages because both are in the same module. It still cannot use unexported names.

Moving a white-box test to `tests/` requires exporting its names in the source code. This layout is the Go convention, and it keeps internal names private.

## 3. Level details

### 3.1 Smoke

The release workflow builds `linux/amd64` and runs `--versi` and `examples/01-hello.basa`. It injects the release version before `--versi` to prove that the linker flag works. It does not run a separate smoke job for `--bantuan` or the REPL. The Go tests run the CLI in process. The Linux SIGPIPE check builds and runs a binary. A separate smoke job for `--bantuan` and the REPL is not implemented.

### 3.2 Syntax and grammar

`docs/grammar.ebnf` is the normative production syntax reference. [design.md](design.md) defines the rules that the grammar cannot express. The conformance suite covers precedence, associativity, interpolation, trailing commas, nesting, and malformed input from the outside.

A syntax change must update the grammar, the parser, and the tests in one change.

### 3.3 Unit

Unit tests live next to the package they test. They cover:

- Value display, equality, copying, type names, and number parsing.
- Error formatting, caret placement, sanitization, and truncation.
- Interpreter behavior that is easier to test in the package than through the CLI.
- Checker redeclaration, function replacement, parameter type checks, name conflicts, and borrowed initial-state maps.
- File opening on Unix, including FIFO rejection without a block.

### 3.4 Conformance

`tests/conformance_test.go` is the behavioral contract. It covers:

- Successful programs and exact output.
- Syntax errors, semantic errors, and runtime errors.
- Input and EOF.
- Null, lists, list replacement with `ganti`, ranges, loops, functions, recursion, and annotations.
- Reserved names and built-in arity.
- Resource limits and crash regressions.
- The README example.
- The Turing machine simulator. The test produces `["0", "1", "0"]`.

### 3.5 Regression

Every fixed bug gets a test that fails on the old code. Examples include:

- Deep list equality without a stack overflow.
- A list cycle during display or copy.
- A parser depth bypass.
- A REPL line that is discarded by a limit.
- A failed stdout write, including `/dev/full` on Linux.
- An integer result above 2^53-1.
- A deadline that expires during an expensive operation.
- A FIFO that is rejected on Unix.

### 3.6 CLI and REPL

The CLI tests cover:

- `--versi`, `--bantuan`, `--`, a missing file, a directory, and a FIFO on Unix.
- Exit codes 0, 1, and 2.
- stdout and stderr separation.
- A failed stdout write, including `/dev/full` on Linux.
- BOM, double BOM, CRLF, bare CR, and invalid UTF-8.

CI also runs a shell check for a closed pipe on Linux with SIGPIPE ignored. The Go tests do not start a separate process for that check.

The REPL tests cover:

- State across entries.
- Multi-line blocks and delimiter balance.
- Absolute line numbers after blank lines and discarded entries.
- The line, buffer, entry, and session work limits.
- Diagnostic source retention.
- Exit status after a failed entry.

### 3.7 Resource and security

These tests make sure that a limit is enforced and that an error does not leak data. They cover:

- Source, token, parser, call, evaluation, block, range, string, display, copy, REPL, and `tanya` limits.
- Error redaction for string and list contents.
- Control-character and bidirectional-text sanitization.
- No panic value and no Go stack trace in user output.
- Directory and FIFO rejection.
- Integer and range boundary cases.

See [design.md](design.md) section 8 for the limit rules.

### 3.8 Fuzz

The project has five fuzz targets:

| Target | Input | Focus |
|---|---|---|
| `FuzzLexerParserChecker` | Source text | Lexer, parser, and checker panics |
| `FuzzInterpreter` | Source text and bounded input lines | Interpreter panics, write failures, and step limits |
| `FuzzInterpreterRanges` | Small literal range bounds | Range construction and iteration |
| `FuzzFormat` | Error text and source text | Diagnostic formatting and caret placement |
| `FuzzPublicAPI` | Source text and bounded input | Public API panics, error type, and limits |

Commands:

```sh
go test ./tests -run=^$ -fuzz='^FuzzLexerParserChecker$' -fuzztime=10s
go test ./tests -run=^$ -fuzz='^FuzzInterpreter$' -fuzztime=10s
go test ./tests -run=^$ -fuzz='^FuzzInterpreterRanges$' -fuzztime=10s
go test ./tests -run=^$ -fuzz='^FuzzFormat$' -fuzztime=10s
go test ./pkg/basa -run=^$ -fuzz='^FuzzPublicAPI$' -fuzztime=10s
```

The interpreter target uses bounded stdin, a writer that can fail, and a step limit. The range target accepts only small literal endpoints so a generated input cannot spend minutes building a large list. The public API target uses a bounded source, a bounded input, a step limit, and a deadline. It also runs two stateful `Engine.RunSource` passes to cover state accumulation. It checks that every returned error is `*basa.Error`.

### 3.9 Static analysis

| Tool | Status | Command |
|---|---|---|
| `gofmt` | Required | `gofmt -l cmd internal pkg tests playground/wasm` |
| `go vet` | Required | `go vet ./...` and `GOOS=js GOARCH=wasm go vet ./playground/wasm` |
| `govulncheck` | Required in CI | `govulncheck ./...` |
| `staticcheck` | Planned | `staticcheck ./...` |
| `gosec` | Planned | `gosec ./...` |
| `markdownlint` | Required in CI for docs | `npx markdownlint-cli2@0.18.1` |

CI pins `govulncheck` version 1.9.0. The release verification runs it on the stable and pinned toolchains.

### 3.10 Cross-platform build

CI builds the five documented targets with `CGO_ENABLED=0`:

- `linux/amd64`
- `linux/arm64`
- `darwin/amd64`
- `darwin/arm64`
- `windows/amd64`

The build uses `-trimpath` and strips symbols for release archives. CI also builds `playground/wasm` for `js/wasm`.

### 3.11 Race

The race detector needs cgo and a C compiler. CI runs it on Linux with the stable toolchain. The local development host has no C compiler, so it cannot run this gate locally. The interpreter starts no goroutines and keeps no shared mutable state across instances, so the risk is low. Do not claim that a race test ran unless you ran the command and saw its output.

Run it on a host with a C compiler:

```sh
CGO_ENABLED=1 go test -race ./...
```

### 3.12 Performance

There is no automated performance gate yet. Manual measurements cover:

- A lazy range of 10,000,000 elements.
- A deep list copy and a deep list display.
- A large string conversion, interpolation, and display.
- A large string index loop.
- A REPL session near the work limit.
- A recursive function near the call depth limit.

The main public API benchmarks in `pkg/basa` are below. The package also benchmarks one-shot runs, function state, and buffered output. The last recorded run on 2026-11-02 used Go 1.27.3 on Windows amd64 with an AMD Ryzen 7 5800H:

```sh
go test -run=^$ -bench=. -benchmem -cpu=1 -count=3 ./pkg/basa
```

| Benchmark | Observed median | Allocations |
|---|---|---|
| `BenchmarkCompile` | 9.3 µs | 82 |
| `BenchmarkRunProgram` | 3.7 µs | 29 |
| `BenchmarkRunProgramSimple` | 241 ns | 3 |
| `BenchmarkLargeEngineState` | 2.3 µs | 19 |
| `BenchmarkLargeStateCachedRun` | 210 ns | 3 |
| `BenchmarkOutputLargeString` | 125 µs | 3 |
| `BenchmarkPanjangRepeated` | 24 µs | 205 |
| `BenchmarkValueListEqual` | 5.4 µs | 0 |
| `BenchmarkValueListDisplay` | 75 µs | 1 |

`BenchmarkLargeEngineState` starts with 1,000 global variables. `BenchmarkValueListEqual` compares two 1,000-element lists. `BenchmarkValueListDisplay` displays a 1,000-element list. `BenchmarkPanjangRepeated` measures 100 `panjang` calls on one 100,000-byte string. `BenchmarkOutputLargeString` prints a 1 MiB string to a writer that copies each write. These numbers are a local reference, not a release gate.

A performance claim in a document must name the command, the input, and the observed result. Do not use an adjective as a measurement.

### 3.13 Public API

The public Go API is available on the `dev` branch in `pkg/basa`. Most tests live in an external package, `basa_test`. Internal tests cover unexported cache, IO, and state helpers. The tests cover:

- `Compile`, `Run`, `Engine.Run`, and `Engine.RunSource`.
- State across runs, global and function replacement, parameter type checks, and type changes.
- `Result` and the opaque `Value`, including list views, indexing, construction, and equality.
- Host functions, arity, name conflicts, errors, and panic recovery.
- Public errors, error kinds, positions, diagnostics, and sanitization.
- Source, input, step, deadline, and engine state limits.
- Check-cache identity and invalidation, including clearing the compiled-program cache after a `RunSource` call. A parse or check failure clears it too.
- Bounded input, CRLF, EOF, read failures, write failures, and typed-nil streams.
- Concurrent use of one `Program` on separate engines.

The package also has examples, benchmarks, and `FuzzPublicAPI`. Run:

```sh
go test ./pkg/basa
go test -run=^$ -bench=. -benchmem ./pkg/basa
go test ./pkg/basa -run=^$ -fuzz='^FuzzPublicAPI$' -fuzztime=10s
```

The package does not test the race safety of an `Engine`, because an `Engine` is documented as not safe for concurrent use. A `Program` is safe to reuse across engines.

### 3.14 Documentation

The documentation gate has an automated part and a manual part.

The automated part covers:

- Markdown structure and style with `markdownlint`.
- Relative links and anchors with `python3 scripts/check_docs_links.py`.

The manual part examines:

- English prose and the simple English rules.
- No duplicated normative text.
- No claim that the code does not support.

Run the automated part with:

```sh
npx markdownlint-cli2@0.18.1
python3 scripts/check_docs_links.py
```

The automated part runs locally and in the CI docs job.

### 3.15 Release verification

The release workflow reuses the normal tests and adds:

- Tag format validation.
- The version injection smoke test.
- Archive content assertions for the binary, `LICENSE`, `README.md`, and `examples/`.
- `BUILDINFO.txt` and `SHA256SUMS`.
- Build provenance attestations.
- Tag, commit, remote tag, and checksum verification before publish.

## 4. CI matrix

The current CI matrix:

| Job | Operating systems | Go versions | Gates |
|---|---|---|---|
| Test | Linux, Windows | 1.22.x, stable | Vet, normal tests, shuffled tests, build. On Linux stable: formatting, tag validator, five cross-builds, and the closed-pipe check. Browser wasm build and vet run on all Linux matrix entries. |
| Vulnerability scan | Linux | stable | `govulncheck` v1.9.0 |
| Documentation and links | Linux | stable | `markdownlint` and the relative link check |
| Race detector | Linux | stable | `go test -race -count=1 ./...` with cgo |
| Short fuzz | Linux, Windows | stable | Five targets, 10 seconds each |

Formatting, the tag validator, cross-builds, and the SIGPIPE check run only on Linux with the stable toolchain.

The release verification adds Go 1.27.3 and the release build gates. See [engineering.md](engineering.md) section 8.

## 5. Coverage

The project does not enforce a coverage threshold. The last recorded run on 2026-11-03 reported 84.8 percent statement coverage for the module and 94.9 percent for `pkg/basa`. Run:

```sh
go test ./... -coverpkg=./... -coverprofile=coverage.out
go tool cover -func=coverage.out
go test ./pkg/basa -coverpkg=./pkg/basa -coverprofile=pkg_coverage.out
go tool cover -func=pkg_coverage.out
```

Coverage must not replace a behavior test. A high number can hide an untested error path.

## 6. Known gaps

| Gap | Reason | Action |
|---|---|---|
| Race detector locally | cgo and a C compiler are absent on the development host | CI runs the gate on Linux |
| Automated performance gate | Benchmarks exist, but no threshold gate | Add a benchmark gate after the hot paths stabilize |
| Browser UI automation | The playground is checked with a manual browser run | Add a headless browser test after CI has a stable runner |

## 7. Adding a test

1. Pick the lowest level that can prove the behavior.
2. Use a table for boundary cases.
3. Compare the exact output and the error kind.
4. Compare a stable part of the message. When the wording can change, do not compare the whole message.
5. Add a regression case for every bug.
6. Run the full suite with the normal and shuffled order.
7. When the change touches parsing, evaluation, ranges, or diagnostics, run the relevant fuzz target.
8. Report the command and the observed result.

## 8. Reporting

A completion report must list:

- The command that ran.
- The observed result.
- Any test or quality gate that did not run and the reason.
- Any known gap that remains.

Do not report a pass from memory. If the command did not run here, do not treat a plan or a manifest as proof.
