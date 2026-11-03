package basa

import (
	"fmt"

	"github.com/basa-lang/basa/internal/ast"
	"github.com/basa-lang/basa/internal/basaerr"
	"github.com/basa-lang/basa/internal/checker"
	"github.com/basa-lang/basa/internal/interpreter"
)

// Engine runs Basa programs. It keeps global variables and functions across
// runs. A later run can replace a global or a function, as in the REPL.
//
// One Engine is one trust boundary. It owns its globals, functions, and
// streams, including buffered input. Do not share an Engine across mutually
// untrusted programs, tenants, or requests. Create a new Engine for each trust
// boundary.
//
// An Engine is not safe for concurrent use. A failed run can leave partial
// state. Create a new Engine when a session must start clean. Do not copy an
// Engine value: a copy shares the same interpreter, state, and streams. A host
// function must not call back into the same Engine; use a new Engine for a
// nested program.
type Engine struct {
	interpreter        *interpreter.Interpreter
	stateLimit         int
	hostArities        map[string]int
	cachedProgramID    uint64
	cachedStateVersion int
	hasCachedCheck     bool
	running            bool
}

// NewEngine creates an engine from config. A negative StepLimit or StateLimit
// is invalid.
func NewEngine(config Config) (*Engine, error) {
	if err := config.validate(); err != nil {
		return nil, err
	}

	stateLimit := config.StateLimit
	if stateLimit == 0 {
		stateLimit = MaxEngineStateUnits
	}

	ioStream := newStdIO(config)
	penafsir := interpreter.New(ioStream, "")
	penafsir.SetStepLimit(config.StepLimit)
	penafsir.SetDeadline(config.Deadline)
	penafsir.SetHostFunctions(buildHostFunctions(config.HostFunctions))

	hostArities := make(map[string]int, len(config.HostFunctions))
	for name, function := range config.HostFunctions {
		hostArities[name] = function.Arity
	}

	return &Engine{
		interpreter: penafsir,
		stateLimit:  stateLimit,
		hostArities: hostArities,
	}, nil
}

// Run runs a compiled program on the engine. It checks the program against the
// current engine state before execution and caches a successful check for that
// Program. It rechecks after the checker-visible state changes. RunSource clears
// the cache.
func (e *Engine) Run(program *Program) (Result, error) {
	if err := e.ready(); err != nil {
		return Result{}, err
	}

	if err := e.beginRun(); err != nil {
		return Result{}, err
	}
	defer e.endRun()

	if program == nil || program.ast == nil {
		return Result{}, newUsageError(
			"Program tidak valid.",
			"Buat Program dengan Compile.")
	}

	return e.runAST(program.ast, program.filename, program.id, true)
}

// RunSource parses and checks source against the current engine state, then
// runs it. Use this method for a session where a later program uses names
// declared by an earlier run.
func (e *Engine) RunSource(source, filename string) (Result, error) {
	if err := e.ready(); err != nil {
		return Result{}, err
	}

	if err := e.beginRun(); err != nil {
		return Result{}, err
	}
	defer e.endRun()

	// A source run never reuses a compiled-program check. Invalidate the
	// single-entry cache even if parsing or checking fails, so the documented
	// cache lifetime is clear.
	e.cachedProgramID = 0
	e.hasCachedCheck = false

	if err := e.stateLimitError(filename); err != nil {
		return Result{}, err
	}

	parsed, err := parseSource(source, filename)
	if err != nil {
		return Result{}, convertError(err)
	}

	return e.runAST(parsed, filename, 0, false)
}

func (e *Engine) stateLimitError(filename string) error {
	if e.interpreter.StateUnits() <= e.stateLimit {
		return nil
	}

	basaError := newUsageError(
		fmt.Sprintf("Status Engine terlalu besar (batas %d unit simbol).", e.stateLimit),
		"Buat Engine baru.")
	basaError.File = basaerr.Sanitize(filename)
	return basaError
}

func (e *Engine) runAST(program *ast.Program, filename string, programID uint64, cacheable bool) (Result, error) {
	if err := e.stateLimitError(filename); err != nil {
		return Result{}, err
	}

	stateVersion := e.interpreter.StateVersion()
	cacheHit := cacheable &&
		e.hasCachedCheck &&
		e.cachedProgramID == programID &&
		e.cachedStateVersion == stateVersion

	if !cacheHit {
		options := checker.Options{
			InitialGlobals:       e.interpreter.Globals(),
			InitialFunctions:     e.interpreter.Functions(),
			HostFunctions:        e.hostArities,
			AllowGlobalRedeclare: true,
			AllowFunctionReplace: true,
		}

		if err := checker.New(program, options, filename).Check(); err != nil {
			return Result{}, convertError(err)
		}

		if cacheable {
			e.cachedProgramID = programID
			e.cachedStateVersion = stateVersion
			e.hasCachedCheck = true
		} else {
			e.cachedProgramID = 0
			e.hasCachedCheck = false
		}
	}

	globalsVersion := e.interpreter.GlobalsVersion()

	e.interpreter.SetFile(filename)
	result, err := e.interpreter.Run(program)
	if err != nil {
		return Result{}, convertError(err)
	}

	// Function registration can change the state version without changing any
	// global name or type. The checker already saw those function signatures,
	// so the successful check remains valid.
	if cacheable &&
		e.hasCachedCheck &&
		e.cachedProgramID == programID &&
		e.interpreter.GlobalsVersion() == globalsVersion {
		e.cachedStateVersion = e.interpreter.StateVersion()
	}

	return Result{Value: wrapValue(result)}, nil
}

func (e *Engine) beginRun() error {
	if e.running {
		return newUsageError(
			"Engine sedang menjalankan program.",
			"Jangan panggil Engine dari fungsi host. Buat Engine baru untuk program lain.")
	}

	e.running = true
	return nil
}

func (e *Engine) endRun() {
	e.running = false
}

func (e *Engine) ready() error {
	if e == nil || e.interpreter == nil {
		return newUsageError(
			"Engine belum dibuat.",
			"Gunakan NewEngine untuk membuat Engine.")
	}

	return nil
}

// Run creates a new engine, runs source once, and returns the result.
func Run(source, filename string, config Config) (Result, error) {
	engine, err := NewEngine(config)
	if err != nil {
		return Result{}, err
	}

	return engine.RunSource(source, filename)
}
