package basa

import (
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/basa-lang/basa/internal/checker"
	"github.com/basa-lang/basa/internal/interpreter"
	"github.com/basa-lang/basa/internal/parser"
)

const (
	// MaxSourceBytes is the largest source that Compile and RunSource accept.
	MaxSourceBytes = 5 << 20

	// MaxInputBytes is the largest input line that tanya and tanyaAngka accept.
	MaxInputBytes = interpreter.MaxInputBytes

	// MaxEngineStateUnits is the default symbol-table budget for a stateful
	// Engine. A unit counts one global or function, the byte length of its name,
	// and the byte length of each parameter name. It is not a memory bound for
	// global values or retained function bodies.
	MaxEngineStateUnits = 5_000_000
)

// Config controls one Engine. The zero value reads no input, discards output,
// sets no step limit, and sets no deadline.
type Config struct {
	// Stdin is the input source for tanya and tanyaAngka. A nil Stdin is an
	// empty input stream. The engine wraps it in a buffered reader, so pass a
	// fresh reader to each engine or Run call. Reusing one underlying reader
	// across calls can lose read-ahead data.
	Stdin io.Reader

	// Stdout receives program output. A nil Stdout discards output. Wrap the
	// writer in a bufio.Writer for output-heavy programs, and check the Flush
	// error. The engine cannot observe a write error deferred by a host buffer.
	Stdout io.Writer

	// StepLimit bounds statements, loop iterations, and tanyaAngka retries per
	// run. A zero limit means unlimited. A negative limit is invalid.
	StepLimit int

	// Deadline is an absolute wall-clock deadline for every run on the engine.
	// A zero deadline means no deadline. The interpreter checks the deadline
	// during execution, not during parsing, checking, blocking host I/O, or
	// every large value operation. It is cooperative and is not a real-time
	// guarantee.
	Deadline time.Time

	// StateLimit is the symbol-table budget for the engine. A zero value uses
	// MaxEngineStateUnits. A negative value is invalid. The budget does not
	// include global values or retained function bodies. The stateless Run
	// helper creates and discards an engine, so StateLimit cannot bound one
	// Run call.
	StateLimit int

	// HostFunctions maps a Basa function name to a native callback. A program
	// cannot declare a function or variable with the same name. Compile does
	// not know these names; use Engine.RunSource or Run for a program that
	// calls one.
	HostFunctions map[string]HostFunction
}

func (c Config) validate() error {
	if c.StepLimit < 0 {
		return newUsageError(
			"StepLimit tidak boleh negatif.",
			"Gunakan 0 untuk tanpa batas atau nilai positif.")
	}

	if c.StateLimit < 0 {
		return newUsageError(
			"StateLimit tidak boleh negatif.",
			"Gunakan 0 untuk batas bawaan atau nilai positif.")
	}

	names := make([]string, 0, len(c.HostFunctions))
	for name := range c.HostFunctions {
		names = append(names, name)
	}

	sort.Strings(names)

	for _, name := range names {
		function := c.HostFunctions[name]

		if !parser.IsValidIdentifier(name) {
			return newUsageError(
				fmt.Sprintf("Nama fungsi host %q tidak sah.", name),
				"Gunakan nama identifier Basa, misalnya ambilWaktu.")
		}

		if checker.IsReservedName(name) {
			return newUsageError(
				fmt.Sprintf("Nama fungsi host %q memakai nama yang dicadangkan.", name),
				"Gunakan nama fungsi host yang lain.")
		}

		if function.Arity < 0 {
			return newUsageError(
				fmt.Sprintf("Arity fungsi host %q tidak boleh negatif.", name),
				"Gunakan 0 atau nilai positif.")
		}

		if function.Call == nil {
			return newUsageError(
				fmt.Sprintf("Fungsi host %q tidak memiliki implementasi.", name),
				"Isi field Call.")
		}
	}

	return nil
}
