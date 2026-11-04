# Engineering handbook

This document explains how to build, change, test, review, and release Basa. It covers the development workflow, the branch strategy, the release process, and common failures. [architecture.md](architecture.md) explains the code structure. [testing.md](testing.md) explains the test levels.

## 1. Prerequisites

- Go 1.22 or newer. Release builds use Go 1.27.3.
- Git.
- Python 3 for the release tag validator, release packaging, prerelease detection, and the documentation link checker.
- Node.js for the local and CI Markdown lint gate.
- A C compiler for a local race detector run. CI runs the race gate.

The project uses the Go standard library only. It has no package manager and no runtime dependency.

## 2. First setup

Build the interpreter and run the first example:

```sh
mkdir -p dist
go build -trimpath -ldflags="-s -w" -o dist/basa ./cmd/basa
./dist/basa examples/01-hello.basa
```

On Windows PowerShell:

```powershell
New-Item -ItemType Directory -Force dist
go build -trimpath -ldflags="-s -w" -o dist/basa.exe ./cmd/basa
.\dist\basa.exe examples\01-hello.basa
```

Run the full test suite:

```sh
go test ./...
```

Start the REPL:

```sh
./dist/basa
```

Type `keluar` or `exit` to leave the REPL.

## 3. Repository layout

| Path | Contents |
|---|---|
| `cmd/basa/` | CLI, REPL, file handling, signals, and exit codes |
| `cmd/basa-playground/` | Local static server for the browser playground |
| `internal/` | Lexer, parser, checker, interpreter, AST, values, errors, and built-ins |
| `pkg/basa/` | Public in-process API, tests, benchmarks, and fuzz target |
| `playground/` | Browser WASM playground and build assets |
| `examples/` | Runnable Basa programs |
| `tests/` | Conformance and fuzz tests, and testdata |
| `scripts/` | Release tag validator, docs link checker, and tests |
| `docs/` | Public knowledge base |
| `.github/` | CI, release workflow, and Dependabot |
| `catatan/` | Local working memory. It is ignored by Git. |

[architecture.md](architecture.md) explains each package and its responsibility.

## 4. Development workflow

Every change follows this order:

1. Decide whether the change affects syntax. If it does, update [docs/grammar.ebnf](grammar.ebnf) first.
2. If semantics, limits, or user-visible behavior change, update [docs/design.md](design.md).
3. Implement the smallest coherent change in the relevant package.
4. Add or update tests for success paths, failure paths, and exact error kinds or messages.
5. If commands, layout, or behavior change, update the owner document: [README.md](../README.md), [docs/architecture.md](architecture.md), [docs/engineering.md](engineering.md), or [docs/testing.md](testing.md).
6. Run formatting, vetting, and the full test suite.
7. Build the binary and run at least one real program.
8. Request code review.
9. When the change triggers a security review, request one.

Commands:

```sh
gofmt -w cmd internal pkg tests playground/wasm
go vet ./...
GOOS=js GOARCH=wasm go vet ./playground/wasm
go test ./...
go build -trimpath -ldflags="-s -w" -o dist/basa ./cmd/basa
./dist/basa examples/01-hello.basa
```

## 5. Branch strategy

The project uses three long-lived branches and temporary work branches. Set `dev` as the default branch.

| Branch | Role | Rules |
|---|---|---|
| `main` | Stable, production-ready code | A change reaches `main` only from `staging` after full verification, or from a `hotfix/*` branch. The project creates stable release tags here. |
| `staging` | Release candidate | Receives merges from `dev` near a release. Runs the full and release verification. The project creates release candidate tags here. A change reaches `main` from here. |
| `dev` | Integration branch | Default target for feature, fix, documentation, and test branches. Holds the work for the next release. |

Temporary branches:

| Prefix | Purpose | Branches from | Merges into |
|---|---|---|---|
| `feat/<topic>` | New behavior | `dev` | `dev` |
| `fix/<topic>` | Bug fix | `dev` | `dev` |
| `docs/<topic>` | Documentation only | `dev` | `dev` |
| `test/<topic>` | Test or CI change | `dev` | `dev` |
| `refactor/<topic>` | Internal change with no behavior change | `dev` | `dev` |
| `hotfix/<topic>` | Urgent fix for a released version | `main` | `main`, then `staging` and `dev` |

Flow for a normal change:

1. Create a temporary branch from `dev`.
2. Make the change and run the local tests.
3. Open a pull request to `dev`.
4. Make sure that CI and review pass.
5. Merge the pull request and delete the temporary branch.
6. When the release is ready, merge `dev` into `staging`.
7. Run the full and release verification on `staging`.
8. For a release candidate, tag `vX.Y.Z-rc.N` on `staging` and run the release workflow.
9. Merge `staging` into `main`.
10. Tag the stable release `vX.Y.Z` on `main`.

Flow for a hotfix:

1. Create a `hotfix/<topic>` branch from `main`.
2. Fix the problem and add a regression test.
3. Open a pull request to `main`.
4. Make sure that CI and review pass.
5. Merge the pull request into `main`.
6. Tag a patch release on `main`.
7. Merge `main` into `staging`, then `staging` into `dev`. This step prevents drift.

Rules for all branches:

- Do not commit directly to `main`, `staging`, or `dev`. Use a pull request.
- Do not force push a shared branch.
- Do not merge a change that fails CI or review.
- Keep one purpose per branch and per pull request.
- After the merge, delete the temporary branch.
- Create a stable tag only on `main`.
- Create a release candidate tag only on `staging`.

Before the first push, create the branches. Add required CI checks to `main` and `staging`. GitHub does not offer branch protection for a private repository on the Free plan. Until the plan supports protection or the repository becomes public, the pull request rules in this section are a process rule, not an enforced control.

The release workflow does not yet make sure that a stable tag is on `main` or that a release candidate tag is on `staging`. Before the first public release, add that guard.

## 6. Change hygiene

- Keep the diff small and focused.
- Do not mix a feature, a refactor, and a formatting change in one pull request.
- Do not reformat unrelated files.
- Do not add a dependency without approval.
- Do not commit build output, coverage files, editor files, or local notes.
- Do not commit secrets, tokens, keys, or private data.
- Do not use a generated file that the author cannot explain line by line.
- Do not leave a placeholder, a TODO, or commented-out code.
- Before you change a limit, a security control, or a public interface, get a review.

## 7. Build commands

Build a stripped static binary:

```sh
mkdir -p dist
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/basa ./cmd/basa
```

Cross-compile the five documented targets:

```sh
mkdir -p dist
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/basa.exe ./cmd/basa
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/basa-linux-amd64 ./cmd/basa
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/basa-linux-arm64 ./cmd/basa
CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/basa-darwin-amd64 ./cmd/basa
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/basa-darwin-arm64 ./cmd/basa
```

On PowerShell, create the directory with `New-Item -ItemType Directory -Force dist`. Before `go build`, set an environment variable with `$env:CGO_ENABLED="0"`, `$env:GOOS="windows"`, or `$env:GOARCH="amd64"`.

Build the browser playground assets and start the local static server:

```sh
python scripts/build_playground.py
go run ./cmd/basa-playground
```

A release build injects the version:

```sh
mkdir -p dist
go build -trimpath -ldflags="-s -w -X main.version=0.1.0" -o dist/basa ./cmd/basa
./dist/basa --versi
```

## 8. Release process

A stable release starts from a tag on `main`. A release candidate starts from a tag on `staging`. The tags use semantic versioning:

- `vMAJOR.MINOR.PATCH` for a stable release on `main`.
- `vMAJOR.MINOR.PATCH-rc.N` for a release candidate on `staging`.

Release checklist:

1. Bump the version and update `CHANGELOG.md` on `dev`.
2. Merge `dev` into `staging`.
3. Run the full and release verification on `staging`.
4. When a candidate is needed, tag a release candidate on `staging`.
5. Merge `staging` into `main`.
6. Tag the stable release on `main`.
7. Push the tag and watch the release workflow.
8. Make sure that each archive matches `SHA256SUMS` and that each attestation is valid.
9. Merge `main` back into `staging` and `dev`.

The `.github/workflows/release.yml` workflow has three parts:

1. Validation. A read-only matrix runs vetting and normal and shuffled tests on Go 1.22, Go 1.27.3, and the current stable toolchain across Linux and Windows. Formatting, fuzzing, and the SIGPIPE test run on Linux with the stable toolchain. The pinned build job checks the tag. `govulncheck` runs on the stable and pinned toolchains.
2. Build. A job with read-only contents plus OIDC and attestation permissions uses pinned Go 1.27.3. It builds `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, and `windows/amd64`. It injects the version and runs a version smoke test. It packages each target with `LICENSE`, `README.md`, and `examples/`. It writes `BUILDINFO.txt` and `SHA256SUMS`, then creates build provenance attestations.
3. Publish. A separate job receives `contents: write`. It makes sure that the tag, the HEAD commit, the workflow commit, and the remote tag match. It makes sure that each file matches `SHA256SUMS`. Then it creates a draft release, uploads the assets, and publishes the release. If a release already exists, the job makes it a draft first.

Checksums are integrity checks. Authenticity comes from the build provenance attestation and the repository release page.

### Verify a release

Download the archive and `SHA256SUMS` from the release page. On Linux, run:

```sh
sha256sum --ignore-missing -c SHA256SUMS
```

On macOS, run:

```sh
shasum -a 256 --ignore-missing -c SHA256SUMS
```

Then install the GitHub CLI and run:

```sh
gh attestation verify basa-linux-amd64.tar.gz --repo basa-lang/basa
```

On Windows PowerShell, run `Get-FileHash .\basa-windows-amd64.zip -Algorithm SHA256`. Compare the hash with the matching line in `SHA256SUMS`.

The release workflow pins Go 1.27.3. When a security patch is released, update the pin.

First make sure that the archive matches `SHA256SUMS` and that the attestation is valid. macOS release binaries are not notarized, so Gatekeeper can require a right-click Open or removal of the quarantine attribute.

## 9. Dependencies and tools

The project uses the Go standard library only. A new dependency requires explicit approval, a maintenance review, and a security review.

The current quality tools are:

| Tool | Purpose | Status |
|---|---|---|
| `gofmt` | Format Go code | Required |
| `go vet` | Find suspicious Go constructs | Required |
| `govulncheck` | Find known vulnerabilities in used packages | Required in CI |
| `staticcheck` | Extended static analysis | Planned |
| `gosec` | Go security analysis | Planned |
| `markdownlint` and `scripts/check_docs_links.py` | Markdown structure, relative links, and anchors | Required in CI and locally for docs |
| Fuzz targets | Panic and resource-limit tests | Required in CI |

When CI installs a tool, pin its version. When a security patch is released, refresh the pin.

## 10. Code standards

The code standards are in [AGENTS.md](../AGENTS.md) section 9. This handbook adds only the build and release checks:

- Keep the build reproducible with a pinned toolchain.
- Keep the release scripts and the release workflow in sync.
- After a change to the tag format, run the release tag validator.

## 11. Documentation maintenance

The documentation rules are in [AGENTS.md](../AGENTS.md) section 15 and [docs/README.md](README.md). This handbook adds the release-specific rules:

- A notable change gets a [CHANGELOG.md](../CHANGELOG.md) entry.
- A major decision gets a record in [docs/decisions/](decisions/README.md).
- Local notes in `catatan/` are Indonesian, private, and never part of the public documentation.

## 12. Review and security gates

Code review is mandatory for a nontrivial change. Security review is mandatory for a change that touches a sensitive area. The areas are input, parsing, error formatting, stdin, the REPL, file paths, resource limits, allocation, and recursion. They also include ranges, build, release, dependency, secret handling, and documentation that can carry prompt injection (instructions hidden in data). [AGENTS.md](../AGENTS.md) section 12 gives the full policy.

For this repository, the owner granted standing permission for automatic code review and security review after every source change. Do not ask before each review. Read the relevant rules in `.agents`, run review, fix findings, and repeat until no blocker or high finding remains. For a standalone review request without source changes, ask first. Do not claim that a review happened without evidence.

The finding format and the blocking rule are in [AGENTS.md](../AGENTS.md) sections 11 and 12.

## 13. Troubleshooting

| Message or symptom | Cause and action |
|---|---|
| `Berkas ... tidak ditemukan`, exit code 2 | The path is wrong. Make sure that the path is correct. |
| `karakter "\" tidak dikenal` at a backslash | A backslash appeared outside a string. Make sure that the escapes are correct. |
| `Pemisah _ harus diikuti angka` | A numeric separator is malformed. Put a digit after `_`. |
| `Fungsi ... tidak dikenal` | The function name is misspelled, or the function is not at the top level. |
| `Variabel global ... diubah tanpa deklarasi global` | Add `global name` at the top of the function body. |
| `Ekspresi pada ... tidak menghasilkan nilai` | A procedure was used as a value. Use its side effect or return a value. |
| `Rekursi terlalu dalam` | Make sure that the base case and the call depth limit are correct. |
| `Kedalaman evaluasi atau blok terlalu dalam` | Reduce nested expressions or blocks, or reduce recursion depth. Expressions and blocks share one 10,000-unit budget. |
| `Range terlalu besar` | Use `selagi` for a large range. |
| `Literal bilangan bulat ... melebihi batas aman` | Use an integer up to 9007199254740991, or a fractional or exponent form for a large approximate value. |
| `Keluaran tidak dapat ditulis` | The stdout destination rejected the write. Make sure that disk space, write permission, and the pipeline consumer are correct. On Unix, SIGPIPE is ignored so a closed pipe reaches this message. |
| A REPL line behaves differently from a file | The REPL is line-oriented. Use a file for a multi-line expression whose later line starts with an operator. Only an open bracket or brace continues automatically. |
| A Windows named pipe or Unix FIFO is rejected | This rejection is intentional. If a handle can be inspected, the message is `bukan berkas biasa`. If a Windows pipe path fails during stat or open, the message is `tidak dapat dibaca` or `tidak ditemukan`. All are exit-2 usage errors. |
| A display or error text change makes a test fail | When the change is intentional and approved, update the conformance expectation. |

## 14. Reporting

State the command and the observed result. Do not report a pass from memory. If a test or a quality gate did not run, say so and give the reason.

A plan is not completion. [AGENTS.md](../AGENTS.md) section 18 gives the communication rules.
