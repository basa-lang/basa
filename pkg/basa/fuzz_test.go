package basa_test

import (
	"io"
	"strings"
	"testing"
	"time"

	"github.com/basa-lang/basa/pkg/basa"
)

func FuzzPublicAPI(f *testing.F) {
	f.Add("1 + 2", "")
	f.Add(`print("x")`, "")
	f.Add(`simpan nama = tanya("")`, "Bray\n")

	f.Fuzz(func(t *testing.T, source, input string) {
		if len(source) > 4096 || len(input) > 4096 {
			return
		}

		_, _ = basa.Run(source, "fuzz.basa", basa.Config{
			Stdin:     strings.NewReader(input),
			Stdout:    io.Discard,
			StepLimit: 10000,
			Deadline:  time.Now().Add(100 * time.Millisecond),
		})
	})
}
