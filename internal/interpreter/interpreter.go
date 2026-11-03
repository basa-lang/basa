package interpreter

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/basa-lang/basa/internal/ast"
	"github.com/basa-lang/basa/internal/basaerr"
	"github.com/basa-lang/basa/internal/builtins"
	"github.com/basa-lang/basa/internal/value"
)

const (
	maxCallDepth         = 1000
	maxRangeElements     = 10_000_000
	maxMaterializedRange = 1_000_000
	maxEvalDepth         = 10_000
	// MaxInputBytes is the largest input line that tanya and tanyaAngka accept.
	MaxInputBytes = 1 << 20
	// The cache budget counts source bytes. One budget is shared by the rune
	// cache and the rune-count cache. A cached []rune can retain up to four
	// times the source size, so four MiB keeps both caches bounded.
	maxCachedStringBytes  = 4 << 20
	maxStringCacheEntries = 64
)

// IO is the interpreter's input/output boundary.
type IO interface {
	Write(text string)
	ReadLine() (string, bool)
}

// writeErrorProvider is implemented by IO adapters that retain the first
// write failure, such as a full disk or a closed pipe.
type writeErrorProvider interface {
	WriteError() error
}

// lineWriter is implemented by IO adapters that can append a newline without
// copying a large display string.
type lineWriter interface {
	WriteLine(text string)
}

// readErrorProvider is implemented by IO adapters that retain the first
// non-EOF input failure.
type readErrorProvider interface {
	ReadError() error
}

type Cell struct {
	Value    value.Value
	TypeName string
}

type Scope struct {
	parent *Scope
	names  map[string]*Cell
}

func newScope(parent *Scope) *Scope {
	return &Scope{
		parent: parent,
		names:  make(map[string]*Cell),
	}
}

func (s *Scope) declare(name string, current value.Value, typeName string) {
	s.names[name] = &Cell{Value: current, TypeName: typeName}
}

func (s *Scope) lookup(name string) (*Scope, *Cell, bool) {
	if cell, ok := s.names[name]; ok {
		return s, cell, true
	}

	if s.parent != nil {
		return s.parent.lookup(name)
	}

	return nil, nil, false
}

func (s *Scope) all() map[string]string {
	result := make(map[string]string, len(s.names))

	for name, cell := range s.names {
		result[name] = cell.TypeName
	}

	return result
}

type FunctionInfo struct {
	Name            string
	Params          []ast.Param
	Body            []ast.Stmt
	DeclaredGlobals map[string]bool
	Node            *ast.FuncDecl
	Units           int
	File            string
}

// HostFunction is a native function supplied by an embedding host.
type HostFunction struct {
	Arity int
	Call  func(args []value.Value) (value.Value, error)
}

type returnSignal struct {
	value value.Value
}

func (s returnSignal) Error() string {
	return "return"
}

type breakSignal struct{}

func (breakSignal) Error() string {
	return "break"
}

type continueSignal struct{}

func (continueSignal) Error() string {
	return "continue"
}

type Interpreter struct {
	global           *Scope
	functions        map[string]*FunctionInfo
	hostFunctions    map[string]HostFunction
	io               IO
	file             string
	depth            int
	evalDepth        int
	steps            int
	stepLimit        int
	deadline         time.Time
	deadlineTicks    int
	stringRunes      map[string][]rune
	stringRuneBytes  int
	stringCounts     map[string]int
	stringCountBytes int
	stateUnits       int
	globalsVersion   int
	globalsCache     map[string]string
	globalsCachedAt  int
	functionsCache   map[string][]ast.Param
	functionsCached  int
	functionsVer     int
}

func New(io IO, file string) *Interpreter {
	return &Interpreter{
		global:        newScope(nil),
		functions:     make(map[string]*FunctionInfo),
		hostFunctions: make(map[string]HostFunction),
		io:            io,
		file:          file,
		stringRunes:   make(map[string][]rune),
		stringCounts:  make(map[string]int),
	}
}

// SetStepLimit bounds the number of executed statements and loop iterations in
// each Run call. A zero or negative limit means unlimited. This is an optional
// host-level safety valve for embedding the interpreter in a service; it does
// not replace process or WASM isolation for untrusted programs.
func (i *Interpreter) SetStepLimit(limit int) {
	i.stepLimit = limit
}

// SetDeadline installs a cooperative wall-clock deadline. It is checked
// periodically during statements/loop iterations and inside large display,
// copy, and range loops. A zero deadline means unlimited. The deadline is a
// safety valve for embedders, not a real-time guarantee and not a replacement
// for process or WASM limits.
func (i *Interpreter) SetDeadline(deadline time.Time) {
	i.deadline = deadline
	i.deadlineTicks = 0
}

// SetHostFunctions installs native functions for this interpreter. Host
// functions are trusted code and are not covered by the language limits.
func (i *Interpreter) SetHostFunctions(functions map[string]HostFunction) {
	i.hostFunctions = functions
}

// SetFile changes the file name used by runtime diagnostics. The public API
// uses it when one engine runs programs with different file names.
func (i *Interpreter) SetFile(file string) {
	i.file = file
}

func (i *Interpreter) deadlineExpired() bool {
	return !i.deadline.IsZero() && time.Now().After(i.deadline)
}

// chargeDeadline counts evaluated expressions and statements. Checking every
// 64 charges bounds a single statement that contains many expensive
// subexpressions, which a statement-only deadline check would miss.
func (i *Interpreter) chargeDeadline(pos ast.Position) error {
	if i.deadline.IsZero() {
		return nil
	}

	i.deadlineTicks++

	if i.deadlineTicks < 64 {
		return nil
	}

	i.deadlineTicks = 0

	if time.Now().After(i.deadline) {
		return i.deadlineError(pos)
	}

	return nil
}

func (i *Interpreter) deadlineError(pos ast.Position) error {
	return i.runtime(pos,
		"Batas waktu eksekusi terlampaui.",
		"Host menetapkan deadline; periksa program atau naikkan deadline.")
}

func (i *Interpreter) Run(program *ast.Program) (value.Value, error) {
	i.steps = 0

	if i.deadlineExpired() {
		return nil, i.deadlineError(ast.Position{})
	}

	i.registerFunctions(program)

	last := value.Value(value.Nothing)

	for _, statement := range program.Statements {
		if _, ok := statement.(*ast.FuncDecl); ok {
			last = value.Nothing
			continue
		}

		result, err := i.executeStatement(statement, i.global, nil)

		if err != nil {
			return nil, err
		}

		if _, ok := statement.(*ast.ExprStmt); ok {
			last = result
		} else {
			last = value.Nothing
		}
	}

	return last, nil
}

// write forwards output to the IO adapter and turns a retained write failure
// into a runtime error. Silently dropping output would corrupt pipelines that
// treat a zero exit code as successful delivery.
func (i *Interpreter) write(pos ast.Position, text string) error {
	i.io.Write(text)
	return i.writeError(pos)
}

// writeLine appends a newline without building a second copy of text. The
// fallback keeps custom IO adapters that implement only Write working.
func (i *Interpreter) writeLine(pos ast.Position, text string) error {
	if writer, ok := i.io.(lineWriter); ok {
		writer.WriteLine(text)
	} else {
		i.io.Write(text + "\n")
	}

	return i.writeError(pos)
}

func (i *Interpreter) writeError(pos ast.Position) error {
	provider, ok := i.io.(writeErrorProvider)

	if !ok {
		return nil
	}

	if err := provider.WriteError(); err != nil {
		return i.runtime(pos,
			fmt.Sprintf("Keluaran tidak dapat ditulis: %v.", err),
			"Periksa ruang disk, izin tulis, dan tujuan keluaran.")
	}

	return nil
}

func (i *Interpreter) inputError(pos ast.Position) error {
	provider, ok := i.io.(readErrorProvider)

	if !ok {
		return nil
	}

	if err := provider.ReadError(); err != nil {
		return i.runtime(pos,
			fmt.Sprintf("Input tidak dapat dibaca: %v.", err),
			"Periksa sumber input dan coba lagi.")
	}

	return nil
}

func (i *Interpreter) runesFor(text string) []rune {
	if cached, found := i.stringRunes[text]; found {
		return cached
	}

	runes := []rune(text)

	if len(text) > maxCachedStringBytes {
		return runes
	}

	i.trimStringCaches(len(text))
	i.stringRunes[text] = runes
	i.stringRuneBytes += len(text)
	return runes
}

func (i *Interpreter) countRunes(text string) int {
	if count, found := i.stringCounts[text]; found {
		return count
	}

	count := utf8.RuneCountInString(text)

	if len(text) > maxCachedStringBytes {
		return count
	}

	i.trimStringCaches(len(text))
	i.stringCounts[text] = count
	i.stringCountBytes += len(text)
	return count
}

func (i *Interpreter) trimStringCaches(extra int) {
	entries := len(i.stringRunes) + len(i.stringCounts)
	bytes := i.stringRuneBytes + i.stringCountBytes

	if entries >= maxStringCacheEntries || bytes+extra > maxCachedStringBytes {
		i.stringRunes = make(map[string][]rune)
		i.stringRuneBytes = 0
		i.stringCounts = make(map[string]int)
		i.stringCountBytes = 0
	}
}

// Globals returns a read-only view of global names and annotations. The map is
// reused and updated in place. Callers must not mutate or retain it across runs.
func (i *Interpreter) Globals() map[string]string {
	if i.globalsCache == nil || i.globalsCachedAt != i.globalsVersion {
		i.globalsCache = i.global.all()
		i.globalsCachedAt = i.globalsVersion
	}

	return i.globalsCache
}

// Functions returns a read-only view of function parameters. The map is reused
// and updated in place. Callers must not mutate or retain it across runs.
func (i *Interpreter) Functions() map[string][]ast.Param {
	if i.functionsCache == nil || i.functionsCached != i.functionsVer {
		result := make(map[string][]ast.Param, len(i.functions))

		for name, function := range i.functions {
			result[name] = function.Params
		}

		i.functionsCache = result
		i.functionsCached = i.functionsVer
	}

	return i.functionsCache
}

// StateUnits returns the current symbol-table budget usage. A unit counts one
// global or function, the byte length of its name, and the byte length of each
// parameter name. It is not a memory bound for values or function bodies.
func (i *Interpreter) StateUnits() int {
	return i.stateUnits
}

// StateVersion changes when the checker-visible global or function state
// changes. It lets an embedder cache a successful static check.
func (i *Interpreter) StateVersion() int {
	return i.globalsVersion + i.functionsVer
}

// GlobalsVersion changes when a global name or annotation changes.
func (i *Interpreter) GlobalsVersion() int {
	return i.globalsVersion
}

// FunctionsVersion changes when a function name or parameter list changes.
func (i *Interpreter) FunctionsVersion() int {
	return i.functionsVer
}

func (i *Interpreter) registerFunctions(program *ast.Program) {
	registeredFunctions := make([]*ast.FuncDecl, 0)
	changedFunctions := make([]*ast.FuncDecl, 0)

	for _, statement := range program.Statements {
		function, ok := statement.(*ast.FuncDecl)
		if !ok {
			continue
		}

		existing, exists := i.functions[function.Name]

		if exists && existing.Node == function {
			existing.File = i.file
			continue
		}

		units := functionUnits(function)
		declaredGlobals := make(map[string]bool)

		for _, item := range function.Body {
			if global, ok := item.(*ast.Global); ok {
				declaredGlobals[global.Name] = true
			}
		}

		if exists {
			i.stateUnits -= existing.Units
		}

		i.functions[function.Name] = &FunctionInfo{
			Name:            function.Name,
			Params:          function.Params,
			Body:            function.Body,
			DeclaredGlobals: declaredGlobals,
			Node:            function,
			Units:           units,
			File:            i.file,
		}
		i.stateUnits += units
		registeredFunctions = append(registeredFunctions, function)

		if !exists || !sameParams(existing.Params, function.Params) {
			changedFunctions = append(changedFunctions, function)
		}
	}

	if len(registeredFunctions) == 0 {
		return
	}

	if len(changedFunctions) > 0 {
		i.functionsVer++

		if i.functionsCache != nil && i.functionsCached == i.functionsVer-1 {
			for _, function := range registeredFunctions {
				i.functionsCache[function.Name] = function.Params
			}

			i.functionsCached = i.functionsVer
		}

		return
	}

	// A body-only replacement keeps the state version, but the cached
	// parameter positions still point at the old syntax tree.
	if i.functionsCache != nil && i.functionsCached == i.functionsVer {
		for _, function := range registeredFunctions {
			i.functionsCache[function.Name] = function.Params
		}
	}
}

func functionUnits(function *ast.FuncDecl) int {
	units := 1 + len(function.Name)

	for _, param := range function.Params {
		units += len(param.Name)
	}

	return units
}

func sameParams(left, right []ast.Param) bool {
	if len(left) != len(right) {
		return false
	}

	for index := range left {
		if left[index].Name != right[index].Name || left[index].TypeName != right[index].TypeName {
			return false
		}
	}

	return true
}

func (i *Interpreter) executeStatement(
	statement ast.Stmt,
	scope *Scope,
	globals map[string]bool,
) (value.Value, error) {
	if err := i.enterDepth(statementPosition(statement)); err != nil {
		return nil, err
	}

	defer func() {
		i.evalDepth--
	}()

	if err := i.tick(statementPosition(statement)); err != nil {
		return nil, err
	}

	switch node := statement.(type) {
	case *ast.VarDecl:
		current, err := i.eval(node.Value, scope)

		if err != nil {
			return nil, err
		}

		current, err = i.ensureValue(current, node.Pos, "simpan")

		if err != nil {
			return nil, err
		}

		if node.TypeName != "" && !value.MatchesType(current, node.TypeName) {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Variabel %q dianotasi %s, tetapi diberi nilai %s.",
					node.Name, node.TypeName, value.Describe(current)),
				fmt.Sprintf("Berikan nilai bertipe %s.", node.TypeName))
		}

		previous, exists := scope.names[node.Name]
		scope.declare(node.Name, current, node.TypeName)

		if scope == i.global {
			if !exists {
				i.stateUnits += 1 + len(node.Name)
			}

			if !exists || previous.TypeName != node.TypeName {
				i.globalsVersion++

				if i.globalsCache != nil && i.globalsCachedAt == i.globalsVersion-1 {
					i.globalsCache[node.Name] = node.TypeName
					i.globalsCachedAt = i.globalsVersion
				}
			}
		}

		return value.Nothing, nil

	case *ast.Assign:
		current, err := i.eval(node.Value, scope)

		if err != nil {
			return nil, err
		}

		current, err = i.ensureValue(current, node.Pos, "assignment")

		if err != nil {
			return nil, err
		}

		targetScope, cell, found := scope.lookup(node.Name)

		if !found {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Variabel %q belum dideklarasikan.", node.Name),
				fmt.Sprintf("Deklarasikan dengan simpan %s = ... terlebih dahulu.", node.Name))
		}

		if targetScope == i.global && globals != nil && !globals[node.Name] {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Variabel global %q diubah tanpa deklarasi global.", node.Name),
				fmt.Sprintf("Tambahkan global %s sebelum assignment pertama ke nama itu.", node.Name))
		}

		if cell.TypeName != "" && !value.MatchesType(current, cell.TypeName) {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Variabel %q bertipe %s, tetapi diberi nilai %s.",
					node.Name, cell.TypeName, value.Describe(current)),
				fmt.Sprintf("Berikan nilai bertipe %s.", cell.TypeName))
		}

		cell.Value = current
		return value.Nothing, nil

	case *ast.ExprStmt:
		return i.eval(node.Value, scope)

	case *ast.If:
		for _, branch := range node.Branches {
			matched, err := i.condition(branch.Condition, scope)

			if err != nil {
				return nil, err
			}

			if matched {
				if err := i.executeBlock(branch.Block, scope, globals); err != nil {
					return nil, err
				}

				return value.Nothing, nil
			}
		}

		if node.Else != nil {
			if err := i.executeBlock(node.Else, scope, globals); err != nil {
				return nil, err
			}
		}

		return value.Nothing, nil

	case *ast.ForEach:
		if rangeExpression, ok := node.Source.(*ast.RangeExpr); ok {
			start, end, err := i.evalRangeBounds(rangeExpression, scope, maxRangeElements)

			if err != nil {
				return nil, err
			}

			loopScope := newScope(scope)
			loopScope.declare(node.Name, value.Nothing, "")

			for current := start; current <= end; current++ {
				if err := i.tick(node.Pos); err != nil {
					return nil, err
				}

				_, cell, found := loopScope.lookup(node.Name)

				if found {
					cell.Value = float64(current)
				}

				stop, err := i.runLoopIteration(node.Block, loopScope, globals)

				if err != nil {
					return nil, err
				}

				if stop {
					break
				}

				if current == end {
					break
				}
			}

			return value.Nothing, nil
		}

		source, err := i.eval(node.Source, scope)

		if err != nil {
			return nil, err
		}

		source, err = i.ensureValue(source, node.Pos, "pengulangan")

		if err != nil {
			return nil, err
		}

		list, ok := source.(*value.List)
		if !ok {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Pengulangan membutuhkan list, bukan %s.", value.Describe(source)),
				"Gunakan range seperti 1..5 atau sebuah list.")
		}

		snapshot := append([]value.Value(nil), list.Elements...)
		loopScope := newScope(scope)
		loopScope.declare(node.Name, value.Nothing, "")

		for _, element := range snapshot {
			if err := i.tick(node.Pos); err != nil {
				return nil, err
			}

			_, cell, found := loopScope.lookup(node.Name)

			if found {
				cell.Value = element
			}

			stop, err := i.runLoopIteration(node.Block, loopScope, globals)

			if err != nil {
				return nil, err
			}

			if stop {
				break
			}
		}

		return value.Nothing, nil

	case *ast.While:
		for {
			if err := i.tick(node.Pos); err != nil {
				return nil, err
			}

			matched, err := i.condition(node.Condition, scope)

			if err != nil {
				return nil, err
			}

			if !matched {
				break
			}

			stop, err := i.runLoopIteration(node.Block, scope, globals)

			if err != nil {
				return nil, err
			}

			if stop {
				break
			}
		}

		return value.Nothing, nil

	case *ast.Continue:
		return nil, continueSignal{}

	case *ast.Break:
		return nil, breakSignal{}

	case *ast.Return:
		current, err := i.eval(node.Value, scope)

		if err != nil {
			return nil, err
		}

		current, err = i.ensureValue(current, node.Pos, "kembalikan")

		if err != nil {
			return nil, err
		}

		return nil, returnSignal{value: current}

	case *ast.Global:
		return value.Nothing, nil

	case *ast.FuncDecl:
		return value.Nothing, nil
	}

	return value.Nothing, nil
}

func (i *Interpreter) executeBlock(
	block []ast.Stmt,
	parent *Scope,
	globals map[string]bool,
) error {
	scope := newScope(parent)

	for _, statement := range block {
		if _, err := i.executeStatement(statement, scope, globals); err != nil {
			return err
		}
	}

	return nil
}

// enterDepth consumes one slot from the shared expression and block budget.
// Counting both is necessary: a recursive function with deeply nested blocks
// can exhaust the native stack even when every individual expression is
// shallow. The caller must decrement evalDepth when it returns.
func (i *Interpreter) enterDepth(pos ast.Position) error {
	i.evalDepth++

	if i.evalDepth > maxEvalDepth {
		i.evalDepth--
		return i.runtime(pos,
			fmt.Sprintf("Kedalaman evaluasi atau blok terlalu dalam (batas %d).", maxEvalDepth),
			"Sederhanakan ekspresi atau blok bersarang, atau kurangi kedalaman rekursi.")
	}

	if err := i.chargeDeadline(pos); err != nil {
		i.evalDepth--
		return err
	}

	return nil
}

// tick consumes one unit of the optional host step budget.
func (i *Interpreter) tick(pos ast.Position) error {
	if i.stepLimit <= 0 && i.deadline.IsZero() {
		return nil
	}

	if i.stepLimit > 0 {
		i.steps++

		if i.steps > i.stepLimit {
			return i.runtime(pos,
				fmt.Sprintf("Batas langkah eksekusi terlampaui (batas %d).", i.stepLimit),
				"Sederhanakan perulangan atau naikkan batas langkah pada host.")
		}
	}

	return i.chargeDeadline(pos)
}

func (i *Interpreter) eval(expression ast.Expr, scope *Scope) (value.Value, error) {
	if err := i.enterDepth(expressionPosition(expression)); err != nil {
		return nil, err
	}

	defer func() {
		i.evalDepth--
	}()

	switch node := expression.(type) {
	case *ast.NumberLit:
		return node.Value, nil

	case *ast.StringLit:
		if len(node.Parts) == 1 &&
			!node.Parts[0].IsVar &&
			len(node.Parts[0].Text) <= value.MaxStringBytes {
			return node.Parts[0].Text, nil
		}

		var builder strings.Builder

		for _, part := range node.Parts {
			if !part.IsVar {
				builder.WriteString(part.Text)
			} else {
				_, cell, found := scope.lookup(part.Text)

				if !found {
					return nil, i.runtime(node.Pos,
						fmt.Sprintf("Variabel %q di dalam teks belum dideklarasikan.", part.Text),
						fmt.Sprintf("Deklarasikan dengan simpan %s = ... terlebih dahulu.", part.Text))
				}

				displayed, stopped := value.DisplayWithStop(cell.Value, false, i.deadlineExpired)

				if stopped {
					return nil, i.deadlineError(node.Pos)
				}

				builder.WriteString(displayed)
			}

			if builder.Len() > value.MaxStringBytes {
				return nil, i.runtime(node.Pos,
					fmt.Sprintf("String terlalu panjang (batas %d byte).", value.MaxStringBytes),
					"Pecah teks menjadi bagian yang lebih kecil.")
			}
		}

		return builder.String(), nil

	case *ast.BoolLit:
		return node.Value, nil

	case *ast.NullLit:
		return value.Null, nil

	case *ast.ListLit:
		elements := make([]value.Value, len(node.Elements))

		for index, element := range node.Elements {
			current, err := i.eval(element, scope)

			if err != nil {
				return nil, err
			}

			current, err = i.ensureValue(current, expressionPosition(element), "list")

			if err != nil {
				return nil, err
			}

			elements[index] = current
		}

		return &value.List{Elements: elements}, nil

	case *ast.VarRef:
		_, cell, found := scope.lookup(node.Name)

		if !found {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Variabel %q belum dideklarasikan.", node.Name),
				fmt.Sprintf("Deklarasikan dengan simpan %s = ... terlebih dahulu.", node.Name))
		}

		return cell.Value, nil

	case *ast.Unary:
		current, err := i.eval(node.Operand, scope)

		if err != nil {
			return nil, err
		}

		current, err = i.ensureValue(current, node.Pos, "operator")

		if err != nil {
			return nil, err
		}

		if node.Operator == "-" {
			number, ok := current.(float64)

			if !ok {
				return nil, i.runtime(node.Pos,
					fmt.Sprintf("Operator - hanya berlaku untuk number, bukan %s.", value.Describe(current)), "")
			}

			return -number, nil
		}

		boolean, ok := current.(bool)

		if !ok {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Operator %s hanya berlaku untuk boolean, bukan %s.",
					node.Operator, value.Describe(current)), "")
		}

		return !boolean, nil

	case *ast.Binary:
		return i.evalBinary(node, scope)

	case *ast.RangeExpr:
		return i.evalRange(node, scope)

	case *ast.Call:
		return i.evalCall(node, scope)

	case *ast.MethodCall:
		object, err := i.eval(node.Object, scope)

		if err != nil {
			return nil, err
		}

		object, err = i.ensureValue(object, node.Pos, "method")

		if err != nil {
			return nil, err
		}

		list, ok := object.(*value.List)

		if !ok {
			return nil, i.runtime(expressionPosition(node.Object),
				fmt.Sprintf("Method .%s hanya berlaku untuk list, bukan %s.",
					node.Name, value.Describe(object)), "")
		}

		switch node.Name {
		case "tambah":
			if len(node.Args) != 1 {
				return nil, i.runtime(node.Pos,
					fmt.Sprintf("Method tambah membutuhkan 1 argumen, bukan %d.", len(node.Args)), "")
			}

			argument, err := i.eval(node.Args[0], scope)

			if err != nil {
				return nil, err
			}

			argument, err = i.ensureValue(argument, node.Pos, "tambah")

			if err != nil {
				return nil, err
			}

			if err := i.rejectCycle(list, argument, node.Pos); err != nil {
				return nil, err
			}

			list.Elements = append(list.Elements, argument)
			return value.Nothing, nil

		case "ganti":
			if len(node.Args) != 2 {
				return nil, i.runtime(node.Pos,
					fmt.Sprintf("Method ganti membutuhkan 2 argumen, bukan %d.", len(node.Args)), "")
			}

			indexValue, err := i.eval(node.Args[0], scope)

			if err != nil {
				return nil, err
			}

			indexValue, err = i.ensureValue(indexValue, node.Pos, "ganti")

			if err != nil {
				return nil, err
			}

			argument, err := i.eval(node.Args[1], scope)

			if err != nil {
				return nil, err
			}

			argument, err = i.ensureValue(argument, node.Pos, "ganti")

			if err != nil {
				return nil, err
			}

			index, err := i.indexNumber(indexValue, expressionPosition(node.Args[0]))

			if err != nil {
				return nil, err
			}

			position, err := i.listIndex(index, len(list.Elements), expressionPosition(node.Args[0]))

			if err != nil {
				return nil, err
			}

			if err := i.rejectCycle(list, argument, node.Pos); err != nil {
				return nil, err
			}

			list.Elements[position] = argument
			return value.Nothing, nil

		default:
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Method %q tidak dikenal.", node.Name),
				"Gunakan method tambah atau ganti untuk list.")
		}

	case *ast.Index:
		object, err := i.eval(node.Object, scope)

		if err != nil {
			return nil, err
		}

		object, err = i.ensureValue(object, node.Pos, "indeks")

		if err != nil {
			return nil, err
		}

		indexValue, err := i.eval(node.Index, scope)

		if err != nil {
			return nil, err
		}

		indexValue, err = i.ensureValue(indexValue, node.Pos, "indeks")

		if err != nil {
			return nil, err
		}

		index, err := i.indexNumber(indexValue, expressionPosition(node.Index))

		if err != nil {
			return nil, err
		}

		switch collection := object.(type) {
		case *value.List:
			position, err := i.listIndex(index, len(collection.Elements), node.Pos)

			if err != nil {
				return nil, err
			}

			return collection.Elements[position], nil

		case string:
			if len(collection) <= maxCachedStringBytes {
				characters := i.runesFor(collection)
				length := len(characters)

				if index >= float64(length) {
					return nil, i.invalidStringIndex(node.Pos, length, index)
				}

				return string(characters[int(index)]), nil
			}

			// Large strings are indexed without building a []rune copy. The
			// byte-length comparison rejects huge indices before converting to
			// int, and the scan stops at the requested rune.
			if index >= float64(len(collection)) {
				return nil, i.invalidStringIndex(node.Pos, utf8.RuneCountInString(collection), index)
			}

			target := int(index)
			offset := 0

			for current := 0; current <= target; current++ {
				if offset >= len(collection) {
					return nil, i.invalidStringIndex(node.Pos, utf8.RuneCountInString(collection), index)
				}

				character, size := utf8.DecodeRuneInString(collection[offset:])

				if current == target {
					return string(character), nil
				}

				offset += size
			}
		}

		return nil, i.runtime(expressionPosition(node.Object),
			fmt.Sprintf("Indeks hanya berlaku untuk list atau string, bukan %s.", value.Describe(object)), "")
	}

	return nil, i.runtime(expressionPosition(expression), "Ekspresi tidak dikenal.", "")
}

func (i *Interpreter) invalidStringIndex(pos ast.Position, length int, index float64) error {
	if length == 0 {
		return i.runtime(pos,
			"String kosong tidak memiliki karakter.",
			"Periksa panjang string sebelum mengakses indeks.")
	}

	return i.runtime(pos,
		fmt.Sprintf("String hanya memiliki %d karakter (indeks 0 sampai %d), sedangkan program meminta karakter ke-%s.",
			length, length-1, value.NumberString(index)),
		"Periksa kembali indeks yang digunakan.")
}

func (i *Interpreter) evalBinary(node *ast.Binary, scope *Scope) (value.Value, error) {
	left, err := i.eval(node.Left, scope)

	if err != nil {
		return nil, err
	}

	left, err = i.ensureValue(left, expressionPosition(node.Left), "operator")

	if err != nil {
		return nil, err
	}

	if node.Operator == "dan" || node.Operator == "&&" {
		boolean, ok := left.(bool)

		if !ok {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Operator %s hanya menerima boolean, bukan %s.",
					node.Operator, value.Describe(left)), "")
		}

		if !boolean {
			return false, nil
		}

		right, err := i.eval(node.Right, scope)

		if err != nil {
			return nil, err
		}

		right, err = i.ensureValue(right, expressionPosition(node.Right), "operator")

		if err != nil {
			return nil, err
		}

		rightBoolean, ok := right.(bool)

		if !ok {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Operator %s hanya menerima boolean, bukan %s.",
					node.Operator, value.Describe(right)), "")
		}

		return rightBoolean, nil
	}

	if node.Operator == "atau" || node.Operator == "||" {
		boolean, ok := left.(bool)

		if !ok {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Operator %s hanya menerima boolean, bukan %s.",
					node.Operator, value.Describe(left)), "")
		}

		if boolean {
			return true, nil
		}

		right, err := i.eval(node.Right, scope)

		if err != nil {
			return nil, err
		}

		right, err = i.ensureValue(right, expressionPosition(node.Right), "operator")

		if err != nil {
			return nil, err
		}

		rightBoolean, ok := right.(bool)

		if !ok {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Operator %s hanya menerima boolean, bukan %s.",
					node.Operator, value.Describe(right)), "")
		}

		return rightBoolean, nil
	}

	right, err := i.eval(node.Right, scope)

	if err != nil {
		return nil, err
	}

	right, err = i.ensureValue(right, expressionPosition(node.Right), "operator")

	if err != nil {
		return nil, err
	}

	switch node.Operator {
	case "==":
		return value.Equal(left, right), nil

	case "!=":
		return !value.Equal(left, right), nil

	case "+":
		if leftNumber, ok := left.(float64); ok {
			if rightNumber, ok := right.(float64); ok {
				return i.integerArithmetic(leftNumber+rightNumber, leftNumber, rightNumber, "+", node.Pos)
			}
		}

		if leftText, ok := left.(string); ok {
			if rightText, ok := right.(string); ok {
				if len(leftText)+len(rightText) > value.MaxStringBytes {
					return nil, i.runtime(node.Pos,
						fmt.Sprintf("String terlalu panjang (batas %d byte).", value.MaxStringBytes),
						"Pecah teks menjadi bagian yang lebih kecil.")
				}

				return leftText + rightText, nil
			}
		}

		return nil, i.runtime(node.Pos,
			fmt.Sprintf("Operator + tidak dapat menggabungkan %s dengan %s.",
				value.Describe(left), value.Describe(right)),
			"Gunakan interpolasi seperti \"Halo {nama}\" untuk mencampur teks dan nilai.")

	case "-", "*", "/", "%":
		leftNumber, leftOK := left.(float64)
		rightNumber, rightOK := right.(float64)

		if !leftOK || !rightOK {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Operator %s hanya berlaku untuk number, bukan %s dan %s.",
					node.Operator, value.Describe(left), value.Describe(right)), "")
		}

		if (node.Operator == "/" || node.Operator == "%") && rightNumber == 0 {
			return nil, i.runtime(node.Pos,
				"Pembagian atau modulo dengan nol tidak diperbolehkan.",
				"Periksa nilai pembagi.")
		}

		switch node.Operator {
		case "-":
			return i.integerArithmetic(leftNumber-rightNumber, leftNumber, rightNumber, "-", node.Pos)
		case "*":
			return i.integerArithmetic(leftNumber*rightNumber, leftNumber, rightNumber, "*", node.Pos)
		case "/":
			return i.finiteNumber(leftNumber/rightNumber, node.Pos)
		default:
			// math.Mod keeps the sign of the dividend. Python, which Basa
			// follows, keeps the sign of the divisor, so adjust only when the
			// remainder is nonzero and the signs differ.
			remainder := math.Mod(leftNumber, rightNumber)

			if remainder != 0 && (remainder < 0) != (rightNumber < 0) {
				remainder += rightNumber
			}

			return i.finiteNumber(remainder, node.Pos)
		}

	case "<", ">", "<=", ">=":
		if leftNumber, ok := left.(float64); ok {
			if rightNumber, ok := right.(float64); ok {
				return compareNumbers(node.Operator, leftNumber, rightNumber), nil
			}
		}

		if leftText, ok := left.(string); ok {
			if rightText, ok := right.(string); ok {
				return compareStrings(node.Operator, leftText, rightText), nil
			}
		}

		return nil, i.runtime(node.Pos,
			fmt.Sprintf("Operator %s tidak dapat membandingkan %s dengan %s.",
				node.Operator, value.Describe(left), value.Describe(right)), "")
	}

	return nil, i.runtime(node.Pos, fmt.Sprintf("Operator %q tidak dikenal.", node.Operator), "")
}

func (i *Interpreter) evalRangeBounds(
	node *ast.RangeExpr,
	scope *Scope,
	limit int64,
) (int64, int64, error) {
	startValue, err := i.eval(node.Start, scope)

	if err != nil {
		return 0, 0, err
	}

	startValue, err = i.ensureValue(startValue, node.Pos, "range")

	if err != nil {
		return 0, 0, err
	}

	endValue, err := i.eval(node.End, scope)

	if err != nil {
		return 0, 0, err
	}

	endValue, err = i.ensureValue(endValue, node.Pos, "range")

	if err != nil {
		return 0, 0, err
	}

	start, startOK := startValue.(float64)
	end, endOK := endValue.(float64)

	if !startOK || !endOK {
		return 0, 0, i.runtime(node.Pos,
			fmt.Sprintf("Ujung range harus number, bukan %s dan %s.",
				value.Describe(startValue), value.Describe(endValue)), "")
	}

	if math.Trunc(start) != start || math.Trunc(end) != end {
		return 0, 0, i.runtime(node.Pos, "Ujung range harus bilangan bulat.",
			"Gunakan angka bulat seperti 1..5.")
	}

	// Descending ranges are empty, so their endpoints never need conversion
	// to int64. Equal endpoints produce exactly one element and are valid for
	// any integral float64 that fits int64, including values above 2^53-1 that
	// exponent syntax can express exactly.
	if start > end {
		return 0, -1, nil
	}

	if start == end {
		// float64(MaxInt64) rounds up to 2^63, so compare with the exact
		// power-of-two boundary instead. Values in [2^63-1024, 2^63) are
		// representable and fit int64; 2^63 itself must be rejected.
		const int64Limit = 9223372036854775808.0

		if start < -int64Limit || start >= int64Limit {
			return 0, 0, i.runtime(node.Pos, "Ujung range terlalu besar.",
				"Gunakan selagi untuk rentang yang sangat besar.")
		}

		single := int64(start)
		return single, single, nil
	}

	// Distinct ascending endpoints must be safe integers so every increment is
	// exact and the element count cannot overflow.
	if math.Abs(start) > value.MaxSafeInteger || math.Abs(end) > value.MaxSafeInteger {
		return 0, 0, i.runtime(node.Pos, "Ujung range terlalu besar.",
			"Gunakan selagi untuk rentang yang sangat besar.")
	}

	startInteger := int64(start)
	endInteger := int64(end)

	size := endInteger - startInteger + 1

	if size > limit {
		return 0, 0, i.runtime(node.Pos,
			fmt.Sprintf("Range terlalu besar: %s elemen. Batasnya %d.",
				strconv.FormatInt(size, 10), limit),
			"Gunakan selagi untuk rentang yang sangat besar.")
	}

	return startInteger, endInteger, nil
}

func (i *Interpreter) evalRange(node *ast.RangeExpr, scope *Scope) (value.Value, error) {
	startInteger, endInteger, err := i.evalRangeBounds(node, scope, maxMaterializedRange)

	if err != nil {
		return nil, err
	}

	if startInteger > endInteger {
		return &value.List{Elements: []value.Value{}}, nil
	}

	size := endInteger - startInteger + 1
	elements := make([]value.Value, 0, int(size))

	counter := 0

	for current := startInteger; ; current++ {
		if !i.deadline.IsZero() {
			counter++

			if counter >= 4096 {
				counter = 0

				if i.deadlineExpired() {
					return nil, i.deadlineError(node.Pos)
				}
			}
		}

		elements = append(elements, float64(current))

		if current == endInteger {
			break
		}
	}

	return &value.List{Elements: elements}, nil
}

func (i *Interpreter) evalCall(node *ast.Call, scope *Scope) (value.Value, error) {
	args := make([]value.Value, len(node.Args))

	for index, argument := range node.Args {
		current, err := i.eval(argument, scope)

		if err != nil {
			return nil, err
		}

		current, err = i.ensureValue(current, expressionPosition(argument), "argumen")

		if err != nil {
			return nil, err
		}

		args[index] = current
	}

	if function, exists := i.functions[node.Name]; exists {
		return i.callFunction(function, args, node.Pos)
	}

	if host, exists := i.hostFunctions[node.Name]; exists {
		if len(args) != host.Arity {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Fungsi host %s membutuhkan %d argumen, bukan %d.",
					node.Name, host.Arity, len(args)), "")
		}

		return i.callHostFunction(host, args, node.Pos, node.Name)
	}

	arity, isBuiltin := builtins.Arity[node.Name]

	if !isBuiltin {
		return nil, i.runtime(node.Pos,
			fmt.Sprintf("Fungsi %q tidak dikenal.", node.Name),
			"Periksa nama fungsi atau gunakan fungsi bawaan.")
	}

	if len(args) != arity {
		return nil, i.runtime(node.Pos,
			fmt.Sprintf("Fungsi %s membutuhkan %d argumen, bukan %d.",
				node.Name, arity, len(args)), "")
	}

	switch node.Name {
	case "tampilkan", "print":
		displayed, stopped := value.DisplayWithStop(args[0], false, i.deadlineExpired)

		if stopped {
			return nil, i.deadlineError(node.Pos)
		}

		if err := i.writeLine(node.Pos, displayed); err != nil {
			return nil, err
		}

		return value.Nothing, nil

	case "tanya":
		prompt, ok := args[0].(string)

		if !ok {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Prompt tanya harus string, bukan %s.", value.Describe(args[0])), "")
		}

		if err := i.write(node.Pos, prompt); err != nil {
			return nil, err
		}

		line, ok := i.io.ReadLine()

		if err := i.inputError(node.Pos); err != nil {
			return nil, err
		}

		if ok && len(line) > MaxInputBytes {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Input terlalu panjang (batas %d byte).", MaxInputBytes),
				"Pecah input menjadi bagian yang lebih kecil.")
		}

		if ok && !utf8.ValidString(line) {
			return nil, i.runtime(node.Pos,
				"Input bukan UTF-8 yang sah.",
				"Masukkan teks UTF-8 yang valid.")
		}

		if !ok {
			return nil, i.runtime(node.Pos,
				"Tidak ada input yang tersedia.",
				"Jalankan program dengan input, atau periksa kembali pemakaian tanya.")
		}

		return line, nil

	case "tanyaAngka":
		prompt, ok := args[0].(string)

		if !ok {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Prompt tanyaAngka harus string, bukan %s.", value.Describe(args[0])), "")
		}

		for {
			if err := i.tick(node.Pos); err != nil {
				return nil, err
			}

			if err := i.write(node.Pos, prompt); err != nil {
				return nil, err
			}

			line, ok := i.io.ReadLine()

			if err := i.inputError(node.Pos); err != nil {
				return nil, err
			}

			if ok && len(line) > MaxInputBytes {
				return nil, i.runtime(node.Pos,
					fmt.Sprintf("Input terlalu panjang (batas %d byte).", MaxInputBytes),
					"Pecah input menjadi bagian yang lebih kecil.")
			}

			if ok && !utf8.ValidString(line) {
				return nil, i.runtime(node.Pos,
					"Input bukan UTF-8 yang sah.",
					"Masukkan teks UTF-8 yang valid.")
			}

			if !ok {
				return nil, i.runtime(node.Pos,
					"Tidak ada input yang tersedia.",
					"Jalankan program dengan input, atau periksa kembali pemakaian tanyaAngka.")
			}

			number, valid := value.ParseNumber(line)

			if valid {
				return number, nil
			}

			if err := i.write(node.Pos, "Masukan bukan angka yang sah. Silakan coba lagi.\n"); err != nil {
				return nil, err
			}
		}

	case "panjang":
		if i.deadlineExpired() {
			return nil, i.deadlineError(node.Pos)
		}

		switch current := args[0].(type) {
		case *value.List:
			return float64(len(current.Elements)), nil
		case string:
			// Count without building a []rune. A bounded count cache keeps
			// repeated calls cheap for long-lived engines.
			return float64(i.countRunes(current)), nil
		default:
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Panjang hanya berlaku untuk list atau string, bukan %s.", value.Describe(args[0])), "")
		}

	case "angka":
		if i.deadlineExpired() {
			return nil, i.deadlineError(node.Pos)
		}

		switch current := args[0].(type) {
		case float64:
			return current, nil
		case string:
			number, valid := value.ParseNumber(current)

			if !valid {
				return nil, i.runtime(node.Pos,
					fmt.Sprintf("Nilai %s tidak dapat diubah menjadi number.", value.Describe(current)),
					"Gunakan angka seperti 17, -3.5, atau 1e3.")
			}

			return number, nil
		default:
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Angka hanya berlaku untuk string atau number, bukan %s.", value.Describe(args[0])), "")
		}

	case "teks":
		displayed, stopped := value.DisplayWithStop(args[0], false, i.deadlineExpired)

		if stopped {
			return nil, i.deadlineError(node.Pos)
		}

		return displayed, nil

	case "salin":
		list, ok := args[0].(*value.List)

		if !ok {
			return nil, i.runtime(node.Pos,
				fmt.Sprintf("Salin hanya berlaku untuk list, bukan %s.", value.Describe(args[0])),
				"Berikan sebuah list.")
		}

		if i.deadlineExpired() {
			return nil, i.deadlineError(node.Pos)
		}

		depth, valid := value.ListDepth(list)

		if !valid {
			return nil, i.runtime(node.Pos,
				"List berisi siklus dan tidak dapat disalin.",
				"Hindari menambahkan list ke dirinya sendiri.")
		}

		if depth > value.MaxValueDepth {
			return nil, i.runtime(node.Pos,
				"List terlalu dalam untuk disalin.",
				"Sederhanakan struktur list.")
		}

		copied, stopped := value.DeepCopyWithStop(list, i.deadlineExpired)

		if stopped {
			return nil, i.deadlineError(node.Pos)
		}

		return copied, nil
	}

	return value.Nothing, nil
}

func (i *Interpreter) runLoopIteration(
	block []ast.Stmt,
	scope *Scope,
	globals map[string]bool,
) (bool, error) {
	err := i.executeBlock(block, scope, globals)

	if err == nil {
		return false, nil
	}

	switch err.(type) {
	case breakSignal:
		return true, nil
	case continueSignal:
		return false, nil
	default:
		return false, err
	}
}

func (i *Interpreter) callFunction(
	function *FunctionInfo,
	args []value.Value,
	pos ast.Position,
) (value.Value, error) {
	if len(args) != len(function.Params) {
		return nil, i.runtime(pos,
			fmt.Sprintf("Fungsi %s membutuhkan %d argumen, bukan %d.",
				function.Name, len(function.Params), len(args)), "")
	}

	if i.depth >= maxCallDepth {
		return nil, i.runtime(pos, "Rekursi terlalu dalam.",
			"Periksa apakah fungsi memanggil dirinya sendiri tanpa kondisi berhenti.")
	}

	scope := newScope(i.global)

	for index, param := range function.Params {
		if param.TypeName != "" && !value.MatchesType(args[index], param.TypeName) {
			return nil, i.runtime(pos,
				fmt.Sprintf("Parameter %q pada fungsi %s harus %s, tetapi diberi %s.",
					param.Name, function.Name, param.TypeName, value.Describe(args[index])), "")
		}

		scope.declare(param.Name, args[index], param.TypeName)
	}

	previousFile := i.file
	i.file = function.File

	defer func() {
		i.file = previousFile
	}()

	i.depth++

	defer func() {
		i.depth--
	}()

	err := i.executeBlock(function.Body, scope, function.DeclaredGlobals)

	if err != nil {
		if signal, ok := err.(returnSignal); ok {
			return signal.value, nil
		}

		return nil, err
	}

	return value.Nothing, nil
}

func (i *Interpreter) condition(expression ast.Expr, scope *Scope) (bool, error) {
	current, err := i.eval(expression, scope)

	if err != nil {
		return false, err
	}

	current, err = i.ensureValue(current, expressionPosition(expression), "kondisi")

	if err != nil {
		return false, err
	}

	boolean, ok := current.(bool)

	if !ok {
		return false, i.runtime(expressionPosition(expression),
			fmt.Sprintf("Kondisi harus bertipe boolean, bukan %s.", value.Describe(current)),
			"Gunakan perbandingan seperti x > 0.")
	}

	return boolean, nil
}

func (i *Interpreter) ensureValue(current value.Value, pos ast.Position, context string) (value.Value, error) {
	if _, isNothing := current.(value.NothingType); isNothing {
		return nil, i.runtime(pos,
			fmt.Sprintf("Ekspresi pada %s tidak menghasilkan nilai.", context),
			"Fungsi tanpa kembalikan adalah prosedur, jadi hasilnya tidak dapat dipakai.")
	}

	return current, nil
}

func (i *Interpreter) integerArithmetic(
	result float64,
	left float64,
	right float64,
	operator string,
	pos ast.Position,
) (value.Value, error) {
	if math.IsInf(result, 0) || math.IsNaN(result) {
		return i.finiteNumber(result, pos)
	}

	if math.Trunc(left) == left && math.Trunc(right) == right &&
		math.Abs(result) > float64(value.MaxSafeInteger) {
		return nil, i.runtime(pos,
			fmt.Sprintf("Hasil operasi %s (%s) melebihi batas bilangan bulat aman %d.",
				operator, value.NumberString(result), value.MaxSafeInteger),
			"Gunakan bentuk float atau eksponen jika pembulatan besar memang disengaja, atau pecah perhitungan.")
	}

	return result, nil
}

func (i *Interpreter) finiteNumber(number float64, pos ast.Position) (value.Value, error) {
	if math.IsInf(number, 0) || math.IsNaN(number) {
		return nil, i.runtime(pos,
			"Hasil operasi angka tidak terhingga atau bukan bilangan.",
			"Periksa nilai yang terlalu besar.")
	}

	return number, nil
}

func (i *Interpreter) indexNumber(indexValue value.Value, pos ast.Position) (float64, error) {
	index, ok := indexValue.(float64)

	if !ok || math.IsNaN(index) || math.IsInf(index, 0) || math.Trunc(index) != index {
		return 0, i.runtime(pos,
			fmt.Sprintf("Indeks harus bilangan bulat yang terbatas, bukan %s.", value.Describe(indexValue)),
			"Gunakan indeks bilangan bulat yang terbatas.")
	}

	if index < 0 {
		return 0, i.runtime(pos,
			fmt.Sprintf("Indeks tidak boleh negatif: %s.", value.NumberString(index)),
			"Indeks dimulai dari 0.")
	}

	return index, nil
}

func (i *Interpreter) listIndex(index float64, length int, pos ast.Position) (int, error) {
	if length == 0 {
		return 0, i.runtime(pos,
			"Daftar kosong tidak memiliki elemen.",
			"Periksa panjang daftar sebelum memakai indeks.")
	}

	if index >= float64(length) {
		return 0, i.runtime(pos,
			fmt.Sprintf("Daftar hanya memiliki %d elemen (indeks 0 sampai %d), sedangkan indeks yang diminta adalah %s.",
				length, length-1, value.NumberString(index)),
			"Periksa kembali indeks yang digunakan.")
	}

	return int(index), nil
}

func (i *Interpreter) rejectCycle(list *value.List, argument value.Value, pos ast.Position) error {
	nested, ok := argument.(*value.List)

	if !ok {
		return nil
	}

	if nested == list || value.ContainsList(nested, list) {
		return i.runtime(pos,
			"List tidak boleh berisi dirinya sendiri atau induknya.",
			"Gunakan salin(nilai) untuk membuat salinan yang berdiri sendiri.")
	}

	return nil
}

func (i *Interpreter) callHostFunction(
	host HostFunction,
	args []value.Value,
	pos ast.Position,
	name string,
) (result value.Value, err error) {
	if host.Call == nil {
		return nil, i.runtime(pos,
			fmt.Sprintf("Fungsi host %s tidak memiliki implementasi.", name),
			"Periksa konfigurasi fungsi host.")
	}

	completed := false

	defer func() {
		if !completed {
			_ = recover()
			result = nil
			err = i.runtime(pos,
				fmt.Sprintf("Fungsi host %s gagal.", name),
				"Periksa implementasi fungsi host.")
		}
	}()

	result, callErr := host.Call(args)
	completed = true

	if callErr != nil {
		return nil, i.runtime(pos,
			fmt.Sprintf("Fungsi host %s gagal.", name),
			"Periksa implementasi fungsi host.")
	}

	if result == nil {
		return value.Nothing, nil
	}

	return result, nil
}

func (i *Interpreter) runtime(pos ast.Position, message, suggestion string) *basaerr.Error {
	return basaerr.New(basaerr.Runtime, message, pos.Line, pos.Column, suggestion, i.file)
}

func statementPosition(statement ast.Stmt) ast.Position {
	switch node := statement.(type) {
	case *ast.VarDecl:
		return node.Pos
	case *ast.Assign:
		return node.Pos
	case *ast.ExprStmt:
		return node.Pos
	case *ast.If:
		return node.Pos
	case *ast.ForEach:
		return node.Pos
	case *ast.While:
		return node.Pos
	case *ast.Continue:
		return node.Pos
	case *ast.Break:
		return node.Pos
	case *ast.Return:
		return node.Pos
	case *ast.Global:
		return node.Pos
	case *ast.FuncDecl:
		return node.Pos
	default:
		return ast.Position{}
	}
}

func expressionPosition(expression ast.Expr) ast.Position {
	switch node := expression.(type) {
	case *ast.NumberLit:
		return node.Pos
	case *ast.StringLit:
		return node.Pos
	case *ast.BoolLit:
		return node.Pos
	case *ast.NullLit:
		return node.Pos
	case *ast.ListLit:
		return node.Pos
	case *ast.VarRef:
		return node.Pos
	case *ast.Binary:
		return node.Pos
	case *ast.Unary:
		return node.Pos
	case *ast.Call:
		return node.Pos
	case *ast.MethodCall:
		return node.Pos
	case *ast.Index:
		return node.Pos
	case *ast.RangeExpr:
		return node.Pos
	default:
		return ast.Position{}
	}
}

func compareNumbers(operator string, left, right float64) bool {
	switch operator {
	case "<":
		return left < right
	case ">":
		return left > right
	case "<=":
		return left <= right
	default:
		return left >= right
	}
}

func compareStrings(operator string, left, right string) bool {
	switch operator {
	case "<":
		return left < right
	case ">":
		return left > right
	case "<=":
		return left <= right
	default:
		return left >= right
	}
}
