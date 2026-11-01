package basa_test

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/basa-lang/basa/pkg/basa"
)

func runSource(t *testing.T, source, input string, config basa.Config) (string, basa.Result, error) {
	t.Helper()

	var output bytes.Buffer
	config.Stdin = strings.NewReader(input)
	config.Stdout = &output

	result, err := basa.Run(source, "test.basa", config)
	return output.String(), result, err
}

func requireError(t *testing.T, err error, kind basa.Kind) *basa.Error {
	t.Helper()

	if err == nil {
		t.Fatal("expected an error")
	}

	var basaError *basa.Error
	if !errors.As(err, &basaError) {
		t.Fatalf("expected *basa.Error, got %T: %v", err, err)
	}

	if basaError.Kind != kind {
		t.Fatalf("expected kind %q, got %q: %s", kind, basaError.Kind, basaError.Message)
	}

	return basaError
}

func TestRunOutputAndNothing(t *testing.T) {
	output, result, err := runSource(t, "simpan x = 2\nprint(x * 3)", "", basa.Config{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	if output != "6\n" {
		t.Fatalf("unexpected output: %q", output)
	}

	if !result.Value.IsNothing() {
		t.Fatalf("expected no result value, got %q", result.Value.Display())
	}
}

func TestRunReturnsLastExpression(t *testing.T) {
	_, result, err := runSource(t, "1 + 2", "", basa.Config{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	number, ok := result.Value.AsNumber()
	if !ok || number != 3 {
		t.Fatalf("expected 3, got %q (number=%v ok=%v)", result.Value.Display(), number, ok)
	}
}

func TestCompileAndEngineRun(t *testing.T) {
	source := `fungsi faktorial(n: number) {
  jika n <= 1 {
    kembalikan 1
  }
  kembalikan n * faktorial(n - 1)
}
faktorial(5)`

	program, err := basa.Compile(source, "faktorial.basa")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	if program.Filename() != "faktorial.basa" {
		t.Fatalf("unexpected filename: %q", program.Filename())
	}

	if program.Source() != source {
		t.Fatal("program source changed")
	}

	engine, err := basa.NewEngine(basa.Config{})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	result, err := engine.Run(program)
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	number, ok := result.Value.AsNumber()
	if !ok || number != 120 {
		t.Fatalf("expected 120, got %q", result.Value.Display())
	}
}

func TestCompileRejectsUndefinedName(t *testing.T) {
	source := "print(x)"
	_, err := basa.Compile(source, "undefined.basa")
	basaError := requireError(t, err, basa.KindSemantic)

	if basaError.File != "undefined.basa" {
		t.Fatalf("unexpected file: %q", basaError.File)
	}

	diagnostic := basaError.Diagnostic(source)
	if !strings.Contains(diagnostic, "Kesalahan semantik") {
		t.Fatalf("diagnostic missing semantic header: %q", diagnostic)
	}

	if !strings.Contains(diagnostic, "print(x)") {
		t.Fatalf("diagnostic missing source line: %q", diagnostic)
	}
}

func TestEngineStateAcrossRuns(t *testing.T) {
	var output bytes.Buffer

	engine, err := basa.NewEngine(basa.Config{Stdout: &output})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	if _, err := engine.RunSource("simpan x = 1", "one.basa"); err != nil {
		t.Fatalf("first run: %v", err)
	}

	if _, err := engine.RunSource("simpan x = x + 1", "two.basa"); err != nil {
		t.Fatalf("second run: %v", err)
	}

	if _, err := engine.RunSource("print(x)", "three.basa"); err != nil {
		t.Fatalf("third run: %v", err)
	}

	if output.String() != "2\n" {
		t.Fatalf("unexpected output: %q", output.String())
	}
}

func TestEngineFunctionAcrossRuns(t *testing.T) {
	engine, err := basa.NewEngine(basa.Config{})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	if _, err := engine.RunSource("fungsi dua() { kembalikan 2 }", "one.basa"); err != nil {
		t.Fatalf("first run: %v", err)
	}

	result, err := engine.RunSource("dua() * 3", "two.basa")
	if err != nil {
		t.Fatalf("second run: %v", err)
	}

	number, ok := result.Value.AsNumber()
	if !ok || number != 6 {
		t.Fatalf("expected 6, got %q", result.Value.Display())
	}
}

func TestEngineReplacesGlobalAndFunction(t *testing.T) {
	engine, err := basa.NewEngine(basa.Config{})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	if _, err := engine.RunSource("simpan x = 1", "one.basa"); err != nil {
		t.Fatalf("first global: %v", err)
	}

	if _, err := engine.RunSource("simpan x = 2", "two.basa"); err != nil {
		t.Fatalf("second global: %v", err)
	}

	result, err := engine.RunSource("x", "three.basa")
	if err != nil {
		t.Fatalf("read global: %v", err)
	}

	number, ok := result.Value.AsNumber()
	if !ok || number != 2 {
		t.Fatalf("expected 2, got %q", result.Value.Display())
	}

	if _, err := engine.RunSource("fungsi f() { kembalikan 1 }", "four.basa"); err != nil {
		t.Fatalf("first function: %v", err)
	}

	if _, err := engine.RunSource("fungsi f() { kembalikan 2 }", "five.basa"); err != nil {
		t.Fatalf("second function: %v", err)
	}

	result, err = engine.RunSource("f()", "six.basa")
	if err != nil {
		t.Fatalf("call function: %v", err)
	}

	number, ok = result.Value.AsNumber()
	if !ok || number != 2 {
		t.Fatalf("expected 2, got %q", result.Value.Display())
	}
}

func TestCompiledProgramReusable(t *testing.T) {
	program, err := basa.Compile(`print("ok")`, "reuse.basa")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	for index := 0; index < 2; index++ {
		var output bytes.Buffer

		engine, err := basa.NewEngine(basa.Config{Stdout: &output})
		if err != nil {
			t.Fatalf("new engine: %v", err)
		}

		if _, err := engine.Run(program); err != nil {
			t.Fatalf("run: %v", err)
		}

		if output.String() != "ok\n" {
			t.Fatalf("unexpected output: %q", output.String())
		}
	}
}

func TestCompiledProgramConcurrentReuse(t *testing.T) {
	program, err := basa.Compile("6 * 7", "concurrent.basa")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	type outcome struct {
		value float64
		err   error
	}

	outcomes := make(chan outcome, 2)
	var group sync.WaitGroup

	for index := 0; index < 2; index++ {
		group.Add(1)

		go func() {
			defer group.Done()

			engine, err := basa.NewEngine(basa.Config{})
			if err != nil {
				outcomes <- outcome{err: err}
				return
			}

			result, err := engine.Run(program)
			if err != nil {
				outcomes <- outcome{err: err}
				return
			}

			number, ok := result.Value.AsNumber()
			if !ok {
				outcomes <- outcome{err: errors.New("result is not a number")}
				return
			}

			outcomes <- outcome{value: number}
		}()
	}

	group.Wait()
	close(outcomes)

	for item := range outcomes {
		if item.err != nil {
			t.Fatalf("concurrent run: %v", item.err)
		}

		if item.value != 42 {
			t.Fatalf("expected 42, got %v", item.value)
		}
	}
}

func TestEngineStateIsolation(t *testing.T) {
	first, err := basa.NewEngine(basa.Config{})
	if err != nil {
		t.Fatalf("first engine: %v", err)
	}

	second, err := basa.NewEngine(basa.Config{})
	if err != nil {
		t.Fatalf("second engine: %v", err)
	}

	if _, err := first.RunSource("simpan x = 1", "first.basa"); err != nil {
		t.Fatalf("first run: %v", err)
	}

	_, err = second.RunSource("print(x)", "second.basa")
	requireError(t, err, basa.KindSemantic)
}

func TestErrors(t *testing.T) {
	t.Run("syntax with correction and hint", func(t *testing.T) {
		source := `tampilkan (Halo, {nama})`
		_, err := basa.Compile(source, "syntax.basa")
		basaError := requireError(t, err, basa.KindSyntax)

		if basaError.Correction == "" {
			t.Fatal("expected a correction")
		}

		if basaError.Hint == "" {
			t.Fatal("expected a hint")
		}

		diagnostic := basaError.Diagnostic(source)
		if !strings.Contains(diagnostic, "Maksud Anda:") || !strings.Contains(diagnostic, "Petunjuk:") {
			t.Fatalf("diagnostic missing correction or hint: %q", diagnostic)
		}
	})

	t.Run("runtime", func(t *testing.T) {
		_, _, err := runSource(t, "print(1 / 0)", "", basa.Config{})
		basaError := requireError(t, err, basa.KindRuntime)

		if !strings.Contains(basaError.Message, "nol") {
			t.Fatalf("unexpected runtime message: %q", basaError.Message)
		}

		if basaError.Error() != basaError.Message {
			t.Fatal("Error() must return the message")
		}
	})

	t.Run("usage source limit", func(t *testing.T) {
		source := strings.Repeat("a", basa.MaxSourceBytes+1)
		_, _, err := runSource(t, source, "", basa.Config{})
		basaError := requireError(t, err, basa.KindUsage)

		if !strings.Contains(basaError.Message, "terlalu besar") {
			t.Fatalf("unexpected usage message: %q", basaError.Message)
		}

		if basaError.File != "test.basa" {
			t.Fatalf("unexpected usage file: %q", basaError.File)
		}

		if basaError.Diagnostic(source) != basaError.Message {
			t.Fatal("usage diagnostic must be the message")
		}
	})
}

func TestInputCRLFAndEmpty(t *testing.T) {
	output, _, err := runSource(t, `simpan nama = tanya("Nama: ")
print("Halo {nama}")`, "Bray\r\n", basa.Config{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	if output != "Nama: Halo Bray\n" {
		t.Fatalf("unexpected output: %q", output)
	}

	output, _, err = runSource(t, `simpan nama = tanya("")
print(">{nama}<")`, "\n", basa.Config{})
	if err != nil {
		t.Fatalf("empty input: %v", err)
	}

	if output != "><\n" {
		t.Fatalf("unexpected empty input output: %q", output)
	}
}

func TestInputEOF(t *testing.T) {
	_, _, err := runSource(t, `tanya("")`, "", basa.Config{})
	basaError := requireError(t, err, basa.KindRuntime)

	if !strings.Contains(basaError.Message, "Tidak ada input") {
		t.Fatalf("unexpected EOF message: %q", basaError.Message)
	}
}

func TestInputTooLong(t *testing.T) {
	input := strings.Repeat("x", basa.MaxInputBytes+1) + "\n"
	_, _, err := runSource(t, `tanya("")`, input, basa.Config{})
	basaError := requireError(t, err, basa.KindRuntime)

	if !strings.Contains(basaError.Message, "terlalu panjang") {
		t.Fatalf("unexpected input limit message: %q", basaError.Message)
	}
}

func TestInputExactLimit(t *testing.T) {
	input := strings.Repeat("x", basa.MaxInputBytes) + "\n"
	_, _, err := runSource(t, `simpan x = tanya("")`, input, basa.Config{})
	if err != nil {
		t.Fatalf("exact input limit: %v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("read failure")
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failure")
}

func TestInputReadFailure(t *testing.T) {
	_, err := basa.Run(`tanya("")`, "read.basa", basa.Config{Stdin: failingReader{}})
	basaError := requireError(t, err, basa.KindRuntime)

	if !strings.Contains(basaError.Message, "tidak dapat dibaca") {
		t.Fatalf("unexpected read failure message: %q", basaError.Message)
	}
}

func TestOutputWriteFailure(t *testing.T) {
	_, err := basa.Run(`print("x")`, "write.basa", basa.Config{Stdout: failingWriter{}})
	basaError := requireError(t, err, basa.KindRuntime)

	if !strings.Contains(basaError.Message, "tidak dapat ditulis") {
		t.Fatalf("unexpected write failure message: %q", basaError.Message)
	}
}

func TestStepLimit(t *testing.T) {
	_, _, err := runSource(t, `selagi benar { }`, "", basa.Config{StepLimit: 100})
	basaError := requireError(t, err, basa.KindRuntime)

	if !strings.Contains(basaError.Message, "Batas langkah") {
		t.Fatalf("unexpected step limit message: %q", basaError.Message)
	}
}

func TestDeadline(t *testing.T) {
	_, _, err := runSource(t, `1 + 1`, "", basa.Config{Deadline: time.Now().Add(-time.Second)})
	basaError := requireError(t, err, basa.KindRuntime)

	if !strings.Contains(basaError.Message, "Batas waktu") {
		t.Fatalf("unexpected deadline message: %q", basaError.Message)
	}
}

func TestValueInspection(t *testing.T) {
	engine, err := basa.NewEngine(basa.Config{})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	numberResult, err := engine.RunSource("1", "value.basa")
	if err != nil {
		t.Fatalf("number: %v", err)
	}

	number, ok := numberResult.Value.AsNumber()
	if !ok || number != 1 {
		t.Fatalf("unexpected number: %q", numberResult.Value.Display())
	}

	stringResult, err := engine.RunSource(`"dua"`, "value.basa")
	if err != nil {
		t.Fatalf("string: %v", err)
	}

	text, ok := stringResult.Value.AsString()
	if !ok || text != "dua" {
		t.Fatalf("unexpected string: %q", stringResult.Value.Display())
	}

	if stringResult.Value.Type() != "string" || stringResult.Value.String() != "dua" {
		t.Fatalf("unexpected string value: type=%q display=%q", stringResult.Value.Type(), stringResult.Value.String())
	}

	boolResult, err := engine.RunSource("benar", "value.basa")
	if err != nil {
		t.Fatalf("bool: %v", err)
	}

	boolean, ok := boolResult.Value.AsBool()
	if !ok || !boolean {
		t.Fatalf("unexpected boolean: %q", boolResult.Value.Display())
	}

	nullResult, err := engine.RunSource("null", "value.basa")
	if err != nil {
		t.Fatalf("null: %v", err)
	}

	if !nullResult.Value.IsNull() || nullResult.Value.Type() != "null" || nullResult.Value.Display() != "null" {
		t.Fatalf("unexpected null: type=%q display=%q", nullResult.Value.Type(), nullResult.Value.Display())
	}

	listResult, err := engine.RunSource(`[1, "dua", benar, null]`, "value.basa")
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	elements, ok := listResult.Value.AsList()
	if !ok || len(elements) != 4 {
		t.Fatalf("unexpected list: %q", listResult.Value.Display())
	}

	if value, ok := elements[0].AsNumber(); !ok || value != 1 {
		t.Fatal("unexpected first element")
	}

	if value, ok := elements[1].AsString(); !ok || value != "dua" {
		t.Fatal("unexpected second element")
	}

	if value, ok := elements[2].AsBool(); !ok || !value {
		t.Fatal("unexpected third element")
	}

	if !elements[3].IsNull() {
		t.Fatal("unexpected fourth element")
	}

	nestedResult, err := engine.RunSource("[[1], [2]]", "value.basa")
	if err != nil {
		t.Fatalf("nested list: %v", err)
	}

	nested, ok := nestedResult.Value.AsList()
	if !ok || len(nested) != 2 {
		t.Fatalf("unexpected nested list: %q", nestedResult.Value.Display())
	}

	first, ok := nested[0].AsList()
	if !ok || len(first) != 1 {
		t.Fatal("unexpected nested first list")
	}

	if value, ok := first[0].AsNumber(); !ok || value != 1 {
		t.Fatal("unexpected nested number")
	}

	nothingResult, err := engine.RunSource("simpan x = 1", "value.basa")
	if err != nil {
		t.Fatalf("nothing: %v", err)
	}

	if !nothingResult.Value.IsNothing() || nothingResult.Value.Type() != "nothing" || nothingResult.Value.Display() != "" {
		t.Fatalf("unexpected nothing value: type=%q display=%q", nothingResult.Value.Type(), nothingResult.Value.Display())
	}

	firstEqual, err := engine.RunSource("[1, 2]", "value.basa")
	if err != nil {
		t.Fatalf("first equal: %v", err)
	}

	secondEqual, err := engine.RunSource("[1, 2]", "value.basa")
	if err != nil {
		t.Fatalf("second equal: %v", err)
	}

	thirdEqual, err := engine.RunSource("[1, 3]", "value.basa")
	if err != nil {
		t.Fatalf("third equal: %v", err)
	}

	if !firstEqual.Value.Equal(secondEqual.Value) {
		t.Fatal("equal lists must compare equal")
	}

	if firstEqual.Value.Equal(thirdEqual.Value) {
		t.Fatal("different lists must not compare equal")
	}

	var zero basa.Value
	if !zero.IsNothing() || zero.Type() != "nothing" || zero.Display() != "" || !zero.Equal(zero) {
		t.Fatal("unexpected zero value")
	}
}

func TestNilAndInvalidInputs(t *testing.T) {
	t.Run("negative step limit", func(t *testing.T) {
		_, err := basa.NewEngine(basa.Config{StepLimit: -1})
		requireError(t, err, basa.KindUsage)
	})

	t.Run("nil engine", func(t *testing.T) {
		var engine *basa.Engine
		_, err := engine.Run(nil)
		requireError(t, err, basa.KindUsage)
	})

	t.Run("zero engine", func(t *testing.T) {
		var engine basa.Engine
		_, err := engine.RunSource("1", "zero.basa")
		requireError(t, err, basa.KindUsage)
	})

	t.Run("nil program", func(t *testing.T) {
		engine, err := basa.NewEngine(basa.Config{})
		if err != nil {
			t.Fatalf("new engine: %v", err)
		}

		_, err = engine.Run(nil)
		requireError(t, err, basa.KindUsage)
	})

	t.Run("zero program", func(t *testing.T) {
		engine, err := basa.NewEngine(basa.Config{})
		if err != nil {
			t.Fatalf("new engine: %v", err)
		}

		var program basa.Program
		_, err = engine.Run(&program)
		requireError(t, err, basa.KindUsage)
	})

	t.Run("nil program methods", func(t *testing.T) {
		var program *basa.Program
		if program.Filename() != "" || program.Source() != "" {
			t.Fatal("nil program methods must return empty strings")
		}
	})

	t.Run("empty source", func(t *testing.T) {
		program, err := basa.Compile("", "")
		if err != nil {
			t.Fatalf("compile empty: %v", err)
		}

		engine, err := basa.NewEngine(basa.Config{})
		if err != nil {
			t.Fatalf("new engine: %v", err)
		}

		result, err := engine.Run(program)
		if err != nil {
			t.Fatalf("run empty: %v", err)
		}

		if !result.Value.IsNothing() {
			t.Fatal("empty program must produce no value")
		}
	})
}

func TestEncoding(t *testing.T) {
	t.Run("BOM", func(t *testing.T) {
		output, _, err := runSource(t, "\ufeffprint(\"ok\")", "", basa.Config{})
		if err != nil {
			t.Fatalf("run: %v", err)
		}

		if output != "ok\n" {
			t.Fatalf("unexpected output: %q", output)
		}
	})

	t.Run("double BOM", func(t *testing.T) {
		_, _, err := runSource(t, "\ufeff\ufeffprint(\"ok\")", "", basa.Config{})
		requireError(t, err, basa.KindSyntax)
	})

	t.Run("invalid UTF-8", func(t *testing.T) {
		_, err := basa.Compile(string([]byte{0xff}), "invalid.basa")
		requireError(t, err, basa.KindSyntax)
	})
}
