# Basa language design

| Item | Value |
|---|---|
| Language | Basa |
| Specification version | 1.1 |
| Specification status | 1.0 frozen on 2026-10-31. 1.1 adds `ganti` before the first public release. |
| File extension | `.basa` |
| Command | `basa` |
| Reference implementation | Go 1.22 or newer, tree-walking interpreter |

This document defines the language. It explains the design goals, the vocabulary, the syntax rules, the semantics, the error standard, and the resource limits. [grammar.ebnf](grammar.ebnf) defines the production syntax. This document defines the lexical rules, precedence, display forms, conventions, and meaning that the grammar cannot express. Both files are normative for syntax.

Source code and comments are English. User-facing error messages are Indonesian. This document is English.

## 1. Design goals

Basa is a bridge language (a first language that leads to another), not a self-contained system. It is not a replacement for Python, Go, or Rust. A new programmer can find the first code they open hard to read. Basa targets that reader.

Success means that a user understands programming concepts and can move to a mature language with the technical vocabulary already in hand. The model is Scratch, the visual programming language for beginners.

Basa has four goals:

1. Easy to use.
2. Easy to understand.
3. Easy to maintain.
4. Easy to hack.

The first-run goal is a working program within two minutes on an empty computer, without reading the full documentation.

Every rule must follow a standard and have a reason. No rule exists only because it was easy to implement. The language is also a foundation for future frameworks. A framework is a reusable set of libraries and conventions. The language must be stable and secure before frameworks appear.

Version 1.0 is frozen. Version 1.1 adds `ganti` without breaking a valid 1.0 program. A new feature must add behavior without breaking a valid existing program.

The grammar must fit on one page. If it does not fit, the language is too large.

## 2. Design layers

| Layer | Decision | Example |
|---|---|---|
| Symbols, operators, and blocks | Use the most common C-family conventions. Existing muscle memory continues to work. | `== != <= >= && \|\| ! + - * / % ( ) { } [ ] , : .` |
| Comments | Use `//`, as in C, C++, Java, JavaScript, Go, Rust, Swift, and Dart. | `// note` |
| Range | Use the Ruby and Rust form. The range includes both ends. | `1..5` means 1, 2, 3, 4, and 5. |
| Core vocabulary | Indonesian. This is the identity of the language. | `tampilkan`, `jika`, `pengulangan`, `fungsi` |
| Data types | English standard terms. These terms are the bridge to other languages. | `number`, `string`, `boolean`, `list` |
| Identifiers | Any language and any Unicode letters. The checker does not care about the language of a name. | `hitungTotal`, `calculateAverage`, `namaSiswa` are all valid. |

## 3. Core vocabulary

The core vocabulary is small. The table lists keywords, built-in forms, and the `print` alias. It is the full memorization load of the language.

| Form | Meaning | Common equivalent |
|---|---|---|
| `simpan x = 5` | Declares a variable. Reassignment uses `x = 6`. | `let`, assignment |
| `tampilkan(x)` / `print(x)` | Prints one value and a newline. `print` is an official alias. | `print` |
| `tanya("...")` | Reads one line of input. The result is always a string. | `input` |
| `tanyaAngka("...")` | Reads a number. It repeats until the input is valid. | `input` with parsing |
| `panjang(x)` | Returns the number of items in a list or code points in a string. | `len` |
| `nilai.tambah(x)` | Adds one item to a list in place. | `append` |
| `nilai.ganti(i, x)` | Replaces one list item in place. | indexed assignment |
| `angka(x)` / `teks(x)` | Converts a value to a number or a string. | `toNumber`, `toString` |
| `salin(x)` | Returns a deep copy of a list. | `deepcopy` |
| `global nama` | Allows a function to change a variable from an outer scope. | `global` |
| `jika ... lain jika ... lain` | Selects a branch. | `if`, `else if`, `else` |
| `pengulangan i 1..5` | Repeats over an inclusive range. | `for i in 1..5` |
| `pengulangan x daftar` | Repeats over each item in a list. | `for each` |
| `selagi kondisi` | Repeats while a condition is true. | `while` |
| `lanjut` | Skips to the next loop iteration. | `continue` |
| `berhenti` | Leaves the loop. | `break` |
| `fungsi f(a, b)` | Defines a function. | `function` |
| `kembalikan v` | Returns a value. | `return` |
| `dan`, `atau`, `tidak` | Boolean operators. | `and`, `or`, `not` |
| `benar`, `salah` | Boolean literals. | `true`, `false` |
| `null` | The empty value. It has its own type. | `null` |

## 4. Aliases

Basa accepts these aliases with the same meaning:

| Alias | Canonical form | Kind |
|---|---|---|
| `&&` | `dan` | Operator |
| `\|\|` | `atau` | Operator |
| `!` | `tidak` | Operator |
| `true` | `benar` | Literal |
| `false` | `salah` | Literal |
| `print` | `tampilkan` | Built-in |

These are the only aliases. Symbols and constants receive aliases because programmers type them automatically. `print` is the one verb alias because it is the most common command and has a universal form.

Documentation can use `print`. The Indonesian identity remains visible through `tampilkan`. No other English keyword alias exists. `if` and `else` are not aliases.

## 5. Syntax rules

- A statement ends at a closing brace or at the end of an expression. Basa has no semicolon.
- Blocks use `{` and `}`. Indentation has no meaning.
- Every call uses parentheses. This rule applies to built-ins and user functions. For example, write `tampilkan("Halo")`.
- String interpolation inserts a variable value into a string with `{name}`. Section 7.12 gives the rules.
- Basa has one number type, `number`. There is no `int` and no `float`. This rule removes a common class of errors.
- Type annotations are optional. Examples use them where they help.
- A variable must have a value when you declare it. `null` is an explicit value with its own type. It is not a default value for an uninitialized variable.
- You can declare a function only at the top level. A function without `kembalikan` is a procedure. Using the result of a procedure is a runtime error.
- `global name` is valid only inside a function. It must come before the first assignment to that name. It is required only when the function changes a variable from an outer scope.
- `=` inside a `jika` or `selagi` condition is a syntax error. The suggestion is `==`.
- A `jika` or `selagi` condition must have type `boolean`.
- An identifier can use any Unicode letter. It cannot use a reserved name.

## 6. Error message standard

All errors use formal Indonesian that follows EYD (the current spelling standard for Indonesian). The messages use "Anda", the polite form of "you". Error categories are Indonesian: `Kesalahan sintaks`, `Kesalahan semantik`, `Kesalahan runtime`, and `Kesalahan pemakaian`.

A program error with a source location has five required components:

1. Formal Indonesian according to EYD, with an Indonesian error category.
2. The location: file, line, and column when available.
3. The source line with the error.
4. A complete statement of what is wrong. It names the variable, value, or word and the actual condition.
5. A concrete repair suggestion.

A CLI usage error has no source line and no caret. It still has a category, a message, and a suggestion.

When possible, a message also includes:

- A corrected source line under `Maksud Anda:`, which means "Did you mean".
- A one-line rule reminder under `Petunjuk:`, which means "Hint".
- A caret that covers the full error range instead of one column.
- A caret position calculated against the escaped text. Tabs, control characters, and format characters do not move the caret. The terminal cell width of wide characters such as Chinese, Japanese, and Korean text or emoji depends on the terminal font. It is not part of the language contract.

Runtime error messages do not print string or list values. Syntax diagnostics can quote the source line and the offending source text. Diagnostic output replaces control characters with safe text and never includes a Go stack trace.

Example syntax error:

```text
Kesalahan sintaks pada contoh.basa, baris 1, kolom 12:
    tampilkan (Halo, {nama})
               ^~~~~~~~~~~~
Teks "Halo, {nama}" tidak diapit oleh tanda kutip ganda sehingga dibaca sebagai nama dan simbol.
Saran: Silakan apit seluruh teks dengan tanda kutip ganda agar dibaca sebagai string.
Maksud Anda:
    tampilkan ("Halo, {nama}")
Petunjuk: Interpolasi {nama} hanya berlaku di dalam string yang diapit tanda kutip.
```

Example runtime error:

```text
Kesalahan runtime pada contoh.basa, baris 2, kolom 16:
    tampilkan(nilai[10])
                   ^
Daftar hanya memiliki 3 elemen (indeks 0 sampai 2), sedangkan program meminta elemen ke-10.
Saran: Periksa kembali indeks yang digunakan.
```

## 7. Semantics

### 7.1 Scope and declarations

A block `{ }` has its own scope. A `simpan` inside a block does not leak out of the block.

Basa allows shadowing. An inner block can declare a name that exists in an outer block. The outer variable does not change.

A duplicate declaration in the same scope is an error. The suggestion is to use assignment `x = ...`.

In a REPL session or a stateful `pkg/basa` engine session, a later `simpan` can replace an earlier global, and a later `fungsi` can replace an earlier function. A file run through `basa file.basa` still reports a duplicate declaration.

The interpreter registers all top-level `fungsi` declarations before execution. A function can be called before its definition line. Mutual recursion works.

A function can read a global variable. To change it, the function must write `global name`. An assignment without that declaration is an error with a clear suggestion.

A loop variable from `pengulangan i ...` lives only inside the loop block.

```basa
simpan x = 1

jika benar {
  simpan x = 2      // block variable, not the outer x
  tampilkan(x)      // 2
}

tampilkan(x)        // 1

simpan skor = 0

fungsi tambahPoin() {
  global skor
  skor = skor + 1
}
```

### 7.2 Aliasing and mutation

A list uses reference semantics. `simpan b = a` makes `b` point to the same list as `a`. Function arguments follow the same rule.

`salin(x)` returns a full independent copy, including nested lists.

A list method changes the list in place.

A string is immutable. `nama[0]` is valid. `nama[0] = "C"` is an error.

List equality compares contents, including nested contents. The ordering operators `<`, `>`, `<=`, and `>=` on lists are errors. Only `==` and `!=` apply.

```basa
simpan a = [1]
simpan b = a

b.tambah(2)
tampilkan(a)        // [1, 2]

simpan c = salin(a)
c.tambah(3)
tampilkan(a)        // [1, 2]
```

### 7.3 Strict booleans

`jika` and `selagi` accept only a boolean. Basa has no truthiness. Truthiness is the conversion of a non-boolean value to a boolean condition.

`dan`, `atau`, and `tidak` accept only booleans and produce booleans.

Short-circuit means that the right side does not run. `dan` and `atau` must short-circuit. `dan` stops when the left side is false. `atau` stops when the left side is true.

```basa
simpan nama = "Bray"

jika panjang(nama) > 0 {    // true
  tampilkan("Halo")
}

jika nama {                  // Error: the condition must be boolean
  tampilkan("Halo")
}
```

### 7.4 Type rules

- `==` and `!=` never fail because of different types. Values of different types produce `salah` for `==` and `benar` for `!=`. Basa has no implicit conversion.
- `<`, `>`, `<=`, and `>=` accept number with number or string with string. String order compares character values. A mix of types, a list, or a boolean is an error.
- `+`, `-`, `*`, `/`, and `%` accept numbers. `+` also accepts string with string. Arithmetic on booleans, or on strings with an operator other than `+`, is an error.
- The checker rejects the operation when one operand is statically null, a list, or a boolean. The other operand can have no known type. The checker defers the decision only when the known side is a number or a string and the other side can still match.
- Division or modulo by zero is a runtime error. Modulo follows Python: the result takes the sign of the divisor. The rule also applies to fractional and large operands.
- Booleans are not numbers. `benar == 1` is `salah`. `benar + 1` is an error.
- If the checker can determine the value type, it enforces a written type annotation. `simpan umur: number = "x"` is an error. If the argument's static type is known, it enforces a parameter annotation at the call. The interpreter enforces the rest at runtime. Version 1.1 has no return-type annotation.
- A string index returns a one-character string. A character is one Unicode code point. An index outside the bounds is a runtime error.
- `null` is a value of type `null`. `null == null` is `benar`. `null` compared with another type is `salah`.
- Arithmetic, ordering, indexing, a method call, `panjang`, `salin`, and a `pengulangan` source on null are errors. If the checker knows the value is null, it reports a semantic error. If the value becomes null at runtime, the interpreter reports a runtime error.
- A list can store null and displays it as `null`.
- A type annotation rejects null. `simpan x: number = null` is an error. The annotation also applies to later assignment.
- `teks(null)` and interpolation produce the string `null`.

### 7.5 Ranges and iteration

`1..5` is an expression that produces the inclusive list `[1, 2, 3, 4, 5]`. Both endpoints must be integers.

A lazy range produces each value when the loop needs it. A `pengulangan` over a range runs lazily and does not build a list. The interpreter limits a range used as a list value to 1,000,000 elements. It limits a lazy range to 10,000,000 elements.

A descending range such as `5..1` produces an empty list. It is not an error and not a descending sequence. A descending endpoint does not need conversion to an integer, so `1e16..1` is still empty.

A one-element range such as `1e16..1e16` is valid. It produces one number when the value is integral and fits in int64 (a 64-bit signed integer). Two distinct ascending endpoints must be safe integers (up to 2^53-1) so each increment is exact.

Version 1.1 has no step. For a step of two, use `selagi` or filter with `%`.

`pengulangan i 1..5` and `pengulangan x daftar` both iterate over a list. The loop variable is declared automatically and lives only in the loop block.

Changing the loop variable inside the body does not affect the next iteration. The next value comes from the list.

A shallow copy copies the list structure but not nested lists. If the body changes the list being iterated, the loop uses a shallow copy taken when the loop starts. A change to the original list does not change the number of iterations.

### 7.6 Error model and exit codes

Version 1.1 has no exception and no try/catch. Every error stops the program at that point with the standard message from section 6.

Errors go to stderr. Program output goes to stdout.

Exit codes:

- `0`: success.
- `1`: program error (syntax, semantic, or runtime).
- `2`: CLI usage error (bad arguments, a missing or unreadable file, a non-regular file, or an oversized source).

A fatal Go runtime failure, such as out-of-memory termination, also uses exit code 2 and prints `fatal error`. That path is outside interpreter control.

If writing to stdout fails, execution stops with a runtime error and exit code 1. Output must not disappear silently. The CLI also makes sure that the `--versi` and `--bantuan` writes succeed. On Unix, Basa ignores SIGPIPE so a closed pipe reaches this error path instead of killing the process with status 141.

A recovered internal panic becomes a sanitized internal-error message. Basa never prints a panic value or a Go stack trace.

The CLI makes sure that the file handle that it opened is a regular file, not only that the path passed the `stat` check. It rejects directories, devices, FIFOs (named pipes on Unix), and Windows named pipes before reading. Some forms of a Windows pipe path can fail during stat or open. On Unix, Basa opens the file non-blocking so a FIFO does not hang.

`tanya` at end of input (EOF) is a runtime error, not an empty string.

Recursion beyond 1000 calls is a runtime error with a friendly message. Depth 1000 is a hard ceiling. The effective depth can be lower when nested blocks or expressions use the shared budget of 10,000.

`kembalikan` outside a function, and `lanjut` or `berhenti` outside a loop, are semantic errors before execution.

The CLI enforces the source, language, and REPL limits in section 8. A trailing LF or CRLF terminator does not count toward a line or buffer limit. The display budget applies only to list expansion. It never truncates a top-level string.

The CLI sets no CPU or memory limit for a user program. The public Go API in `pkg/basa` exposes `Config.StepLimit`, `Config.Deadline`, and `Config.StateLimit`. The CLI sets none of them. The API is not a sandbox and does not bound memory.

A step limit is not a time bound because one expensive operation can take seconds. The deadline is cooperative. The interpreter applies it periodically and inside the display, copy, and range loops. It is checked before an expensive conversion.

It starts after parsing and analysis. It cannot stop blocking host I/O. It is not a real-time guarantee.

The CLI sets neither. A future playground must use step and deadline limits and process or WASM isolation.

The REPL is line-oriented. A delimiter-balanced line is one submission. An open block continues to the next line. Because a newline is not a statement separator, a multi-line expression whose later line starts with an operator must run from a file. The `{` of a function header must be on the header line.

Diagnostic line numbers are session-absolute, including functions defined in an earlier submission. Blank lines and lines discarded by a limit also count. The REPL stores submission sources for diagnostics up to 8 MiB or 10,000 entries. Older sources can be dropped, so an error from an old definition can show only the header and no source line.

Every balanced submission charges the current symbol table. A unit counts one global or function symbol, plus the byte length of its name and each parameter name. The total accumulates across the session. A new symbol is first charged on the following submission. Session work is limited to 5,000,000 units. If the limit is exceeded, the session stops with exit code 1 and asks the user to start a new session.

A line, buffer, or entry limit discards the pending submission and continues the session. The final exit code is 1 in that case. If the rest of an overlong line exceeds the CLI drain budget, the CLI discards the remaining stream and ends the session.

### 7.7 Literals and display format

Numbers use a decimal point, scientific notation (`1e3`), and the `_` separator (`1_000`). Version 1.1 has no hexadecimal, octal, or binary literal. It has no `.5` or `5.` form. A decimal number needs a digit on both sides of the point.

An integer literal without a point or exponent is limited to 2^53-1 = 9007199254740991. A literal above that limit is a syntax error, not a rounded value. A fractional or exponent literal can be larger and follows IEEE 754 (the standard for 64-bit floating-point arithmetic).

String escapes are `\n`, `\t`, `\\`, and `\"`. Another escape is an error. Version 1.1 has no multiline string.

Number display: an integer displays without `.0`, so `2`, not `2.0`. A round-trip reads back as the same number. A fraction uses the shortest round-trip representation, as in JavaScript.

Top-level string display has no quotes. The display shows the full string up to the 10 MiB string limit. The display budget never truncates a valid string. Inside a list, a string uses double quotes and is subject to the list display budget.

Boolean display is `benar` and `salah`. Null displays as `null`.

List display is `[1, 2, 3]`. Strings inside the list are quoted. Nested lists display recursively. List expansion is limited to 1,000,000 runes (Unicode code points). If the output is cut, the suffix `...` is added.

Inside a list, the display escapes `\\`, `\"`, a newline, a tab, and a carriage return. It renders another control, format, line-separator, or paragraph-separator character as `\xNN` when the code point is at most 0xFF. It uses `\uNNNN` with at least four hex digits for a larger code point. These display escapes are not all valid source escapes. Source syntax accepts only `\n`, `\t`, `\\`, and `\"`.

`teks(x)` and `{}` interpolation use the same display format as `tampilkan`.

`tampilkan` always adds one newline.

Source code and output use a decimal point, not a comma. `tampilkan(3.14)` produces `3.14`, not `3,14`. Basa follows programming language convention, not locale format.

### 7.8 `tampilkan` with one argument

`tampilkan` accepts exactly one argument and always adds a newline.

To mix text and values, use interpolation `{}`. `tampilkan("x", y)` is an error with a suggestion to use interpolation.

`tampilkan()` with no argument is an error.

The interpolation rules are in section 7.12.

### 7.9 Precedence and associativity

The order from strongest to weakest:

1. Call `()`, index `[]`, and method `.`
2. Unary `-`, `tidak`, and `!`
3. Multiplication `*`, `/`, and `%`
4. Addition `+` and `-`
5. Range `..`
6. Comparison `<`, `>`, `<=`, and `>=`
7. Equality `==` and `!=`
8. `dan` and `&&`
9. `atau` and `||`

Additional rules:

- `tidak` and `!` have high precedence, equal to unary minus. `tidak a == b` means `(tidak a) == b`. To negate a comparison, write `tidak (a == b)`.
- Comparison and equality are non-associative. `0 < x < 10` and `a == b == c` are errors with a suggestion to use `dan`.
- Range is left-associative, but `1..5..2` becomes a type error because a range operand must be a number.
- `dan` and `atau` are left-associative and must short-circuit.
- Assignment and `simpan` are statements, not expressions. `a = b = c` is not valid.
- Parentheses always override this order.

### 7.10 Comments and conventions

The only comment form is `//` to the end of the line. Block comments `/* */` are deferred. A comment can appear at the end of a code line.

Identifiers are case-sensitive. `Nama` and `nama` are different.

Keywords must be lowercase.

An identifier starts with a Unicode letter or `_`. The following characters can be letters, digits, or `_`. An identifier cannot start with a digit.

The checker does not enforce these conventions: camelCase for variables and functions (`hitungTotal`, `tanyaAngka`), and lowercase type names (`number`, `string`).

A trailing comma is allowed in a list, an argument list, and a parameter list.

A source file must be UTF-8. The lexer ignores a leading BOM (byte order mark). CRLF (carriage return and line feed) and LF (line feed) are accepted.

A line ends with LF, CRLF, or CR (carriage return). A logical line is one line after this rule.

### 7.11 Built-in names and shadowing

Every keyword and built-in name is reserved, except the `ganti` method name described below.

The type names `number`, `string`, `boolean`, and `list` are also reserved. `null` and `print` are reserved.

`simpan tampilkan = 5` and `fungsi panjang(...)` are errors. The message explains that the name belongs to the language.

The `tambah` method name is also reserved. `ganti` stays available as a normal identifier because a method name is recognized only after a dot. Other identifiers are free.

This rule prevents a program from breaking the basic ability of the language. It differs from Python and JavaScript, which allow a program to replace a built-in.

### 7.12 Text interpolation

A string can contain `{name}` to insert a variable value. The content between the braces must be an identifier. Version 1.1 does not support a full expression inside the braces.

The value uses the same format as `teks(x)` and `tampilkan`.

`{{` produces the character `{`. `}}` produces `}`.

A variable that is not in scope is a semantic error with line and column.

The `+` operator does not convert between types. `"Umur: " + umur` is an error. Use `"Umur: {umur}"`.

Interpolation applies only to a string literal. It does not apply to a string returned by `tanya`.

### 7.13 Input and conversion

`tanya("prompt")` writes the prompt without a newline, reads one line from stdin, removes the trailing newline, and returns a string.

Empty input returns an empty string, not an error.

EOF or a closed stdin is a runtime error.

`tanyaAngka("prompt")` reads until the input converts to a number. Invalid input produces a short message and the prompt repeats.

`tanyaAngka` has no built-in retry cap. It reads until the input is valid or EOF. A host that runs untrusted input must set a step limit or provide a finite input stream. The 1 MiB line cap does not limit the number of lines.

`angka(x)` converts a string to a number. `angka` ignores leading and trailing spaces. The accepted forms match a number literal: optional sign, digits, decimal point, scientific notation, and `_` separators. An integer form without a point or exponent is limited to 2^53-1 = 9007199254740991 so no value rounds silently. A fractional or exponent form can be larger.

`angka` on a number returns that number. `angka` on a boolean or a list is an error.

`teks(x)` converts a value to a string with the display format from section 7.7. `teks` on a string returns that string.

`tanyaAngka` uses the `angka` rules.

### 7.14 List operations

The model follows Python: `panjang(x)` is a global function and works on a list or a string. A list mutation uses a method.

Version 1.1 has two methods. `nilai.tambah(x)` adds one element at the end. `nilai.ganti(i, x)` replaces the element at index `i`. Both change the list in place and return no value. Using their result is a procedure error.

A method is available only on a list. `5.tambah(1)`, `"halo".tambah("x")`, and `5.ganti(0, 1)` are errors.

`panjang(nilai)` returns a number. `panjang("halo")` returns the number of code points.

`nilai.tambah(null)` and `nilai.ganti(i, null)` are valid. A list can contain null.

The index for `ganti` must be an integer from 0 to the last index. A negative index, a fractional index, or an index outside that range is a runtime error. If the list is empty after both arguments are evaluated, there is no index to replace.

Basa evaluates method arguments from left to right before it checks the index. If the value expression changes the list, the check uses the new length. A value expression that appends an element can therefore make a previously out-of-range index valid.

`nilai.tambah(x)` rejects `x` when `x` is the same list. It also rejects `x` when `x` already contains the list anywhere inside it, because that operation can create a cycle. `nilai.ganti(i, x)` applies the same rule. Both report a runtime error and suggest `salin`.

Basa still has no `daftar[i] = x` assignment. Use `ganti` to replace one element.

A list deeper than 1000 levels displays as `[...]` and `salin` rejects it. A list that contains a cycle also displays `[...]` where the list repeats, and `salin` reports a runtime error for the cycle. Equality still compares contents.

`salin(x)` applies only to a list. Null and scalar values are errors. A statically known value produces a semantic error. A dynamic value produces a runtime error.

The `tambah` method name is reserved. `ganti` is not reserved.

Other methods such as `hapus`, `sisip`, and `urutkan` are deferred to a later version.

Version 1.1 has no user-defined method because it has no `kelas` (class).

### 7.15 Floats and rounding

Every number is an IEEE 754 double, a 64-bit floating-point value. Basa has no separate int and float.

`0.1 + 0.2` produces `0.30000000000000004`, as in Python and JavaScript. Basa does not round fractional operations automatically.

For `+`, `-`, and `*` with two integral operands, a result outside 2^53-1 is a runtime error, not a rounded value. Fractional operations, division, and exponent forms follow IEEE 754.

Display uses the shortest round-trip form from section 7.7.

Version 1.1 has no `bulat(x, n)`, which rounds a number to n digits. The decision is deferred until the rounding semantics are settled.

Modulo `%` follows Python: the result takes the sign of the divisor. `-7 % 3` is `2`.

Division always produces a fractional number. `4 / 2` displays as `2`.

A result that is infinite or not a number is a runtime error. Overflow does not produce `Infinity` or `NaN`.

## 8. Resource limits

The limits use MiB (mebibytes). One MiB is 1,048,576 bytes. The limits are security controls. A change that weakens one requires a security review.

| Limit | Value | Effect |
|---|---|---|
| Source size | 5 MiB | The CLI rejects a larger file with exit code 2. |
| Token count | 200,000 | The lexer and parser reject a larger program. |
| Parser nesting | 512 | The parser rejects deeper syntax nesting. |
| Call depth | 1000 | A deeper call stops with a runtime error. This is a hard ceiling. |
| Shared evaluation and block depth | 10,000 | Expressions and blocks share one budget. Effective recursion can be lower than 1000. |
| Lazy range | 10,000,000 elements | A range used by `pengulangan` is limited. |
| Materialized range | 1,000,000 elements | The interpreter limits a range used as a list value. |
| String length | 10 MiB | A longer string is a runtime error. |
| List display | 1,000,000 runes | A longer list display is cut with `...`. |
| List display and copy depth | 1000 | A deeper list displays as `[...]`, and `salin` rejects it. |
| REPL line content | 1 MiB | A longer line is rejected. The trailing LF or CRLF terminator does not count. |
| REPL buffer content | 1 MiB | A larger pending submission is rejected. The trailing LF or CRLF terminator does not count. |
| REPL entry | 10,000 logical lines | A larger entry is rejected. |
| REPL session work | 5,000,000 symbol units | Each balanced submission charges the current symbol table. The session stops with exit code 1 when the total is exceeded. |
| `tanya` input | 1 MiB | A longer input line is a runtime error. |
| Safe integer | 2^53-1 | Integer literals and integer-shaped conversions above this value are errors. So are range endpoints and integral `+`, `-`, and `*` results, with the range exceptions in section 7.5. Fractional and exponent forms can be larger. |
| Diagnostic source retention | 8 MiB or 10,000 entries | Older REPL sources can be dropped. The absolute line number remains. |
| Step limit | Host-set, per `Run` | Bounds statements, loop iterations, and `tanyaAngka` retries. It is not a time bound. |
| Deadline | Host-set, absolute per engine | A cooperative wall-clock check. It is not a real-time guarantee. |

The display budget never truncates a top-level string. Strings pass through intact up to the 10 MiB string limit.

The CLI leaves the step limit and the deadline unlimited. The public API exposes them through `Config`. The engine state budget is a symbol-table budget, not a language limit. Neither control replaces process or WASM isolation.

## 9. Examples

This example uses English identifiers. They are valid.

```basa
fungsi calculateAverage(scores: list) {
  simpan total = 0
  pengulangan s scores {
    total = total + s
  }
  kembalikan total / panjang(scores)
}

tampilkan(calculateAverage([80, 75, 90]))
```

This example uses Indonesian identifiers. They are equally valid.

```basa
simpan nama: string = "Bray"
simpan umur = 17

jika umur >= 17 {
  tampilkan("Halo, " + nama + ": sudah bisa bikin KTP")
} lain {
  tampilkan("Belum cukup umur")
}
```

## 10. Versioning and compatibility

The implementation uses semantic versioning. The first version is 0.1.0. See [../CHANGELOG.md](../CHANGELOG.md).

The language specification has its own version, currently 1.1.

An additive language feature can appear in a minor release. Removing behavior, changing semantics, or breaking an existing program requires a major specification version and an explicit decision record.

A change to a limit is a semantic change when a valid program can observe it.

The public Go API is in `pkg/basa` on the development branch. It is experimental until implementation version 1.0. See [embedding.md](embedding.md).

## 11. Not in version 1.1

- No `daftar[i] = x` assignment. Version 1.1 adds `nilai.ganti(i, x)` for the same job. This is decision P10.
- No `map`, no classes, and no user-defined methods. This is decision P8.
- No exceptions or try/catch. A runtime error stops the program.
- No file input or output, no network access, and no module imports in the language.
- Functions are declared only at the top level. There are no nested functions or closures.
- No block comments, multiline strings, or hexadecimal, octal, or binary literals.
- English aliases are limited to `print`, `true`, and `false`. Other keywords are Indonesian only. This is decision P6.
- No `bulat(x, n)`. This is decision P9.
- No step in a range.
- No return-type annotation.
- No user-defined method.
- No bytecode compiler. The implementation is a tree-walking interpreter.
- The CLI is not a sandbox.

## 12. Deferred decisions

| ID | Decision | Status |
|---|---|---|
| P6 | English keyword aliases other than `print` | Deferred until a real need appears |
| P8 | `map` type and object-oriented programming with `kelas` | Deferred until the implementation is stable. Methods for built-in types can come first. |
| P9 | `bulat(x, n)` | Deferred until rounding semantics are decided |
| P10 | List element replacement | Implemented as `ganti(index, value)` in version 1.1. Direct index assignment stays out. |

## 13. Specification errata

Version 1.0 is frozen and was never released. Version 1.1 adds `ganti` without changing the behavior of a valid version 1.0 program. A source that called `ganti` before now succeeds. The entries below correct or extend the pre-release specification. If a public release later changes an observable behavior, it needs a correction entry and a version decision.

| Date | Correction | Classification |
|---|---|---|
| 2026-10-31 | The display budget applies only to list expansion. A top-level string is never truncated. The 10 MiB string limit still applies. | Clarification |
| 2026-10-31 | Expressions and blocks share one 10,000-unit depth budget. | Clarification |
| 2026-10-31 | A failed stdout write is a runtime error with exit code 1. | Clarification |
| 2026-10-31 | Integer literals and integer-shaped conversions above 2^53-1 are errors, not rounded values. | Clarification |
| 2026-10-31 | Modulo follows Python for fractional and large operands. | Clarification |
| 2026-10-31 | A statically known null, list, or boolean operand is rejected even when the other operand has no known type. | Clarification |
| 2026-10-31 | A descending range is empty. A one-element range above 2^53-1 is valid. Distinct ascending endpoints must be safe integers. | Clarification |
| 2026-11-01 | Integral `+`, `-`, and `*` results above 2^53-1 are runtime errors. | Clarification of the safe-integer rule |
| 2026-11-01 | The internal `SetDeadline` is not a public method. The public API exposes the same control through `Config.Deadline`. | Additive host control |
| 2026-11-01 | REPL session work counts symbol-name bytes. Blank and discarded lines count toward absolute line numbers. | Clarification of REPL behavior |
| 2026-11-03 | Version 1.1 adds `nilai.ganti(indeks, nilai)` for list element replacement. Direct index assignment stays out. | Additive language feature |

## 14. Change history

[../CHANGELOG.md](../CHANGELOG.md) records every released and unreleased change. [decisions/](decisions/README.md) records the reasons for major choices.
