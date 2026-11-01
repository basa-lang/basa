package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/basa-lang/basa/internal/basaerr"
	"github.com/basa-lang/basa/internal/checker"
	"github.com/basa-lang/basa/internal/interpreter"
	"github.com/basa-lang/basa/internal/lexer"
	"github.com/basa-lang/basa/internal/parser"
	"github.com/basa-lang/basa/internal/value"
)

const (
	maxSourceBytes       = 5 << 20
	maxLineBytes         = 1 << 20
	maxReplBufferBytes   = 1 << 20
	maxReplLines         = 10000
	maxReplSourceBytes   = 8 << 20
	maxReplSourceEntries = 10000
	maxReplWork          = 5000000
)

type replSource struct {
	startLine int
	lines     int
	text      string
}

// version is a variable so release builds can set it with -ldflags -X.
var version = "0.1.0"

type stdio struct {
	reader      *bufio.Reader
	writer      io.Writer
	writeErr    error
	readErr     error
	lastLogical int
	discard     bool
}

func newStdio(reader io.Reader, writer io.Writer) *stdio {
	return &stdio{
		reader: bufio.NewReader(reader),
		writer: writer,
	}
}

func (s *stdio) Write(text string) {
	if s.writeErr != nil {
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

// WriteError returns the first error produced while writing program output.
// The interpreter checks this method through its optional write-error
// interface so a full or closed destination stops execution instead of
// silently dropping data.
func (s *stdio) WriteError() error {
	return s.writeErr
}

// ReadError returns the first non-EOF error from reading input.
func (s *stdio) ReadError() error {
	return s.readErr
}

// LastLogicalLines reports how many logical lines the most recent ReadLine
// consumed, treating bare CR as a line terminator. It is meaningful for REPL
// source accounting even when an overlong line is replaced by a sentinel.
func (s *stdio) LastLogicalLines() int {
	return s.lastLogical
}

func (s *stdio) ReadLine() (string, bool) {
	if s.discard || s.readErr != nil {
		return "", false
	}

	var builder strings.Builder
	crCount := 0
	var previous, tail byte

	s.lastLogical = 0

	count := func(chunk []byte) {
		for _, current := range chunk {
			if current == '\r' {
				crCount++
			}

			previous = tail
			tail = current
		}
	}

	setDiscardedLogical := func(err error) {
		cr := crCount

		if tail == '\n' && previous == '\r' {
			cr--
		}

		if tail == '\r' && errors.Is(err, io.EOF) {
			cr--
		}

		if cr < 0 {
			cr = 0
		}

		s.lastLogical = 1 + cr
	}

	for {
		chunk, err := s.reader.ReadSlice(byte(10))

		if err == bufio.ErrBufferFull && len(chunk) == 0 {
			s.readErr = io.ErrNoProgress
			return "", false
		}

		if err != nil && !errors.Is(err, io.EOF) && err != bufio.ErrBufferFull && s.readErr == nil {
			s.readErr = err
		}

		// Leave room for the line terminator so a line of exactly
		// maxLineBytes of content is accepted whether it ends with EOF, LF,
		// or CRLF. The content limit is enforced again after stripping.
		if builder.Len()+len(chunk) > maxLineBytes+2 {
			count(chunk)
			drained := 0

			for err == bufio.ErrBufferFull && drained < maxLineBytes {
				next, nextErr := s.reader.ReadSlice(byte(10))

				if nextErr == bufio.ErrBufferFull && len(next) == 0 {
					s.readErr = io.ErrNoProgress
					s.discard = true
					break
				}

				count(next)
				drained += len(next)
				err = nextErr
			}

			if err == bufio.ErrBufferFull {
				s.discard = true
				err = nil
			}

			if err != nil && !errors.Is(err, io.EOF) && s.readErr == nil {
				s.readErr = err
			}

			setDiscardedLogical(err)
			return strings.Repeat("x", maxLineBytes+1), true
		}

		builder.Write(chunk)
		count(chunk)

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
	line = strings.TrimSuffix(line, string(rune(10)))
	line = strings.TrimSuffix(line, string(rune(13)))
	s.lastLogical = 1 + strings.Count(line, string(rune(13)))

	if len(line) > maxLineBytes {
		return strings.Repeat("x", maxLineBytes+1), true
	}

	return line, true
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, input io.Reader, output io.Writer, errorOutput io.Writer) (code int) {
	defer func() {
		if recovered := recover(); recovered != nil {
			writeInternalError(errorOutput, "panic tak terduga")
			code = 1
		}
	}()

	ioStream := newStdio(input, output)

	if len(args) == 0 {
		return repl(ioStream, errorOutput)
	}

	if args[0] == "--" {
		if len(args) == 1 {
			return repl(ioStream, errorOutput)
		}

		if len(args) == 2 {
			return runFile(args[1], ioStream, errorOutput)
		}

		writeUsageError(errorOutput, "Terlalu banyak argumen setelah --.",
			"Gunakan basa -- <berkas.basa>.")
		return 2
	}

	if len(args) > 1 {
		writeUsageError(errorOutput, "Terlalu banyak argumen.",
			"Gunakan basa <berkas.basa> atau basa untuk REPL.")
		return 2
	}

	command := args[0]

	switch command {
	case "--versi", "-v":
		ioStream.Write(fmt.Sprintf("Basa %s\n", version))

		if err := ioStream.WriteError(); err != nil {
			writeOutputError(errorOutput, err)
			return 1
		}
		return 0
	case "--bantuan", "-h":
		ioStream.Write(helpText() + "\n")

		if err := ioStream.WriteError(); err != nil {
			writeOutputError(errorOutput, err)
			return 1
		}
		return 0
	}

	if strings.HasPrefix(command, "-") {
		writeUsageError(errorOutput, fmt.Sprintf("Pilihan %q tidak dikenal.", command),
			"Gunakan --versi atau --bantuan, atau -- <berkas.basa>.")
		return 2
	}

	return runFile(command, ioStream, errorOutput)
}

func runFile(path string, ioStream *stdio, errorOutput io.Writer) (code int) {
	defer func() {
		if recovered := recover(); recovered != nil {
			writeInternalError(errorOutput, "panic saat menjalankan berkas")
			code = 1
		}
	}()

	info, err := os.Stat(path)

	if err != nil {
		if os.IsNotExist(err) {
			writeUsageError(errorOutput, fmt.Sprintf("Berkas %q tidak ditemukan.", path),
				"Periksa kembali nama dan lokasi berkas.")
		} else {
			writeUsageError(errorOutput, fmt.Sprintf("Berkas %q tidak dapat diakses.", path),
				"Periksa izin berkas.")
		}
		return 2
	}

	if !info.Mode().IsRegular() {
		writeUsageError(errorOutput, fmt.Sprintf("%q bukan berkas biasa.", path),
			"Berikan path ke berkas .basa, bukan folder atau device.")
		return 2
	}

	if info.Size() > maxSourceBytes {
		writeUsageError(errorOutput, fmt.Sprintf("Berkas %q terlalu besar (batas %d byte).", path, maxSourceBytes),
			"Pecah program menjadi bagian yang lebih kecil.")
		return 2
	}

	file, err := openSourceFile(path)

	if err != nil {
		writeUsageError(errorOutput, fmt.Sprintf("Berkas %q tidak dapat dibaca.", path),
			"Periksa izin berkas.")
		return 2
	}

	defer func() {
		_ = file.Close()
	}()

	// Validate the object that was actually opened, not only the path. Some
	// Windows named-pipe path forms can fail during stat or open, while a
	// successful open reports the pipe mode and must be rejected before reading.
	info, err = file.Stat()

	if err != nil {
		writeUsageError(errorOutput, fmt.Sprintf("Berkas %q tidak dapat dibaca.", path),
			"Periksa izin berkas.")
		return 2
	}

	if !info.Mode().IsRegular() {
		writeUsageError(errorOutput, fmt.Sprintf("%q bukan berkas biasa.", path),
			"Berikan path ke berkas .basa, bukan folder atau device.")
		return 2
	}

	if info.Size() > maxSourceBytes {
		writeUsageError(errorOutput, fmt.Sprintf("Berkas %q terlalu besar (batas %d byte).", path, maxSourceBytes),
			"Pecah program menjadi bagian yang lebih kecil.")
		return 2
	}

	raw, err := io.ReadAll(io.LimitReader(file, maxSourceBytes+1))

	if err != nil {
		writeUsageError(errorOutput, fmt.Sprintf("Berkas %q tidak dapat dibaca.", path),
			"Periksa izin berkas.")
		return 2
	}

	if len(raw) > maxSourceBytes {
		writeUsageError(errorOutput, fmt.Sprintf("Berkas %q terlalu besar (batas %d byte).", path, maxSourceBytes),
			"Pecah program menjadi bagian yang lebih kecil.")
		return 2
	}

	source := string(raw)
	penafsir := interpreter.New(ioStream, path)

	if _, err := executeSource(source, path, 1, penafsir, checker.Options{}); err != nil {
		writeBasaError(errorOutput, err, source)
		return 1
	}

	if writeErr := ioStream.WriteError(); writeErr != nil {
		writeOutputError(errorOutput, writeErr)
		return 1
	}

	return 0
}

func executeSource(
	source string,
	file string,
	startLine int,
	penafsir *interpreter.Interpreter,
	options checker.Options,
) (result value.Value, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			result = nil
			err = basaerr.New(basaerr.Runtime,
				"Terjadi kesalahan internal pada interpreter.",
				0,
				0,
				"Laporkan masalah ini tanpa menyertakan data sensitif.",
				file)
		}
	}()

	tokens, err := lexer.NewAt(source, file, startLine).Tokenize()

	if err != nil {
		return nil, err
	}

	program, err := parser.NewAt(tokens, file, source, startLine-1).Parse()

	if err != nil {
		return nil, err
	}

	if err := checker.New(program, options, file).Check(); err != nil {
		return nil, err
	}

	return penafsir.Run(program)
}

func repl(ioStream *stdio, errorOutput io.Writer) int {
	penafsir := interpreter.New(ioStream, "")
	ioStream.Write(fmt.Sprintf("Basa %s. Ketik \"keluar\" untuk keluar.%c", version, rune(10)))

	if writeErr := ioStream.WriteError(); writeErr != nil {
		writeOutputError(errorOutput, writeErr)
		return 1
	}

	lines := make([]string, 0, 8)
	bufferBytes := 0
	balance := &balanceState{}
	hadError := false
	sources := make([]replSource, 0, 16)
	sourceBytes := 0
	sessionLines := 0
	replWork := 0
	logicalLines := 0

	for {
		if len(lines) == 0 {
			ioStream.Write("basa> ")
		} else {
			ioStream.Write("...   ")
		}

		if writeErr := ioStream.WriteError(); writeErr != nil {
			writeOutputError(errorOutput, writeErr)
			return 1
		}

		line, ok := ioStream.ReadLine()

		if readErr := ioStream.ReadError(); readErr != nil {
			writeReadError(errorOutput, readErr)
			return 1
		}

		if !ok {
			if len(lines) > 0 {
				writePendingIncomplete(errorOutput, lines, sessionLines+1)
				return 1
			}

			if hadError {
				return 1
			}

			return 0
		}

		// The lexer treats bare CR as a line terminator. Normalize CR in REPL
		// source lines so balance tracking, session lines, and diagnostics use
		// the same boundaries. tanya input is not normalized.
		lineLogical := ioStream.LastLogicalLines()
		line = strings.ReplaceAll(line, string(rune(13)), string(rune(10)))

		if len(line) > maxLineBytes {
			writeBasaError(errorOutput,
				basaerr.New(basaerr.Usage,
					fmt.Sprintf("Baris terlalu panjang (batas %d byte).", maxLineBytes),
					0,
					0,
					"Pecah baris menjadi bagian yang lebih kecil.",
					""),
				"")
			hadError = true
			sessionLines += logicalLines + lineLogical
			lines = lines[:0]
			bufferBytes = 0
			logicalLines = 0
			balance.reset()
			continue
		}

		trimmed := strings.TrimSpace(line)

		if trimmed == "keluar" || trimmed == "exit" {
			if len(lines) > 0 {
				writePendingIncomplete(errorOutput, lines, sessionLines+1)
				return 1
			}

			if hadError {
				return 1
			}

			return 0
		}

		if len(lines) == 0 && trimmed == "" {
			sessionLines += lineLogical
			continue
		}

		if bufferBytes+len(line) > maxReplBufferBytes {
			writeBasaError(errorOutput,
				basaerr.New(basaerr.Usage,
					fmt.Sprintf("Buffer REPL terlalu besar (batas %d byte).", maxReplBufferBytes),
					0,
					0,
					"Selesaikan atau batalkan blok sebelum menambah baris.",
					""),
				"")
			hadError = true
			sessionLines += logicalLines + lineLogical
			lines = lines[:0]
			bufferBytes = 0
			logicalLines = 0
			balance.reset()
			continue
		}

		if logicalLines+lineLogical > maxReplLines {
			writeBasaError(errorOutput,
				basaerr.New(basaerr.Usage,
					fmt.Sprintf("Terlalu banyak baris dalam satu entri (batas %d).", maxReplLines),
					0,
					0,
					"Selesaikan atau batalkan blok sebelum menambah baris.",
					""),
				"")
			hadError = true
			sessionLines += logicalLines + lineLogical
			lines = lines[:0]
			bufferBytes = 0
			logicalLines = 0
			balance.reset()
			continue
		}

		lines = append(lines, line)
		bufferBytes += len(line)
		logicalLines += lineLogical

		if !balance.add(line) {
			continue
		}

		globals := penafsir.Globals()
		functions := penafsir.Functions()
		work := penafsir.StateUnits()

		if work > 0 && (work > maxReplWork || replWork > maxReplWork-work) {
			writeBasaError(errorOutput,
				basaerr.New(basaerr.Usage,
					fmt.Sprintf("Batas kerja sesi REPL terlampaui (batas %d unit).", maxReplWork),
					0,
					0,
					"Mulai sesi baru atau kurangi jumlah global dan fungsi.",
					""),
				"")
			return 1
		}

		replWork += work

		buffer := strings.Join(lines, string(rune(10))) + string(rune(10))
		startLine := sessionLines + 1
		lineCount := countSourceLines(buffer)
		entry := replSource{startLine: startLine, lines: lineCount, text: buffer}
		sources = append(sources, entry)
		sourceBytes += len(buffer)

		for (sourceBytes > maxReplSourceBytes || len(sources) > maxReplSourceEntries) && len(sources) > 1 {
			sourceBytes -= len(sources[0].text)
			sources[0] = replSource{}
			sources = sources[1:]
		}

		if cap(sources) > 2*len(sources)+1024 {
			compact := make([]replSource, len(sources))
			copy(compact, sources)
			sources = compact
		}

		sessionLines += lineCount
		options := checker.Options{
			InitialGlobals:       globals,
			InitialFunctions:     functions,
			AllowGlobalRedeclare: true,
			AllowFunctionReplace: true,
		}

		result, err := executeSource(buffer, "", startLine, penafsir, options)

		if err != nil {
			writeReplError(errorOutput, err, sources)
			hadError = true
		} else if _, isNothing := result.(value.NothingType); !isNothing {
			ioStream.Write(value.Display(result, false) + string(rune(10)))

			if writeErr := ioStream.WriteError(); writeErr != nil {
				writeOutputError(errorOutput, writeErr)
				return 1
			}
		}

		lines = lines[:0]
		bufferBytes = 0
		logicalLines = 0
		balance.reset()
	}
}

// balanceState tracks bracket depth across REPL lines. Strings and comments
// cannot span lines, so each line resets the in-string and comment state.
type balanceState struct {
	round    int
	curly    int
	square   int
	inString bool
	escaped  bool
}

func (b *balanceState) reset() {
	*b = balanceState{}
}

func (b *balanceState) add(line string) bool {
	b.inString = false
	b.escaped = false
	comment := false
	runes := []rune(line)

	for index := 0; index < len(runes); index++ {
		current := runes[index]

		if comment {
			if current == rune(10) {
				comment = false
			}

			continue
		}

		if b.inString {
			if current == rune(10) {
				return true
			}

			if b.escaped {
				b.escaped = false
				continue
			}

			if current == rune(92) {
				b.escaped = true
				continue
			}

			if current == '"' {
				b.inString = false
			}

			continue
		}

		if current == '/' && index+1 < len(runes) && runes[index+1] == '/' {
			comment = true
			index++
			continue
		}

		if current == '"' {
			b.inString = true
			continue
		}

		switch current {
		case '(':
			b.round++
		case ')':
			b.round--
		case '{':
			b.curly++
		case '}':
			b.curly--
		case '[':
			b.square++
		case ']':
			b.square--
		}

		if b.round < 0 || b.curly < 0 || b.square < 0 {
			return true
		}
	}

	if b.inString {
		// Strings cannot span lines, so an unterminated string is already an
		// invalid submission. Submit it so the lexer can report the real error
		// instead of swallowing the line and every command after it.
		return true
	}

	return b.round == 0 && b.curly == 0 && b.square == 0
}

func countSourceLines(text string) int {
	count := 0

	for index := 0; index < len(text); index++ {
		switch text[index] {
		case '\n':
			count++
		case '\r':
			if index+1 < len(text) && text[index+1] == '\n' {
				index++
			}
			count++
		}
	}

	return count
}

func parseErrorForSource(source string, startLine int) error {
	tokens, err := lexer.NewAt(source, "", startLine).Tokenize()

	if err != nil {
		return err
	}

	_, err = parser.NewAt(tokens, "", source, startLine-1).Parse()
	return err
}

func writeReplError(writer io.Writer, err error, sources []replSource) {
	var basaError *basaerr.Error

	if !errors.As(err, &basaError) {
		writeInternalError(writer, "kesalahan tak terduga saat memproses entri REPL")
		return
	}

	for _, source := range sources {
		local := basaError.Line - source.startLine + 1

		if local >= 1 && local <= source.lines {
			_, _ = io.WriteString(writer, basaerr.FormatAt(basaError, source.text, local)+"\n")
			return
		}
	}

	// An EOF error can sit on the empty line after a submission's final
	// newline. Only the last retained submission owns that position.
	if len(sources) > 0 {
		source := sources[len(sources)-1]
		local := basaError.Line - source.startLine + 1

		if local == source.lines+1 {
			_, _ = io.WriteString(writer, basaerr.FormatAt(basaError, source.text, local)+"\n")
			return
		}
	}

	_, _ = io.WriteString(writer, basaerr.Format(basaError, "")+"\n")
}

func writePendingIncomplete(writer io.Writer, lines []string, startLine int) {
	source := strings.Join(lines, string(rune(10))) + string(rune(10))
	err := parseErrorForSource(source, startLine)

	var basaError *basaerr.Error

	if errors.As(err, &basaError) {
		local := basaError.Line - startLine + 1

		if local < 1 {
			local = 1
		}

		_, _ = io.WriteString(writer, basaerr.FormatAt(basaError, source, local)+"\n")
		return
	}

	writeBasaError(writer,
		basaerr.New(basaerr.Syntax,
			"Input tidak lengkap: blok atau string belum ditutup.",
			0,
			0,
			"Lengkapi blok sebelum mengakhiri input.",
			""),
		source)
}

func writeReadError(writer io.Writer, err error) {
	basaError := basaerr.New(basaerr.Runtime,
		fmt.Sprintf("Input tidak dapat dibaca: %v.", err),
		0,
		0,
		"Periksa sumber input dan coba lagi.",
		"")
	_, _ = io.WriteString(writer, basaerr.Format(basaError, "")+"\n")
}

func writeUsageError(writer io.Writer, message, suggestion string) {
	basaError := basaerr.New(basaerr.Usage, message, 0, 0, suggestion, "")
	_, _ = io.WriteString(writer, basaerr.Format(basaError, "")+"\n")
}

func writeOutputError(writer io.Writer, err error) {
	basaError := basaerr.New(basaerr.Runtime,
		fmt.Sprintf("Keluaran tidak dapat ditulis: %v.", err),
		0,
		0,
		"Periksa ruang disk, izin tulis, dan tujuan keluaran.",
		"")
	_, _ = io.WriteString(writer, basaerr.Format(basaError, "")+"\n")
}

func writeBasaError(writer io.Writer, err error, source string) {
	var basaError *basaerr.Error

	if errors.As(err, &basaError) {
		_, _ = io.WriteString(writer, basaerr.Format(basaError, source)+"\n")
		return
	}

	writeInternalError(writer, "kesalahan tak terduga saat memproses program")
}

func helpText() string {
	return strings.Join([]string{
		"Basa " + version,
		"",
		"Pemakaian:",
		"  basa <berkas.basa>   Jalankan program",
		"  basa                 Buka REPL",
		"  basa --              Buka REPL",
		"  basa -- <berkas>     Jalankan berkas yang namanya dimulai dengan -",
		"  basa --versi, -v     Tampilkan versi",
		"  basa --bantuan, -h   Tampilkan bantuan",
	}, "\n")
}

func writeInternalError(writer io.Writer, message string) {
	basaError := basaerr.New(basaerr.Runtime, "Kesalahan internal: "+message, 0, 0,
		"Laporkan masalah ini tanpa menyertakan data sensitif.", "")
	_, _ = io.WriteString(writer, basaerr.Format(basaError, "")+string(rune(10)))
}
