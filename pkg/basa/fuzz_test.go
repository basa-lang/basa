package basa_test

import (
	"errors"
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

		_, err := basa.Run(source, "fuzz.basa", basa.Config{
			Stdin:     strings.NewReader(input),
			Stdout:    io.Discard,
			StepLimit: 10000,
			Deadline:  time.Now().Add(100 * time.Millisecond),
		})

		if err != nil {
			requirePublicFuzzError(t, err)
		}

		engine, err := basa.NewEngine(basa.Config{
			Stdin:     strings.NewReader(input),
			Stdout:    io.Discard,
			StepLimit: 10000,
			Deadline:  time.Now().Add(100 * time.Millisecond),
		})
		if err != nil {
			t.Fatalf("new engine: %v", err)
		}

		for index := 0; index < 2; index++ {
			if _, err := engine.RunSource(source, "fuzz-engine.basa"); err != nil {
				requirePublicFuzzError(t, err)
			}
		}
	})
}

func requirePublicFuzzError(t *testing.T, err error) {
	t.Helper()

	var basaError *basa.Error
	if !errors.As(err, &basaError) {
		t.Fatalf("error is not *basa.Error: %T: %v", err, err)
	}
}
