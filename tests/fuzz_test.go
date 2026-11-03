package tests

import (
	"errors"
	"strings"
	"testing"

	"github.com/basa-lang/basa/internal/ast"
	"github.com/basa-lang/basa/internal/basaerr"
	"github.com/basa-lang/basa/internal/checker"
	"github.com/basa-lang/basa/internal/interpreter"
	"github.com/basa-lang/basa/internal/lexer"
	"github.com/basa-lang/basa/internal/parser"
)

func FuzzLexerParserChecker(f *testing.F) {
	seeds := []string{
		`print("ok")`,
		`simpan x = 1`,
		`jika benar { print(1) }`,
		`pengulangan i 1..5 { print(i) }`,
		`fungsi f(a: number) { kembalikan a }`,
		`print("Halo {nama}")`,
		`print("a\tb\nc")`,
		`simpan a = [1, 2, 3]`,
		`global x`,
		`kembalikan 1`,
		`"unterminated`,
		`1..`,
		`0x10`,
		``,
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source string) {
		tokens, err := lexer.New(source, "").Tokenize()
		if err != nil {
			return
		}

		program, err := parser.New(tokens, "", source).Parse()
		if err != nil {
			return
		}

		_ = checker.New(program, checker.Options{}, "").Check()
	})
}

type fuzzIO struct {
	lines  []string
	index  int
	writes int
}

func (stream *fuzzIO) Write(string) {
	stream.writes++
}

func (stream *fuzzIO) WriteError() error {
	if stream.writes > 64 {
		return errors.New("fuzz write failure")
	}

	return nil
}

func (stream *fuzzIO) ReadLine() (string, bool) {
	if stream.index >= len(stream.lines) {
		return "", false
	}

	line := stream.lines[stream.index]
	stream.index++
	return line, true
}

func newFuzzIO() *fuzzIO {
	return &fuzzIO{lines: []string{"1", "abc", "", "2", "-3", "1e3"}}
}

func FuzzInterpreter(f *testing.F) {
	seeds := []string{
		`print("ok")`,
		`simpan x = 1
print(x + 2)`,
		`simpan i = 0
selagi i < 3 {
  i = i + 1
}`,
		`simpan a = [1, 2]
a.tambah(3)
a.ganti(0, 9)
print(a)`,
		`fungsi f(n: number) {
  jika n == 0 { kembalikan 0 }
  kembalikan f(n - 1)
}
print(f(10))`,
		`simpan s = "a"
selagi panjang(s) < 8 { s = s + s }`,
		`print(panjang("halo"))`,
		`print("Halo {nama}")`,
		`print([1, [2], "x"][0])`,
		`simpan n = null
print(n == null)`,
		`tanya("x: ")`,
		`tanyaAngka("x: ")`,
		`0x10`,
		``,
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source string) {
		// Ranges are skipped so a generated materialized range cannot spend
		// the fuzzer's time allocating millions of elements. The step limit
		// bounds loops and recursion; output is discarded.
		if len(source) > 64*1024 || strings.Contains(source, "..") {
			return
		}

		tokens, err := lexer.New(source, "").Tokenize()
		if err != nil {
			return
		}

		program, err := parser.New(tokens, "", source).Parse()
		if err != nil {
			return
		}

		if err := checker.New(program, checker.Options{}, "").Check(); err != nil {
			return
		}

		penafsir := interpreter.New(newFuzzIO(), "")
		penafsir.SetStepLimit(1000)
		_, _ = penafsir.Run(program)
	})
}

func FuzzInterpreterRanges(f *testing.F) {
	seeds := []string{
		`pengulangan i 1..5 { print(i) }`,
		`pengulangan i 3..1 { print(i) }`,
		`print(1..5)`,
		`print(0..0)`,
		`simpan r = 1..100
print(r[50])`,
		`pengulangan i 1..3 {
  jika i == 2 { lanjut }
  berhenti
}`,
		`print(1..1001)`,
		`print(1.5..3)`,
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 16*1024 {
			return
		}

		tokens, err := lexer.New(source, "").Tokenize()
		if err != nil {
			return
		}

		program, err := parser.New(tokens, "", source).Parse()
		if err != nil {
			return
		}

		if err := checker.New(program, checker.Options{}, "").Check(); err != nil {
			return
		}

		if !smallRanges(program) {
			return
		}

		penafsir := interpreter.New(newFuzzIO(), "")
		penafsir.SetStepLimit(500)
		_, _ = penafsir.Run(program)
	})
}

func smallRanges(program *ast.Program) bool {
	for _, statement := range program.Statements {
		if !smallStatement(statement) {
			return false
		}
	}

	return true
}

func smallStatement(statement ast.Stmt) bool {
	switch node := statement.(type) {
	case *ast.VarDecl:
		return smallExpression(node.Value)
	case *ast.Assign:
		return smallExpression(node.Value)
	case *ast.ExprStmt:
		return smallExpression(node.Value)
	case *ast.If:
		for _, branch := range node.Branches {
			if !smallExpression(branch.Condition) || !smallBlock(branch.Block) {
				return false
			}
		}

		return smallBlock(node.Else)
	case *ast.ForEach:
		return smallExpression(node.Source) && smallBlock(node.Block)
	case *ast.While:
		return smallExpression(node.Condition) && smallBlock(node.Block)
	case *ast.Return:
		return smallExpression(node.Value)
	case *ast.FuncDecl:
		return smallBlock(node.Body)
	default:
		return true
	}
}

func smallBlock(block []ast.Stmt) bool {
	for _, statement := range block {
		if !smallStatement(statement) {
			return false
		}
	}

	return true
}

func smallExpression(expression ast.Expr) bool {
	switch node := expression.(type) {
	case *ast.RangeExpr:
		start, startOK := node.Start.(*ast.NumberLit)
		end, endOK := node.End.(*ast.NumberLit)

		return startOK && endOK && start.Value >= -1000 && start.Value <= 1000 &&
			end.Value >= -1000 && end.Value <= 1000
	case *ast.ListLit:
		for _, element := range node.Elements {
			if !smallExpression(element) {
				return false
			}
		}

		return true
	case *ast.Binary:
		return smallExpression(node.Left) && smallExpression(node.Right)
	case *ast.Unary:
		return smallExpression(node.Operand)
	case *ast.Call:
		for _, argument := range node.Args {
			if !smallExpression(argument) {
				return false
			}
		}

		return true
	case *ast.MethodCall:
		if !smallExpression(node.Object) {
			return false
		}

		for _, argument := range node.Args {
			if !smallExpression(argument) {
				return false
			}
		}

		return true
	case *ast.Index:
		return smallExpression(node.Object) && smallExpression(node.Index)
	default:
		return true
	}
}

func FuzzFormat(f *testing.F) {
	seeds := []string{
		``,
		`print(x)`,
		"\ttampilkan(tidakAda)",
		"\x1b]0;PWNED\x07",
		strings.Repeat("a", 300),
		string(rune(0xFEFF)) + "print(x)",
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 16*1024 {
			return
		}

		column := 1 + len([]rune(source))%100
		basaError := basaerr.New(basaerr.Syntax, source, 1, column, "saran", source).
			WithSpan(column + len([]rune(source))%40).
			WithHint(source).
			WithCorrection(source)

		_ = basaerr.Format(basaError, source)
	})
}
