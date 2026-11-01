package basaerr

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kind identifies the category of a Basa error.
type Kind string

const (
	Syntax   Kind = "sintaks"
	Semantic Kind = "semantik"
	Runtime  Kind = "runtime"
	Usage    Kind = "pemakaian"
)

// Error is the single error type used across the lexer, parser, checker,
// interpreter, and CLI.
type Error struct {
	Kind       Kind
	Message    string
	Line       int
	Column     int
	EndColumn  int
	Suggestion string
	Hint       string
	Correction string
	File       string
}

func (e *Error) Error() string {
	return e.Message
}

// WithSpan marks the inclusive end column of the offending source span.
func (e *Error) WithSpan(endColumn int) *Error {
	e.EndColumn = endColumn
	return e
}

// WithHint adds a short rule reminder to the diagnostic.
func (e *Error) WithHint(hint string) *Error {
	e.Hint = hint
	return e
}

// WithCorrection adds a corrected source line under "Maksud Anda".
func (e *Error) WithCorrection(correction string) *Error {
	e.Correction = correction
	return e
}

// New builds a Basa error. Line and column are 1-based; zero means absent.
// Every error carries an actionable suggestion, so the five-part diagnostic
// contract holds even when a caller omits one.
func New(kind Kind, message string, line, column int, suggestion, file string) *Error {
	if suggestion == "" {
		switch kind {
		case Syntax:
			suggestion = "Periksa sintaks di sekitar lokasi ini."
		case Semantic:
			suggestion = "Periksa nama, tipe, dan scope yang digunakan."
		case Runtime:
			suggestion = "Periksa nilai dan tipe yang digunakan pada baris ini."
		case Usage:
			suggestion = "Periksa argumen dan path yang diberikan."
		}
	}

	return &Error{
		Kind:       kind,
		Message:    message,
		Line:       line,
		Column:     column,
		Suggestion: suggestion,
		File:       file,
	}
}

// Format renders the five-part error format used by the language:
// location, source line, caret, explanation, and suggestion.
func Format(e *Error, source string) string {
	return format(e, source, e.Line)
}

// FormatAt renders an error whose absolute Line refers to sourceLine in a
// smaller source fragment, such as one REPL submission. The header keeps the
// absolute line number.
func FormatAt(e *Error, source string, sourceLine int) string {
	return format(e, source, sourceLine)
}

func format(e *Error, source string, sourceLine int) string {
	parts := make([]string, 0, 5)
	location := make([]string, 0, 3)

	if e.File != "" {
		location = append(location, truncateText(sanitize(e.File), 200))
	}

	if e.Line > 0 {
		location = append(location, fmt.Sprintf("baris %d", e.Line))

		if e.Column > 0 {
			location = append(location, fmt.Sprintf("kolom %d", e.Column))
		}
	}

	header := fmt.Sprintf("Kesalahan %s", e.Kind)
	if len(location) > 0 {
		header += " pada " + strings.Join(location, ", ")
	}

	parts = append(parts, header+":")

	if source != "" && sourceLine > 0 {
		if line, found := lineAt(source, sourceLine); found {
			display, visible, truncated := renderDisplayLine(line, maxDisplayLine)
			parts = append(parts, "    "+display)

			if e.Column > 0 {
				start := renderedStartColumn(line, e.Column, visible, truncated, display)

				width := 1

				if e.EndColumn >= e.Column {
					if e.EndColumn <= visible {
						width = renderedWidth(line, e.EndColumn) - renderedWidth(line, e.Column-1)
					} else if truncated {
						width = len([]rune(display)) - start + 1
					}
				}

				displayRunes := []rune(display)

				if start > len(displayRunes)+1 {
					start = len(displayRunes) + 1
				}

				if start < 1 {
					start = 1
				}

				if start+width-1 > len(displayRunes) {
					width = len(displayRunes) - start + 1
				}

				if width < 1 {
					width = 1
				}

				padding := strings.Repeat(" ", start-1)
				marker := "^" + strings.Repeat("~", width-1)
				parts = append(parts, "    "+padding+marker)
			}
		}
	}

	parts = append(parts, truncateText(sanitize(e.Message), 500))

	if e.Suggestion != "" {
		parts = append(parts, "Saran: "+truncateText(sanitize(e.Suggestion), 300))
	}

	if e.Correction != "" {
		parts = append(parts, "Maksud Anda:")

		for _, correctionLine := range strings.Split(e.Correction, "\n") {
			parts = append(parts, "    "+truncateText(sanitizeCorrection(correctionLine), 240))
		}
	}

	if e.Hint != "" {
		parts = append(parts, "Petunjuk: "+truncateText(sanitize(e.Hint), 300))
	}

	return strings.Join(parts, "\n")
}

// LineText returns the requested 1-based source line, or an empty string.
// It scans only up to the requested line, so formatting an error on line one
// does not allocate a slice for every line in the file.
func LineText(source string, line int) string {
	text, _ := lineAt(source, line)
	return text
}

func lineAt(source string, line int) (string, bool) {
	if line < 1 {
		return "", false
	}

	current := 1
	start := 0

	for index := 0; index < len(source); index++ {
		switch source[index] {
		case '\n':
			if current == line {
				return sourceLine(source[start:index], line), true
			}

			current++
			start = index + 1

		case '\r':
			if current == line {
				return sourceLine(source[start:index], line), true
			}

			if index+1 < len(source) && source[index+1] == '\n' {
				index++
			}

			current++
			start = index + 1
		}
	}

	if current == line {
		return sourceLine(source[start:], line), true
	}

	return "", false
}

// sourceLine removes the one BOM that the lexer ignores at the start of the
// file, so display columns and corrections use the same coordinates as tokens.
func sourceLine(text string, line int) string {
	if line == 1 {
		return strings.TrimPrefix(text, "\uFEFF")
	}

	return text
}

const maxDisplayLine = 240

// renderDisplayLine escapes a source line for terminal output and stops at the
// rendered-character budget. The returned visible count is the number of raw
// source runes that were fully rendered.
func renderDisplayLine(line string, limit int) (string, int, bool) {
	var builder strings.Builder

	width := 0
	visible := 0
	truncated := false

	for _, r := range line {
		escaped := sanitizeRune(r)
		escapedWidth := utf8.RuneCountInString(escaped)

		if width+escapedWidth > limit {
			truncated = true
			break
		}

		builder.WriteString(escaped)
		width += escapedWidth
		visible++
	}

	if truncated {
		builder.WriteString("...")
	}

	return builder.String(), visible, truncated
}

func renderedStartColumn(line string, column, visible int, truncated bool, display string) int {
	if column <= visible {
		return renderedWidth(line, column-1) + 1
	}

	if truncated {
		return renderedWidth(line, visible) + 1
	}

	return utf8.RuneCountInString(display) + 1
}

// renderedWidth returns the display width of the first count source runes.
func renderedWidth(line string, count int) int {
	if count <= 0 {
		return 0
	}

	width := 0
	current := 0

	for _, r := range line {
		if current >= count {
			break
		}

		width += utf8.RuneCountInString(sanitizeRune(r))
		current++
	}

	return width
}

// Sanitize makes text safe for a terminal or a log line. It escapes control
// and format characters. Code, identifiers, and quoted source text stay
// readable.
func Sanitize(text string) string {
	return sanitize(text)
}

func sanitize(text string) string {
	var builder strings.Builder

	for _, r := range text {
		builder.WriteString(sanitizeRune(r))
	}

	return builder.String()
}

// SanitizeCorrection keeps a corrected source line copyable by expanding tabs
// to spaces. Other control characters still use visible escapes.
func SanitizeCorrection(text string) string {
	return sanitizeCorrection(text)
}

// sanitizeCorrection keeps a corrected source line copyable by expanding tabs
// to spaces; other control characters still use visible escapes.
func sanitizeCorrection(text string) string {
	var builder strings.Builder

	for _, r := range text {
		if r == '\t' {
			builder.WriteString("    ")
			continue
		}

		builder.WriteString(sanitizeRune(r))
	}

	return builder.String()
}

func sanitizeRune(r rune) string {
	switch r {
	case '\n':
		return `\n`
	case '\t':
		return `\t`
	case '\r':
		return `\r`
	}

	if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
		if r <= 0xff {
			return fmt.Sprintf(`\x%02x`, r)
		}

		return fmt.Sprintf(`\u%04x`, r)
	}

	if unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
		return fmt.Sprintf(`\u%04x`, r)
	}

	return string(r)
}

func truncateText(text string, limit int) string {
	runes := []rune(text)

	if len(runes) <= limit {
		return text
	}

	return string(runes[:limit]) + "..."
}
