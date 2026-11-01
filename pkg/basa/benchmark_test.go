package basa_test

import (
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

func BenchmarkCompile(b *testing.B) {
	b.ReportAllocs()

	for index := 0; index < b.N; index++ {
		if _, err := basa.Compile(benchmarkSource, "bench.basa"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRunSource(b *testing.B) {
	b.ReportAllocs()

	for index := 0; index < b.N; index++ {
		if _, err := basa.Run(benchmarkSource, "bench.basa", basa.Config{Stdout: io.Discard}); err != nil {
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
