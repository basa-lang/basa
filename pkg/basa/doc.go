// Package basa provides an in-process API for compiling and running Basa
// programs.
//
// The API is experimental until implementation version 1.0. It is not a
// sandbox. It has no network access and no file input or output. It reads from
// the provided Stdin, writes to the provided Stdout, and returns errors to the
// caller. Untrusted programs still need a separate process with OS limits or a
// WASM sandbox.
//
// A Program is compiled once and can run on multiple engines. An Engine keeps
// global variables and functions across runs. A Config controls input, output,
// the step limit, and the deadline.
package basa
