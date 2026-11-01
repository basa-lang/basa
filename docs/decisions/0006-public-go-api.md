# 0006. Public Go API

- Status: Superseded by [0007](0007-public-api-contract.md)
- Date: 2026-11-01

This record proposed the public API. [0007](0007-public-api-contract.md) defines the implemented contract and replaces the proposed details below.

## Context

A host program that wants to run Basa in process cannot import the `internal/` packages. The CLI subprocess works, but it adds process startup, file handling, and stream copying. The project needs a supported library API before it can support editors, services, and a playground.

## Decision

The project will add a public package at `pkg/basa` with this shape:

- `Config` holds IO, a step limit, and a deadline.
- `Engine` holds state for repeated runs.
- `NewEngine` creates an engine.
- `Compile` parses and analyzes source and returns a reusable `Program`.
- `Run` runs a program on an engine or through a stateless helper.
- `Result` holds the value, output, and error information.
- `Value` is an opaque public value with methods for inspection.
- Public errors map to the documented syntax, semantic, runtime, and usage kinds.

The API is experimental until implementation version 1.0. The first slice covers the stateful engine and the stateless helpers. A later slice can add host functions and a value inspection API.

## Consequences

An opaque `Value` lets the project add map and record values later without breaking the API. An `Engine` supports a REPL or a long-lived service. A stateless helper keeps a one-shot call simple.

The API surface is a compatibility promise. It needs external tests, documentation, and a deprecation policy before version 1.0. It is not a sandbox, and it does not remove the need for process or WASM isolation.

Version 0.1.0 does not provide this API.

## Links

- [../embedding.md](../embedding.md) section 2
- [../architecture.md](../architecture.md) section 9
