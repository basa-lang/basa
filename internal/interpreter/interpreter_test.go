package interpreter

import (
	"strings"
	"testing"

	"github.com/basa-lang/basa/internal/ast"
	"github.com/basa-lang/basa/internal/basaerr"
	"github.com/basa-lang/basa/internal/checker"
	"github.com/basa-lang/basa/internal/lexer"
	"github.com/basa-lang/basa/internal/parser"
	"github.com/basa-lang/basa/internal/value"
)

type noopIO struct{}

func (noopIO) Write(string) {}

func (noopIO) ReadLine() (string, bool) {
	return "", false
}

func TestRuneCacheKeepsMediumStrings(t *testing.T) {
	penafsir := New(noopIO{}, "")
	first := strings.Repeat("a", 600_000)
	second := strings.Repeat("b", 600_000)

	firstRunes := penafsir.runesFor(first)
	secondRunes := penafsir.runesFor(second)
	firstAgain := penafsir.runesFor(first)

	if len(firstRunes) != 600_000 || len(secondRunes) != 600_000 {
		t.Fatal("unexpected rune counts")
	}

	if &firstRunes[0] != &firstAgain[0] {
		t.Fatal("alternating medium strings evicted each other from the rune cache")
	}
}

func TestStaticStringLiteralHonorsLimit(t *testing.T) {
	source := `"` + strings.Repeat("x", value.MaxStringBytes+1) + `"`

	tokens, err := lexer.NewAt(source, "literal.basa", 1).Tokenize()
	if err != nil {
		t.Fatalf("tokenize: %v", err)
	}

	program, err := parser.NewAt(tokens, "literal.basa", source, 0).Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if err := checker.New(program, checker.Options{}, "literal.basa").Check(); err != nil {
		t.Fatalf("check: %v", err)
	}

	penafsir := New(noopIO{}, "literal.basa")

	if _, err := penafsir.Run(program); err == nil || !strings.Contains(err.Error(), "String terlalu panjang") {
		t.Fatalf("expected the string limit error, got %v", err)
	}
}

func TestFunctionFileRefreshesForSameAST(t *testing.T) {
	const source = `fungsi f() { kembalikan 1 / 0 }`

	tokens, err := lexer.NewAt(source, "a.basa", 1).Tokenize()
	if err != nil {
		t.Fatalf("tokenize: %v", err)
	}

	program, err := parser.NewAt(tokens, "a.basa", source, 0).Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	penafsir := New(noopIO{}, "a.basa")

	if _, err := penafsir.Run(program); err != nil {
		t.Fatalf("first run: %v", err)
	}

	penafsir.SetFile("b.basa")

	if _, err := penafsir.Run(program); err != nil {
		t.Fatalf("second run: %v", err)
	}

	_, err = penafsir.callFunction(penafsir.functions["f"], nil, ast.Position{Line: 1, Column: 1})
	if err == nil {
		t.Fatal("expected a division-by-zero error")
	}

	internal, ok := err.(*basaerr.Error)
	if !ok || internal.File != "b.basa" {
		t.Fatalf("function error file = %v, want b.basa", err)
	}
}
