package basa

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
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

	if next, ok := stream.ReadLine(); ok || next != "" {
		t.Fatalf("expected the stream to be discarded, got %q, %v", next, ok)
	}
}

type countingReader struct {
	chunk []byte
	reads int
	max   int
}

func (r *countingReader) Read(buffer []byte) (int, error) {
	if r.reads >= r.max {
		return 0, io.EOF
	}

	r.reads++
	return copy(buffer, r.chunk), nil
}

func TestStdIOOverlongInputDoesNotDrain(t *testing.T) {
	reader := &countingReader{
		chunk: bytes.Repeat([]byte("x"), 4096),
		max:   1000,
	}
	stream := newStdIO(Config{Stdin: reader})

	line, ok := stream.ReadLine()
	if !ok || len(line) != MaxInputBytes+1 {
		t.Fatalf("expected the overlong sentinel, got %d bytes, %v", len(line), ok)
	}

	if reader.reads >= 500 {
		t.Fatalf("ReadLine drained the input: %d reads", reader.reads)
	}

	if next, ok := stream.ReadLine(); ok || next != "" {
		t.Fatalf("expected the stream to be discarded, got %q, %v", next, ok)
	}
}

type wrappedEOFReader struct{}

func (wrappedEOFReader) Read([]byte) (int, error) {
	return 0, fmt.Errorf("end: %w", io.EOF)
}

func TestStdIOWrappedEOF(t *testing.T) {
	stream := newStdIO(Config{Stdin: wrappedEOFReader{}})

	if _, ok := stream.ReadLine(); ok {
		t.Fatal("wrapped EOF must be treated as end of input")
	}

	if stream.ReadError() != nil {
		t.Fatalf("wrapped EOF must not be a read error: %v", stream.ReadError())
	}
}

type shortWriter struct{}

func (shortWriter) Write(buffer []byte) (int, error) {
	if len(buffer) == 0 {
		return 0, nil
	}

	return len(buffer) - 1, nil
}

func TestStdIOShortWrite(t *testing.T) {
	stream := newStdIO(Config{Stdout: shortWriter{}})
	stream.Write("abc")

	if !errors.Is(stream.WriteError(), io.ErrShortWrite) {
		t.Fatalf("expected io.ErrShortWrite, got %v", stream.WriteError())
	}
}

type newlineFailWriter struct {
	writes int
}

func (w *newlineFailWriter) Write(buffer []byte) (int, error) {
	w.writes++

	if w.writes > 1 {
		return 0, errors.New("newline failure")
	}

	return len(buffer), nil
}

func TestStdIOWriteLineLargeNewlineFailure(t *testing.T) {
	writer := &newlineFailWriter{}
	stream := newStdIO(Config{Stdout: writer})
	stream.WriteLine(strings.Repeat("x", 5000))

	if stream.WriteError() == nil {
		t.Fatal("expected the newline write failure")
	}
}

func TestStdIOTypedNilStreams(t *testing.T) {
	var stdin *strings.Reader
	var stdout *bytes.Buffer

	stream := newStdIO(Config{Stdin: stdin, Stdout: stdout})

	if line, ok := stream.ReadLine(); ok || line != "" {
		t.Fatalf("expected empty input, got %q, %v", line, ok)
	}

	stream.Write("discarded")

	if stream.WriteError() != nil {
		t.Fatalf("unexpected write error: %v", stream.WriteError())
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

func TestStdIOOverlongLine(t *testing.T) {
	input := strings.Repeat("x", MaxInputBytes*2)
	reader := bufio.NewReaderSize(strings.NewReader(input), MaxInputBytes*2)
	stream := newStdIO(Config{Stdin: reader})

	line, ok := stream.ReadLine()
	if !ok || len(line) != MaxInputBytes+1 {
		t.Fatalf("expected the overlong sentinel, got %d bytes, %v", len(line), ok)
	}

	if next, ok := stream.ReadLine(); ok || next != "" {
		t.Fatalf("expected the stream to be discarded, got %q, %v", next, ok)
	}
}

type failingOnceReader struct {
	reads int
}

func (r *failingOnceReader) Read([]byte) (int, error) {
	r.reads++
	return 0, errors.New("read failure")
}

func TestStdIOReadErrorFailFast(t *testing.T) {
	reader := &failingOnceReader{}
	stream := newStdIO(Config{Stdin: reader})

	if _, ok := stream.ReadLine(); ok {
		t.Fatal("expected no line on a read error")
	}

	if stream.ReadError() == nil {
		t.Fatal("expected a retained read error")
	}

	reads := reader.reads

	if _, ok := stream.ReadLine(); ok {
		t.Fatal("expected no line after a retained read error")
	}

	if reader.reads != reads {
		t.Fatal("a retained read error must stop further host reads")
	}
}

type bufferFullReader struct{}

func (bufferFullReader) Read([]byte) (int, error) {
	return 0, bufio.ErrBufferFull
}

func TestStdIOEmptyBufferFull(t *testing.T) {
	stream := newStdIO(Config{Stdin: bufferFullReader{}})

	if _, ok := stream.ReadLine(); ok {
		t.Fatal("expected no line from an empty ErrBufferFull")
	}

	if !errors.Is(stream.ReadError(), io.ErrNoProgress) {
		t.Fatalf("expected io.ErrNoProgress, got %v", stream.ReadError())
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
