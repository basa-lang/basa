package basa

import (
	"sync/atomic"

	"github.com/basa-lang/basa/internal/ast"
	"github.com/basa-lang/basa/internal/checker"
	"github.com/basa-lang/basa/internal/lexer"
	"github.com/basa-lang/basa/internal/parser"
)

// Program is a parsed and checked Basa program. It is immutable and safe to
// reuse across engines.
type Program struct {
	source   string
	filename string
	ast      *ast.Program
	id       uint64
}

var nextProgramID atomic.Uint64

// Filename returns the file name used in diagnostics. The name is host-supplied
// text. Escape it before terminal or log use.
func (p *Program) Filename() string {
	if p == nil {
		return ""
	}

	return p.filename
}

// Source returns the program source. The source is untrusted text. Escape it
// before terminal or log use.
func (p *Program) Source() string {
	if p == nil {
		return ""
	}

	return p.source
}

// Compile parses and checks a self-contained program. It does not know the
// state of an Engine. Use Engine.RunSource when a program depends on globals or
// functions declared by an earlier run.
func Compile(source, filename string) (*Program, error) {
	parsed, err := parseSource(source, filename)
	if err != nil {
		return nil, convertError(err)
	}

	if err := checker.New(parsed, checker.Options{}, filename).Check(); err != nil {
		return nil, convertError(err)
	}

	return &Program{
		source:   source,
		filename: filename,
		ast:      parsed,
		id:       nextProgramID.Add(1),
	}, nil
}

func parseSource(source, filename string) (*ast.Program, error) {
	if len(source) > MaxSourceBytes {
		return nil, sourceTooLargeError(filename)
	}

	tokens, err := lexer.NewAt(source, filename, 1).Tokenize()
	if err != nil {
		return nil, err
	}

	return parser.NewAt(tokens, filename, source, 0).Parse()
}
