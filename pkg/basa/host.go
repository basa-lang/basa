package basa

import (
	"github.com/basa-lang/basa/internal/interpreter"
	"github.com/basa-lang/basa/internal/value"
)

// HostFunction is a native function that a host makes available to a Basa
// engine. Arity is the exact number of arguments. Call runs on the goroutine
// that runs the engine and is trusted host code. It is not covered by the
// language step, deadline, or memory limits.
//
// The zero Value means no value. A returned error or a panic becomes a runtime
// error with a generic message. A host should not return a Value from a
// different engine. A callback must not call back into the same Engine; create
// a new Engine for a nested program.
type HostFunction struct {
	Arity int
	Call  func(args []Value) (Value, error)
}

func buildHostFunctions(functions map[string]HostFunction) map[string]interpreter.HostFunction {
	if len(functions) == 0 {
		return nil
	}

	result := make(map[string]interpreter.HostFunction, len(functions))

	for name, function := range functions {
		call := function.Call

		result[name] = interpreter.HostFunction{
			Arity: function.Arity,
			Call: func(args []value.Value) (value.Value, error) {
				publicArgs := make([]Value, len(args))

				for index, argument := range args {
					publicArgs[index] = wrapValue(argument)
				}

				result, err := call(publicArgs)
				if err != nil {
					return nil, err
				}

				return result.inner, nil
			},
		}
	}

	return result
}
