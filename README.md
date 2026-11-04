# Basa

Basa is a programming language with Indonesian keywords and English technical terms for types. This repository contains the reference implementation (the implementation that defines expected behavior): a tree-walking interpreter (it runs the syntax tree directly) written in Go. The project includes a command-line interface (CLI) and a REPL (read-eval-print loop). It also includes a conformance test suite (tests that compare the implementation with the specification).

Status: early development, version 0.1.0. The language specification is at version 1.1 and has no public release yet. The Go implementation is the reference for behavior. The public Go API is available on the `dev` branch in `pkg/basa`. It is experimental and not part of a published release yet. The charter and governance are approved. Project policy is in [docs/charter.md](docs/charter.md) and [docs/governance.md](docs/governance.md).

## Why Basa

Basa is a bridge language. It helps a new programmer read code in their own language, then move to a mature language with the technical vocabulary already in hand.

- Indonesian control flow and built-ins: `simpan`, `jika`, `pengulangan`, `selagi`, `fungsi`, `kembalikan`. Output uses `print` (`tampilkan` is the Indonesian alias).
- English type names: `number`, `string`, `boolean`, `list`.
- Standard C-family arithmetic and comparison symbols: `+`, `-`, `*`, `/`, `%`, `==`, `!=`, `<`, `>`, `<=`, `>=`.
- Standard grouping symbols: `{`, `}`, `[`, `]`.
- Strict semantics: conditions must be boolean. Globals need an explicit `global` declaration. Strings are immutable. Lists use reference semantics (assignment shares one list), and `salin` makes an explicit copy.
- Indonesian error messages include a source location, a caret that marks the full error range, and a concrete suggestion. They often add a corrected example under `Maksud Anda` or a rule reminder under `Petunjuk`.
- One native binary with no runtime dependency, no package manager, and no external library.

## Quick start

Building from source requires Go 1.22 or newer. Download Go from <https://go.dev/dl/>.

```sh
# Linux and macOS
go build -trimpath -ldflags="-s -w" -o basa ./cmd/basa
./basa examples/01-hello.basa
```

```powershell
# Windows PowerShell
go build -trimpath -ldflags="-s -w" -o basa.exe ./cmd/basa
.\basa.exe examples\01-hello.basa
```

Expected output:

```text
Hello World
Halo dari Basa
```

When a release is available, download one archive for your platform and `SHA256SUMS` from the repository releases page. The archive contains the binary, `LICENSE`, `README.md`, and `examples/`. `SHA256SUMS` is a separate asset. Before you run the binary, make sure that the archive matches `SHA256SUMS`. Also make sure that the build provenance attestation (a signed record of the build) is valid. [docs/engineering.md](docs/engineering.md) section 8 gives the verification commands.

Start the REPL:

```sh
./basa
```

The REPL keeps variables and functions across entries. It prints a banner, then a `basa>` prompt and a space, then the value of each expression that returns a value. Type `keluar` or `exit` to leave. The REPL is line-oriented: a delimiter-balanced line runs as one submission, and an open bracket or brace continues the block.

A newline is not a statement separator in Basa. Put a multi-line expression whose later line starts with an operator in a file. An opening brace that belongs to a function header must be on the same line as the header. [docs/design.md](docs/design.md) section 7.6 gives the session rules.

Run a program with input:

```sh
printf '10\n4\n' | ./basa examples/02-calculator.basa
```

On Windows PowerShell, run `basa.exe examples\02-calculator.basa` and enter the numbers interactively.

## Playground

The local playground runs Basa in the browser with WebAssembly:

```sh
python scripts/build_playground.py
go run ./cmd/basa-playground
```

Open <http://127.0.0.1:8080>. The server sends static files only. It does not execute user code. See [playground/README.md](playground/README.md) for limits and details.

## Example

```basa
fungsi faktorial(n: number) {
  jika n <= 1 {
    kembalikan 1
  }
  kembalikan n * faktorial(n - 1)
}

simpan nama: string = "Bray"
simpan nilai = [80, 75, 90]

nilai.tambah(100)
nilai.ganti(1, 85)

print("Halo, {nama}")
simpan total = panjang(nilai)
simpan fakt = faktorial(5)
print("Jumlah nilai: {total}")
print("Faktorial 5: {fakt}")
```

Output:

```text
Halo, Bray
Jumlah nilai: 4
Faktorial 5: 120
```

The language has variables, assignment, conditionals, loops, functions, `kembalikan`, `global`, `lanjut`, `berhenti`, `null`, lists, ranges, and interpolation. The built-ins are `print` (`tampilkan`), `tanya`, `tanyaAngka`, `panjang`, `angka`, `teks`, and `salin`. The list methods are `tambah` and `ganti`.

## Command line

```text
basa <berkas.basa>   run a program
basa                 start the REPL
basa --              start the REPL
basa -- <berkas>     run a file whose name starts with -
basa --versi, -v     print the version
basa --bantuan, -h   print usage
```

Exit codes are 0 for success, 1 for a program error, and 2 for a CLI usage error. A REPL limit error exits 1. [docs/design.md](docs/design.md) section 7.6 gives the full error and exit rules.

## What language specification 1.1 does not include yet

- No assignment to a list index. Use `nilai.ganti(i, x)` to replace one element.
- No `map`, classes, or user-defined methods.
- No exceptions or try/catch.
- No file input or output, network access, or module imports.
- No nested functions or closures.

[docs/design.md](docs/design.md) sections 11 and 12 give the full list, the reasons, and the deferred decisions.

## Documentation

| File | Purpose |
|---|---|
| [docs/README.md](docs/README.md) | Documentation index and reading paths |
| [docs/charter.md](docs/charter.md) | Purpose, priority order, and feature gates |
| [docs/governance.md](docs/governance.md) | Roles, proposals, release policy, and security response |
| [docs/design.md](docs/design.md) | Language design, semantics, error standard, and limits |
| [docs/grammar.ebnf](docs/grammar.ebnf) | Normative production syntax |
| [docs/architecture.md](docs/architecture.md) | Pipeline, packages, and limit enforcement |
| [docs/engineering.md](docs/engineering.md) | Setup, branches, release, and troubleshooting |
| [docs/testing.md](docs/testing.md) | Test levels, CI matrix, and known gaps |
| [docs/roadmap.md](docs/roadmap.md) | Direction and proposed language work |
| [docs/embedding.md](docs/embedding.md) | Host integration and the public Go API |
| [docs/decisions/README.md](docs/decisions/README.md) | Decision records |
| [AGENTS.md](AGENTS.md) | Operating handbook and knowledge base entry point for AI agents and maintainers |
| [SECURITY.md](SECURITY.md) | Vulnerability reporting and security scope |
| [CHANGELOG.md](CHANGELOG.md) | Version history and unreleased changes |

## Development

Format, vet, and test:

```sh
gofmt -w cmd internal pkg tests playground/wasm
go vet ./...
GOOS=js GOARCH=wasm go vet ./playground/wasm
go test ./...
```

Build a binary for local use:

```sh
mkdir -p dist
go build -trimpath -ldflags="-s -w" -o dist/basa ./cmd/basa
./dist/basa examples/01-hello.basa
```

[docs/testing.md](docs/testing.md) gives the test levels, the fuzz commands, and the known gaps. [docs/engineering.md](docs/engineering.md) section 5 gives the branch model for `main`, `staging`, `dev`, and temporary branches.

## Security

The language has no network access and no file input or output. The CLI reads one source file and stdin. It is not a sandbox.

The public Go API is available on the `dev` branch. It exposes a step limit, a deadline, a state budget, and host functions. It is not a sandbox and not a memory bound. A host function is trusted code and can add host capabilities. The CLI sets no step limit, deadline, or memory limit. Give `tanyaAngka` a finite input stream or external limits. It can retry until EOF.

Do not expose the CLI to untrusted code. Run it in a separate process with OS memory and time limits, or in a WASM sandbox. See [SECURITY.md](SECURITY.md) for the reporting policy and the full boundary.

## Contributing

Read [AGENTS.md](AGENTS.md) and [docs/engineering.md](docs/engineering.md) before you change code. Before you open a pull request, run the formatting, vetting, and test commands. Before you run a code review or a security review, ask for maintainer permission.

## Versioning

The implementation uses semantic versioning. The first version is 0.1.0. The language specification has its own version, currently 1.1. [docs/design.md](docs/design.md) section 10 gives the compatibility rule. See [CHANGELOG.md](CHANGELOG.md).

## License

Apache License 2.0. See [LICENSE](LICENSE).
