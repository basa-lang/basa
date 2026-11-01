package basa

import (
	"errors"
	"fmt"

	"github.com/basa-lang/basa/internal/basaerr"
)

// Kind identifies the category of a Basa error.
type Kind string

const (
	// KindSyntax reports a lexer or parser error.
	KindSyntax Kind = "syntax"

	// KindSemantic reports a checker error.
	KindSemantic Kind = "semantic"

	// KindRuntime reports an interpreter error.
	KindRuntime Kind = "runtime"

	// KindUsage reports an invalid API call or an exceeded resource limit.
	KindUsage Kind = "usage"
)

// Error is an error returned by the public API. Message and suggestions are in
// Indonesian, matching the language diagnostics. Use errors.As to obtain this
// type.
type Error struct {
	Kind       Kind
	Message    string
	File       string
	Line       int
	Column     int
	EndColumn  int
	Suggestion string
	Hint       string
	Correction string

	internal *basaerr.Error
}

// Error returns the message without the source excerpt.
func (e *Error) Error() string {
	if e == nil {
		return ""
	}

	return e.Message
}

// Diagnostic returns the full diagnostic for the original source. It includes
// the source line, caret, suggestion, correction, and hint when the error has
// an internal diagnostic. For an API usage error, it returns the message.
func (e *Error) Diagnostic(source string) string {
	if e == nil {
		return ""
	}

	if e.internal != nil {
		return basaerr.Format(e.internal, source)
	}

	return e.Message
}

func newUsageError(message, suggestion string) *Error {
	return &Error{
		Kind:       KindUsage,
		Message:    message,
		Suggestion: suggestion,
	}
}

func sourceTooLargeError(filename string) *Error {
	basaError := newUsageError(
		fmt.Sprintf("Sumber terlalu besar (batas %d byte).", MaxSourceBytes),
		"Pecah program menjadi bagian yang lebih kecil.")
	basaError.File = filename
	return basaError
}

func convertError(err error) error {
	if err == nil {
		return nil
	}

	var public *Error
	if errors.As(err, &public) {
		return public
	}

	var internal *basaerr.Error
	if errors.As(err, &internal) {
		return fromInternal(internal)
	}

	return err
}

func fromInternal(internal *basaerr.Error) *Error {
	return &Error{
		Kind:       kindFromInternal(internal.Kind),
		Message:    internal.Message,
		File:       internal.File,
		Line:       internal.Line,
		Column:     internal.Column,
		EndColumn:  internal.EndColumn,
		Suggestion: internal.Suggestion,
		Hint:       internal.Hint,
		Correction: internal.Correction,
		internal:   internal,
	}
}

func kindFromInternal(kind basaerr.Kind) Kind {
	switch kind {
	case basaerr.Syntax:
		return KindSyntax
	case basaerr.Semantic:
		return KindSemantic
	case basaerr.Usage:
		return KindUsage
	default:
		return KindRuntime
	}
}
