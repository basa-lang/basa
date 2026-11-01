package basa

import (
	"bufio"
	"errors"
	"io"
	"reflect"
	"strings"
	"sync"
)

type stdio struct {
	reader   *bufio.Reader
	writer   io.Writer
	writeErr error
	readErr  error
	discard  bool
}

var (
	overlongInputOnce sync.Once
	overlongInputLine string
)

// overlongLine returns the shared sentinel for an input line above
// MaxInputBytes. It is built once, and only if a caller actually exceeds the
// limit.
func overlongLine() string {
	overlongInputOnce.Do(func() {
		overlongInputLine = strings.Repeat("x", MaxInputBytes+1)
	})

	return overlongInputLine
}

func newStdIO(config Config) *stdio {
	var reader *bufio.Reader
	if !isNilInterface(config.Stdin) {
		reader = bufio.NewReader(config.Stdin)
	}

	var writer io.Writer
	if !isNilInterface(config.Stdout) {
		writer = config.Stdout
	}

	return &stdio{
		reader: reader,
		writer: writer,
	}
}

func isNilInterface(value any) bool {
	if value == nil {
		return true
	}

	reflected := reflect.ValueOf(value)

	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}

func (s *stdio) Write(text string) {
	if s.writer == nil || s.writeErr != nil {
		return
	}

	written, err := io.WriteString(s.writer, text)

	if err == nil && written != len(text) {
		err = io.ErrShortWrite
	}

	s.writeErr = err
}

// WriteLine appends a newline. Small lines stay in one write so the adapter
// does not split them. Large lines avoid a second copy. A writer can still
// accept part of a line before it fails.
func (s *stdio) WriteLine(text string) {
	if len(text) <= 4096 {
		s.Write(text + "\n")
		return
	}

	s.Write(text)
	s.Write("\n")
}

func (s *stdio) WriteError() error {
	return s.writeErr
}

func (s *stdio) ReadError() error {
	return s.readErr
}

// ReadLine returns one line without its trailing LF or CRLF. It bounds the
// accumulated line so a host reader cannot force an unbounded allocation.
// An overlong line returns a sentinel of MaxInputBytes+1 characters and leaves
// the rest of the stream unread. The interpreter rejects the sentinel with the
// documented tanya limit. Create a new Engine after an input limit error.
func (s *stdio) ReadLine() (string, bool) {
	if s.reader == nil || s.discard || s.readErr != nil {
		return "", false
	}

	chunk, err := s.reader.ReadSlice('\n')

	if err == bufio.ErrBufferFull && len(chunk) == 0 {
		s.readErr = io.ErrNoProgress
		return "", false
	}

	if err == nil {
		line := strings.TrimSuffix(string(chunk), "\n")
		line = strings.TrimSuffix(line, "\r")

		if len(line) > MaxInputBytes {
			s.discard = true
			return overlongLine(), true
		}

		return line, true
	}

	if !errors.Is(err, io.EOF) && err != bufio.ErrBufferFull && s.readErr == nil {
		s.readErr = err
	}

	var builder strings.Builder
	_, _ = builder.Write(chunk)

	for err == bufio.ErrBufferFull {
		chunk, err = s.reader.ReadSlice('\n')

		if err == bufio.ErrBufferFull && len(chunk) == 0 {
			s.readErr = io.ErrNoProgress
			return "", false
		}

		if err != nil && !errors.Is(err, io.EOF) && err != bufio.ErrBufferFull && s.readErr == nil {
			s.readErr = err
		}

		if builder.Len()+len(chunk) > MaxInputBytes+2 {
			s.discard = true
			return overlongLine(), true
		}

		_, _ = builder.Write(chunk)
	}

	if err != nil && !errors.Is(err, io.EOF) && s.readErr == nil {
		s.readErr = err
	}

	if builder.Len() == 0 {
		return "", false
	}

	line := builder.String()
	line = strings.TrimSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\r")

	if len(line) > MaxInputBytes {
		s.discard = true
		return overlongLine(), true
	}

	return line, true
}
