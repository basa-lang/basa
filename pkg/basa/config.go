package basa

import (
	"io"
	"time"
)

const (
	// MaxSourceBytes is the largest source that Compile and RunSource accept.
	MaxSourceBytes = 5 << 20

	// MaxInputBytes is the largest input line that tanya accepts.
	MaxInputBytes = 1 << 20

	// MaxEngineStateUnits bounds the symbol table of a stateful Engine. A unit
	// counts one global or function, the byte length of its name, and the byte
	// length of each parameter name.
	MaxEngineStateUnits = 5_000_000
)

// Config controls one Engine. The zero value reads no input, discards output,
// sets no step limit, and sets no deadline.
type Config struct {
	// Stdin is the input source for tanya and tanyaAngka. A nil Stdin is an
	// empty input stream.
	Stdin io.Reader

	// Stdout receives program output. A nil Stdout discards output.
	Stdout io.Writer

	// StepLimit bounds statements, loop iterations, and tanyaAngka retries per
	// run. A zero limit means unlimited. A negative limit is invalid.
	StepLimit int

	// Deadline is an absolute wall-clock deadline for every run on the engine.
	// A zero deadline means no deadline. The deadline is cooperative and is not
	// a real-time guarantee.
	Deadline time.Time
}

func (c Config) validate() error {
	if c.StepLimit < 0 {
		return newUsageError(
			"StepLimit tidak boleh negatif.",
			"Gunakan 0 untuk tanpa batas atau nilai positif.")
	}

	return nil
}
