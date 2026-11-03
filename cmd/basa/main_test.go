package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type limitedWriter struct {
	buffer bytes.Buffer
	writes int
	limit  int
}

func (w *limitedWriter) Write(data []byte) (int, error) {
	if w.writes >= w.limit {
		return 0, errors.New("disk penuh")
	}

	w.writes++
	return w.buffer.Write(data)
}

type shortWriter struct{}

func (shortWriter) Write(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}

	return len(data) - 1, nil
}

func runCLI(t *testing.T, args []string, input string) (int, string, string) {
	t.Helper()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run(args, strings.NewReader(input), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestVersionAndHelp(t *testing.T) {
	code, stdout, stderr := runCLI(t, []string{"--versi"}, "")

	if code != 0 || stdout != "Basa 0.1.0\n" || stderr != "" {
		t.Fatalf("unexpected version result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = runCLI(t, []string{"--bantuan"}, "")

	if code != 0 || !strings.Contains(stdout, "Pemakaian:") || stderr != "" {
		t.Fatalf("unexpected help result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = runCLI(t, []string{"-v"}, "")

	if code != 0 || stdout != "Basa 0.1.0\n" || stderr != "" {
		t.Fatalf("unexpected short version result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = runCLI(t, []string{"-h"}, "")

	if code != 0 || !strings.Contains(stdout, "Pemakaian:") || stderr != "" {
		t.Fatalf("unexpected short help result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestUsageErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "missing file", args: []string{"tidak-ada.basa"}},
		{name: "too many arguments", args: []string{"a.basa", "b.basa"}},
		{name: "too many after terminator", args: []string{"--", "a.basa", "b.basa"}},
		{name: "unknown flag", args: []string{"--salah"}},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			code, _, stderr := runCLI(t, test.args, "")

			if code != 2 {
				t.Fatalf("expected exit 2, got %d", code)
			}

			if stderr == "" {
				t.Fatal("expected an error on stderr")
			}
		})
	}
}

func TestDirectoryIsRejected(t *testing.T) {
	directory := t.TempDir()
	code, _, stderr := runCLI(t, []string{directory}, "")

	if code != 2 || !strings.Contains(stderr, "bukan berkas biasa") {
		t.Fatalf("unexpected directory result: code=%d stderr=%q", code, stderr)
	}
}

func TestRunFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "hello.basa")

	if err := os.WriteFile(path, []byte(`print("ok")`), 0o600); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runCLI(t, []string{path}, "")

	if code != 0 || stdout != "ok\n" || stderr != "" {
		t.Fatalf("unexpected file result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestDashDashTerminator(t *testing.T) {
	directory := t.TempDir()

	if err := os.WriteFile(filepath.Join(directory, "-dash.basa"), []byte(`print("ok")`), 0o600); err != nil {
		t.Fatal(err)
	}

	previous, err := os.Getwd()

	if err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(directory); err != nil {
		t.Fatal(err)
	}

	defer func() {
		_ = os.Chdir(previous)
	}()

	code, stdout, stderr := runCLI(t, []string{"--", "-dash.basa"}, "")

	if code != 0 || stdout != "ok\n" || stderr != "" {
		t.Fatalf("unexpected -- result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, _, stderr = runCLI(t, []string{"-dash.basa"}, "")

	if code != 2 || !strings.Contains(stderr, "tidak dikenal") {
		t.Fatalf("leading-dash file without -- was not rejected: code=%d stderr=%q", code, stderr)
	}
}

func TestDoubleBOMFileRejected(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "double-bom.basa")
	content := string(rune(0xFEFF)) + string(rune(0xFEFF)) + `print("ok")`

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runCLI(t, []string{path}, "")

	if code != 1 || !strings.Contains(stderr, "tidak dikenal") {
		t.Fatalf("double BOM was not rejected: code=%d stderr=%q", code, stderr)
	}
}

func TestBOMFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "bom.basa")
	content := string(rune(0xFEFF)) + `print("ok")`

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runCLI(t, []string{path}, "")

	if code != 0 || stdout != "ok\n" || stderr != "" {
		t.Fatalf("unexpected BOM result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestInvalidUTF8Location(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "invalid-line.basa")
	content := "print(1)\nprint(2)\nprint(\"a" + string([]byte{0xff}) + "b\")\n"

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runCLI(t, []string{path}, "")

	if code != 1 || !strings.Contains(stderr, "baris 3") {
		t.Fatalf("invalid UTF-8 location is wrong: code=%d stderr=%q", code, stderr)
	}

	if strings.Contains(stderr, "baris 1") {
		t.Fatalf("invalid UTF-8 was reported on line 1: %q", stderr)
	}
}

func TestReplInvalidUTF8Location(t *testing.T) {
	input := "print(1)\nprint(\"a" + string([]byte{0xff}) + "b\")\nkeluar\n"
	code, _, stderr := runCLI(t, nil, input)

	if code != 1 || !strings.Contains(stderr, "baris 2") {
		t.Fatalf("REPL invalid UTF-8 location is wrong: code=%d stderr=%q", code, stderr)
	}

	if strings.Contains(stderr, "print(1)") {
		t.Fatalf("REPL invalid UTF-8 pointed at an earlier submission: %q", stderr)
	}
}

func TestInvalidUTF8File(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "invalid.basa")

	if err := os.WriteFile(path, []byte{0xff}, 0o600); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runCLI(t, []string{path}, "")

	if code != 1 || !strings.Contains(stderr, "UTF-8") {
		t.Fatalf("unexpected invalid UTF-8 result: code=%d stderr=%q", code, stderr)
	}
}

func TestSourceSizeLimit(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "large.basa")

	if err := os.WriteFile(path, bytes.Repeat([]byte(" "), maxSourceBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runCLI(t, []string{path}, "")

	if code != 2 || !strings.Contains(stderr, "terlalu besar") {
		t.Fatalf("unexpected size-limit result: code=%d stderr=%q", code, stderr)
	}
}

func TestReplState(t *testing.T) {
	code, stdout, stderr := runCLI(t, nil,
		"simpan x = 2\nprint(x * 3)\nkeluar\n")

	if code != 0 || !strings.Contains(stdout, "6\n") || stderr != "" {
		t.Fatalf("unexpected REPL result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestReplRedefinition(t *testing.T) {
	code, stdout, stderr := runCLI(t, nil,
		"simpan x = 1\nsimpan x = 2\nprint(x)\nkeluar\n")

	if code != 0 || !strings.Contains(stdout, "2\n") || stderr != "" {
		t.Fatalf("unexpected REPL redefinition result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestReplFunctionDeclarationHasNoValue(t *testing.T) {
	code, stdout, stderr := runCLI(t, nil, "fungsi f() { }\nkeluar\n")

	if code != 0 || strings.Contains(stdout, "nothing") || stderr != "" {
		t.Fatalf("unexpected REPL function result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestReplIncompleteEOF(t *testing.T) {
	code, _, stderr := runCLI(t, nil, "jika benar {\n")

	if code != 1 || !strings.Contains(stderr, "tidak ditutup") {
		t.Fatalf("unexpected incomplete EOF result: code=%d stderr=%q", code, stderr)
	}
}

func TestReplRuntimeErrorExit(t *testing.T) {
	code, _, stderr := runCLI(t, nil, "print(1 / 0)\n")

	if code != 1 || !strings.Contains(stderr, "Pembagian atau modulo dengan nol") {
		t.Fatalf("unexpected runtime error result: code=%d stderr=%q", code, stderr)
	}
}

func TestReplFunctionGlobalCollision(t *testing.T) {
	code, _, stderr := runCLI(t, nil,
		"simpan f = 1\nfungsi f() { kembalikan 2 }\n")

	if code != 1 || !strings.Contains(stderr, "sudah dipakai variabel global") {
		t.Fatalf("unexpected collision result: code=%d stderr=%q", code, stderr)
	}
}

func TestReplExitAfterError(t *testing.T) {
	code, _, stderr := runCLI(t, nil, "print(1 / 0)"+string(rune(10))+"keluar"+string(rune(10)))

	if code != 1 || !strings.Contains(stderr, "Pembagian atau modulo dengan nol") {
		t.Fatalf("unexpected exit-after-error result: code=%d stderr=%q", code, stderr)
	}
}

func TestReplIncompleteExpressionMessage(t *testing.T) {
	code, _, stderr := runCLI(t, nil, "simpan x = 1 +\n")

	if code != 1 || !strings.Contains(stderr, "baris") {
		t.Fatalf("incomplete expression lost its location: code=%d stderr=%q", code, stderr)
	}

	if strings.Contains(stderr, "blok atau string belum ditutup") {
		t.Fatalf("incomplete expression used the block/string message: %q", stderr)
	}
}

func TestReplIncompleteExit(t *testing.T) {
	code, _, stderr := runCLI(t, nil, "jika benar {"+string(rune(10))+"keluar"+string(rune(10)))

	if code != 1 || !strings.Contains(stderr, "tidak ditutup") {
		t.Fatalf("unexpected incomplete-exit result: code=%d stderr=%q", code, stderr)
	}
}

func TestReplLineLimit(t *testing.T) {
	input := strings.Repeat("x", maxLineBytes+1) + string(rune(10))
	code, _, stderr := runCLI(t, nil, input)

	if code != 1 || !strings.Contains(stderr, "Baris terlalu panjang") {
		t.Fatalf("unexpected line-limit result: code=%d stderr=%q", code, stderr)
	}
}

type endlessLineReader struct{}

func (endlessLineReader) Read(buffer []byte) (int, error) {
	for index := range buffer {
		buffer[index] = 'x'
	}

	return len(buffer), nil
}

func TestReplEndlessLineDoesNotHang(t *testing.T) {
	var stderr bytes.Buffer

	done := make(chan int, 1)

	go func() {
		done <- run(nil, endlessLineReader{}, io.Discard, &stderr)
	}()

	select {
	case code := <-done:
		if code != 1 || !strings.Contains(stderr.String(), "Baris terlalu panjang") {
			t.Fatalf("unexpected endless-line result: code=%d stderr=%q", code, stderr.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("REPL hung on an endless line")
	}
}

type emptyBufferFullReader struct{}

func (emptyBufferFullReader) Read([]byte) (int, error) {
	return 0, bufio.ErrBufferFull
}

func TestReplEmptyBufferFullDoesNotHang(t *testing.T) {
	var stderr bytes.Buffer

	done := make(chan int, 1)

	go func() {
		done <- run(nil, emptyBufferFullReader{}, io.Discard, &stderr)
	}()

	select {
	case code := <-done:
		if code != 1 || !strings.Contains(stderr.String(), "tidak dapat dibaca") {
			t.Fatalf("unexpected empty ErrBufferFull result: code=%d stderr=%q", code, stderr.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("REPL hung on an empty bufio.ErrBufferFull")
	}
}

func TestReplOverlongLineBeyondDrainEndsSession(t *testing.T) {
	input := strings.Repeat("x", maxLineBytes*3) + "\nprint(1)\nkeluar\n"
	code, stdout, stderr := runCLI(t, nil, input)

	if code != 1 || !strings.Contains(stderr, "Baris terlalu panjang") {
		t.Fatalf("unexpected overlong result: code=%d stderr=%q", code, stderr)
	}

	if strings.Contains(stdout, "1\n") {
		t.Fatalf("the session continued after an over-budget line: %q", stdout)
	}
}

func TestReplDiscardedLinesAdvanceSession(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "overlong line",
			input:    "jika benar {\n" + strings.Repeat("x", maxLineBytes+1) + "\nprint(1/0)\nkeluar\n",
			expected: "baris 3",
		},
		{
			name:     "buffer limit",
			input:    strings.Repeat("("+strings.Repeat("x", 600000)+"\n", 2) + "print(1/0)\nkeluar\n",
			expected: "baris 3",
		},
		{
			name:     "line cap",
			input:    "jika benar {\n" + strings.Repeat(string(rune(10)), maxReplLines+1) + "print(1/0)\nkeluar\n",
			expected: "baris 10003",
		},
		{
			name: "overlong line with bare CR",
			input: "// " + strings.Repeat("x", 600000) + "\r// " + strings.Repeat("y", 600000) +
				"\nprint(1/0)\nkeluar\n",
			expected: "baris 3",
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			code, _, stderr := runCLI(t, nil, test.input)

			if code != 1 || !strings.Contains(stderr, test.expected) {
				t.Fatalf("discarded entry broke session lines: code=%d stderr=%q", code, stderr)
			}
		})
	}
}

func TestReplBlankLinesAdvanceSession(t *testing.T) {
	code, _, stderr := runCLI(t, nil, "\n\nprint(1/0)\nkeluar\n")

	if code != 1 || !strings.Contains(stderr, "baris 3") {
		t.Fatalf("blank lines did not advance session lines: code=%d stderr=%q", code, stderr)
	}
}

func TestReplLoneCR(t *testing.T) {
	code, _, stderr := runCLI(t, nil,
		"simpan a = 1\rprint(\"cr\")\nprint(1/0)\nkeluar\n")

	if code != 1 || !strings.Contains(stderr, "baris 3") || !strings.Contains(stderr, "print(1/0)") {
		t.Fatalf("lone CR shifted REPL diagnostics: code=%d stderr=%q", code, stderr)
	}
}

func TestReplCRStringReportedImmediately(t *testing.T) {
	input := "\"\r\"(\nkeluar\n"
	code, _, stderr := runCLI(t, nil, input)

	if code != 1 || !strings.Contains(stderr, "String tidak boleh berisi baris baru") {
		t.Fatalf("CR-normalized string was not reported immediately: code=%d stderr=%q", code, stderr)
	}
}

func TestReplLoneCRBlock(t *testing.T) {
	code, stdout, stderr := runCLI(t, nil,
		"fungsi f() {\n// c\r}\nprint(1)\nkeluar\n")

	if code != 0 || !strings.Contains(stdout, "1\n") || stderr != "" {
		t.Fatalf("lone CR broke block continuation: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestReplDoubleBOMRejected(t *testing.T) {
	input := string(rune(0xFEFF)) + string(rune(0xFEFF)) + "print(\"ok\")\nkeluar\n"
	code, stdout, stderr := runCLI(t, nil, input)

	if code != 1 || strings.Contains(stdout, "ok\n") || !strings.Contains(stderr, "tidak dikenal") {
		t.Fatalf("double BOM was accepted in the REPL: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestReplTooManyLines(t *testing.T) {
	input := "fungsi f() {\n" + strings.Repeat(string(rune(10)), maxReplLines+1) + "}\nkeluar\n"
	code, _, stderr := runCLI(t, nil, input)

	if code != 1 || !strings.Contains(stderr, "Terlalu banyak baris") {
		t.Fatalf("zero-content lines bypassed the REPL line cap: code=%d stderr=%q", code, stderr)
	}
}

func TestReplTooManyLogicalLinesFromCR(t *testing.T) {
	input := "fungsi f() {\n" + strings.Repeat(string(rune(13)), maxReplLines+1) + "}\nkeluar\n"
	code, _, stderr := runCLI(t, nil, input)

	if code != 1 || !strings.Contains(stderr, "Terlalu banyak baris") {
		t.Fatalf("CR-separated lines bypassed the REPL line cap: code=%d stderr=%q", code, stderr)
	}
}

func TestReplSourceRetentionLimit(t *testing.T) {
	var input strings.Builder
	input.WriteString("fungsi f() {\n  kembalikan [1][5]\n}\n")

	for index := 0; index < 9; index++ {
		input.WriteString("//")
		input.WriteString(strings.Repeat("x", 950_000))
		input.WriteString("\n")
	}

	input.WriteString("print(f())\nkeluar\n")
	code, _, stderr := runCLI(t, nil, input.String())

	if code != 1 || !strings.Contains(stderr, "baris 2") {
		t.Fatalf("unexpected source-retention result: code=%d stderr=%q", code, strings.TrimSpace(stderr))
	}

	if strings.Contains(stderr, "kembalikan [1][5]") {
		t.Fatalf("old source was retained past the 8 MB cap: %q", strings.TrimSpace(stderr))
	}
}

func TestReplSessionWorkLimit(t *testing.T) {
	var input strings.Builder

	for index := 0; index < 5000; index++ {
		input.WriteString("simpan v")
		input.WriteString(strconv.Itoa(index))
		input.WriteString(" = 1 ")
	}

	input.WriteString("\n")

	for index := 0; index < maxReplWork/5000+2; index++ {
		input.WriteString("//\n")
	}

	input.WriteString("keluar\n")
	code, _, stderr := runCLI(t, nil, input.String())

	if code != 1 || !strings.Contains(stderr, "Batas kerja sesi REPL") {
		t.Fatalf("session work limit was not enforced: code=%d stderr=%q", code, strings.TrimSpace(stderr))
	}
}

func TestReplReadError(t *testing.T) {
	reader := &failingReader{data: []byte("print(1)"), err: errors.New("disk input rusak")}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run(nil, reader, &stdout, &stderr)

	if code != 1 || !strings.Contains(stderr.String(), "Input tidak dapat dibaca") {
		t.Fatalf("stdin read error was treated as EOF: code=%d stderr=%q", code, stderr.String())
	}

	if strings.Contains(stdout.String(), "1\n") {
		t.Fatalf("truncated input was executed: stdout=%q", stdout.String())
	}
}

type failingReader struct {
	data []byte
	err  error
}

func (r *failingReader) Read(buffer []byte) (int, error) {
	if len(r.data) > 0 {
		written := copy(buffer, r.data)
		r.data = r.data[written:]
		return written, nil
	}

	return 0, r.err
}

type countingFailingReader struct {
	reads int
}

func (r *countingFailingReader) Read([]byte) (int, error) {
	r.reads++
	return 0, errors.New("read failure")
}

func TestReadLineReadErrorFailFast(t *testing.T) {
	reader := &countingFailingReader{}
	stream := newStdio(reader, io.Discard)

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

func TestReplBufferLimit(t *testing.T) {
	input := strings.Repeat("("+strings.Repeat("x", maxReplBufferBytes/2)+string(rune(10)), 2)
	code, _, stderr := runCLI(t, nil, input)

	if code != 1 || !strings.Contains(stderr, "Buffer REPL terlalu besar") {
		t.Fatalf("unexpected buffer-limit result: code=%d stderr=%q", code, stderr)
	}
}

func TestOutputWriteErrorStopsFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "output.basa")

	if err := os.WriteFile(path, []byte("print(\"a\")\nprint(\"b\")\nprint(\"c\")\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	writer := &limitedWriter{limit: 1}
	var stderr bytes.Buffer
	code := run([]string{path}, strings.NewReader(""), writer, &stderr)

	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}

	if writer.buffer.String() != "a\n" {
		t.Fatalf("expected execution to stop after the failed write, got %q", writer.buffer.String())
	}

	if !strings.Contains(stderr.String(), "Keluaran tidak dapat ditulis") {
		t.Fatalf("expected an output error, got %q", stderr.String())
	}
}

func TestOutputShortWriteStopsFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "output.basa")

	if err := os.WriteFile(path, []byte(`print("abc")`), 0o600); err != nil {
		t.Fatal(err)
	}

	var stderr bytes.Buffer
	code := run([]string{path}, strings.NewReader(""), shortWriter{}, &stderr)

	if code != 1 || !strings.Contains(stderr.String(), "Keluaran tidak dapat ditulis") {
		t.Fatalf("unexpected short-write result: code=%d stderr=%q", code, stderr.String())
	}
}

func TestDevFullWriteError(t *testing.T) {
	device, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)

	if err != nil {
		t.Skip("/dev/full is not available on this platform")
	}

	defer func() {
		_ = device.Close()
	}()

	directory := t.TempDir()
	path := filepath.Join(directory, "output.basa")

	if err := os.WriteFile(path, []byte(`print("hilang")`), 0o600); err != nil {
		t.Fatal(err)
	}

	var stderr bytes.Buffer
	code := run([]string{path}, strings.NewReader(""), device, &stderr)

	if code != 1 || !strings.Contains(stderr.String(), "Keluaran tidak dapat ditulis") {
		t.Fatalf("unexpected /dev/full result: code=%d stderr=%q", code, stderr.String())
	}
}

func TestHelpWriteError(t *testing.T) {
	writer := &limitedWriter{}
	var stderr bytes.Buffer
	code := run([]string{"--bantuan"}, strings.NewReader(""), writer, &stderr)

	if code != 1 || !strings.Contains(stderr.String(), "Keluaran tidak dapat ditulis") {
		t.Fatalf("unexpected help write-error result: code=%d stderr=%q", code, stderr.String())
	}
}

func TestVersionWriteError(t *testing.T) {
	writer := &limitedWriter{}
	var stderr bytes.Buffer
	code := run([]string{"--versi"}, strings.NewReader(""), writer, &stderr)

	if code != 1 || !strings.Contains(stderr.String(), "Keluaran tidak dapat ditulis") {
		t.Fatalf("unexpected version write-error result: code=%d stderr=%q", code, stderr.String())
	}
}

func TestVersionAndHelpShortWrite(t *testing.T) {
	for _, argument := range []string{"--versi", "--bantuan"} {
		var stderr bytes.Buffer
		code := run([]string{argument}, strings.NewReader(""), shortWriter{}, &stderr)

		if code != 1 || !strings.Contains(stderr.String(), "Keluaran tidak dapat ditulis") {
			t.Fatalf("%s short-write result: code=%d stderr=%q", argument, code, stderr.String())
		}
	}
}

func TestReplWriteError(t *testing.T) {
	writer := &limitedWriter{}
	var stderr bytes.Buffer
	code := run(nil, strings.NewReader("print(1)\n"), writer, &stderr)

	if code != 1 || !strings.Contains(stderr.String(), "Keluaran tidak dapat ditulis") {
		t.Fatalf("unexpected REPL write-error result: code=%d stderr=%q", code, stderr.String())
	}
}

func TestReplUnterminatedString(t *testing.T) {
	code, _, stderr := runCLI(t, nil, "simpan s = \"abc\nkeluar\n")

	if code != 1 || !strings.Contains(stderr, "String tidak boleh berisi baris baru") {
		t.Fatalf("unexpected unterminated-string result: code=%d stderr=%q", code, stderr)
	}

	if strings.Contains(stderr, "Input tidak lengkap") {
		t.Fatalf("unterminated string was treated as incomplete input: %q", stderr)
	}
}

func TestReplBlockContinuation(t *testing.T) {
	code, stdout, stderr := runCLI(t, nil,
		"jika benar {\n  print(\"ok\")\n}\nkeluar\n")

	if code != 0 || !strings.Contains(stdout, "ok\n") || stderr != "" {
		t.Fatalf("unexpected block-continuation result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestReplGlobalTypeChangeInOneEntry(t *testing.T) {
	code, stdout, stderr := runCLI(t, nil,
		"simpan x: number = 1\nfungsi f() { kembalikan x + 1 } print(f()) simpan x: string = \"s\"\nkeluar\n")

	if code != 0 || !strings.Contains(stdout, "2\n") || stderr != "" {
		t.Fatalf("unexpected global type-change result: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestReplFunctionDefinitionDiagnostic(t *testing.T) {
	code, _, stderr := runCLI(t, nil,
		"fungsi f() {\n  kembalikan [1][5]\n}\nprint(\n  f())\nkeluar\n")

	if code != 1 || !strings.Contains(stderr, "kembalikan [1][5]") || !strings.Contains(stderr, "baris 2") {
		t.Fatalf("unexpected function diagnostic: code=%d stderr=%q", code, stderr)
	}

	if strings.Contains(stderr, "  f())") {
		t.Fatalf("diagnostic used the call-site source instead of the definition: %q", stderr)
	}
}

func TestReplBOMDiagnostic(t *testing.T) {
	input := string(rune(0xFEFF)) + "tampilkan (Halo, {nama})\nkeluar\n"
	code, _, stderr := runCLI(t, nil, input)

	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}

	if !strings.Contains(stderr, `Teks "Halo, {nama}"`) || !strings.Contains(stderr, `tampilkan ("Halo, {nama}")`) {
		t.Fatalf("BOM shifted the diagnostic or correction: %q", stderr)
	}

	if strings.Contains(stderr, "\\ufeff") {
		t.Fatalf("diagnostic still contains a BOM escape: %q", stderr)
	}
}

func TestReadLineBoundaries(t *testing.T) {
	for name, suffix := range map[string]string{
		"eof":  "",
		"lf":   "\n",
		"crlf": "\r\n",
	} {
		t.Run(name, func(t *testing.T) {
			stream := newStdio(strings.NewReader(strings.Repeat("a", maxLineBytes)+suffix), io.Discard)
			line, ok := stream.ReadLine()

			if !ok || len(line) != maxLineBytes {
				t.Fatalf("exact-limit line was not accepted: len=%d ok=%v", len(line), ok)
			}
		})
	}

	stream := newStdio(strings.NewReader(strings.Repeat("a", maxLineBytes+1)+"\n"), io.Discard)
	line, ok := stream.ReadLine()

	if !ok || len(line) <= maxLineBytes {
		t.Fatalf("over-limit line was not rejected: len=%d ok=%v", len(line), ok)
	}
}

func TestWriteInternalErrorSanitizes(t *testing.T) {
	var buffer bytes.Buffer
	writeInternalError(&buffer, "panic \x1b[31m")

	if strings.ContainsRune(buffer.String(), '\x1b') {
		t.Fatalf("internal error contains a raw escape character: %q", buffer.String())
	}

	if !strings.Contains(buffer.String(), "Kesalahan internal") {
		t.Fatalf("internal error format is missing: %q", buffer.String())
	}
}

func TestReadLineCRLF(t *testing.T) {
	stream := newStdio(strings.NewReader("Bray"+string(rune(13))+string(rune(10))), io.Discard)
	line, ok := stream.ReadLine()

	if !ok || line != "Bray" {
		t.Fatalf("unexpected CRLF result: line=%q ok=%v", line, ok)
	}
}
