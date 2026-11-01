package basa

import (
	"fmt"

	"github.com/basa-lang/basa/internal/ast"
	"github.com/basa-lang/basa/internal/checker"
	"github.com/basa-lang/basa/internal/interpreter"
)

// Engine runs Basa programs. It keeps global variables and functions across
// runs. A later run can replace a global or a function, as in the REPL.
//
// An Engine is not safe for concurrent use. A failed run can leave partial
// state. Create a new Engine when a session must start clean.
type Engine struct {
	interpreter *interpreter.Interpreter
}

// NewEngine creates an engine from config. A negative StepLimit is invalid.
func NewEngine(config Config) (*Engine, error) {
	if err := config.validate(); err != nil {
		return nil, err
	}

	ioStream := newStdIO(config)
	penafsir := interpreter.New(ioStream, "")
	penafsir.SetStepLimit(config.StepLimit)
	penafsir.SetDeadline(config.Deadline)

	return &Engine{
		interpreter: penafsir,
	}, nil
}

// Run runs a compiled program on the engine. It re-checks the program against
// the current engine state before execution.
func (e *Engine) Run(program *Program) (Result, error) {
	if err := e.ready(); err != nil {
		return Result{}, err
	}

	if program == nil || program.ast == nil {
		return Result{}, newUsageError(
			"Program tidak valid.",
			"Buat Program dengan Compile.")
	}

	return e.runAST(program.ast, program.filename)
}

// RunSource parses and checks source against the current engine state, then
// runs it. Use this method for a session where a later program uses names
// declared by an earlier run.
func (e *Engine) RunSource(source, filename string) (Result, error) {
	if err := e.ready(); err != nil {
		return Result{}, err
	}

	parsed, err := parseSource(source, filename)
	if err != nil {
		return Result{}, convertError(err)
	}

	return e.runAST(parsed, filename)
}

func (e *Engine) runAST(program *ast.Program, filename string) (Result, error) {
	globals := e.interpreter.Globals()
	functions := e.interpreter.Functions()

	if engineStateExceeds(globals, functions, MaxEngineStateUnits) {
		return Result{}, newUsageError(
			fmt.Sprintf("Status Engine terlalu besar (batas %d unit simbol).", MaxEngineStateUnits),
			"Buat Engine baru atau kurangi global dan fungsi.")
	}

	options := checker.Options{
		InitialGlobals:       globals,
		InitialFunctions:     functions,
		AllowGlobalRedeclare: true,
		AllowFunctionReplace: true,
	}

	if err := checker.New(program, options, filename).Check(); err != nil {
		return Result{}, convertError(err)
	}

	e.interpreter.SetFile(filename)
	result, err := e.interpreter.Run(program)
	if err != nil {
		return Result{}, convertError(err)
	}

	return Result{Value: wrapValue(result)}, nil
}

func (e *Engine) ready() error {
	if e == nil || e.interpreter == nil {
		return newUsageError(
			"Engine belum dibuat.",
			"Gunakan NewEngine untuk membuat Engine.")
	}

	return nil
}

func engineStateExceeds(globals map[string]string, functions map[string][]ast.Param, limit int) bool {
	return engineStateUnits(globals, functions) > limit
}

func engineStateUnits(globals map[string]string, functions map[string][]ast.Param) int {
	units := len(globals) + len(functions)

	for name := range globals {
		units += len(name)
	}

	for name, params := range functions {
		units += len(name)

		for _, param := range params {
			units += len(param.Name)
		}
	}

	return units
}

// Run creates a new engine, runs source once, and returns the result.
func Run(source, filename string, config Config) (Result, error) {
	engine, err := NewEngine(config)
	if err != nil {
		return Result{}, err
	}

	return engine.RunSource(source, filename)
}
