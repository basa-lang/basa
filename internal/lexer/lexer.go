package lexer

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/basa-lang/basa/internal/basaerr"
	"github.com/basa-lang/basa/internal/value"
)

type TokenKind int

const (
	TokenNumber TokenKind = iota
	TokenString
	TokenIdentifier
	TokenKeyword
	TokenOperator
	TokenPunct
	TokenEOF
)

type Token struct {
	Kind   TokenKind
	Text   string
	Number float64
	Line   int
	Column int
}

const MaxTokens = 200000

var keywords = map[string]bool{
	"simpan":      true,
	"jika":        true,
	"lain":        true,
	"pengulangan": true,
	"selagi":      true,
	"lanjut":      true,
	"berhenti":    true,
	"fungsi":      true,
	"kembalikan":  true,
	"global":      true,
	"dan":         true,
	"atau":        true,
	"tidak":       true,
	"benar":       true,
	"salah":       true,
	"null":        true,
	"true":        true,
	"false":       true,
}

var twoCharOperators = map[string]bool{
	"==": true,
	"!=": true,
	"<=": true,
	">=": true,
	"&&": true,
	"||": true,
	"..": true,
}

var singleCharTokens = map[rune]bool{
	'+': true,
	'-': true,
	'*': true,
	'/': true,
	'%': true,
	'<': true,
	'>': true,
	'=': true,
	'!': true,
	'.': true,
	',': true,
	':': true,
	'(': true,
	')': true,
	'{': true,
	'}': true,
	'[': true,
	']': true,
}

type Lexer struct {
	raw       string
	source    []rune
	file      string
	index     int
	line      int
	column    int
	startLine int
}

func New(source, file string) *Lexer {
	return NewAt(source, file, 1)
}

// NewAt starts line numbering at startLine. The REPL uses it to produce
// session-absolute positions without padding every submission with newlines.
func NewAt(source, file string, startLine int) *Lexer {
	if startLine < 1 {
		startLine = 1
	}

	return &Lexer{
		raw:       source,
		file:      file,
		line:      startLine,
		column:    1,
		startLine: startLine,
	}
}

func (l *Lexer) Tokenize() ([]Token, error) {
	content := strings.TrimPrefix(l.raw, "\uFEFF")
	l.line = l.startLine
	l.column = 1

	if line, column, invalid := firstInvalidUTF8(content, l.startLine); invalid {
		return nil, basaerr.New(
			basaerr.Syntax,
			"Sumber bukan UTF-8 yang sah.",
			line,
			column,
			"Simpan berkas sebagai UTF-8 tanpa byte rusak.",
			l.file,
		)
	}

	l.source = []rune(content)
	l.index = 0
	tokens := make([]Token, 0, 128)

	for {
		l.skipWhitespaceAndComments()

		if l.index >= len(l.source) {
			tokens = append(tokens, Token{
				Kind:   TokenEOF,
				Line:   l.line,
				Column: l.column,
			})
			return tokens, nil
		}

		if len(tokens) >= MaxTokens {
			return nil, basaerr.New(
				basaerr.Syntax,
				fmt.Sprintf("Sumber terlalu kompleks: lebih dari %d token.", MaxTokens),
				l.line,
				l.column,
				"Pecah program menjadi bagian yang lebih kecil.",
				l.file,
			)
		}

		startLine := l.line
		startColumn := l.column
		current := l.peek(0)

		if isIdentifierStart(current) {
			tokens = append(tokens, l.readIdentifier(startLine, startColumn))
			continue
		}

		if isASCIIDigit(current) {
			token, err := l.readNumber(startLine, startColumn)
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, token)
			continue
		}

		if current == '"' {
			token, err := l.readString(startLine, startColumn)
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, token)
			continue
		}

		two := string([]rune{current, l.peek(1)})
		if twoCharOperators[two] {
			l.advance()
			l.advance()
			tokens = append(tokens, Token{
				Kind:   TokenOperator,
				Text:   two,
				Line:   startLine,
				Column: startColumn,
			})
			continue
		}

		if singleCharTokens[current] {
			l.advance()
			kind := TokenPunct
			if strings.ContainsRune("+-*/%<>=!.", current) {
				kind = TokenOperator
			}
			tokens = append(tokens, Token{
				Kind:   kind,
				Text:   string(current),
				Line:   startLine,
				Column: startColumn,
			})
			continue
		}

		if current == '&' || current == '|' {
			suggestion := "Apakah maksud Anda &&?"
			if current == '|' {
				suggestion = "Apakah maksud Anda ||?"
			}
			return nil, basaerr.New(
				basaerr.Syntax,
				"Karakter \""+string(current)+"\" tidak dikenal.",
				startLine,
				startColumn,
				suggestion,
				l.file,
			)
		}

		if current == ';' {
			return nil, basaerr.New(
				basaerr.Syntax,
				"Basa tidak memakai titik koma.",
				startLine,
				startColumn,
				"Hapus tanda titik koma.",
				l.file,
			)
		}

		return nil, basaerr.New(
			basaerr.Syntax,
			"Karakter \""+string(current)+"\" tidak dikenal.",
			startLine,
			startColumn,
			"",
			l.file,
		)
	}
}

func (l *Lexer) skipWhitespaceAndComments() {
	for l.index < len(l.source) {
		current := l.peek(0)

		if current == ' ' || current == '\t' || current == '\n' || current == '\r' {
			l.advance()
			continue
		}

		if current == '/' && l.peek(1) == '/' {
			for l.index < len(l.source) {
				next := l.peek(0)
				if next == '\n' || next == '\r' {
					break
				}
				l.advance()
			}
			continue
		}

		return
	}
}

func (l *Lexer) readIdentifier(line, column int) Token {
	var builder strings.Builder

	for {
		current := l.peek(0)
		if isIdentifierContinue(current) {
			builder.WriteRune(current)
			l.advance()
			continue
		}
		break
	}

	text := builder.String()
	kind := TokenIdentifier
	if keywords[text] {
		kind = TokenKeyword
	}

	return Token{
		Kind:   kind,
		Text:   text,
		Line:   line,
		Column: column,
	}
}

func (l *Lexer) readNumber(line, column int) (Token, error) {
	start := l.index
	if err := l.readDigitsAndUnderscores(); err != nil {
		return Token{}, err
	}

	if l.peek(0) == '.' && isASCIIDigit(l.peek(1)) {
		l.advance()
		if err := l.readDigitsAndUnderscores(); err != nil {
			return Token{}, err
		}
	}

	if l.peek(0) == 'e' || l.peek(0) == 'E' {
		l.advance()

		if l.peek(0) == '+' || l.peek(0) == '-' {
			l.advance()
		}

		if !isASCIIDigit(l.peek(0)) {
			return Token{}, basaerr.New(
				basaerr.Syntax,
				"Eksponen pada angka tidak lengkap.",
				l.line,
				l.column,
				"Tulis eksponen seperti 1e3 atau 1.5e-2.",
				l.file,
			)
		}

		if err := l.readDigitsAndUnderscores(); err != nil {
			return Token{}, err
		}
	}

	raw := string(l.source[start:l.index])

	if raw == "0" {
		prefix := l.peek(0)
		if prefix == 'x' || prefix == 'X' || prefix == 'o' || prefix == 'O' || prefix == 'b' || prefix == 'B' {
			return Token{}, basaerr.New(
				basaerr.Syntax,
				"Literal bilangan dengan awalan 0x, 0o, atau 0b belum didukung.",
				line,
				column,
				"Gunakan angka desimal.",
				l.file,
			)
		}
	}

	clean := strings.ReplaceAll(raw, "_", "")
	number, err := strconv.ParseFloat(clean, 64)

	if err != nil || math.IsInf(number, 0) || math.IsNaN(number) {
		return Token{}, basaerr.New(
			basaerr.Syntax,
			"Angka \""+raw+"\" terlalu besar atau tidak sah.",
			line,
			column,
			"",
			l.file,
		)
	}

	// Integer literals above the safe range would be rounded silently by
	// float64. Reject them instead of printing a different value than the
	// source contains. Fractional and exponent forms remain available when a
	// large approximate magnitude is intentional.
	if !strings.ContainsAny(raw, ".eE") && number > float64(value.MaxSafeInteger) {
		return Token{}, basaerr.New(
			basaerr.Syntax,
			fmt.Sprintf("Literal bilangan bulat %q melebihi batas aman %d.", raw, int64(value.MaxSafeInteger)),
			line,
			column,
			"Gunakan bilangan bulat sampai 9007199254740991, atau tulis bentuk pecahan atau eksponen bila besaran besar memang diperlukan.",
			l.file,
		).WithSpan(column + len(raw) - 1)
	}

	return Token{
		Kind:   TokenNumber,
		Text:   raw,
		Number: number,
		Line:   line,
		Column: column,
	}, nil
}

func (l *Lexer) readDigitsAndUnderscores() error {
	l.advance()

	for {
		current := l.peek(0)

		if isASCIIDigit(current) {
			l.advance()
			continue
		}

		if current == '_' {
			if !isASCIIDigit(l.peek(1)) {
				return basaerr.New(
					basaerr.Syntax,
					"Pemisah _ harus diikuti angka.",
					l.line,
					l.column,
					"Contoh yang benar: 1_000.",
					l.file,
				)
			}
			l.advance()
			continue
		}

		return nil
	}
}

func (l *Lexer) readString(line, column int) (Token, error) {
	l.advance()

	var raw strings.Builder

	for {
		if l.index >= len(l.source) {
			return Token{}, basaerr.New(
				basaerr.Syntax,
				"String tidak ditutup dengan tanda kutip.",
				line,
				column,
				"Tambahkan \" di akhir string.",
				l.file,
			)
		}

		current := l.peek(0)

		if current == '"' {
			l.advance()
			break
		}

		if current == '\n' || current == '\r' {
			return Token{}, basaerr.New(
				basaerr.Syntax,
				"String tidak boleh berisi baris baru.",
				l.line,
				l.column,
				"Gunakan \\n di dalam string.",
				l.file,
			)
		}

		if current == '\\' {
			if l.index+1 >= len(l.source) {
				return Token{}, basaerr.New(
					basaerr.Syntax,
					"Escape tidak lengkap di akhir berkas.",
					l.line,
					l.column,
					"Tambahkan karakter escape setelah \\ atau tutup string.",
					l.file,
				)
			}

			next := l.peek(1)

			if next == '\n' || next == '\r' {
				return Token{}, basaerr.New(
					basaerr.Syntax,
					"String tidak boleh berisi baris baru setelah escape.",
					l.line,
					l.column,
					"Gunakan \\n di dalam string.",
					l.file,
				)
			}

			if next != 'n' && next != 't' && next != '\\' && next != '"' {
				return Token{}, basaerr.New(
					basaerr.Syntax,
					"Escape \\"+string(next)+" tidak dikenal.",
					l.line,
					l.column,
					"Escape yang tersedia: \\n, \\t, \\\\, dan \\\".",
					l.file,
				)
			}

			raw.WriteRune(current)
			raw.WriteRune(next)
			l.advance()
			l.advance()
			continue
		}

		raw.WriteRune(current)
		l.advance()
	}

	return Token{
		Kind:   TokenString,
		Text:   raw.String(),
		Line:   line,
		Column: column,
	}, nil
}

func (l *Lexer) peek(offset int) rune {
	position := l.index + offset
	if position < 0 || position >= len(l.source) {
		return 0
	}
	return l.source[position]
}

func (l *Lexer) advance() rune {
	if l.index >= len(l.source) {
		return 0
	}

	current := l.source[l.index]
	l.index++

	if current == '\n' {
		l.line++
		l.column = 1
		return current
	}

	if current == '\r' {
		if l.index < len(l.source) && l.source[l.index] == '\n' {
			l.index++
		}
		l.line++
		l.column = 1
		return current
	}

	l.column++
	return current
}

func firstInvalidUTF8(text string, startLine int) (int, int, bool) {
	line := startLine
	column := 1

	for index := 0; index < len(text); {
		current, size := utf8.DecodeRuneInString(text[index:])

		if current == utf8.RuneError && size == 1 {
			return line, column, true
		}

		switch current {
		case '\n':
			line++
			column = 1
		case '\r':
			if index+1 < len(text) && text[index+1] == '\n' {
				index++
			}
			line++
			column = 1
		default:
			column++
		}

		index += size
	}

	return 0, 0, false
}

func isASCIIDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isIdentifierStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentifierContinue(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
