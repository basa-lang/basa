# 0009. Host functions and value construction

- Status: Accepted
- Date: 2026-11-03

## Context

An embedding host often needs a native operation: read a clock, fetch a local value, or call a trusted service. The first public API slice ran only Basa code. A host had no native callback or result builder.

The language has no function values and no native function syntax. Host functions are an API feature, not a language feature.

## Decision

`Config` gains a host function map:

```go
type HostFunction struct {
	Arity int
	Call  func(args []Value) (Value, error)
}

type Config struct {
	// ...
	HostFunctions map[string]HostFunction
}
```

- A host name must be a valid Basa identifier and must not be a keyword, type name, built-in, or reserved method name.
- The host function arity is exact.
- A program cannot declare a function or variable with a host function name.
- `Compile` does not know host functions. Use `Engine.RunSource` or `Run` for a program that calls one.
- The zero Value means no value.
- A callback error becomes a `KindRuntime` error with a generic message. The callback panic is recovered with the same generic message.
- Host functions are trusted host code. They run on the engine goroutine and are not covered by the step, deadline, or memory limits.
- A callback must not call back into the same `Engine`. A nested program needs a new engine.

`Value` gains constructors for host results: `NewNumber`, `NewString`, `NewBool`, `NewNull`, and `NewList`. `NewNumber` rejects NaN and infinity. `NewString` rejects invalid UTF-8 and strings over 10 MiB. `NewList` rejects an absent element. `Value` also gains `Index` and `ListLength` for deeper list inspection.

## Consequences

A host can extend a program without opening the internal packages. The language stays unchanged. A host callback can block, allocate, or panic, so a service must treat the host as trusted and apply its own limits.

## Links

- [../embedding.md](../embedding.md) section 2
- [../design.md](../design.md) section 1
- [0007](0007-public-api-contract.md)
