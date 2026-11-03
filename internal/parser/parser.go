package parser

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/basa-lang/basa/internal/ast"
	"github.com/basa-lang/basa/internal/basaerr"
	"github.com/basa-lang/basa/internal/lexer"
)

const (
	maxDepth  = 512
	maxTokens = 200000
)

var validTypes = map[string]bool{
	"number":  true,
	"string":  true,
	"boolean": true,
	"list":    true,
}

type Parser struct {
	tokens             []lexer.Token
	pos                int
	file               string
	source             string
	err                *basaerr.Error
	depth              int
	lineOffset         int
	suppressCorrection bool
}

func New(tokens []lexer.Token, file, source string) *Parser {
	return NewAt(tokens, file, source, 0)
}

// NewAt records that the source starts at lineOffset lines into the session,
// so source corrections can index the local source while positions stay
// absolute.
func NewAt(tokens []lexer.Token, file, source string, lineOffset int) *Parser {
	if lineOffset < 0 {
		lineOffset = 0
	}

	return &Parser{
		tokens:     tokens,
		file:       file,
		source:     source,
		lineOffset: lineOffset,
	}
}

func (p *Parser) Parse() (*ast.Program, error) {
	realTokens := len(p.tokens) - 1

	if realTokens > maxTokens {
		p.fail(p.tokens[len(p.tokens)-1],
			fmt.Sprintf("Sumber terlalu kompleks: %d token, batasnya %d.", realTokens, maxTokens),
			"Pecah program menjadi bagian yang lebih kecil.")
		return nil, p.err
	}

	statements := make([]ast.Stmt, 0, 16)

	for !p.check(lexer.TokenEOF, "") {
		statement := p.parseStatement(true)

		if p.err != nil {
			return nil, p.err
		}

		statements = append(statements, statement)
	}

	program := &ast.Program{Statements: statements}
	p.validateDepth(program)

	if p.err != nil {
		return nil, p.err
	}

	return program, nil
}

func (p *Parser) parseStatement(topLevel bool) ast.Stmt {
	if p.err != nil {
		return nil
	}

	token := p.current()

	if token.Kind == lexer.TokenKeyword {
		switch token.Text {
		case "simpan":
			return p.parseVarDecl()
		case "fungsi":
			if !topLevel {
				p.fail(token, "Fungsi hanya boleh dideklarasikan di level atas.",
					"Pindahkan deklarasi fungsi ke luar blok.")
				return nil
			}
			return p.parseFuncDecl()
		case "jika":
			return p.parseIf()
		case "pengulangan":
			return p.parseForEach()
		case "selagi":
			return p.parseWhile()
		case "kembalikan":
			return p.parseReturn()
		case "lanjut":
			p.advance()
			return &ast.Continue{Pos: position(token)}
		case "berhenti":
			p.advance()
			return &ast.Break{Pos: position(token)}
		case "global":
			return p.parseGlobal()
		default:
			if token.Text == "benar" || token.Text == "salah" ||
				token.Text == "true" || token.Text == "false" ||
				token.Text == "null" || token.Text == "tidak" {
				value := p.parseExpression()

				if p.err != nil {
					return nil
				}

				return &ast.ExprStmt{Pos: valuePosition(value), Value: value}
			}

			p.fail(token, fmt.Sprintf("Kata kunci %q tidak dapat memulai pernyataan.", token.Text), "")
			return nil
		}
	}

	if token.Kind == lexer.TokenIdentifier && p.peek(1).Kind == lexer.TokenOperator && p.peek(1).Text == "=" {
		name := p.advance()
		p.advance()
		value := p.parseExpression()

		if p.err != nil {
			return nil
		}

		return &ast.Assign{
			Pos:   position(name),
			Name:  name.Text,
			Value: value,
		}
	}

	value := p.parseExpression()

	if p.err != nil {
		return nil
	}

	return &ast.ExprStmt{Pos: valuePosition(value), Value: value}
}

func (p *Parser) parseVarDecl() ast.Stmt {
	start := p.advance()
	name := p.expectIdentifier("Simpan membutuhkan nama variabel.")
	typeName := ""

	if p.match(lexer.TokenPunct, ":") {
		typeName = p.parseType()
	}

	p.expect(lexer.TokenOperator, "=", "Simpan membutuhkan tanda = setelah nama variabel.")
	value := p.parseExpression()

	if p.err != nil {
		return nil
	}

	return &ast.VarDecl{
		Pos:      position(start),
		Name:     name.Text,
		TypeName: typeName,
		Value:    value,
	}
}

func (p *Parser) parseFuncDecl() ast.Stmt {
	start := p.advance()
	name := p.expectIdentifier("Fungsi membutuhkan nama.")
	params := p.parseParameters()
	body := p.parseBlock()

	if p.err != nil {
		return nil
	}

	return &ast.FuncDecl{
		Pos:    position(start),
		Name:   name.Text,
		Params: params,
		Body:   body,
	}
}

func (p *Parser) parseParameters() []ast.Param {
	p.expect(lexer.TokenPunct, "(", "Fungsi membutuhkan tanda ( setelah nama.")
	params := make([]ast.Param, 0, 4)

	if p.check(lexer.TokenPunct, ")") {
		p.advance()
		return params
	}

	for {
		name := p.expectIdentifier("Parameter membutuhkan nama.")
		typeName := ""

		if p.match(lexer.TokenPunct, ":") {
			typeName = p.parseType()
		}

		params = append(params, ast.Param{
			Pos:      position(name),
			Name:     name.Text,
			TypeName: typeName,
		})

		if !p.match(lexer.TokenPunct, ",") {
			break
		}

		if p.check(lexer.TokenPunct, ")") {
			break
		}
	}

	p.expect(lexer.TokenPunct, ")", "Daftar parameter harus ditutup dengan ).")
	return params
}

func (p *Parser) parseIf() ast.Stmt {
	start := p.advance()
	condition := p.parseExpression()
	block := p.parseBlock()

	if p.err != nil {
		return nil
	}

	branches := []ast.IfBranch{{Condition: condition, Block: block}}
	var elseBlock []ast.Stmt

	for p.check(lexer.TokenKeyword, "lain") {
		p.advance()

		if p.check(lexer.TokenKeyword, "jika") {
			p.advance()
			nextCondition := p.parseExpression()
			nextBlock := p.parseBlock()

			if p.err != nil {
				return nil
			}

			branches = append(branches, ast.IfBranch{
				Condition: nextCondition,
				Block:     nextBlock,
			})
			continue
		}

		elseBlock = p.parseBlock()
		break
	}

	return &ast.If{
		Pos:      position(start),
		Branches: branches,
		Else:     elseBlock,
	}
}

func (p *Parser) parseForEach() ast.Stmt {
	start := p.advance()
	name := p.expectIdentifier("Pengulangan membutuhkan nama variabel.")
	source := p.parseExpression()
	body := p.parseBlock()

	if p.err != nil {
		return nil
	}

	return &ast.ForEach{
		Pos:    position(start),
		Name:   name.Text,
		Source: source,
		Block:  body,
	}
}

func (p *Parser) parseWhile() ast.Stmt {
	start := p.advance()
	condition := p.parseExpression()
	body := p.parseBlock()

	if p.err != nil {
		return nil
	}

	return &ast.While{
		Pos:       position(start),
		Condition: condition,
		Block:     body,
	}
}

func (p *Parser) parseReturn() ast.Stmt {
	start := p.advance()
	value := p.parseExpression()

	if p.err != nil {
		return nil
	}

	return &ast.Return{Pos: position(start), Value: value}
}

func (p *Parser) parseGlobal() ast.Stmt {
	start := p.advance()
	name := p.expectIdentifier("Global membutuhkan nama variabel.")

	if p.err != nil {
		return nil
	}

	return &ast.Global{Pos: position(start), Name: name.Text}
}

func (p *Parser) parseBlock() []ast.Stmt {
	p.enter(p.current())
	defer p.leave()

	if p.err != nil {
		return nil
	}

	p.expect(lexer.TokenPunct, "{", "Blok harus dimulai dengan {.")
	statements := make([]ast.Stmt, 0, 8)

	for !p.check(lexer.TokenPunct, "}") {
		if p.check(lexer.TokenEOF, "") {
			p.fail(p.current(), "Blok tidak ditutup.", "Tambahkan } untuk menutup blok.")
			return nil
		}

		statement := p.parseStatement(false)

		if p.err != nil {
			return nil
		}

		statements = append(statements, statement)
	}

	p.advance()
	return statements
}

func (p *Parser) parseExpression() ast.Expr {
	p.enter(p.current())
	defer p.leave()

	if p.err != nil {
		return nil
	}

	expression := p.parseOr()

	if p.err != nil {
		return nil
	}

	if p.check(lexer.TokenOperator, "=") {
		switch expression.(type) {
		case *ast.Index:
			p.fail(p.current(),
				"Assignment ke indeks belum didukung (P10).",
				"Gunakan nilai.ganti(indeks, nilai_baru).")
		case *ast.MethodCall:
			p.fail(p.current(),
				"Hasil method tidak dapat menjadi target assignment.",
				"Panggil method sebagai pernyataan.")
		default:
			p.fail(p.current(),
				"Operator = dipakai untuk mengisi nilai, bukan membandingkan.",
				"Gunakan == untuk membandingkan dua nilai.")
		}
		return nil
	}

	return expression
}

func (p *Parser) parseOr() ast.Expr {
	left := p.parseAnd()

	for !p.failed() && (p.check(lexer.TokenKeyword, "atau") || p.check(lexer.TokenOperator, "||")) {
		operator := p.advance()
		right := p.parseAnd()

		if p.err != nil {
			return nil
		}

		left = &ast.Binary{
			Pos:      position(operator),
			Operator: operator.Text,
			Left:     left,
			Right:    right,
		}
	}

	return left
}

func (p *Parser) parseAnd() ast.Expr {
	left := p.parseEquality()

	for !p.failed() && (p.check(lexer.TokenKeyword, "dan") || p.check(lexer.TokenOperator, "&&")) {
		operator := p.advance()
		right := p.parseEquality()

		if p.err != nil {
			return nil
		}

		left = &ast.Binary{
			Pos:      position(operator),
			Operator: operator.Text,
			Left:     left,
			Right:    right,
		}
	}

	return left
}

func (p *Parser) parseEquality() ast.Expr {
	left := p.parseComparison()

	if p.failed() || (!p.check(lexer.TokenOperator, "==") && !p.check(lexer.TokenOperator, "!=")) {
		return left
	}

	operator := p.advance()
	right := p.parseComparison()

	if p.err != nil {
		return nil
	}

	result := &ast.Binary{
		Pos:      position(operator),
		Operator: operator.Text,
		Left:     left,
		Right:    right,
	}

	if p.check(lexer.TokenOperator, "==") || p.check(lexer.TokenOperator, "!=") {
		p.fail(p.current(),
			"Perbandingan kesamaan tidak dapat dirangkai.",
			"Gunakan dan untuk menggabungkan dua perbandingan.")
		return nil
	}

	return result
}

func (p *Parser) parseComparison() ast.Expr {
	left := p.parseRange()

	if p.failed() {
		return nil
	}

	var operator lexer.Token
	found := false

	for _, candidate := range []string{"<", ">", "<=", ">="} {
		if p.check(lexer.TokenOperator, candidate) {
			operator = p.advance()
			found = true
			break
		}
	}

	if !found {
		return left
	}

	right := p.parseRange()

	if p.err != nil {
		return nil
	}

	result := &ast.Binary{
		Pos:      position(operator),
		Operator: operator.Text,
		Left:     left,
		Right:    right,
	}

	for _, candidate := range []string{"<", ">", "<=", ">="} {
		if p.check(lexer.TokenOperator, candidate) {
			p.fail(p.current(),
				"Perbandingan tidak dapat dirangkai seperti 0 < x < 10.",
				"Tulis 0 < x dan x < 10.")
			return nil
		}
	}

	return result
}

func (p *Parser) parseRange() ast.Expr {
	left := p.parseAdditive()

	for !p.failed() && p.check(lexer.TokenOperator, "..") {
		operator := p.advance()
		right := p.parseAdditive()

		if p.err != nil {
			return nil
		}

		left = &ast.RangeExpr{
			Pos:   position(operator),
			Start: left,
			End:   right,
		}
	}

	return left
}

func (p *Parser) parseAdditive() ast.Expr {
	left := p.parseMultiplicative()

	for !p.failed() && (p.check(lexer.TokenOperator, "+") || p.check(lexer.TokenOperator, "-")) {
		operator := p.advance()
		right := p.parseMultiplicative()

		if p.err != nil {
			return nil
		}

		left = &ast.Binary{
			Pos:      position(operator),
			Operator: operator.Text,
			Left:     left,
			Right:    right,
		}
	}

	return left
}

func (p *Parser) parseMultiplicative() ast.Expr {
	left := p.parseUnary()

	for !p.failed() && (p.check(lexer.TokenOperator, "*") ||
		p.check(lexer.TokenOperator, "/") ||
		p.check(lexer.TokenOperator, "%")) {
		operator := p.advance()
		right := p.parseUnary()

		if p.err != nil {
			return nil
		}

		left = &ast.Binary{
			Pos:      position(operator),
			Operator: operator.Text,
			Left:     left,
			Right:    right,
		}
	}

	return left
}

func (p *Parser) parseUnary() ast.Expr {
	operators := make([]lexer.Token, 0, 2)

	for p.check(lexer.TokenOperator, "-") ||
		p.check(lexer.TokenOperator, "!") ||
		p.check(lexer.TokenKeyword, "tidak") {
		operator := p.advance()
		operators = append(operators, operator)

		if len(operators) > maxDepth {
			p.fail(operator, "Terlalu banyak operator unary.",
				"Sederhanakan ekspresi.")
			return nil
		}
	}

	operand := p.parsePostfix()

	if p.err != nil {
		return nil
	}

	for index := len(operators) - 1; index >= 0; index-- {
		operand = &ast.Unary{
			Pos:      position(operators[index]),
			Operator: operators[index].Text,
			Operand:  operand,
		}
	}

	return operand
}

func (p *Parser) parsePostfix() ast.Expr {
	expression := p.parsePrimary()

	for !p.failed() {
		if p.check(lexer.TokenOperator, ".") {
			dot := p.advance()
			name := p.expectIdentifier("Method membutuhkan nama setelah titik.")

			if !p.check(lexer.TokenPunct, "(") {
				p.fail(p.current(), "Method harus dipanggil dengan tanda kurung.", "")
				return nil
			}

			args := p.parseArguments()

			if p.err != nil {
				return nil
			}

			expression = &ast.MethodCall{
				Pos:    position(dot),
				Object: expression,
				Name:   name.Text,
				Args:   args,
			}
			continue
		}

		if p.check(lexer.TokenPunct, "[") {
			bracket := p.advance()
			index := p.parseExpression()
			p.expect(lexer.TokenPunct, "]", "Indeks harus ditutup dengan ].")

			if p.err != nil {
				return nil
			}

			expression = &ast.Index{
				Pos:    position(bracket),
				Object: expression,
				Index:  index,
			}
			continue
		}

		break
	}

	return expression
}

func (p *Parser) parsePrimary() ast.Expr {
	token := p.current()

	if token.Kind == lexer.TokenNumber {
		p.advance()
		return &ast.NumberLit{Pos: position(token), Value: token.Number}
	}

	if token.Kind == lexer.TokenString {
		p.advance()
		parts := p.parseStringParts(token)

		if p.err != nil {
			return nil
		}

		return &ast.StringLit{Pos: position(token), Parts: parts}
	}

	if token.Kind == lexer.TokenKeyword {
		switch token.Text {
		case "benar", "true":
			p.advance()
			return &ast.BoolLit{Pos: position(token), Value: true}
		case "salah", "false":
			p.advance()
			return &ast.BoolLit{Pos: position(token), Value: false}
		case "null":
			p.advance()
			return &ast.NullLit{Pos: position(token)}
		}
	}

	if token.Kind == lexer.TokenIdentifier {
		p.advance()

		if p.check(lexer.TokenPunct, "(") {
			args := p.parseArguments()

			if p.err != nil {
				return nil
			}

			return &ast.Call{
				Pos:  position(token),
				Name: token.Text,
				Args: args,
			}
		}

		return &ast.VarRef{Pos: position(token), Name: token.Text}
	}

	if p.check(lexer.TokenPunct, "(") {
		p.advance()
		expression := p.parseExpression()
		p.expect(lexer.TokenPunct, ")", "Kurung harus ditutup dengan ).")

		if p.err != nil {
			return nil
		}

		return expression
	}

	if p.check(lexer.TokenPunct, "[") {
		return p.parseList()
	}

	if token.Kind == lexer.TokenPunct && token.Text == "{" {
		p.fail(token, "Tanda { tidak dapat memulai ekspresi.",
			"Gunakan {nama} hanya di dalam string yang diapit tanda kutip ganda.")

		if p.err != nil {
			p.err.Hint = "Interpolasi {nama} hanya berlaku di dalam string yang diapit tanda kutip."
		}

		return nil
	}

	p.fail(token, fmt.Sprintf("Ekspresi tidak dikenal: %s.", describeToken(token)), "")
	return nil
}

func (p *Parser) adjustUnquotedTextError(start lexer.Token) {
	if p.suppressCorrection {
		return
	}

	if p.err == nil || p.err.Correction != "" || !p.check(lexer.TokenPunct, "{") {
		return
	}

	if start.Kind != lexer.TokenIdentifier {
		return
	}

	if start.Line != p.current().Line || start.Column >= p.current().Column {
		return
	}

	startIndex := -1

	for index := 0; index < p.pos; index++ {
		if p.tokens[index].Line == start.Line && p.tokens[index].Column == start.Column {
			startIndex = index
			break
		}
	}

	if startIndex < 0 {
		return
	}

	// Only plain text may be wrapped in quotes. Calls, indexing, methods, and
	// operators must keep their ordinary syntax error instead of a correction
	// that changes their meaning.
	for index := startIndex; index < p.pos; index++ {
		candidate := p.tokens[index]

		if candidate.Kind == lexer.TokenIdentifier ||
			candidate.Kind == lexer.TokenNumber ||
			candidate.Kind == lexer.TokenString {
			continue
		}

		if candidate.Kind == lexer.TokenPunct && candidate.Text == "," {
			continue
		}

		return
	}

	endIndex := -1
	depth := 0

	for index := p.pos; index < len(p.tokens); index++ {
		candidate := p.tokens[index]

		if candidate.Line != start.Line {
			break
		}

		if candidate.Kind == lexer.TokenPunct && candidate.Text == "{" {
			depth++
		}

		if candidate.Kind == lexer.TokenPunct && candidate.Text == "}" {
			depth--

			if depth == 0 {
				endIndex = index
				break
			}
		}
	}

	if endIndex < 0 {
		return
	}

	endColumn := p.tokens[endIndex].Column
	line := basaerr.LineText(p.source, start.Line-p.lineOffset)

	if line == "" {
		return
	}

	runes := []rune(line)

	if start.Column-1 < 0 || start.Column-1 >= len(runes) || endColumn > len(runes) {
		return
	}

	segment := string(runes[start.Column-1 : endColumn])

	if !validCorrectionSegment(segment) {
		return
	}

	before := string(runes[:start.Column-1])
	after := string(runes[endColumn:])
	escaped := strings.ReplaceAll(segment, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	correction := before + "\"" + escaped + "\"" + after

	if !correctionParses(correction) {
		return
	}

	p.err.Line = start.Line
	p.err.Column = start.Column
	p.err.EndColumn = endColumn
	p.err.Message = fmt.Sprintf("Teks %q tidak diapit oleh tanda kutip ganda sehingga dibaca sebagai nama dan simbol.", segment)
	p.err.Suggestion = "Silakan apit seluruh teks dengan tanda kutip ganda agar dibaca sebagai string."
	p.err.Correction = correction
	p.err.Hint = "Interpolasi {nama} hanya berlaku di dalam string yang diapit tanda kutip."
}

func (p *Parser) parseArguments() []ast.Expr {
	p.expect(lexer.TokenPunct, "(", "Daftar argumen harus dimulai dengan (.")
	args := make([]ast.Expr, 0, 4)

	if p.check(lexer.TokenPunct, ")") {
		p.advance()
		return args
	}

	var previousStart lexer.Token
	hasPrevious := false

	for {
		argStart := p.current()
		adjustStart := argStart

		if hasPrevious && p.check(lexer.TokenPunct, "{") &&
			(previousStart.Kind == lexer.TokenIdentifier || previousStart.Kind == lexer.TokenNumber) {
			adjustStart = previousStart
		}

		args = append(args, p.parseExpression())

		if p.err != nil {
			p.adjustUnquotedTextError(adjustStart)
			return nil
		}

		previousStart = argStart
		hasPrevious = true

		if !p.match(lexer.TokenPunct, ",") {
			break
		}

		if p.check(lexer.TokenPunct, ")") {
			break
		}
	}

	p.expect(lexer.TokenPunct, ")", "Daftar argumen harus ditutup dengan ).")
	return args
}

func (p *Parser) parseList() ast.Expr {
	start := p.advance()

	if p.check(lexer.TokenPunct, "]") {
		p.advance()
		return &ast.ListLit{Pos: position(start), Elements: []ast.Expr{}}
	}

	elements := make([]ast.Expr, 0, 4)

	for {
		elements = append(elements, p.parseExpression())

		if p.err != nil {
			return nil
		}

		if !p.match(lexer.TokenPunct, ",") {
			break
		}

		if p.check(lexer.TokenPunct, "]") {
			break
		}
	}

	p.expect(lexer.TokenPunct, "]", "Daftar harus ditutup dengan ].")

	if p.err != nil {
		return nil
	}

	return &ast.ListLit{Pos: position(start), Elements: elements}
}

func (p *Parser) parseStringParts(token lexer.Token) []ast.StringPart {
	raw := []rune(token.Text)
	parts := make([]ast.StringPart, 0, 4)
	var buffer strings.Builder

	flush := func() {
		if buffer.Len() > 0 {
			parts = append(parts, ast.StringPart{Text: buffer.String()})
			buffer.Reset()
		}
	}

	for i := 0; i < len(raw); {
		current := raw[i]

		if current == '\\' {
			if i+1 >= len(raw) {
				p.fail(token, "Escape tidak lengkap di dalam string.", "")
				return nil
			}

			next := raw[i+1]

			switch next {
			case 'n':
				buffer.WriteRune('\n')
			case 't':
				buffer.WriteRune('\t')
			case '\\':
				buffer.WriteRune('\\')
			case '"':
				buffer.WriteRune('"')
			default:
				p.fail(token, "Escape \\"+string(next)+" tidak dikenal.", "")
				return nil
			}

			i += 2
			continue
		}

		if current == '{' {
			if i+1 < len(raw) && raw[i+1] == '{' {
				buffer.WriteRune('{')
				i += 2
				continue
			}

			end := i + 1
			for end < len(raw) && raw[end] != '}' {
				end++
			}

			if end >= len(raw) {
				p.fail(token, "Interpolasi tidak ditutup dengan }.",
					"Tulis {nama} atau {{ untuk kurung kurawal biasa.")
				return nil
			}

			name := string(raw[i+1 : end])

			if !isValidIdentifier(name) {
				p.fail(token, fmt.Sprintf("Isi interpolasi %q bukan nama variabel yang sah.", "{"+name+"}"),
					"Gunakan {namaVariabel} tanpa spasi atau ekspresi.")
				return nil
			}

			flush()
			parts = append(parts, ast.StringPart{IsVar: true, Text: name})
			i = end + 1
			continue
		}

		if current == '}' {
			if i+1 < len(raw) && raw[i+1] == '}' {
				buffer.WriteRune('}')
				i += 2
				continue
			}

			p.fail(token, "Tanda } tidak berpasangan di dalam string.",
				"Gunakan }} untuk menampilkan kurung kurawal.")
			return nil
		}

		buffer.WriteRune(current)
		i++
	}

	flush()

	if len(parts) == 0 {
		parts = append(parts, ast.StringPart{Text: ""})
	}

	return parts
}

func (p *Parser) parseType() string {
	token := p.expectIdentifier("Anotasi tipe membutuhkan nama tipe.")

	if p.err != nil {
		return ""
	}

	if !validTypes[token.Text] {
		p.fail(token, fmt.Sprintf("Tipe %q tidak dikenal.", token.Text),
			"Tipe yang tersedia: number, string, boolean, list.")
		return ""
	}

	return token.Text
}

func (p *Parser) expectIdentifier(message string) lexer.Token {
	if p.check(lexer.TokenIdentifier, "") {
		return p.advance()
	}

	p.fail(p.current(), fmt.Sprintf("%s Ditemukan %s.", message, describeToken(p.current())), "")
	return lexer.Token{}
}

func (p *Parser) expect(kind lexer.TokenKind, text, message string) lexer.Token {
	if p.check(kind, text) {
		return p.advance()
	}

	p.fail(p.current(), fmt.Sprintf("%s Ditemukan %s.", message, describeToken(p.current())), "")
	return lexer.Token{}
}

func (p *Parser) match(kind lexer.TokenKind, text string) bool {
	if p.check(kind, text) {
		p.advance()
		return true
	}

	return false
}

func (p *Parser) check(kind lexer.TokenKind, text string) bool {
	token := p.current()

	if token.Kind != kind {
		return false
	}

	return text == "" || token.Text == text
}

func (p *Parser) current() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Kind: lexer.TokenEOF}
	}

	return p.tokens[p.pos]
}

func (p *Parser) peek(offset int) lexer.Token {
	position := p.pos + offset
	if position >= len(p.tokens) {
		return lexer.Token{Kind: lexer.TokenEOF}
	}
	return p.tokens[position]
}

func (p *Parser) advance() lexer.Token {
	token := p.current()

	if p.pos < len(p.tokens)-1 {
		p.pos++
	}

	return token
}

func (p *Parser) failed() bool {
	return p.err != nil
}

func (p *Parser) fail(token lexer.Token, message, suggestion string) {
	if p.err != nil {
		return
	}

	p.err = basaerr.New(basaerr.Syntax, message, token.Line, token.Column, suggestion, p.file)
}

func (p *Parser) enter(token lexer.Token) {
	p.depth++

	if p.depth <= maxDepth {
		return
	}

	p.fail(token, "Struktur kode terlalu dalam.", "Sederhanakan ekspresi atau blok bersarang.")
}

func (p *Parser) leave() {
	if p.depth > 0 {
		p.depth--
	}
}

func position(token lexer.Token) ast.Position {
	return ast.Position{Line: token.Line, Column: token.Column}
}

func valuePosition(expression ast.Expr) ast.Position {
	switch value := expression.(type) {
	case *ast.NumberLit:
		return value.Pos
	case *ast.StringLit:
		return value.Pos
	case *ast.BoolLit:
		return value.Pos
	case *ast.NullLit:
		return value.Pos
	case *ast.ListLit:
		return value.Pos
	case *ast.VarRef:
		return value.Pos
	case *ast.Binary:
		return value.Pos
	case *ast.Unary:
		return value.Pos
	case *ast.Call:
		return value.Pos
	case *ast.MethodCall:
		return value.Pos
	case *ast.Index:
		return value.Pos
	case *ast.RangeExpr:
		return value.Pos
	default:
		return ast.Position{}
	}
}

func correctionParses(source string) bool {
	tokens, err := lexer.New(source, "").Tokenize()

	if err != nil {
		return false
	}

	parser := New(tokens, "", source)
	parser.suppressCorrection = true
	_, err = parser.Parse()
	return err == nil
}

// validCorrectionSegment reports whether wrapping segment in quotes produces
// valid Basa source. A braced part must be a valid interpolation name.
func validCorrectionSegment(segment string) bool {
	for index := 0; index < len(segment); {
		switch segment[index] {
		case '{':
			end := strings.IndexByte(segment[index+1:], '}')

			if end < 0 {
				return false
			}

			name := segment[index+1 : index+1+end]

			if !isValidIdentifier(name) {
				return false
			}

			index += end + 2

		case '}':
			return false

		default:
			index++
		}
	}

	return true
}

// IsValidIdentifier reports whether name follows the Basa identifier rule.
func IsValidIdentifier(name string) bool {
	return isValidIdentifier(name)
}

func isValidIdentifier(name string) bool {
	runes := []rune(name)
	if len(runes) == 0 {
		return false
	}

	if !isIdentifierStart(runes[0]) {
		return false
	}

	for _, r := range runes[1:] {
		if !isIdentifierContinue(r) {
			return false
		}
	}

	return true
}

func isIdentifierStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentifierContinue(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func (p *Parser) validateDepth(program *ast.Program) {
	type item struct {
		node  any
		depth int
	}

	stack := make([]item, 0, len(program.Statements))

	for _, statement := range program.Statements {
		stack = append(stack, item{node: statement, depth: 1})
	}

	for len(stack) > 0 {
		last := len(stack) - 1
		current := stack[last]
		stack = stack[:last]

		if current.depth > maxDepth {
			p.failAtPosition(nodePosition(current.node),
				"Struktur kode terlalu dalam.",
				"Sederhanakan ekspresi atau blok bersarang.")
			return
		}

		next := current.depth + 1

		switch node := current.node.(type) {
		case *ast.VarDecl:
			stack = append(stack, item{node: node.Value, depth: next})
		case *ast.Assign:
			stack = append(stack, item{node: node.Value, depth: next})
		case *ast.ExprStmt:
			stack = append(stack, item{node: node.Value, depth: next})
		case *ast.If:
			for _, branch := range node.Branches {
				stack = append(stack, item{node: branch.Condition, depth: next})
				for _, statement := range branch.Block {
					stack = append(stack, item{node: statement, depth: next})
				}
			}
			for _, statement := range node.Else {
				stack = append(stack, item{node: statement, depth: next})
			}
		case *ast.ForEach:
			stack = append(stack, item{node: node.Source, depth: next})
			for _, statement := range node.Block {
				stack = append(stack, item{node: statement, depth: next})
			}
		case *ast.While:
			stack = append(stack, item{node: node.Condition, depth: next})
			for _, statement := range node.Block {
				stack = append(stack, item{node: statement, depth: next})
			}
		case *ast.FuncDecl:
			for _, statement := range node.Body {
				stack = append(stack, item{node: statement, depth: next})
			}
		case *ast.Return:
			stack = append(stack, item{node: node.Value, depth: next})
		case *ast.ListLit:
			for _, element := range node.Elements {
				stack = append(stack, item{node: element, depth: next})
			}
		case *ast.Binary:
			stack = append(stack, item{node: node.Left, depth: next})
			stack = append(stack, item{node: node.Right, depth: next})
		case *ast.Unary:
			stack = append(stack, item{node: node.Operand, depth: next})
		case *ast.Call:
			for _, argument := range node.Args {
				stack = append(stack, item{node: argument, depth: next})
			}
		case *ast.MethodCall:
			stack = append(stack, item{node: node.Object, depth: next})
			for _, argument := range node.Args {
				stack = append(stack, item{node: argument, depth: next})
			}
		case *ast.Index:
			stack = append(stack, item{node: node.Object, depth: next})
			stack = append(stack, item{node: node.Index, depth: next})
		case *ast.RangeExpr:
			stack = append(stack, item{node: node.Start, depth: next})
			stack = append(stack, item{node: node.End, depth: next})
		}
	}
}

func (p *Parser) failAtPosition(pos ast.Position, message, suggestion string) {
	if p.err != nil {
		return
	}

	p.err = basaerr.New(basaerr.Syntax, message, pos.Line, pos.Column, suggestion, p.file)
}

func nodePosition(node any) ast.Position {
	switch value := node.(type) {
	case *ast.VarDecl:
		return value.Pos
	case *ast.Assign:
		return value.Pos
	case *ast.ExprStmt:
		return value.Pos
	case *ast.If:
		return value.Pos
	case *ast.ForEach:
		return value.Pos
	case *ast.While:
		return value.Pos
	case *ast.Continue:
		return value.Pos
	case *ast.Break:
		return value.Pos
	case *ast.FuncDecl:
		return value.Pos
	case *ast.Return:
		return value.Pos
	case *ast.Global:
		return value.Pos
	case *ast.NumberLit:
		return value.Pos
	case *ast.StringLit:
		return value.Pos
	case *ast.BoolLit:
		return value.Pos
	case *ast.NullLit:
		return value.Pos
	case *ast.ListLit:
		return value.Pos
	case *ast.VarRef:
		return value.Pos
	case *ast.Binary:
		return value.Pos
	case *ast.Unary:
		return value.Pos
	case *ast.Call:
		return value.Pos
	case *ast.MethodCall:
		return value.Pos
	case *ast.Index:
		return value.Pos
	case *ast.RangeExpr:
		return value.Pos
	default:
		return ast.Position{}
	}
}

func describeToken(token lexer.Token) string {
	switch token.Kind {
	case lexer.TokenEOF:
		return "akhir berkas"
	case lexer.TokenNumber:
		return fmt.Sprintf("angka %q", token.Text)
	case lexer.TokenString:
		return "teks"
	case lexer.TokenIdentifier:
		return fmt.Sprintf("identifier %q", token.Text)
	case lexer.TokenKeyword:
		return fmt.Sprintf("kata kunci %q", token.Text)
	case lexer.TokenOperator:
		return fmt.Sprintf("operator %q", token.Text)
	case lexer.TokenPunct:
		return fmt.Sprintf("tanda %q", token.Text)
	default:
		return "token"
	}
}
