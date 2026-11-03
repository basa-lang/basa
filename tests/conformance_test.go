package tests

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/basa-lang/basa/internal/basaerr"
	"github.com/basa-lang/basa/internal/checker"
	"github.com/basa-lang/basa/internal/interpreter"
	"github.com/basa-lang/basa/internal/lexer"
	"github.com/basa-lang/basa/internal/parser"
)

type testIO struct {
	output strings.Builder
	lines  []string
	index  int
}

func (stream *testIO) Write(text string) {
	stream.output.WriteString(text)
}

func (stream *testIO) ReadLine() (string, bool) {
	if stream.index >= len(stream.lines) {
		return "", false
	}

	line := stream.lines[stream.index]
	stream.index++
	return line, true
}

func runSource(source string, input []string) (string, error) {
	stream := &testIO{lines: input}

	tokens, err := lexer.New(source, "").Tokenize()

	if err != nil {
		return stream.output.String(), err
	}

	program, err := parser.New(tokens, "", source).Parse()

	if err != nil {
		return stream.output.String(), err
	}

	if err := checker.New(program, checker.Options{}, "").Check(); err != nil {
		return stream.output.String(), err
	}

	_, err = interpreter.New(stream, "").Run(program)
	return stream.output.String(), err
}

type testCase struct {
	name          string
	source        string
	input         []string
	output        string
	errorKind     basaerr.Kind
	errorContains string
}

func TestConformance(t *testing.T) {
	cases := []testCase{
		{
			name:   "print text",
			source: `print("Hello World")`,
			output: "Hello World\n",
		},
		{
			name:   "tampilkan alias",
			source: `tampilkan("Halo")`,
			output: "Halo\n",
		},
		{
			name:   "precedence",
			source: `print(1 + 2 * 3)`,
			output: "7\n",
		},
		{
			name:   "parentheses",
			source: `print((1 + 2) * 3)`,
			output: "9\n",
		},
		{
			name:   "string concatenation",
			source: `print("a" + "b")`,
			output: "ab\n",
		},
		{
			name: "interpolation",
			source: `simpan nama = "Bray"
print("Halo {nama}")`,
			output: "Halo Bray\n",
		},
		{
			name:   "literal braces",
			source: `print("{{literal}}")`,
			output: "{literal}\n",
		},
		{
			name: "boolean display",
			source: `print(benar)
print(false)`,
			output: "benar\nsalah\n",
		},
		{
			name:   "null display",
			source: `print(null)`,
			output: "null\n",
		},
		{
			name:   "list display",
			source: `print([1, "dua", null, benar])`,
			output: "[1, \"dua\", null, benar]\n",
		},
		{
			name: "list reference",
			source: `simpan a = [1]
simpan b = a
b.tambah(2)
print(a)`,
			output: "[1, 2]\n",
		},
		{
			name: "list copy",
			source: `simpan a = [1]
simpan b = salin(a)
b.tambah(2)
print(a)
print(b)`,
			output: "[1]\n[1, 2]\n",
		},
		{
			name: "range loop",
			source: `pengulangan i 1..5 {
  print(i)
}`,
			output: "1\n2\n3\n4\n5\n",
		},
		{
			name: "descending range is empty",
			source: `pengulangan i 5..1 {
  print(i)
}
print("selesai")`,
			output: "selesai\n",
		},
		{
			name: "continue and break",
			source: `pengulangan i 1..5 {
  jika i == 2 { lanjut }
  jika i == 4 { berhenti }
  print(i)
}`,
			output: "1\n3\n",
		},
		{
			name: "while loop",
			source: `simpan i = 1
selagi i <= 3 {
  print(i)
  i = i + 1
}`,
			output: "1\n2\n3\n",
		},
		{
			name: "loop variable reassignment does not affect next iteration",
			source: `pengulangan i 1..3 {
  i = 10
  print(i)
}`,
			output: "10\n10\n10\n",
		},
		{
			name: "list iteration uses a snapshot",
			source: `simpan a = [1, 2, 3]
pengulangan x a {
  print(x)
  a.tambah(x)
}`,
			output: "1\n2\n3\n",
		},
		{
			name: "factorial",
			source: `fungsi faktorial(n: number) {
  jika n <= 1 { kembalikan 1 }
  kembalikan n * faktorial(n - 1)
}
print(faktorial(5))`,
			output: "120\n",
		},
		{
			name: "factorial beyond safe integer",
			source: `fungsi faktorial(n: number) {
  jika n <= 1 { kembalikan 1 }
  kembalikan n * faktorial(n - 1)
}
print(faktorial(22))`,
			errorKind:     basaerr.Runtime,
			errorContains: "batas bilangan bulat aman",
		},
		{
			name: "mutual recursion and hoisting",
			source: `print(genap(4))
fungsi genap(n) {
  jika n == 0 { kembalikan benar }
  kembalikan ganjil(n - 1)
}
fungsi ganjil(n) {
  jika n == 0 { kembalikan salah }
  kembalikan genap(n - 1)
}`,
			output: "benar\n",
		},
		{
			name: "global write",
			source: `simpan skor = 0
fungsi tambahSkor() {
  global skor
  skor = skor + 1
}
tambahSkor()
print(skor)`,
			output: "1\n",
		},
		{
			name: "block scope",
			source: `simpan x = 1
jika benar {
  simpan x = 2
  print(x)
}
print(x)`,
			output: "2\n1\n",
		},
		{
			name: "condition must be boolean",
			source: `jika 1 {
}`,
			errorKind:     basaerr.Semantic,
			errorContains: "Kondisi harus bertipe boolean",
		},
		{
			name:          "mixed type plus",
			source:        `print(1 + "a")`,
			errorKind:     basaerr.Semantic,
			errorContains: "Operator + tidak dapat menggabungkan",
		},
		{
			name:          "division by zero",
			source:        `print(1 / 0)`,
			errorKind:     basaerr.Runtime,
			errorContains: "Pembagian atau modulo dengan nol",
		},
		{
			name:          "null arithmetic",
			source:        `print(null + 1)`,
			errorKind:     basaerr.Semantic,
			errorContains: "tidak dapat menggabungkan null",
		},
		{
			name:          "unknown variable",
			source:        `print(x)`,
			errorKind:     basaerr.Semantic,
			errorContains: `Variabel "x" belum dideklarasikan`,
		},
		{
			name: "duplicate declaration",
			source: `simpan x = 1
simpan x = 2`,
			errorKind:     basaerr.Semantic,
			errorContains: "sudah dideklarasikan",
		},
		{
			name:          "wrong annotation",
			source:        `simpan x: number = "a"`,
			errorKind:     basaerr.Semantic,
			errorContains: "Anotasi number tidak cocok",
		},
		{
			name:          "procedure result",
			source:        `print(print("x"))`,
			errorKind:     basaerr.Runtime,
			errorContains: "tidak menghasilkan nilai",
		},
		{
			name: "global without declaration",
			source: `simpan x = 0
fungsi f() {
  x = 1
}`,
			errorKind:     basaerr.Semantic,
			errorContains: "tanpa deklarasi global",
		},
		{
			name:          "continue outside loop",
			source:        `lanjut`,
			errorKind:     basaerr.Semantic,
			errorContains: "hanya boleh dipakai di dalam pengulangan",
		},
		{
			name:          "return outside function",
			source:        `kembalikan 1`,
			errorKind:     basaerr.Semantic,
			errorContains: "hanya boleh dipakai di dalam fungsi",
		},
		{
			name:   "string index",
			source: `print("Basa"[0])`,
			output: "B\n",
		},
		{
			name: "list index out of bounds",
			source: `simpan a = [1]
print(a[2])`,
			errorKind:     basaerr.Runtime,
			errorContains: "hanya memiliki 1 elemen",
		},
		{
			name:   "negative modulo",
			source: `print(-7 % 3)`,
			output: "2\n",
		},
		{
			name:   "modulo follows divisor sign",
			source: `print(7 % -3)`,
			output: "-2\n",
		},
		{
			name:   "fractional modulo",
			source: `print(1 % 0.1)`,
			output: "0.09999999999999995\n",
		},
		{
			name:   "large modulo",
			source: `print(1e16 % 3)`,
			output: "1\n",
		},
		{
			name: "input",
			source: `simpan nama = tanya("Nama: ")
print("Halo {nama}")`,
			input:  []string{"Bray"},
			output: "Nama: Halo Bray\n",
		},
		{
			name: "numeric input retry",
			source: `simpan umur = tanyaAngka("Umur: ")
print(umur)`,
			input:  []string{"abc", "17"},
			output: "Umur: Masukan bukan angka yang sah. Silakan coba lagi.\nUmur: 17\n",
		},
		{
			name:          "input without data",
			source:        `tanya("Nama: ")`,
			errorKind:     basaerr.Runtime,
			errorContains: "Tidak ada input",
		},
		{
			name:          "print with two arguments",
			source:        `print("a", "b")`,
			errorKind:     basaerr.Semantic,
			errorContains: "membutuhkan 1 argumen",
		},
		{
			name:          "print without arguments",
			source:        `tampilkan()`,
			errorKind:     basaerr.Semantic,
			errorContains: "membutuhkan 1 argumen",
		},
		{
			name:   "trailing comma in call",
			source: `print(1,)`,
			output: "1\n",
		},
		{
			name: "trailing comma in parameters",
			source: `fungsi f(a: number,) { kembalikan a }
print(f(1))`,
			output: "1\n",
		},
		{
			name: "parameter type mismatch",
			source: `fungsi f(a: number) { }
f("s")`,
			errorKind:     basaerr.Semantic,
			errorContains: "Parameter \"a\" pada fungsi f harus number, bukan string",
		},
		{
			name: "null parameter type mismatch",
			source: `fungsi f(a: number) { }
f(null)`,
			errorKind:     basaerr.Semantic,
			errorContains: "harus number, bukan null",
		},
		{
			name: "parameter type match",
			source: `fungsi f(a: number) { print(a) }
f(7)`,
			output: "7\n",
		},
		{
			name:   "teks null",
			source: `print(teks(null))`,
			output: "null\n",
		},
		{
			name:          "equality chaining",
			source:        `print(1 == 1 == benar)`,
			errorKind:     basaerr.Syntax,
			errorContains: "tidak dapat dirangkai",
		},
		{
			name:          "tambah as function",
			source:        `tambah([1], 2)`,
			errorKind:     basaerr.Semantic,
			errorContains: "Tambah adalah method",
		},
		{
			name:          "ganti as a global call is unknown",
			source:        `ganti([1], 0, 2)`,
			errorKind:     basaerr.Semantic,
			errorContains: "tidak dikenal",
		},
		{
			name: "ganti remains a valid variable name",
			source: `simpan ganti = 5
print(ganti)`,
			output: "5\n",
		},
		{
			name: "ganti remains a valid function name",
			source: `fungsi ganti() { kembalikan 7 }
print(ganti())`,
			output: "7\n",
		},
		{
			name: "ganti remains a valid parameter name",
			source: `fungsi tampil(ganti: number) { print(ganti) }
tampil(4)`,
			output: "4\n",
		},
		{
			name: "method on non-list",
			source: `simpan x: number = 1
x.tambah(2)`,
			errorKind:     basaerr.Semantic,
			errorContains: "Method tambah hanya berlaku untuk list",
		},
		{
			name: "ganti replaces an element",
			source: `simpan a = [1, 2, 3]
a.ganti(1, 9)
print(a)`,
			output: "[1, 9, 3]\n",
		},
		{
			name: "ganti returns no value",
			source: `simpan a = [1]
print(a.ganti(0, 2))`,
			errorKind:     basaerr.Runtime,
			errorContains: "tidak menghasilkan nilai",
		},
		{
			name: "ganti method on a non-list",
			source: `simpan x: number = 1
x.ganti(0, 2)`,
			errorKind:     basaerr.Semantic,
			errorContains: "Method ganti hanya berlaku untuk list",
		},
		{
			name: "ganti with too many arguments",
			source: `simpan a = [1]
a.ganti(0, 2, 3)`,
			errorKind:     basaerr.Semantic,
			errorContains: "membutuhkan 2 argumen",
		},
		{
			name: "ganti accepts null",
			source: `simpan a = [1]
a.ganti(0, null)
print(a)`,
			output: "[null]\n",
		},
		{
			name: "ganti accepts a nested list",
			source: `simpan a = [1]
simpan b = [2]
a.ganti(0, b)
print(a)`,
			output: "[[2]]\n",
		},
		{
			name: "ganti rejects a negative index",
			source: `simpan a = [1]
a.ganti(-1, 2)`,
			errorKind:     basaerr.Runtime,
			errorContains: "tidak boleh negatif",
		},
		{
			name: "ganti rejects a fractional index",
			source: `simpan a = [1]
a.ganti(0.5, 2)`,
			errorKind:     basaerr.Runtime,
			errorContains: "bilangan bulat",
		},
		{
			name: "ganti rejects an out-of-range index",
			source: `simpan a = [1]
a.ganti(1, 2)`,
			errorKind:     basaerr.Runtime,
			errorContains: "hanya memiliki 1 elemen",
		},
		{
			name: "ganti rejects an empty list",
			source: `simpan a = []
a.ganti(0, 2)`,
			errorKind:     basaerr.Runtime,
			errorContains: "Daftar kosong",
		},
		{
			name: "ganti rejects a non-number index",
			source: `simpan a = [1]
a.ganti("0", 2)`,
			errorKind:     basaerr.Semantic,
			errorContains: "Indeks ganti harus number",
		},
		{
			name: "ganti arity",
			source: `simpan a = [1]
a.ganti(0)`,
			errorKind:     basaerr.Semantic,
			errorContains: "membutuhkan 2 argumen",
		},
		{
			name: "ganti rejects self-reference",
			source: `simpan a = [1]
a.ganti(0, a)`,
			errorKind:     basaerr.Runtime,
			errorContains: "tidak boleh berisi",
		},
		{
			name: "ganti rejects a containing parent",
			source: `simpan a = [1]
simpan b = [a]
a.ganti(0, b)`,
			errorKind:     basaerr.Runtime,
			errorContains: "tidak boleh berisi",
		},
		{
			name: "ganti mutates through an alias",
			source: `simpan a = [1]
simpan b = a
a.ganti(0, 9)
print(b)`,
			output: "[9]\n",
		},
		{
			name: "ganti evaluates the value before checking bounds",
			source: `simpan a = [1]
fungsi ubah() {
  a.tambah(2)
  kembalikan 9
}
a.ganti(1, ubah())
print(a)`,
			output: "[1, 9]\n",
		},
		{
			name: "ganti checks bounds after the value grows an empty list",
			source: `simpan a = []
fungsi isi() {
  a.tambah(5)
  kembalikan 9
}
a.ganti(0, isi())
print(a)`,
			output: "[9]\n",
		},
		{
			name: "ganti evaluates arguments from left to right",
			source: `simpan a = [1]
fungsi indeks() {
  print("indeks")
  kembalikan 0
}
fungsi nilai() {
  print("nilai")
  kembalikan 9
}
a.ganti(indeks(), nilai())`,
			output: "indeks\nnilai\n",
		},
		{
			name: "ganti rejects a transitive parent",
			source: `simpan a = [1]
simpan b = [a]
simpan c = [b]
a.ganti(0, c)`,
			errorKind:     basaerr.Runtime,
			errorContains: "tidak boleh berisi",
		},
		{
			name: "ganti rejects a dynamic non-list receiver",
			source: `fungsi f() { kembalikan 1 }
f().ganti(0, 2)`,
			errorKind:     basaerr.Runtime,
			errorContains: "hanya berlaku untuk list",
		},
		{
			name:   "list equality",
			source: `print([1, [2]] == [1, [2]])`,
			output: "benar\n",
		},
		{
			name: "null equality",
			source: `print(null == null)
print(null == 0)`,
			output: "benar\nsalah\n",
		},
		{
			name:   "string comparison",
			source: `print("a" < "b")`,
			output: "benar\n",
		},
		{
			name:   "cross-type equality",
			source: `print(1 == "1")`,
			output: "salah\n",
		},
		{
			name: "range as value",
			source: `simpan r = 1..3
print(r)`,
			output: "[1, 2, 3]\n",
		},
		{
			name:   "large descending range is empty",
			source: `print(1e16..1)`,
			output: "[]\n",
		},
		{
			name:   "large single-element range",
			source: `print(1e16..1e16)`,
			output: "[10000000000000000]\n",
		},
		{
			name:          "int64 upper boundary is rejected",
			source:        `print(9223372036854775808.0..9223372036854775808.0)`,
			errorKind:     basaerr.Runtime,
			errorContains: "Ujung range terlalu besar",
		},
		{
			name:   "largest representable float below int64 limit",
			source: `print(panjang(9223372036854774784.0..9223372036854774784.0))`,
			output: "1\n",
		},
		{
			name:   "int64 minimum singleton",
			source: `print(panjang(-9223372036854775808.0..-9223372036854775808.0))`,
			output: "1\n",
		},
		{
			name: "dynamic int64 overflow endpoint",
			source: `simpan x = angka("9.223372036854775808e18")
print(x..x)`,
			errorKind:     basaerr.Runtime,
			errorContains: "Ujung range terlalu besar",
		},
		{
			name:          "range size diagnostic is exact",
			source:        `pengulangan i -9007199254740991..9007199254740991 { }`,
			errorKind:     basaerr.Runtime,
			errorContains: "18014398509481983",
		},
		{
			name: "large descending range loop does not run",
			source: `pengulangan i 1e16..1 {
  print(i)
}`,
			output: "",
		},
		{
			name: "fractional range",
			source: `pengulangan i 1.5..3 {
}`,
			errorKind:     basaerr.Runtime,
			errorContains: "Ujung range harus bilangan bulat",
		},
		{
			name: "global inside block",
			source: `simpan skor = 0
fungsi f() {
  jika benar {
    global skor
  }
}`,
			errorKind:     basaerr.Semantic,
			errorContains: "Global harus berada di level atas",
		},
		{
			name: "function inside block",
			source: `jika benar {
  fungsi f() {
  }
}`,
			errorKind:     basaerr.Syntax,
			errorContains: "Fungsi hanya boleh dideklarasikan di level atas",
		},
		{
			name:          "chained comparison",
			source:        `print(0 < 1 < 2)`,
			errorKind:     basaerr.Syntax,
			errorContains: "Perbandingan tidak dapat dirangkai",
		},
		{
			name: "stray equals",
			source: `jika benar = salah {
}`,
			errorKind:     basaerr.Syntax,
			errorContains: "Operator = dipakai untuk mengisi nilai",
		},
		{
			name:          "semicolon",
			source:        `print("a");`,
			errorKind:     basaerr.Syntax,
			errorContains: "tidak memakai titik koma",
		},
		{
			name:          "unterminated string",
			source:        `print("a)`,
			errorKind:     basaerr.Syntax,
			errorContains: "String tidak ditutup",
		},
		{
			name:          "unknown escape",
			source:        `print("a\q")`,
			errorKind:     basaerr.Syntax,
			errorContains: "Escape",
		},
		{
			name:          "incomplete escape at EOF",
			source:        "print(\"abc\\",
			errorKind:     basaerr.Syntax,
			errorContains: "Escape tidak lengkap",
		},
		{
			name:          "backslash before newline in string",
			source:        "print(\"abc\\\n\")",
			errorKind:     basaerr.Syntax,
			errorContains: "baris baru setelah escape",
		},
		{
			name: "list annotation",
			source: `simpan a: list = [1]
print(a)`,
			output: "[1]\n",
		},
		{
			name:          "null annotation rejected",
			source:        `simpan x: number = null`,
			errorKind:     basaerr.Semantic,
			errorContains: "Anotasi number tidak cocok",
		},
		{
			name:   "nested list display",
			source: `print([[1], [2, "x"]])`,
			output: "[[1], [2, \"x\"]]\n",
		},
		{
			name: "unicode identifier",
			source: `simpan nama = "Basa"
print(nama)`,
			output: "Basa\n",
		},
		{
			name: "comments",
			source: `// komentar
print("ok") // akhir`,
			output: "ok\n",
		},
		{
			name:   "string escapes",
			source: `print("a\tb\nc")`,
			output: "a\tb\nc\n",
		},
		{
			name:   "escaped quote",
			source: `print("kata \"basa\"")`,
			output: "kata \"basa\"\n",
		},
		{
			name:          "huge index",
			source:        `print([1][1e300])`,
			errorKind:     basaerr.Runtime,
			errorContains: "hanya memiliki 1 elemen",
		},
		{
			name:          "numeric overflow",
			source:        `print(1e308 * 10)`,
			errorKind:     basaerr.Runtime,
			errorContains: "tidak terhingga",
		},
		{
			name:          "unsafe integer literal",
			source:        `print(9007199254740993)`,
			errorKind:     basaerr.Syntax,
			errorContains: "melebihi batas aman",
		},
		{
			name:          "unsafe integer addition",
			source:        `print(9007199254740991 + 2)`,
			errorKind:     basaerr.Runtime,
			errorContains: "batas bilangan bulat aman",
		},
		{
			name:          "unsafe integer subtraction",
			source:        `print(-9007199254740991 - 2)`,
			errorKind:     basaerr.Runtime,
			errorContains: "batas bilangan bulat aman",
		},
		{
			name:          "unsafe integer multiplication",
			source:        `print(9007199254740991 * 2)`,
			errorKind:     basaerr.Runtime,
			errorContains: "batas bilangan bulat aman",
		},
		{
			name:          "unsafe integer exponent arithmetic",
			source:        `print(1e16 + 1)`,
			errorKind:     basaerr.Runtime,
			errorContains: "batas bilangan bulat aman",
		},
		{
			name:   "safe integer boundary",
			source: `print(9007199254740991)`,
			output: "9007199254740991\n",
		},
		{
			name:   "large exponent literal remains available",
			source: `print(1e16)`,
			output: "10000000000000000\n",
		},
		{
			name:          "empty list index",
			source:        `print([][0])`,
			errorKind:     basaerr.Runtime,
			errorContains: "Daftar kosong",
		},
		{
			name:          "empty string index",
			source:        `print(""[0])`,
			errorKind:     basaerr.Runtime,
			errorContains: "String kosong",
		},
		{
			name: "self-referential list rejected",
			source: `simpan a = [1]
a.tambah(a)`,
			errorKind:     basaerr.Runtime,
			errorContains: "tidak boleh berisi",
		},
		{
			name:          "salin requires a list",
			source:        `print(salin(5))`,
			errorKind:     basaerr.Semantic,
			errorContains: "tidak berlaku untuk number",
		},
		{
			name:          "salin rejects null",
			source:        `print(salin(null))`,
			errorKind:     basaerr.Semantic,
			errorContains: "tidak berlaku untuk null",
		},
		{
			name:          "salin has static list type for plus",
			source:        `print(salin([1]) + 1)`,
			errorKind:     basaerr.Semantic,
			errorContains: "list dengan number",
		},
		{
			name:          "salin has static list type for ordering",
			source:        `print(salin([1]) < "a")`,
			errorKind:     basaerr.Semantic,
			errorContains: "list dengan string",
		},
		{
			name:          "salin has static list type for condition",
			source:        `jika salin([benar]) { }`,
			errorKind:     basaerr.Semantic,
			errorContains: "Kondisi harus bertipe boolean",
		},
		{
			name:          "salin has static list type for annotation",
			source:        `simpan a: number = salin([1])`,
			errorKind:     basaerr.Semantic,
			errorContains: "Anotasi number tidak cocok",
		},
		{
			name:          "panjang rejects null statically",
			source:        `print(panjang(null))`,
			errorKind:     basaerr.Semantic,
			errorContains: "tidak berlaku untuk null",
		},
		{
			name:          "angka rejects null statically",
			source:        `print(angka(null))`,
			errorKind:     basaerr.Semantic,
			errorContains: "tidak berlaku untuk null",
		},
		{
			name:          "angka rejects unsafe integer string",
			source:        `print(angka("9007199254740993"))`,
			errorKind:     basaerr.Runtime,
			errorContains: "tidak dapat diubah menjadi number",
		},
		{
			name:   "angka accepts safe integer string",
			source: `print(angka("9007199254740991"))`,
			output: "9007199254740991\n",
		},
		{
			name: "dynamic null panjang",
			source: `simpan n = null
print(panjang(n))`,
			errorKind:     basaerr.Runtime,
			errorContains: "Panjang hanya berlaku",
		},
		{
			name:          "static null loop source",
			source:        `pengulangan x null { }`,
			errorKind:     basaerr.Semantic,
			errorContains: "Pengulangan membutuhkan list, bukan null",
		},
		{
			name:          "deep unary chain",
			source:        "print(" + strings.Repeat("-", 1000) + "1)",
			errorKind:     basaerr.Syntax,
			errorContains: "Terlalu banyak operator unary",
		},
		{
			name:          "deep binary chain",
			source:        "print(" + strings.Repeat("1+", 599) + "1)",
			errorKind:     basaerr.Syntax,
			errorContains: "Struktur kode terlalu dalam",
		},
		{
			name:          "deep parentheses",
			source:        "print(" + strings.Repeat("(", 520) + "1" + strings.Repeat(")", 520) + ")",
			errorKind:     basaerr.Syntax,
			errorContains: "Struktur kode terlalu dalam",
		},
		{
			name: "top-level forward reference",
			source: `print(x)
simpan x = 1`,
			errorKind:     basaerr.Semantic,
			errorContains: `Variabel "x" belum dideklarasikan`,
		},
		{
			name:          "self reference",
			source:        `simpan x = x`,
			errorKind:     basaerr.Semantic,
			errorContains: `Variabel "x" belum dideklarasikan`,
		},
		{
			name:          "parameter collides with function",
			source:        `fungsi f(f: number) { kembalikan f }`,
			errorKind:     basaerr.Semantic,
			errorContains: "memakai nama fungsi",
		},
		{
			name: "loop variable collides with function",
			source: `fungsi f() { kembalikan 1 }
pengulangan f 1..2 { print(f) }`,
			errorKind:     basaerr.Semantic,
			errorContains: "sudah dipakai sebagai fungsi",
		},
		{
			name:          "reserved variable name",
			source:        `simpan angka = 1`,
			errorKind:     basaerr.Semantic,
			errorContains: "nama bawaan",
		},
		{
			name:          "reserved method variable name",
			source:        `simpan tambah = 1`,
			errorKind:     basaerr.Semantic,
			errorContains: "nama method bawaan",
		},
		{
			name:          "reserved method parameter name",
			source:        `fungsi f(tambah: number) { }`,
			errorKind:     basaerr.Semantic,
			errorContains: "nama method bawaan",
		},
		{
			name:          "reserved function name",
			source:        `fungsi panjang() { }`,
			errorKind:     basaerr.Semantic,
			errorContains: "nama bawaan",
		},
		{
			name:          "reserved parameter name",
			source:        `fungsi f(print: number) { }`,
			errorKind:     basaerr.Semantic,
			errorContains: "nama bawaan",
		},
		{
			name:          "reserved loop variable",
			source:        `pengulangan print 1..2 { }`,
			errorKind:     basaerr.Semantic,
			errorContains: "nama bawaan",
		},
		{
			name: "dynamic null arithmetic",
			source: `simpan n = null
print(n + 1)`,
			errorKind:     basaerr.Runtime,
			errorContains: "tidak dapat menggabungkan null",
		},
		{
			name: "known null with unknown operand is semantic",
			source: `simpan n = 1
fungsi g() { kembalikan null + n }
print("ok")`,
			errorKind:     basaerr.Semantic,
			errorContains: "null dengan operand yang tipenya belum diketahui",
		},
		{
			name: "known list ordering with unknown operand is semantic",
			source: `simpan n = 1
print([1] < n)`,
			errorKind:     basaerr.Semantic,
			errorContains: "list dengan operand yang tipenya belum diketahui",
		},
		{
			name: "known boolean plus unknown operand is semantic",
			source: `simpan n = 1
print(benar + n)`,
			errorKind:     basaerr.Semantic,
			errorContains: "boolean dengan operand yang tipenya belum diketahui",
		},
		{
			name: "index assignment not supported",
			source: `simpan a = [1]
a[0] = 2`,
			errorKind:     basaerr.Syntax,
			errorContains: "P10",
		},
		{
			name: "method result assignment not supported",
			source: `simpan a = [1]
a.tambah(2) = 3`,
			errorKind:     basaerr.Syntax,
			errorContains: "Hasil method",
		},
		{
			name:          "unquoted text argument",
			source:        `tampilkan (Halo, {nama})`,
			errorKind:     basaerr.Syntax,
			errorContains: "tidak diapit",
		},
		{
			name:          "hex literal not supported",
			source:        `print(0x10)`,
			errorKind:     basaerr.Syntax,
			errorContains: "belum didukung",
		},
		{
			name: "null inside list",
			source: `simpan a = []
a.tambah(null)
print(a)`,
			output: "[null]\n",
		},
		{
			name: "short circuit",
			source: `fungsi efek() {
  print("x")
  kembalikan benar
}
jika salah dan efek() {
}
print("selesai")`,
			output: "selesai\n",
		},
		{
			name:   "bom is ignored",
			source: string(rune(0xFEFF)) + `print("ok")`,
			output: "ok\n",
		},
		{
			name:          "invalid utf-8 rejected",
			source:        "print(\"a" + string([]byte{0xff}) + "b\")",
			errorKind:     basaerr.Syntax,
			errorContains: "bukan UTF-8",
		},
		{
			name:   "crlf source",
			source: "print(\"ok\")\r\nprint(\"lagi\")",
			output: "ok\nlagi\n",
		},
		{
			name: "unicode identifier",
			source: `simpan ñ = 5
print(ñ)`,
			output: "5\n",
		},
		{
			name: "unicode string index",
			source: `print("é"[0])
print(panjang("é"))`,
			output: "é\n1\n",
		},
		{
			name: "lazy large range",
			source: `pengulangan i 1..1000000 {
  jika i == 1000000 { print("selesai") }
}`,
			output: "selesai" + string(rune(10)),
		},
		{
			name:          "materialized range limit",
			source:        `simpan r = 1..1000001`,
			errorKind:     basaerr.Runtime,
			errorContains: "Range terlalu besar",
		},
		{
			name:          "range size limit",
			source:        `pengulangan i 1..10000001 { }`,
			errorKind:     basaerr.Runtime,
			errorContains: "Range terlalu besar",
		},
		{
			name: "combined expression and recursion depth",
			source: `fungsi f(n: number) {
  jika n == 0 { kembalikan 0 }
  kembalikan ` + strings.Repeat("1 + (", 200) + "f(n - 1)" + strings.Repeat(")", 200) + `
}
print(f(999))`,
			errorKind:     basaerr.Runtime,
			errorContains: "Kedalaman evaluasi atau blok terlalu dalam",
		},
		{
			name: "recursion depth limit",
			source: `fungsi turun(n: number) {
  jika n == 0 { kembalikan 0 }
  kembalikan turun(n - 1)
}
print(turun(2000))`,
			errorKind:     basaerr.Runtime,
			errorContains: "Rekursi terlalu dalam",
		},
		{
			name:   "keyword literal expression statement",
			source: `benar`,
			output: "",
		},
		{
			name:   "null expression statement",
			source: `null`,
			output: "",
		},
		{
			name:   "unary expression statement",
			source: `tidak benar`,
			output: "",
		},
		{
			name: "string growth limit",
			source: `simpan s = "x"
pengulangan i 1..30 { s = s + s }`,
			errorKind:     basaerr.Runtime,
			errorContains: "String terlalu panjang",
		},
		{
			name:          "token limit",
			source:        strings.Repeat("1+", 100001) + "1",
			errorKind:     basaerr.Syntax,
			errorContains: "terlalu kompleks",
		},
		{
			name: "invalid input utf-8",
			source: `simpan s = tanya("x: ")
print(s)`,
			input:         []string{string([]byte{0xff})},
			errorKind:     basaerr.Runtime,
			errorContains: "UTF-8",
		},
		{
			name: "global shadow inside block",
			source: `simpan x = 0
fungsi f() {
  global x
  jika benar {
    simpan x = 2
  }
}
f()
print(x)`,
			output: "0" + string(rune(10)),
		},
		{
			name: "readme example",
			source: `fungsi faktorial(n: number) {
  jika n <= 1 {
    kembalikan 1
  }
  kembalikan n * faktorial(n - 1)
}

simpan nama: string = "Bray"
simpan nilai = [80, 75, 90]

nilai.tambah(100)

simpan total = panjang(nilai)
simpan fakt = faktorial(5)
print("Halo, {nama}")
print("Jumlah nilai: {total}")
print("Faktorial 5: {fakt}")`,
			output: `Halo, Bray
Jumlah nilai: 4
Faktorial 5: 120
`,
		},
		{
			name: "deep list copy rejected",
			source: `simpan akar = []
simpan sekarang = akar
pengulangan i 1..1100 {
  simpan baru = []
  sekarang.tambah(baru)
  sekarang = baru
}
print(salin(akar))`,
			errorKind:     basaerr.Runtime,
			errorContains: "terlalu dalam untuk disalin",
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			output, err := runSource(test.source, test.input)

			if test.errorKind != "" {
				if err == nil {
					t.Fatalf("expected %s error, but the program succeeded", test.errorKind)
				}

				var basaError *basaerr.Error

				if !errors.As(err, &basaError) {
					t.Fatalf("expected Basa error, got %v", err)
				}

				if basaError.Kind != test.errorKind {
					t.Fatalf("expected kind %s, got %s: %s", test.errorKind, basaError.Kind, basaError.Message)
				}

				if !strings.Contains(basaError.Message, test.errorContains) {
					t.Fatalf("expected message containing %q, got %q", test.errorContains, basaError.Message)
				}

				if basaError.Suggestion == "" {
					t.Fatalf("expected an actionable suggestion for %s error", test.errorKind)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if output != test.output {
				t.Fatalf("output mismatch\nexpected: %q\nactual:   %q", test.output, output)
			}
		})
	}
}

func TestGantiEvaluatesValueBeforeBoundsError(t *testing.T) {
	output, err := runSource(`simpan a = [1]
fungsi nilai() {
  print("nilai")
  kembalikan 9
}
a.ganti(1, nilai())`, nil)

	if err == nil {
		t.Fatal("expected an out-of-range error")
	}

	var basaError *basaerr.Error
	if !errors.As(err, &basaError) || basaError.Kind != basaerr.Runtime {
		t.Fatalf("unexpected error: %v", err)
	}

	if output != "nilai\n" {
		t.Fatalf("value argument did not run before the bounds error: %q", output)
	}
}

func TestListDisplayDepthMarker(t *testing.T) {
	source := `simpan akar = []
simpan sekarang = akar
pengulangan i 1..1001 {
  simpan baru = []
  sekarang.tambah(baru)
  sekarang = baru
}
print(akar)`

	output, err := runSource(source, nil)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(output, "[...]") {
		t.Fatalf("deep list display did not include the depth marker: %q", output[:min(80, len(output))])
	}
}

func TestDisplayPreservesLargeStrings(t *testing.T) {
	const size = 2_097_152
	text := strings.Repeat("a", size)
	source := `simpan s = "` + text + `"
simpan hasilTeks = teks(s)
simpan hasilInterpolasi = "{s}"
print(hasilTeks == s)
print(hasilInterpolasi == s)
print(panjang(hasilTeks))
print(panjang(hasilInterpolasi))
tampilkan(s)`

	output, err := runSource(source, nil)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	const prefix = "benar\nbenar\n2097152\n2097152\n"

	if !strings.HasPrefix(output, prefix) {
		t.Fatalf("unexpected prefix: got %d bytes starting with %q", len(output), firstBytes(output, 80))
	}

	written := output[len(prefix):]

	if len(written) != size+1 {
		t.Fatalf("tampilkan wrote %d bytes, want %d", len(written), size+1)
	}

	if written[:size] != text || written[size] != '\n' {
		t.Fatal("tampilkan did not write the complete string")
	}
}

func TestNestedBlockDepthGuard(t *testing.T) {
	const depth = 400
	var builder strings.Builder

	builder.WriteString("fungsi f(n: number) {\n")
	builder.WriteString("  jika n == 0 { kembalikan 0 }\n")

	for index := 0; index < depth; index++ {
		builder.WriteString("jika benar {\n")
	}

	builder.WriteString("kembalikan f(n - 1)\n")

	for index := 0; index < depth; index++ {
		builder.WriteString("}\n")
	}

	builder.WriteString("}\nprint(f(999))")

	_, err := runSource(builder.String(), nil)

	if err == nil {
		t.Fatal("expected a depth error")
	}

	var basaError *basaerr.Error

	if !errors.As(err, &basaError) {
		t.Fatalf("expected a Basa error, got %v", err)
	}

	if basaError.Kind != basaerr.Runtime {
		t.Fatalf("expected a runtime error, got %s: %s", basaError.Kind, basaError.Message)
	}

	if !strings.Contains(basaError.Message, "Kedalaman evaluasi atau blok terlalu dalam") {
		t.Fatalf("unexpected message: %q", basaError.Message)
	}

	if basaError.Suggestion == "" {
		t.Fatal("expected an actionable suggestion")
	}
}

func TestStepLimit(t *testing.T) {
	run := func(penafsir *interpreter.Interpreter, source string) error {
		tokens, err := lexer.New(source, "").Tokenize()

		if err != nil {
			return err
		}

		program, err := parser.New(tokens, "", source).Parse()

		if err != nil {
			return err
		}

		if err := checker.New(program, checker.Options{}, "").Check(); err != nil {
			return err
		}

		_, err = penafsir.Run(program)
		return err
	}

	stream := &testIO{}
	penafsir := interpreter.New(stream, "")
	penafsir.SetStepLimit(50)

	err := run(penafsir, `selagi benar { }`)

	if err == nil {
		t.Fatal("expected a step-limit error")
	}

	var basaError *basaerr.Error

	if !errors.As(err, &basaError) {
		t.Fatalf("expected a Basa error, got %v", err)
	}

	if basaError.Kind != basaerr.Runtime || !strings.Contains(basaError.Message, "Batas langkah eksekusi") {
		t.Fatalf("unexpected step-limit error: %s: %s", basaError.Kind, basaError.Message)
	}

	if err := run(penafsir, `print("ok")`); err != nil {
		t.Fatalf("step budget did not reset for the next Run: %v", err)
	}

	if stream.output.String() != "ok\n" {
		t.Fatalf("unexpected output after step reset: %q", stream.output.String())
	}

	retryStream := &testIO{lines: []string{"a", "b", "c", "d", "e", "f", "g", "h"}}
	retry := interpreter.New(retryStream, "")
	retry.SetStepLimit(5)

	if err := run(retry, `tanyaAngka("? ")`); err == nil || !strings.Contains(err.Error(), "Batas langkah eksekusi") {
		t.Fatalf("tanyaAngka retry loop ignored the step limit: %v", err)
	}
}

type readErrorIO struct {
	line string
	err  error
}

func (*readErrorIO) Write(string) {}

func (stream *readErrorIO) ReadLine() (string, bool) {
	return stream.line, true
}

func (stream *readErrorIO) ReadError() error {
	return stream.err
}

func TestTanyaInputLimit(t *testing.T) {
	_, err := runSource(`simpan s = tanya("")`, []string{strings.Repeat("x", (1<<20)+1)})

	if err == nil {
		t.Fatal("expected an input-limit error")
	}

	var basaError *basaerr.Error

	if !errors.As(err, &basaError) || basaError.Kind != basaerr.Runtime ||
		!strings.Contains(basaError.Message, "Input terlalu panjang") {
		t.Fatalf("unexpected tanya limit error: %v", err)
	}
}

func TestTanyaReadError(t *testing.T) {
	source := `simpan s = tanya("Nama: ")
print(s)`
	tokens, err := lexer.New(source, "").Tokenize()

	if err != nil {
		t.Fatal(err)
	}

	program, err := parser.New(tokens, "", source).Parse()

	if err != nil {
		t.Fatal(err)
	}

	if err := checker.New(program, checker.Options{}, "").Check(); err != nil {
		t.Fatal(err)
	}

	stream := &readErrorIO{line: "Bray", err: errors.New("disk input rusak")}
	_, err = interpreter.New(stream, "").Run(program)

	if err == nil || !strings.Contains(err.Error(), "Input tidak dapat dibaca") {
		t.Fatalf("tanya ignored the input read error: %v", err)
	}
}

func TestDeadlineExpiredAtStart(t *testing.T) {
	source := `print("tidak boleh tampil")`
	tokens, err := lexer.New(source, "").Tokenize()

	if err != nil {
		t.Fatal(err)
	}

	program, err := parser.New(tokens, "", source).Parse()

	if err != nil {
		t.Fatal(err)
	}

	if err := checker.New(program, checker.Options{}, "").Check(); err != nil {
		t.Fatal(err)
	}

	stream := &testIO{}
	penafsir := interpreter.New(stream, "")
	penafsir.SetDeadline(time.Now().Add(-time.Second))
	_, err = penafsir.Run(program)

	if err == nil || !strings.Contains(err.Error(), "Batas waktu eksekusi") {
		t.Fatalf("expired deadline did not stop Run: %v", err)
	}

	if stream.output.String() != "" {
		t.Fatalf("expired deadline executed output: %q", stream.output.String())
	}
}

func TestDeadlineStopsManyExpensiveEvals(t *testing.T) {
	var source strings.Builder
	source.WriteString("simpan s = \"x\"\n")
	source.WriteString("pengulangan i 1..23 { s = s + s }\n")
	source.WriteString("simpan a = [")

	for index := 0; index < 200; index++ {
		if index > 0 {
			source.WriteString(", ")
		}

		source.WriteString("panjang(s)")
	}

	source.WriteString("]\n")
	tokens, err := lexer.New(source.String(), "").Tokenize()

	if err != nil {
		t.Fatal(err)
	}

	program, err := parser.New(tokens, "", source.String()).Parse()

	if err != nil {
		t.Fatal(err)
	}

	if err := checker.New(program, checker.Options{}, "").Check(); err != nil {
		t.Fatal(err)
	}

	penafsir := interpreter.New(&testIO{}, "")
	penafsir.SetDeadline(time.Now().Add(100 * time.Millisecond))
	start := time.Now()
	_, err = penafsir.Run(program)
	elapsed := time.Since(start)

	if err == nil || !strings.Contains(err.Error(), "Batas waktu eksekusi") {
		t.Fatalf("deadline did not stop expensive subexpressions: %v", err)
	}

	if elapsed > time.Second {
		t.Fatalf("deadline overshoot in one statement: %v", elapsed)
	}
}

func TestDeadlineStopsManyExpensiveConversions(t *testing.T) {
	var source strings.Builder
	source.WriteString("simpan z = \"0\"\n")
	source.WriteString("pengulangan i 1..20 { z = z + z }\n")
	source.WriteString("simpan s = \"1.\" + z\n")
	source.WriteString("simpan a = [")

	for index := 0; index < 200; index++ {
		if index > 0 {
			source.WriteString(", ")
		}

		source.WriteString("angka(s)")
	}

	source.WriteString("]\n")
	tokens, err := lexer.New(source.String(), "").Tokenize()

	if err != nil {
		t.Fatal(err)
	}

	program, err := parser.New(tokens, "", source.String()).Parse()

	if err != nil {
		t.Fatal(err)
	}

	if err := checker.New(program, checker.Options{}, "").Check(); err != nil {
		t.Fatal(err)
	}

	penafsir := interpreter.New(&testIO{}, "")
	penafsir.SetDeadline(time.Now().Add(100 * time.Millisecond))
	start := time.Now()
	_, err = penafsir.Run(program)
	elapsed := time.Since(start)

	if err == nil || !strings.Contains(err.Error(), "Batas waktu eksekusi") {
		t.Fatalf("deadline did not stop expensive conversions: %v", err)
	}

	if elapsed > time.Second {
		t.Fatalf("conversion deadline overshoot: %v", elapsed)
	}
}

func TestDeadlineStopsExpensiveCopy(t *testing.T) {
	source := `simpan r = 1..1000000
simpan s = salin(r)`
	tokens, err := lexer.New(source, "").Tokenize()

	if err != nil {
		t.Fatal(err)
	}

	program, err := parser.New(tokens, "", source).Parse()

	if err != nil {
		t.Fatal(err)
	}

	if err := checker.New(program, checker.Options{}, "").Check(); err != nil {
		t.Fatal(err)
	}

	penafsir := interpreter.New(&testIO{}, "")
	penafsir.SetDeadline(time.Now().Add(time.Millisecond))
	start := time.Now()
	_, err = penafsir.Run(program)
	elapsed := time.Since(start)

	if err == nil || !strings.Contains(err.Error(), "Batas waktu eksekusi") {
		t.Fatalf("deadline did not stop the expensive copy: %v", err)
	}

	if elapsed > time.Second {
		t.Fatalf("deadline check was too coarse: %v", elapsed)
	}
}

func TestLargeStringIndex(t *testing.T) {
	text := strings.Repeat("a", 1<<20) + "é"
	source := `simpan s = "` + text + `"
print(s[1048576])
print(panjang(s))`

	output, err := runSource(source, nil)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if output != "é\n1048577\n" {
		t.Fatalf("unexpected large-string index output: %q", output)
	}
}

func TestUnquotedTextCorrectionIsSafe(t *testing.T) {
	for _, source := range []string{
		`print(Halo, {nama`,
		`print(f(1, {nama}))`,
		`print(Halo[0], {nama})`,
		`print(Halo + 1, {nama})`,
		`tampilkan (Halo, {1+2})`,
		`tampilkan (Halo, {})`,
		`tampilkan (Halo, {nama}))`,
		`tampilkan (Halo, {a}})`,
		`tampilkan (Halo, {x}), 1`,
	} {
		_, err := runSource(source, nil)

		if err == nil {
			t.Fatalf("expected a syntax error for %q", source)
		}

		var basaError *basaerr.Error

		if !errors.As(err, &basaError) {
			t.Fatalf("expected a Basa error, got %v", err)
		}

		if basaError.Correction != "" {
			t.Fatalf("unsafe correction for %q: %q", source, basaError.Correction)
		}
	}
}

func TestPrintAritySuggestion(t *testing.T) {
	_, err := runSource(`tampilkan("Halo", 1)`, nil)

	if err == nil {
		t.Fatal("expected an arity error")
	}

	var basaError *basaerr.Error

	if !errors.As(err, &basaError) {
		t.Fatalf("expected a Basa error, got %v", err)
	}

	if !strings.Contains(basaError.Suggestion, "interpolasi") {
		t.Fatalf("expected an interpolation suggestion, got %q", basaError.Suggestion)
	}
}

func firstBytes(text string, limit int) string {
	if len(text) <= limit {
		return text
	}

	return text[:limit]
}

func TestErrorsDoNotLeakInput(t *testing.T) {
	_, err := runSource(`simpan sandi = tanya("Password: ")
print(sandi + 1)`, []string{"hunter2-SECRET"})

	if err == nil {
		t.Fatal("expected a runtime error")
	}

	var basaError *basaerr.Error

	if !errors.As(err, &basaError) {
		t.Fatalf("expected a Basa error, got %v", err)
	}

	if strings.Contains(basaError.Message, "hunter2") {
		t.Fatalf("error message leaked the input value: %q", basaError.Message)
	}
}

func TestREADMEExample(t *testing.T) {
	data, err := os.ReadFile("../README.md")

	if err != nil {
		t.Fatalf("read README: %v", err)
	}

	markdown := string(data)
	start := strings.Index(markdown, "```basa")

	if start < 0 {
		t.Fatal("README does not contain a basa code block")
	}

	start += len("```basa")
	body := strings.TrimPrefix(markdown[start:], string(rune(10)))
	end := strings.Index(body, "```")

	if end < 0 {
		t.Fatal("README basa code block is not closed")
	}

	output, err := runSource(body[:end], nil)

	if err != nil {
		t.Fatalf("run README example: %v", err)
	}

	expected := `Halo, Bray
Jumlah nilai: 4
Faktorial 5: 120
`

	if output != expected {
		t.Fatalf("README output mismatch"+string(rune(10))+"expected: %q"+string(rune(10))+"actual:   %q", expected, output)
	}
}

func TestUnquotedTextDiagnostic(t *testing.T) {
	source := `tampilkan (Halo, {nama})`
	_, err := runSource(source, nil)

	if err == nil {
		t.Fatal("expected a syntax error")
	}

	var basaError *basaerr.Error

	if !errors.As(err, &basaError) {
		t.Fatalf("expected a Basa error, got %v", err)
	}

	if basaError.EndColumn <= basaError.Column {
		t.Fatalf("expected a span, got column %d and end column %d", basaError.Column, basaError.EndColumn)
	}

	formatted := basaerr.Format(basaError, source)

	required := []string{
		"^~",
		"Maksud Anda:",
		`tampilkan ("Halo, {nama}")`,
		"Saran:",
		"Petunjuk:",
	}

	for _, part := range required {
		if !strings.Contains(formatted, part) {
			t.Fatalf("diagnostic is missing %q:"+string(rune(10))+"%s", part, formatted)
		}
	}
}

func TestTuringMachine(t *testing.T) {
	source, err := os.ReadFile("testdata/turing_machine.basa")

	if err != nil {
		t.Fatalf("read Turing test data: %v", err)
	}

	output, err := runSource(string(source), nil)

	if err != nil {
		t.Fatalf("run Turing machine: %v", err)
	}

	const expected = "[\"0\", \"1\", \"0\"]\n"

	if output != expected {
		t.Fatalf("output mismatch\nexpected: %q\nactual:   %q", expected, output)
	}
}

func TestExamples(t *testing.T) {
	examples := []struct {
		name     string
		path     string
		input    []string
		output   string
		contains string
	}{
		{
			name:   "hello",
			path:   "../examples/01-hello.basa",
			output: "Hello World\nHalo dari Basa\n",
		},
		{
			name:   "calculator",
			path:   "../examples/02-calculator.basa",
			input:  []string{"10", "4"},
			output: "Angka pertama: Angka kedua: Jumlah: 14\nKurang: 6\nKali: 40\nBagi: 2.5\n",
		},
		{
			name:   "guess number",
			path:   "../examples/03-guess-number.basa",
			input:  []string{"3", "9", "7"},
			output: "Tebak angka 1 sampai 10: Terlalu kecil.\nTebak angka 1 sampai 10: Terlalu besar.\nTebak angka 1 sampai 10: Benar! Percobaan: 3\n",
		},
		{
			name:     "multiplication table",
			path:     "../examples/04-multiplication-table.basa",
			contains: "5 x 5 = 25\n",
		},
		{
			name:   "functions",
			path:   "../examples/05-functions.basa",
			output: "Rata-rata: 81.66666666666667\nFaktorial 5: 120\na: [1, 2, 3]\na setelah salin: [1, 2, 3]\nc: [1, 2, 3, 4]\nNilai kosong terdeteksi\nSkor: 1\n",
		},
	}

	for _, example := range examples {
		t.Run(example.name, func(t *testing.T) {
			source, err := os.ReadFile(example.path)

			if err != nil {
				t.Fatalf("read example: %v", err)
			}

			output, err := runSource(string(source), example.input)

			if err != nil {
				t.Fatalf("run example: %v", err)
			}

			if example.output != "" && output != example.output {
				t.Fatalf("output mismatch\nexpected: %q\nactual:   %q", example.output, output)
			}

			if example.contains != "" && !strings.Contains(output, example.contains) {
				t.Fatalf("expected output containing %q, got %q", example.contains, output)
			}
		})
	}
}
