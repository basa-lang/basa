package basa

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func TestStdIOReadLine(t *testing.T) {
	stream := newStdIO(Config{Stdin: strings.NewReader("a\r\nb\nc")})

	for _, want := range []string{"a", "b", "c"} {
		line, ok := stream.ReadLine()
		if !ok || line != want {
			t.Fatalf("ReadLine = %q, %v; want %q, true", line, ok, want)
		}
	}

	if line, ok := stream.ReadLine(); ok || line != "" {
		t.Fatalf("expected EOF, got %q, %v", line, ok)
	}
}

func TestStdIOExactInputLimit(t *testing.T) {
	input := strings.Repeat("x", MaxInputBytes) + "\n"
	stream := newStdIO(Config{Stdin: strings.NewReader(input)})

	line, ok := stream.ReadLine()
	if !ok || len(line) != MaxInputBytes {
		t.Fatalf("expected a line of %d bytes, got %d, %v", MaxInputBytes, len(line), ok)
	}
}

func TestStdIOOverlongInput(t *testing.T) {
	input := strings.Repeat("x", MaxInputBytes+10) + "\nnext\n"
	stream := newStdIO(Config{Stdin: strings.NewReader(input)})

	line, ok := stream.ReadLine()
	if !ok || len(line) != MaxInputBytes+1 {
		t.Fatalf("expected the overlong sentinel, got %d bytes, %v", len(line), ok)
	}

	next, ok := stream.ReadLine()
	if !ok || next != "next" {
		t.Fatalf("expected the next line, got %q, %v", next, ok)
	}
}

func TestStdIOReadError(t *testing.T) {
	stream := newStdIO(Config{Stdin: iotest.ErrReader(errors.New("read failure"))})

	if _, ok := stream.ReadLine(); ok {
		t.Fatal("expected no line on a read error")
	}

	if stream.ReadError() == nil {
		t.Fatal("expected a retained read error")
	}
}

type errorWriter struct{}

func (errorWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failure")
}

func TestStdIOWriteError(t *testing.T) {
	stream := newStdIO(Config{Stdout: errorWriter{}})
	stream.Write("x")

	if stream.WriteError() == nil {
		t.Fatal("expected a retained write error")
	}
}

func TestStdIONilStreams(t *testing.T) {
	stream := newStdIO(Config{})

	if line, ok := stream.ReadLine(); ok || line != "" {
		t.Fatalf("expected empty input, got %q, %v", line, ok)
	}

	stream.Write("discarded")

	if stream.WriteError() != nil {
		t.Fatalf("unexpected write error: %v", stream.WriteError())
	}

	if stream.ReadError() != nil {
		t.Fatalf("unexpected read error: %v", stream.ReadError())
	}
}
