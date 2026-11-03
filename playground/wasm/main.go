//go:build js && wasm

package main

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"syscall/js"
	"time"

	"github.com/basa-lang/basa/pkg/basa"
)

const maxPlaygroundOutput = 10<<20 + 1

type limitedWriter struct {
	buffer bytes.Buffer
}

func (w *limitedWriter) Write(data []byte) (int, error) {
	if w.buffer.Len()+len(data) > maxPlaygroundOutput {
		return 0, fmt.Errorf("batas keluaran playground %d byte", maxPlaygroundOutput)
	}

	return w.buffer.Write(data)
}

func main() {
	js.Global().Set("basaRun", js.FuncOf(run))
	select {}
}

func run(_ js.Value, args []js.Value) (payload any) {
	defer func() {
		if recover() != nil {
			payload = js.ValueOf(map[string]any{
				"error": "Terjadi kesalahan internal pada playground.",
			})
		}
	}()

	if len(args) != 2 {
		return js.ValueOf(map[string]any{
			"error": "basaRun requires source and input strings",
		})
	}

	source := args[0].String()
	input := args[1].String()

	output := &limitedWriter{}

	result, err := basa.Run(source, "playground.basa", basa.Config{
		Stdin:     strings.NewReader(input),
		Stdout:    output,
		StepLimit: 100000,
		Deadline:  time.Now().Add(2 * time.Second),
	})

	resultPayload := map[string]any{
		"output": output.buffer.String(),
	}

	if err != nil {
		var basaError *basa.Error

		if errors.As(err, &basaError) {
			resultPayload["error"] = basaError.Message
			resultPayload["diagnostic"] = basaError.Diagnostic(source)
			resultPayload["kind"] = string(basaError.Kind)
		} else {
			resultPayload["error"] = "Program gagal."
		}

		return js.ValueOf(resultPayload)
	}

	if !result.Value.IsNothing() {
		displayed := result.Value.Display()

		if len(displayed) > maxPlaygroundOutput {
			resultPayload["error"] = "Nilai terlalu besar untuk playground."
			return js.ValueOf(resultPayload)
		}

		resultPayload["value"] = displayed
	}

	return js.ValueOf(resultPayload)
}
