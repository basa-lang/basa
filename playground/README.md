# Basa playground

The playground runs Basa in the browser with WebAssembly. The browser downloads a compiled runtime and runs the program locally. The local server sends static files only. It does not execute user code.

## Build and run

Requirements: Go 1.22 or newer and Python 3.

```sh
python scripts/build_playground.py
go run ./cmd/basa-playground
```

Some Unix hosts provide `python3` instead of `python`.

Open <http://127.0.0.1:8080>. The server binds to localhost by default. Use `-addr` to change the address and `-dir` to change the asset directory.

The build script writes `playground/basa.wasm` and copies `wasm_exec.js` from the current Go installation. Both files are build output and are not committed.

## Limits

A playground run has a 100,000-step limit, a 2-second execution deadline, and a 10 MiB output cap plus one newline byte. The deadline does not cover parsing, checking, blocking host I/O, or every large value operation. The browser tab can still use memory for large values. The page has no network access from the interpreter. It is a local demonstration, not a sandbox for hostile code.

The server binds to loopback by default. It serves four files through five allowlisted paths and checks the Host header on a loopback bind. It rejects non-regular files and methods other than GET and HEAD.

## Files

- `index.html`: page and styles.
- `playground.js`: runtime loader and editor actions.
- `wasm/main.go`: browser entry point.
- `../cmd/basa-playground`: static file server.
- `../scripts/build_playground.py`: build helper.
