package basa_test

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/basa-lang/basa/pkg/basa"
)

func hostConfig() basa.Config {
	return basa.Config{
		HostFunctions: map[string]basa.HostFunction{
			"ambil": {
				Arity: 1,
				Call: func(args []basa.Value) (basa.Value, error) {
					number, ok := args[0].AsNumber()
					if !ok {
						return basa.Value{}, errors.New("expected a number")
					}

					return basa.NewNumber(number)
				},
			},
			"jumlah": {
				Arity: 2,
				Call: func(args []basa.Value) (basa.Value, error) {
					left, leftOK := args[0].AsNumber()
					right, rightOK := args[1].AsNumber()

					if !leftOK || !rightOK {
						return basa.Value{}, errors.New("expected numbers")
					}

					return basa.NewNumber(left + right)
				},
			},
			"daftar": {
				Arity: 0,
				Call: func([]basa.Value) (basa.Value, error) {
					number, err := basa.NewNumber(1)
					if err != nil {
						return basa.Value{}, err
					}

					text, err := basa.NewString("dua")
					if err != nil {
						return basa.Value{}, err
					}

					first, err := basa.NewList([]basa.Value{number, text})
					if err != nil {
						return basa.Value{}, err
					}

					return basa.NewList([]basa.Value{first, basa.NewNull()})
				},
			},
			"pertama": {
				Arity: 1,
				Call: func(args []basa.Value) (basa.Value, error) {
					element, ok := args[0].Index(0)
					if !ok {
						return basa.Value{}, errors.New("expected a non-empty list")
					}

					return element, nil
				},
			},
		},
	}
}

func TestHostFunctions(t *testing.T) {
	output, result, err := runSource(t, `print(ambil(4))
print(jumlah(2, 3))
print(pertama([7, 8]))`, "", hostConfig())
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	if output != "4\n5\n7\n" {
		t.Fatalf("unexpected output: %q", output)
	}

	if !result.Value.IsNothing() {
		t.Fatalf("expected no result, got %q", result.Value.Display())
	}
}

func TestHostFunctionReturnsNestedList(t *testing.T) {
	output, result, err := runSource(t, `simpan x = daftar()
print(x)
x`, "", hostConfig())
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	if output != "[[1, \"dua\"], null]\n" {
		t.Fatalf("unexpected output: %q", output)
	}

	elements, ok := result.Value.AsList()
	if !ok || len(elements) != 2 {
		t.Fatalf("expected a two-element list, got %q", result.Value.Display())
	}

	nested, ok := elements[0].AsList()
	if !ok || len(nested) != 2 {
		t.Fatalf("expected a nested list, got %q", elements[0].Display())
	}

	number, ok := nested[0].AsNumber()
	if !ok || number != 1 {
		t.Fatalf("unexpected first element: %q", nested[0].Display())
	}

	if length, ok := elements[0].ListLength(); !ok || length != 2 {
		t.Fatalf("unexpected list length: %d, %v", length, ok)
	}

	element, ok := elements[0].Index(1)
	if !ok || element.Display() != "dua" {
		t.Fatalf("unexpected indexed element: %q, %v", element.Display(), ok)
	}
}

func TestHostFunctionErrorAndPanic(t *testing.T) {
	config := basa.Config{
		HostFunctions: map[string]basa.HostFunction{
			"gagal": {
				Arity: 0,
				Call: func([]basa.Value) (basa.Value, error) {
					return basa.Value{}, errors.New("secret host detail")
				},
			},
			"panik": {
				Arity: 0,
				Call: func([]basa.Value) (basa.Value, error) {
					panic("secret panic detail")
				},
			},
			"panikNil": {
				Arity: 0,
				Call: func([]basa.Value) (basa.Value, error) {
					panic(nil)
				},
			},
		},
	}

	_, _, err := runSource(t, `gagal()`, "", config)
	basaError := requireError(t, err, basa.KindRuntime)
	if strings.Contains(basaError.Message, "secret") {
		t.Fatalf("host error leaked details: %q", basaError.Message)
	}

	_, _, err = runSource(t, `panik()`, "", config)
	basaError = requireError(t, err, basa.KindRuntime)
	if strings.Contains(basaError.Message, "secret") {
		t.Fatalf("host panic leaked details: %q", basaError.Message)
	}

	_, _, err = runSource(t, `panikNil()`, "", config)
	basaError = requireError(t, err, basa.KindRuntime)
	if !strings.Contains(basaError.Message, "gagal") {
		t.Fatalf("nil panic was not reported: %q", basaError.Message)
	}

	if _, _, err := runSource(t, `1 + 1`, "", config); err != nil {
		t.Fatalf("engine did not recover after a nil panic: %v", err)
	}
}

func TestHostFunctionConfigurationValidation(t *testing.T) {
	cases := []struct {
		name     string
		function basa.HostFunction
	}{
		{name: "", function: basa.HostFunction{Call: func([]basa.Value) (basa.Value, error) { return basa.NewNull(), nil }}},
		{name: "1x", function: basa.HostFunction{Call: func([]basa.Value) (basa.Value, error) { return basa.NewNull(), nil }}},
		{name: "panjang", function: basa.HostFunction{Call: func([]basa.Value) (basa.Value, error) { return basa.NewNull(), nil }}},
		{name: "negatif", function: basa.HostFunction{Arity: -1, Call: func([]basa.Value) (basa.Value, error) { return basa.NewNull(), nil }}},
		{name: "kosong", function: basa.HostFunction{}},
	}

	for _, test := range cases {
		_, err := basa.NewEngine(basa.Config{
			HostFunctions: map[string]basa.HostFunction{test.name: test.function},
		})
		basaError := requireError(t, err, basa.KindUsage)

		if !strings.Contains(basaError.Message, fmt.Sprintf("%q", test.name)) {
			t.Fatalf("error does not name %q: %q", test.name, basaError.Message)
		}
	}
}

func TestHostFunctionNameConflicts(t *testing.T) {
	engine, err := basa.NewEngine(hostConfig())
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	_, err = engine.RunSource(`simpan ambil = 1`, "conflict.basa")
	requireError(t, err, basa.KindSemantic)

	_, err = engine.RunSource(`fungsi ambil() { }`, "conflict.basa")
	requireError(t, err, basa.KindSemantic)

	_, err = engine.RunSource(`ambil()`, "arity.basa")
	requireError(t, err, basa.KindSemantic)

	_, err = engine.RunSource(`fungsi f(ambil: number) { }`, "parameter.basa")
	requireError(t, err, basa.KindSemantic)

	_, err = engine.RunSource(`print(ambil)`, "value.basa")
	requireError(t, err, basa.KindSemantic)
}

func TestHostFunctionNeedsRunSource(t *testing.T) {
	_, err := basa.Compile(`ambil(1)`, "compile.basa")
	requireError(t, err, basa.KindSemantic)

	_, _, err = runSource(t, `ambil(1)`, "", hostConfig())
	if err != nil {
		t.Fatalf("host function through Run: %v", err)
	}
}

func TestNewListRejectsAbsentElement(t *testing.T) {
	if _, err := basa.NewList([]basa.Value{basa.Value{}}); err == nil {
		t.Fatal("expected an error for an absent list element")
	}
}

func TestValueConstructorsValidate(t *testing.T) {
	if _, err := basa.NewNumber(math.NaN()); err == nil {
		t.Fatal("expected NaN to be rejected")
	}

	if _, err := basa.NewNumber(math.Inf(1)); err == nil {
		t.Fatal("expected positive infinity to be rejected")
	}

	if _, err := basa.NewNumber(math.Inf(-1)); err == nil {
		t.Fatal("expected negative infinity to be rejected")
	}

	if _, err := basa.NewString(string([]byte{0xff})); err == nil {
		t.Fatal("expected invalid UTF-8 to be rejected")
	}

	if _, err := basa.NewString(strings.Repeat("x", 10<<20+1)); err == nil {
		t.Fatal("expected an oversized string to be rejected")
	}

	if _, err := basa.NewString(strings.Repeat("x", 10<<20)); err != nil {
		t.Fatalf("exact string limit rejected: %v", err)
	}

	number, err := basa.NewNumber(2)
	if err != nil {
		t.Fatalf("valid number: %v", err)
	}

	text, err := basa.NewString("dua")
	if err != nil {
		t.Fatalf("valid string: %v", err)
	}

	boolean := basa.NewBool(true)
	if value, ok := boolean.AsBool(); !ok || !value {
		t.Fatal("unexpected boolean value")
	}

	if !basa.NewNull().IsNull() {
		t.Fatal("expected null")
	}

	elements := []basa.Value{number, text}
	list, err := basa.NewList(elements)
	if err != nil {
		t.Fatalf("new list: %v", err)
	}

	elements[0] = basa.NewNull()

	if first, ok := list.Index(0); !ok || first.Display() != "2" {
		t.Fatalf("NewList did not copy the element slice: %q", first.Display())
	}

	if _, ok := list.Index(-1); ok {
		t.Fatal("negative index must fail")
	}

	if _, ok := list.Index(2); ok {
		t.Fatal("out-of-range index must fail")
	}

	if _, ok := number.Index(0); ok {
		t.Fatal("index on a number must fail")
	}

	if _, ok := number.ListLength(); ok {
		t.Fatal("list length on a number must fail")
	}
}

func TestEngineRejectsReentrantHostCall(t *testing.T) {
	var engine *basa.Engine
	var innerErr error
	var innerRunErr error

	program, err := basa.Compile("1 + 1", "inner.basa")
	if err != nil {
		t.Fatalf("compile inner program: %v", err)
	}

	config := basa.Config{
		HostFunctions: map[string]basa.HostFunction{
			"masuk": {
				Arity: 0,
				Call: func([]basa.Value) (basa.Value, error) {
					_, innerErr = engine.RunSource("1 + 1", "inner.basa")
					return basa.Value{}, errors.New("host stopped")
				},
			},
			"masukRun": {
				Arity: 0,
				Call: func([]basa.Value) (basa.Value, error) {
					_, innerRunErr = engine.Run(program)
					return basa.Value{}, errors.New("host stopped")
				},
			},
		},
	}

	engine, err = basa.NewEngine(config)
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	_, err = engine.RunSource("masuk()", "outer.basa")
	requireError(t, err, basa.KindRuntime)

	if innerErr == nil {
		t.Fatal("expected the nested source run to fail")
	}

	requireError(t, innerErr, basa.KindUsage)

	_, err = engine.RunSource("masukRun()", "outer.basa")
	requireError(t, err, basa.KindRuntime)

	if innerRunErr == nil {
		t.Fatal("expected the nested program run to fail")
	}

	requireError(t, innerRunErr, basa.KindUsage)

	result, err := engine.RunSource("1 + 2", "after.basa")
	if err != nil {
		t.Fatalf("engine unusable after reentry: %v", err)
	}

	number, ok := result.Value.AsNumber()
	if !ok || number != 3 {
		t.Fatalf("unexpected result after reentry: %q", result.Value.Display())
	}
}
