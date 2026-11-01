package basa_test

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/basa-lang/basa/pkg/basa"
)

const benchmarkSource = `fungsi faktorial(n: number) {
  jika n <= 1 {
    kembalikan 1
  }
  kembalikan n * faktorial(n - 1)
}
faktorial(5)`

// plainWriter implements only Write, so io.WriteString must copy the string.
// It measures the host-side output cost, unlike io.Discard.
type plainWriter struct{}

func (plainWriter) Write(data []byte) (int, error) {
	return len(data), nil
}

func BenchmarkCompile(b *testing.B) {
	b.ReportAllocs()

	for index := 0; index < b.N; index++ {
		if _, err := basa.Compile(benchmarkSource, "bench.basa"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRunOneShot(b *testing.B) {
	b.ReportAllocs()

	for index := 0; index < b.N; index++ {
		if _, err := basa.Run(benchmarkSource, "bench.basa", basa.Config{Stdout: io.Discard}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEngineRunSource(b *testing.B) {
	engine, err := basa.NewEngine(basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if _, err := engine.RunSource(benchmarkSource, "bench.basa"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRunProgram(b *testing.B) {
	program, err := basa.Compile(benchmarkSource, "bench.basa")
	if err != nil {
		b.Fatal(err)
	}

	engine, err := basa.NewEngine(basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if _, err := engine.Run(program); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRunProgramSimple(b *testing.B) {
	program, err := basa.Compile("1 + 2", "bench.basa")
	if err != nil {
		b.Fatal(err)
	}

	engine, err := basa.NewEngine(basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if _, err := engine.Run(program); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStatefulSource(b *testing.B) {
	engine, err := basa.NewEngine(basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if _, err := engine.RunSource("simpan x = 1", "bench.basa"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLargeEngineState(b *testing.B) {
	var setup strings.Builder

	for index := 0; index < 1000; index++ {
		_, _ = fmt.Fprintf(&setup, "simpan g%d = %d\n", index, index)
	}

	engine, err := basa.NewEngine(basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	if _, err := engine.RunSource(setup.String(), "setup.basa"); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if _, err := engine.RunSource("1 + 2", "bench.basa"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLargeStateCachedRun(b *testing.B) {
	var setup strings.Builder

	for index := 0; index < 1000; index++ {
		_, _ = fmt.Fprintf(&setup, "simpan g%d = %d\n", index, index)
	}

	engine, err := basa.NewEngine(basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	if _, err := engine.RunSource(setup.String(), "setup.basa"); err != nil {
		b.Fatal(err)
	}

	program, err := basa.Compile("1 + 2", "bench.basa")
	if err != nil {
		b.Fatal(err)
	}

	if _, err := engine.Run(program); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if _, err := engine.Run(program); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLargeFunctionState(b *testing.B) {
	var setup strings.Builder

	for index := 0; index < 1000; index++ {
		_, _ = fmt.Fprintf(&setup, "fungsi f%d() { }\n", index)
	}

	engine, err := basa.NewEngine(basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	if _, err := engine.RunSource(setup.String(), "setup.basa"); err != nil {
		b.Fatal(err)
	}

	b.Run("no declaration", func(b *testing.B) {
		b.ReportAllocs()

		for index := 0; index < b.N; index++ {
			if _, err := engine.RunSource("1 + 2", "bench.basa"); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("replace one function", func(b *testing.B) {
		b.ReportAllocs()

		for index := 0; index < b.N; index++ {
			if _, err := engine.RunSource("fungsi f0() { }", "bench.basa"); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("replace signature", func(b *testing.B) {
		sources := []string{"fungsi f0() { }", "fungsi f0(a: number) { }"}

		b.ReportAllocs()

		for index := 0; index < b.N; index++ {
			if _, err := engine.RunSource(sources[index%2], "bench.basa"); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkStateGrowth(b *testing.B) {
	engine, err := basa.NewEngine(basa.Config{Stdout: io.Discard, StateLimit: 50000000})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()

	for index := 0; index < b.N; index++ {
		b.StopTimer()
		source := fmt.Sprintf("simpan g%d = %d", index, index)
		b.StartTimer()

		if _, err := engine.RunSource(source, "bench.basa"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkOutputBuffered(b *testing.B) {
	program, err := basa.Compile(`pengulangan i 1..1000 { print(i) }`, "bench.basa")
	if err != nil {
		b.Fatal(err)
	}

	writer := bufio.NewWriter(io.Discard)

	engine, err := basa.NewEngine(basa.Config{Stdout: writer})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if _, err := engine.Run(program); err != nil {
			b.Fatal(err)
		}

		if err := writer.Flush(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkOutputLargeString(b *testing.B) {
	const size = 1 << 20
	source := `print("` + strings.Repeat("x", size) + `")`

	program, err := basa.Compile(source, "bench.basa")
	if err != nil {
		b.Fatal(err)
	}

	engine, err := basa.NewEngine(basa.Config{Stdout: plainWriter{}})
	if err != nil {
		b.Fatal(err)
	}

	b.SetBytes(size)
	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if _, err := engine.Run(program); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPanjangRepeated(b *testing.B) {
	const size = 100_000
	source := `simpan s = "` + strings.Repeat("x", size) + `"
pengulangan i 1..100 { panjang(s) }`

	program, err := basa.Compile(source, "bench.basa")
	if err != nil {
		b.Fatal(err)
	}

	engine, err := basa.NewEngine(basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if _, err := engine.Run(program); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValueEqual(b *testing.B) {
	result, err := basa.Run("1", "bench.basa", basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if !result.Value.Equal(result.Value) {
			b.Fatal("number must equal itself")
		}
	}
}

func BenchmarkValueDisplay(b *testing.B) {
	result, err := basa.Run(`"teks"`, "bench.basa", basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if result.Value.Display() != "teks" {
			b.Fatal("unexpected display")
		}
	}
}

func BenchmarkValueNumberDisplay(b *testing.B) {
	result, err := basa.Run("1", "bench.basa", basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if result.Value.Display() != "1" {
			b.Fatal("unexpected display")
		}
	}
}

func BenchmarkValueListEqual(b *testing.B) {
	source := "[" + strings.Repeat("1, ", 999) + "1]"

	engine, err := basa.NewEngine(basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	first, err := engine.RunSource(source, "bench.basa")
	if err != nil {
		b.Fatal(err)
	}

	second, err := engine.RunSource(source, "bench.basa")
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if !first.Value.Equal(second.Value) {
			b.Fatal("equal lists must compare equal")
		}
	}
}

func BenchmarkValueListDisplay(b *testing.B) {
	source := "[" + strings.Repeat("1, ", 999) + "1]"

	result, err := basa.Run(source, "bench.basa", basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if result.Value.Display() == "" {
			b.Fatal("unexpected empty display")
		}
	}
}

func BenchmarkValueList(b *testing.B) {
	source := "[" + strings.Repeat("1, ", 999) + "1]"

	result, err := basa.Run(source, "bench.basa", basa.Config{Stdout: io.Discard})
	if err != nil {
		b.Fatal(err)
	}

	if _, ok := result.Value.AsList(); !ok {
		b.Fatal("expected a list")
	}

	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		if _, ok := result.Value.AsList(); !ok {
			b.Fatal("expected a list")
		}
	}
}
