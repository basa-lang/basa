package basa

import (
	"errors"
	"fmt"

	"github.com/basa-lang/basa/internal/basaerr"
)

// Kind identifies the category of a Basa error.
type Kind string

const (
	// KindSyntax reports a lexer or parser error, including token and parser
	// limits.
	KindSyntax Kind = "syntax"

	// KindSemantic reports a checker error.
	KindSemantic Kind = "semantic"

	// KindRuntime reports an interpreter error, including step, deadline,
	// input, output-write, call-depth, evaluation-depth, range, and string
	// limits. A display budget truncates with "..." and is not an error.
	KindRuntime Kind = "runtime"

	// KindUsage reports an invalid API call or a host-level limit such as the
	// source size or the engine state budget.
	KindUsage Kind = "usage"
)

// Error is an error returned by the public API. Message and suggestions are in
// Indonesian, matching the language diagnostics. The fields and Diagnostic text
// are untrusted text. Escape them before terminal or log use. Use errors.As to
// obtain this type.
type Error struct {
	// Kind is the error category.
	Kind Kind

	// Message is the sanitized Indonesian message.
	Message string

	// File is the sanitized file name associated with the error, or empty.
	// A usage error can carry a file name even though Diagnostic omits it.
	File string

	// Line is the 1-based line number, or zero when absent.
	Line int

	// Column is the 1-based column number, or zero when absent.
	Column int

	// EndColumn is the 1-based inclusive end column, or zero when absent.
	EndColumn int

	// Suggestion is a concrete repair suggestion.
	Suggestion string

	// Hint is a one-line rule reminder.
	Hint string

	// Correction is a corrected source line.
	Correction string

	internal *basaerr.Error
}

// Error returns the sanitized message without the source excerpt.
func (e *Error) Error() string {
	if e == nil {
		return ""
	}

	return e.Message
}

// Diagnostic returns the full diagnostic for the original source. It includes
// the source line, caret, suggestion, correction, and hint when the error has
// an internal diagnostic. For an API usage error, it returns the message and
// the suggestion.
func (e *Error) Diagnostic(source string) string {
	if e == nil {
		return ""
	}

	if e.internal != nil {
		return basaerr.Format(e.internal, source)
	}

	if e.Suggestion != "" {
		return e.Message + "\nSaran: " + e.Suggestion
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
	basaError.File = basaerr.Sanitize(filename)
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

	return &Error{
		Kind:       KindRuntime,
		Message:    basaerr.Sanitize(err.Error()),
		Suggestion: "Laporkan masalah ini tanpa menyertakan data sensitif.",
	}
}

func fromInternal(internal *basaerr.Error) *Error {
	return &Error{
		Kind:       kindFromInternal(internal.Kind),
		Message:    basaerr.Sanitize(internal.Message),
		File:       basaerr.Sanitize(internal.File),
		Line:       internal.Line,
		Column:     internal.Column,
		EndColumn:  internal.EndColumn,
		Suggestion: basaerr.Sanitize(internal.Suggestion),
		Hint:       basaerr.Sanitize(internal.Hint),
		Correction: basaerr.SanitizeCorrection(internal.Correction),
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
