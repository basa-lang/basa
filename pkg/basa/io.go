package basa

import (
	"bufio"
	"io"
	"strings"
)

type stdio struct {
	reader   *bufio.Reader
	writer   io.Writer
	writeErr error
	readErr  error
}

func newStdIO(config Config) *stdio {
	var reader *bufio.Reader
	if config.Stdin != nil {
		reader = bufio.NewReader(config.Stdin)
	}

	return &stdio{
		reader: reader,
		writer: config.Stdout,
	}
}

func (s *stdio) Write(text string) {
	if s.writer == nil || s.writeErr != nil {
		return
	}

	_, s.writeErr = io.WriteString(s.writer, text)
}

func (s *stdio) WriteError() error {
	return s.writeErr
}

func (s *stdio) ReadError() error {
	return s.readErr
}

// ReadLine returns one line without its trailing LF or CRLF. It bounds the
// accumulated line so a host reader cannot force an unbounded allocation. An
// overlong line becomes a sentinel of MaxInputBytes+1 characters. The
// interpreter rejects that sentinel with the documented tanya limit.
func (s *stdio) ReadLine() (string, bool) {
	if s.reader == nil {
		return "", false
	}

	var builder strings.Builder

	for {
		chunk, err := s.reader.ReadSlice('\n')

		if err != nil && err != io.EOF && err != bufio.ErrBufferFull && s.readErr == nil {
			s.readErr = err
		}

		// Leave room for a trailing LF or CRLF terminator.
		if builder.Len()+len(chunk) > MaxInputBytes+2 {
			for err == bufio.ErrBufferFull {
				_, err = s.reader.ReadSlice('\n')
			}

			if err != nil && err != io.EOF && s.readErr == nil {
				s.readErr = err
			}

			return strings.Repeat("x", MaxInputBytes+1), true
		}

		_, _ = builder.Write(chunk)

		if err == nil {
			break
		}

		if err == bufio.ErrBufferFull {
			continue
		}

		if builder.Len() == 0 {
			return "", false
		}

		break
	}

	line := builder.String()
	line = strings.TrimSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\r")

	if len(line) > MaxInputBytes {
		return strings.Repeat("x", MaxInputBytes+1), true
	}

	return line, true
}
