package basa_test

import (
	"bytes"
	"fmt"

	"github.com/basa-lang/basa/pkg/basa"
)

func ExampleRun() {
	var output bytes.Buffer

	result, err := basa.Run(`print("Halo")`, "example.basa", basa.Config{Stdout: &output})
	if err != nil {
		panic(err)
	}

	fmt.Print(output.String())
	fmt.Println(result.Value.IsNothing())

	// Output:
	// Halo
	// true
}

func ExampleCompile() {
	program, err := basa.Compile(`fungsi ganda(n: number) {
  kembalikan n * 2
}
ganda(21)`, "example.basa")
	if err != nil {
		panic(err)
	}

	engine, err := basa.NewEngine(basa.Config{})
	if err != nil {
		panic(err)
	}

	result, err := engine.Run(program)
	if err != nil {
		panic(err)
	}

	fmt.Println(result.Value.Display())

	// Output:
	// 42
}

func ExampleValue() {
	result, err := basa.Run(`[1, "dua", benar]`, "example.basa", basa.Config{})
	if err != nil {
		panic(err)
	}

	elements, ok := result.Value.AsList()
	if !ok {
		panic("expected a list")
	}

	fmt.Println(result.Value.Type(), len(elements), elements[1].Display())

	// Output:
	// list 3 dua
}
