# 0010. Browser playground boundary

- Status: Accepted
- Date: 2026-11-03

## Context

A playground lets users try Basa without installing the CLI. Running user code on a server adds a network-facing execution service and a new trust boundary. The project already has an in-process API and a Go compiler that targets `js/wasm`.

## Decision

The playground is a local browser application:

- The interpreter is built for `js/wasm`.
- The browser runs each program with a 100,000-step limit, a 2-second execution deadline, and a 10 MiB output cap plus one newline byte.
- The local server sends only `index.html`, `playground.js`, `wasm_exec.js`, and `basa.wasm`.
- The server rejects non-regular files, non-GET and non-HEAD methods, and foreign Host headers on a loopback bind.
- The server adds cache, content-type, frame, and CSP headers.
- The server never executes Basa code.
- The playground is a local demonstration, not a sandbox for hostile code.

## Consequences

The playground needs no server-side execution service. A browser tab can still use CPU and memory, and a fatal WebAssembly error can stop the tab. A hosted playground needs its own origin, monitoring, and browser isolation policy.

## Links

- [../../playground/README.md](../../playground/README.md)
- [../embedding.md](../embedding.md) section 6
- [../design.md](../design.md) section 8
