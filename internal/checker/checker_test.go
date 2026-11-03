package checker_test

import (
	"reflect"
	"testing"

	"github.com/basa-lang/basa/internal/ast"
	"github.com/basa-lang/basa/internal/checker"
	"github.com/basa-lang/basa/internal/lexer"
	"github.com/basa-lang/basa/internal/parser"
)

func checkSource(t *testing.T, source string, options checker.Options) error {
	t.Helper()

	tokens, err := lexer.NewAt(source, "test.basa", 1).Tokenize()
	if err != nil {
		t.Fatalf("tokenize: %v", err)
	}

	program, err := parser.NewAt(tokens, "test.basa", source, 0).Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	return checker.New(program, options, "test.basa").Check()
}

func TestInitialGlobalRedeclareOption(t *testing.T) {
	globals := map[string]string{"x": "number"}
	source := "simpan x = 1"

	if err := checkSource(t, source, checker.Options{InitialGlobals: globals}); err == nil {
		t.Fatal("expected a redeclaration error when AllowGlobalRedeclare is false")
	}

	if err := checkSource(t, source, checker.Options{
		InitialGlobals:       globals,
		AllowGlobalRedeclare: true,
	}); err != nil {
		t.Fatalf("redeclaration with permission: %v", err)
	}

	if !reflect.DeepEqual(globals, map[string]string{"x": "number"}) {
		t.Fatalf("initial globals were mutated: %v", globals)
	}
}

func TestInitialGlobalRedeclareTwice(t *testing.T) {
	err := checkSource(t, "simpan x = 1\nsimpan x = 2", checker.Options{
		InitialGlobals:       map[string]string{"x": "number"},
		AllowGlobalRedeclare: true,
	})
	if err == nil {
		t.Fatal("expected a second declaration to fail")
	}
}

func TestInitialFunctionReplaceOption(t *testing.T) {
	functions := map[string][]ast.Param{"f": nil}
	source := "fungsi f() { }"

	if err := checkSource(t, source, checker.Options{InitialFunctions: functions}); err == nil {
		t.Fatal("expected a replacement error when AllowFunctionReplace is false")
	}

	if err := checkSource(t, source, checker.Options{
		InitialFunctions:     functions,
		AllowFunctionReplace: true,
	}); err != nil {
		t.Fatalf("replacement with permission: %v", err)
	}

	if !reflect.DeepEqual(functions, map[string][]ast.Param{"f": nil}) {
		t.Fatalf("initial functions were mutated: %v", functions)
	}
}

func TestFunctionBodyReadsInitialGlobal(t *testing.T) {
	err := checkSource(t, "fungsi f() { kembalikan x }", checker.Options{
		InitialGlobals: map[string]string{"x": "number"},
	})
	if err != nil {
		t.Fatalf("function body could not read an initial global: %v", err)
	}
}

func TestProgramGlobalConflictsWithInitialFunction(t *testing.T) {
	err := checkSource(t, "simpan f = 1", checker.Options{
		InitialFunctions: map[string][]ast.Param{"f": nil},
	})
	if err == nil {
		t.Fatal("expected a global and function name conflict")
	}
}

func TestProgramFunctionConflictsWithInitialGlobal(t *testing.T) {
	err := checkSource(t, "fungsi x() { }", checker.Options{
		InitialGlobals: map[string]string{"x": "number"},
	})
	if err == nil {
		t.Fatal("expected a function and global name conflict")
	}
}

func TestInitialMapsAreNotMutated(t *testing.T) {
	globals := map[string]string{"x": "number", "nama": "string"}
	functions := map[string][]ast.Param{"f": {{Name: "a"}}}

	err := checkSource(t, "simpan y = 1", checker.Options{
		InitialGlobals:       globals,
		InitialFunctions:     functions,
		AllowGlobalRedeclare: true,
		AllowFunctionReplace: true,
	})
	if err != nil {
		t.Fatalf("check: %v", err)
	}

	if !reflect.DeepEqual(globals, map[string]string{"x": "number", "nama": "string"}) {
		t.Fatalf("initial globals were mutated: %v", globals)
	}

	if !reflect.DeepEqual(functions, map[string][]ast.Param{"f": {{Name: "a"}}}) {
		t.Fatalf("initial functions were mutated: %v", functions)
	}
}

func TestInitialFunctionReplacementDifferentParams(t *testing.T) {
	err := checkSource(t, "fungsi f(a: number, b: string) { }", checker.Options{
		InitialFunctions:     map[string][]ast.Param{"f": {{Name: "x"}}},
		AllowFunctionReplace: true,
	})
	if err != nil {
		t.Fatalf("replacement with different parameters: %v", err)
	}
}

func TestFunctionReplacementThenDuplicate(t *testing.T) {
	err := checkSource(t, "fungsi f() { }\nfungsi f() { }", checker.Options{
		InitialFunctions:     map[string][]ast.Param{"f": nil},
		AllowFunctionReplace: true,
	})
	if err == nil {
		t.Fatal("expected a duplicate declaration after replacing an initial function")
	}
}

func TestParameterConflictsWithInitialFunction(t *testing.T) {
	err := checkSource(t, "fungsi g(f: number) { }", checker.Options{
		InitialFunctions: map[string][]ast.Param{"f": nil},
	})
	if err == nil {
		t.Fatal("expected a parameter and initial-function name conflict")
	}
}

func TestFunctionBodyReadsProgramGlobalDeclaredLater(t *testing.T) {
	err := checkSource(t, "fungsi f() { kembalikan y }\nsimpan y = 1", checker.Options{})
	if err != nil {
		t.Fatalf("function body could not read a later program global: %v", err)
	}
}

func TestFunctionBodyReadsInitialAndProgramGlobals(t *testing.T) {
	err := checkSource(t, "simpan y = 1\nfungsi f() { kembalikan x + y }", checker.Options{
		InitialGlobals: map[string]string{"x": "number"},
	})
	if err != nil {
		t.Fatalf("function body could not read initial and program globals: %v", err)
	}
}

func TestAssignmentToInitialGlobalWithProgramGlobals(t *testing.T) {
	err := checkSource(t, "simpan y = 1\nx = 2", checker.Options{
		InitialGlobals: map[string]string{"x": "number"},
	})
	if err != nil {
		t.Fatalf("top-level assignment to an initial global: %v", err)
	}
}

func TestInitialFunctionsNotMutatedByProgramFunction(t *testing.T) {
	functions := map[string][]ast.Param{"f": {{Name: "a"}}}

	err := checkSource(t, "fungsi g(b: number) { }", checker.Options{
		InitialFunctions: functions,
	})
	if err != nil {
		t.Fatalf("check: %v", err)
	}

	if !reflect.DeepEqual(functions, map[string][]ast.Param{"f": {{Name: "a"}}}) {
		t.Fatalf("initial functions were mutated: %v", functions)
	}
}

func TestFunctionCallParameterTypeMismatch(t *testing.T) {
	err := checkSource(t, "fungsi f(a: number) { }\nf(\"s\")", checker.Options{})
	if err == nil {
		t.Fatal("expected a parameter type mismatch")
	}
}

func TestInitialFunctionCallParameterTypeMismatch(t *testing.T) {
	err := checkSource(t, "f(\"s\")", checker.Options{
		InitialFunctions: map[string][]ast.Param{
			"f": {{Name: "a", TypeName: "number"}},
		},
	})
	if err == nil {
		t.Fatal("expected a parameter type mismatch for an initial function")
	}
}

func TestFunctionReplacementCallUsesNewParams(t *testing.T) {
	err := checkSource(t, "fungsi f(a: string) { }\nf(1)", checker.Options{
		InitialFunctions: map[string][]ast.Param{
			"f": {{Name: "a", TypeName: "number"}},
		},
		AllowFunctionReplace: true,
	})
	if err == nil {
		t.Fatal("expected the replacement parameter type to be enforced")
	}
}

func TestFunctionCallUnknownParameterType(t *testing.T) {
	err := checkSource(t, "fungsi g() { kembalikan 1 }\nfungsi f(a: number) { }\nf(g())", checker.Options{})
	if err != nil {
		t.Fatalf("the checker must defer an unknown argument type: %v", err)
	}
}

func TestGantiMethodChecking(t *testing.T) {
	valid := []string{
		"simpan a = [1]\na.ganti(0, 2)",
		"simpan a = [1]\na.ganti(0, null)",
	}
	for _, source := range valid {
		if err := checkSource(t, source, checker.Options{}); err != nil {
			t.Fatalf("valid ganti program rejected: %v", err)
		}
	}

	invalid := []string{
		"simpan a = [1]\na.ganti(0)",
		"simpan a = [1]\na.ganti(0, 2, 3)",
		"simpan a = [1]\na.ganti(\"0\", 2)",
		"simpan x: number = 1\nx.ganti(0, 2)",
		"simpan a = [1]\nganti(a, 0, 2)",
	}
	for _, source := range invalid {
		if err := checkSource(t, source, checker.Options{}); err == nil {
			t.Fatalf("invalid ganti program accepted: %q", source)
		}
	}
}
