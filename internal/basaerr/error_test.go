package basaerr

import (
	"strings"
	"testing"
)

func TestNewProvidesSuggestion(t *testing.T) {
	error := New(Runtime, "sesuatu salah", 1, 2, "", "")

	if error.Suggestion == "" {
		t.Fatal("New did not provide a default suggestion")
	}
}

func TestFormatIncludesFiveParts(t *testing.T) {
	source := "print(x)\n"
	error := New(Semantic, `Variabel "x" belum dideklarasikan.`, 1, 7,
		"Deklarasikan variabel terlebih dahulu.", "main.basa")
	formatted := Format(error, source)

	required := []string{
		"Kesalahan semantik",
		"main.basa",
		"baris 1",
		"kolom 7",
		"print(x)",
		"^",
		`Variabel "x" belum dideklarasikan.`,
		"Saran:",
	}

	for _, part := range required {
		if !strings.Contains(formatted, part) {
			t.Fatalf("formatted output missing %q:\n%s", part, formatted)
		}
	}
}

func TestFormatSanitizesControlCharacters(t *testing.T) {
	source := "print(1)\x1b]0;PWNED\x07\n"
	error := New(Syntax, "karakter \x00 tidak dikenal", 1, 9, "", "")
	formatted := Format(error, source)

	if strings.ContainsRune(formatted, '\x1b') || strings.ContainsRune(formatted, '\x07') || strings.ContainsRune(formatted, '\x00') {
		t.Fatalf("formatted output contains raw control characters: %q", formatted)
	}

	if !strings.Contains(formatted, `\x1b`) {
		t.Fatalf("formatted output did not escape the escape character: %q", formatted)
	}
}

func TestFormatTruncatesLongLines(t *testing.T) {
	source := strings.Repeat("a", 400) + "\n"
	error := New(Runtime, "kesalahan", 1, 10, "perbaiki", "")
	formatted := Format(error, source)

	if !strings.Contains(formatted, "...") {
		t.Fatalf("formatted output did not truncate the long line: %q", formatted)
	}

	if strings.Contains(formatted, strings.Repeat("a", maxDisplayLine+1)) {
		t.Fatalf("formatted output was not truncated to %d source characters", maxDisplayLine)
	}
}

func TestFormatSanitizesBidiControls(t *testing.T) {
	bidi := string(rune(0x202E))
	source := "print(" + bidi + ")"
	error := New(Syntax, "karakter "+bidi+" tidak dikenal", 1, 7, "", "")
	formatted := Format(error, source)

	if strings.ContainsRune(formatted, rune(0x202E)) {
		t.Fatalf("formatted output contains a raw bidi control: %q", formatted)
	}

	if !strings.Contains(formatted, string(rune(92))+"u202e") {
		t.Fatalf("formatted output did not escape the bidi control: %q", formatted)
	}
}

func TestFormatTruncatesLongMessage(t *testing.T) {
	error := New(Runtime, strings.Repeat("m", 600), 1, 1, "", "")
	formatted := Format(error, "x")

	if strings.Contains(formatted, strings.Repeat("m", 501)) {
		t.Fatal("formatted output did not truncate the long message")
	}
}

func TestFormatCaretAccountsForEscapedTabs(t *testing.T) {
	source := "\ttampilkan(tidakAda)"
	error := New(Semantic, "tidak ditemukan", 1, 12, "perbaiki", "")
	formatted := Format(error, source)
	expected := "    " + strings.Repeat(" ", 12) + "^"

	if !strings.Contains(formatted, expected) {
		t.Fatalf("caret did not account for escaped tab width:\n%s", formatted)
	}
}

func TestFormatLongLineWithoutSpanUsesSingleCaret(t *testing.T) {
	source := "tampilkan(tidakAda) // " + strings.Repeat("a", 400)
	error := New(Semantic, "tidak ditemukan", 1, 11, "perbaiki", "")
	formatted := Format(error, source)
	lines := strings.Split(formatted, "\n")

	for _, line := range lines {
		if strings.Contains(line, "^") {
			if strings.Contains(line, "~") {
				t.Fatalf("span marker was invented for a no-span error:\n%s", formatted)
			}

			if !strings.HasSuffix(line, "^") {
				t.Fatalf("unexpected caret line: %q", line)
			}

			return
		}
	}

	t.Fatalf("formatted output has no caret:\n%s", formatted)
}

func TestFormatCaretPastEndOfLine(t *testing.T) {
	error := New(Syntax, "tidak lengkap", 1, 8, "perbaiki", "")
	formatted := Format(error, "print(1")
	expected := "    " + strings.Repeat(" ", 7) + "^"

	if !strings.Contains(formatted, expected) {
		t.Fatalf("past-end caret did not match the reported column:\n%s", formatted)
	}
}

func TestFormatEmptyTrailingLineShowsCaret(t *testing.T) {
	error := New(Syntax, "Blok tidak ditutup.", 2, 1, "Tambahkan }.", "")
	formatted := Format(error, "fungsi f() {\n")

	if !strings.Contains(formatted, "    \n    ^") {
		t.Fatalf("empty source line was omitted from the diagnostic:\n%s", formatted)
	}
}

func TestFormatCorrectionExpandsTabs(t *testing.T) {
	error := New(Syntax, "pesan", 1, 1, "perbaiki", "").
		WithCorrection("\ttampilkan (Halo)")
	formatted := Format(error, "\ttampilkan (Halo)")

	if strings.Contains(formatted, `\tampilkan`) {
		t.Fatalf("correction contains a non-copyable escaped tab:\n%s", formatted)
	}

	if !strings.Contains(formatted, "    tampilkan (Halo)") {
		t.Fatalf("correction did not expand the tab:\n%s", formatted)
	}
}

func TestFormatStripsLeadingBOM(t *testing.T) {
	source := string(rune(0xFEFF)) + "print(x)"
	error := New(Semantic, "tidak ditemukan", 1, 7, "perbaiki", "")
	formatted := Format(error, source)

	if strings.Contains(formatted, `\ufeff`) {
		t.Fatalf("BOM was not removed from the display line:\n%s", formatted)
	}

	if !strings.Contains(formatted, "print(x)") {
		t.Fatalf("display line is missing:\n%s", formatted)
	}
}

func TestFormatSpanHintAndCorrection(t *testing.T) {
	source := `tampilkan (Halo, {nama})`
	error := New(Syntax, "pesan", 1, 12, "saran", "").
		WithSpan(23).
		WithHint("interpolasi hanya di dalam string").
		WithCorrection(`tampilkan ("Halo, {nama}")`)
	formatted := Format(error, source)

	required := []string{
		"^~",
		"Maksud Anda:",
		`tampilkan ("Halo, {nama}")`,
		"Petunjuk:",
		"interpolasi hanya di dalam string",
	}

	for _, part := range required {
		if !strings.Contains(formatted, part) {
			t.Fatalf("formatted output is missing %q:"+string(rune(10))+"%s", part, formatted)
		}
	}
}
