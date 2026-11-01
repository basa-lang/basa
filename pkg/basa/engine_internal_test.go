package basa

import (
	"testing"

	"github.com/basa-lang/basa/internal/ast"
)

func TestEngineStateUnits(t *testing.T) {
	globals := map[string]string{
		"x":           "number",
		"panjangNama": "string",
	}
	functions := map[string][]ast.Param{
		"f": {{Name: "a"}, {Name: "b"}},
	}

	if got, want := engineStateUnits(globals, functions), 18; got != want {
		t.Fatalf("engineStateUnits = %d, want %d", got, want)
	}

	if !engineStateExceeds(globals, functions, 17) {
		t.Fatal("limit 17 must be exceeded")
	}

	if engineStateExceeds(globals, functions, 18) {
		t.Fatal("limit 18 must not be exceeded")
	}

	if engineStateExceeds(nil, nil, -1) != true {
		t.Fatal("an empty state must exceed a negative limit")
	}
}
