package checker

import (
	"fmt"

	"github.com/basa-lang/basa/internal/ast"
	"github.com/basa-lang/basa/internal/basaerr"
	"github.com/basa-lang/basa/internal/builtins"
)

var typeNames = map[string]bool{
	"number":  true,
	"string":  true,
	"boolean": true,
	"list":    true,
}

var reserved = map[string]bool{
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

var methodNames = map[string]bool{
	"tambah": true,
}

// IsReservedName reports whether name is a keyword, type name, built-in, or
// reserved method name.
func IsReservedName(name string) bool {
	return reserved[name] || typeNames[name] || builtins.IsBuiltin(name) || methodNames[name]
}

type Binding struct {
	TypeName string
}

type Scope struct {
	parent *Scope
	names  map[string]Binding
	base   map[string]string
}

func newScope(parent *Scope) *Scope {
	return &Scope{
		parent: parent,
		names:  make(map[string]Binding),
	}
}

func newBaseScope(base map[string]string) *Scope {
	return &Scope{
		names: make(map[string]Binding),
		base:  base,
	}
}

func (s *Scope) declare(name string, typeName string) {
	s.names[name] = Binding{TypeName: typeName}
}

func (s *Scope) lookupLocal(name string) (Binding, bool) {
	if binding, ok := s.names[name]; ok {
		return binding, true
	}

	if s.base != nil {
		if typeName, ok := s.base[name]; ok {
			return Binding{TypeName: typeName}, true
		}
	}

	return Binding{}, false
}

func (s *Scope) lookup(name string) (*Scope, Binding, bool) {
	if binding, ok := s.names[name]; ok {
		return s, binding, true
	}

	if s.base != nil {
		if typeName, ok := s.base[name]; ok {
			return s, Binding{TypeName: typeName}, true
		}
	}

	if s.parent != nil {
		return s.parent.lookup(name)
	}

	return nil, Binding{}, false
}

type Options struct {
	InitialGlobals       map[string]string
	InitialFunctions     map[string][]ast.Param
	HostFunctions        map[string]int
	AllowGlobalRedeclare bool
	AllowFunctionReplace bool
}

type Context struct {
	InFunction      bool
	LoopDepth       int
	BlockDepth      int
	Params          map[string]bool
	DeclaredGlobals map[string]bool
}

type Checker struct {
	program        *ast.Program
	options        Options
	file           string
	global         *Scope
	functions      map[string][]ast.Param
	hasGlobalDecls bool
	err            *basaerr.Error
}

func New(program *ast.Program, options Options, file string) *Checker {
	return &Checker{
		program:   program,
		options:   options,
		file:      file,
		global:    newBaseScope(options.InitialGlobals),
		functions: make(map[string][]ast.Param),
	}
}

func (c *Checker) functionParams(name string) ([]ast.Param, bool) {
	if params, ok := c.functions[name]; ok {
		return params, true
	}

	params, ok := c.options.InitialFunctions[name]
	return params, ok
}

func (c *Checker) functionExists(name string) bool {
	_, ok := c.functionParams(name)
	return ok
}

func (c *Checker) isInitialFunction(name string) bool {
	_, ok := c.options.InitialFunctions[name]
	return ok
}

func (c *Checker) hostFunctionArity(name string) (int, bool) {
	arity, ok := c.options.HostFunctions[name]
	return arity, ok
}

func (c *Checker) Check() error {
	c.collectFunctions()

	if c.err != nil {
		return c.err
	}

	c.collectGlobals()

	if c.err != nil {
		return c.err
	}

	context := &Context{
		InFunction:      false,
		LoopDepth:       0,
		BlockDepth:      0,
		Params:          make(map[string]bool),
		DeclaredGlobals: make(map[string]bool),
	}

	topScope := c.global

	if c.hasGlobalDecls {
		topScope = newBaseScope(c.options.InitialGlobals)
	}

	for _, statement := range c.program.Statements {
		if function, ok := statement.(*ast.FuncDecl); ok {
			c.checkFunction(function)
		} else {
			c.checkStatement(statement, topScope, context, true)
		}

		if c.err != nil {
			return c.err
		}
	}

	return nil
}

func (c *Checker) collectFunctions() {
	declaredInProgram := make(map[string]bool)

	for _, statement := range c.program.Statements {
		function, ok := statement.(*ast.FuncDecl)
		if !ok {
			continue
		}

		c.ensureNameAllowed(function.Name, function.Pos)

		if c.err != nil {
			return
		}

		if _, exists := c.options.InitialGlobals[function.Name]; exists {
			c.fail(function.Pos,
				fmt.Sprintf("Nama %q sudah dipakai variabel global.", function.Name),
				"Gunakan nama fungsi lain.")
			return
		}

		if c.functionExists(function.Name) {
			allowed := c.options.AllowFunctionReplace &&
				c.isInitialFunction(function.Name) &&
				!declaredInProgram[function.Name]

			if !allowed {
				c.fail(function.Pos,
					fmt.Sprintf("Fungsi %q sudah dideklarasikan.", function.Name),
					"Gunakan nama fungsi lain.")
				return
			}
		}

		seen := make(map[string]bool)

		for _, param := range function.Params {
			c.ensureNameAllowed(param.Name, param.Pos)

			if c.err != nil {
				return
			}

			if seen[param.Name] {
				c.fail(param.Pos,
					fmt.Sprintf("Parameter %q ganda pada fungsi %q.", param.Name, function.Name),
					"Gunakan nama parameter yang berbeda.")
				return
			}

			seen[param.Name] = true
		}

		c.functions[function.Name] = function.Params
		declaredInProgram[function.Name] = true
	}
}

func (c *Checker) collectGlobals() {
	hasDeclarations := false

	for _, statement := range c.program.Statements {
		if _, ok := statement.(*ast.VarDecl); ok {
			hasDeclarations = true
			break
		}
	}

	if !hasDeclarations {
		return
	}

	c.hasGlobalDecls = true
	declared := make(map[string]bool)
	declaredTypes := make(map[string]string)
	unknownTypes := make(map[string]bool)

	for _, statement := range c.program.Statements {
		declaration, ok := statement.(*ast.VarDecl)
		if !ok {
			continue
		}

		c.ensureNameAllowed(declaration.Name, declaration.Pos)

		if c.err != nil {
			return
		}

		if c.functionExists(declaration.Name) {
			c.fail(declaration.Pos,
				fmt.Sprintf("Nama %q sudah dipakai sebagai fungsi.", declaration.Name),
				"Gunakan nama variabel lain.")
			return
		}

		initialType, isInitial := c.options.InitialGlobals[declaration.Name]
		allowedRedeclare := c.options.AllowGlobalRedeclare &&
			isInitial &&
			!declared[declaration.Name]

		_, existsLocal := c.global.lookupLocal(declaration.Name)

		if declared[declaration.Name] || (!allowedRedeclare && existsLocal) {
			c.fail(declaration.Pos,
				fmt.Sprintf("Variabel %q sudah dideklarasikan.", declaration.Name),
				"Gunakan assignment tanpa simpan untuk mengubah nilainya.")
			return
		}

		if isInitial && initialType != declaration.TypeName {
			// A function body may run before or after this redeclaration, so
			// neither the old nor the new static type is safe for the body.
			unknownTypes[declaration.Name] = true
		}

		if previousType, seen := declaredTypes[declaration.Name]; seen && previousType != declaration.TypeName {
			unknownTypes[declaration.Name] = true
		}

		if _, seen := declaredTypes[declaration.Name]; !seen {
			declaredTypes[declaration.Name] = declaration.TypeName
		}

		declared[declaration.Name] = true

		if unknownTypes[declaration.Name] {
			c.global.declare(declaration.Name, "")
		} else {
			c.global.declare(declaration.Name, declaration.TypeName)
		}
	}
}

func (c *Checker) checkFunction(function *ast.FuncDecl) {
	scope := newScope(c.global)
	params := make(map[string]bool)

	for _, param := range function.Params {
		if c.functionExists(param.Name) {
			c.fail(param.Pos,
				fmt.Sprintf("Parameter %q memakai nama fungsi.", param.Name),
				"Gunakan nama parameter lain.")
			return
		}

		scope.declare(param.Name, param.TypeName)
		params[param.Name] = true
	}

	context := &Context{
		InFunction:      true,
		LoopDepth:       0,
		BlockDepth:      0,
		Params:          params,
		DeclaredGlobals: make(map[string]bool),
	}

	bodyScope := newScope(scope)

	for _, statement := range function.Body {
		c.checkStatement(statement, bodyScope, context, false)

		if c.err != nil {
			return
		}
	}
}

func (c *Checker) checkStatement(
	statement ast.Stmt,
	scope *Scope,
	context *Context,
	topLevel bool,
) {
	if c.err != nil {
		return
	}

	switch node := statement.(type) {
	case *ast.VarDecl:
		c.checkExpression(node.Value, scope, context)

		if c.err != nil {
			return
		}

		if !topLevel {
			c.ensureNameAllowed(node.Name, node.Pos)

			if c.err != nil {
				return
			}

			if c.functionExists(node.Name) {
				c.fail(node.Pos,
					fmt.Sprintf("Nama %q sudah dipakai sebagai fungsi.", node.Name),
					"Gunakan nama variabel lain.")
				return
			}

			if context.BlockDepth == 0 && context.DeclaredGlobals[node.Name] {
				c.fail(node.Pos,
					fmt.Sprintf("Variabel %q sudah dideklarasikan sebagai global di fungsi ini.", node.Name),
					"Hapus global untuk nama ini atau gunakan assignment.")
				return
			}

			if _, exists := scope.lookupLocal(node.Name); exists {
				c.fail(node.Pos,
					fmt.Sprintf("Variabel %q sudah dideklarasikan di blok ini.", node.Name),
					"Gunakan assignment tanpa simpan untuk mengubah nilainya.")
				return
			}
		}

		c.checkAnnotation(node.TypeName, node.Value, node.Pos, scope)

		if c.err != nil {
			return
		}

		scope.declare(node.Name, node.TypeName)

	case *ast.Assign:
		c.checkAssign(node.Name, node.Pos, scope, context)
		c.checkExpression(node.Value, scope, context)

		if c.err != nil {
			return
		}

		if _, binding, found := scope.lookup(node.Name); found && binding.TypeName != "" {
			valueType := c.staticType(node.Value, scope)

			if valueType != "" && valueType != binding.TypeName {
				c.fail(node.Pos,
					fmt.Sprintf("Variabel %q bertipe %s, tetapi diberi nilai bertipe %s.",
						node.Name, binding.TypeName, valueType),
					fmt.Sprintf("Berikan nilai bertipe %s.", binding.TypeName))
			}
		}

	case *ast.ExprStmt:
		c.checkExpression(node.Value, scope, context)

	case *ast.If:
		for _, branch := range node.Branches {
			c.checkCondition(branch.Condition, scope, context)
			c.checkBlock(branch.Block, scope, context)

			if c.err != nil {
				return
			}
		}

		if node.Else != nil {
			c.checkBlock(node.Else, scope, context)
		}

	case *ast.ForEach:
		c.ensureNameAllowed(node.Name, node.Pos)

		if c.err != nil {
			return
		}

		if c.functionExists(node.Name) {
			c.fail(node.Pos,
				fmt.Sprintf("Nama %q sudah dipakai sebagai fungsi.", node.Name),
				"Gunakan nama variabel loop lain.")
			return
		}

		c.checkExpression(node.Source, scope, context)

		if c.err != nil {
			return
		}

		if c.staticType(node.Source, scope) == "null" {
			c.fail(expressionPosition(node.Source),
				"Pengulangan membutuhkan list, bukan null.",
				"Gunakan range seperti 1..5 atau sebuah list.")
			return
		}

		loopScope := newScope(scope)
		loopScope.declare(node.Name, "")
		loopContext := *context
		loopContext.LoopDepth++
		c.checkBlock(node.Block, loopScope, &loopContext)

	case *ast.While:
		c.checkCondition(node.Condition, scope, context)

		if c.err != nil {
			return
		}

		loopContext := *context
		loopContext.LoopDepth++
		c.checkBlock(node.Block, scope, &loopContext)

	case *ast.Continue:
		if context.LoopDepth == 0 {
			c.fail(node.Pos, "Lanjut hanya boleh dipakai di dalam pengulangan.",
				"Pindahkan ke dalam blok pengulangan atau selagi.")
		}

	case *ast.Break:
		if context.LoopDepth == 0 {
			c.fail(node.Pos, "Berhenti hanya boleh dipakai di dalam pengulangan.",
				"Pindahkan ke dalam blok pengulangan atau selagi.")
		}

	case *ast.Return:
		if !context.InFunction {
			c.fail(node.Pos, "Kembalikan hanya boleh dipakai di dalam fungsi.", "")
			return
		}

		c.checkExpression(node.Value, scope, context)

	case *ast.Global:
		c.checkGlobal(node, scope, context)

	case *ast.FuncDecl:
		c.fail(node.Pos, "Fungsi hanya boleh dideklarasikan di level atas.", "")
	}
}

func (c *Checker) checkBlock(block []ast.Stmt, scope *Scope, context *Context) {
	blockScope := newScope(scope)
	blockContext := *context
	blockContext.BlockDepth++

	for _, statement := range block {
		c.checkStatement(statement, blockScope, &blockContext, false)

		if c.err != nil {
			return
		}
	}
}

func (c *Checker) checkAssign(
	name string,
	pos ast.Position,
	scope *Scope,
	context *Context,
) {
	c.ensureNameAllowed(name, pos)

	if c.err != nil {
		return
	}

	if c.functionExists(name) {
		c.fail(pos, fmt.Sprintf("Nama %q adalah fungsi, bukan variabel.", name),
			"Gunakan nama variabel lain.")
		return
	}

	bindingScope, _, found := scope.lookup(name)

	if !found {
		c.fail(pos, fmt.Sprintf("Variabel %q belum dideklarasikan.", name),
			fmt.Sprintf("Deklarasikan dengan simpan %s = ... terlebih dahulu.", name))
		return
	}

	if context.InFunction && bindingScope == c.global && !context.DeclaredGlobals[name] {
		c.fail(pos, fmt.Sprintf("Variabel global %q diubah tanpa deklarasi global.", name),
			fmt.Sprintf("Tambahkan global %s sebelum assignment pertama ke nama itu.", name))
	}
}

func (c *Checker) checkGlobal(node *ast.Global, scope *Scope, context *Context) {
	if !context.InFunction {
		c.fail(node.Pos, "Global hanya boleh dipakai di dalam fungsi.", "")
		return
	}

	if context.BlockDepth > 0 {
		c.fail(node.Pos, "Global harus berada di level atas badan fungsi.",
			"Pindahkan global ke awal fungsi, di luar blok.")
		return
	}

	c.ensureNameAllowed(node.Name, node.Pos)

	if c.err != nil {
		return
	}

	if context.Params[node.Name] {
		c.fail(node.Pos, fmt.Sprintf("Parameter %q tidak dapat dijadikan global.", node.Name),
			"Gunakan nama parameter lain.")
		return
	}

	if c.functionExists(node.Name) {
		c.fail(node.Pos, fmt.Sprintf("Nama %q adalah fungsi, bukan variabel global.", node.Name), "")
		return
	}

	if _, _, found := c.global.lookup(node.Name); !found {
		c.fail(node.Pos, fmt.Sprintf("Variabel global %q belum dideklarasikan di level atas.", node.Name),
			"Deklarasikan dengan simpan di level atas terlebih dahulu.")
		return
	}

	if context.DeclaredGlobals[node.Name] {
		c.fail(node.Pos, fmt.Sprintf("Global %q sudah dideklarasikan di fungsi ini.", node.Name), "")
		return
	}

	if _, exists := scope.lookupLocal(node.Name); exists {
		c.fail(node.Pos, fmt.Sprintf("Variabel lokal %q sudah ada di fungsi ini.", node.Name),
			"Hapus simpan lokal atau ganti nama variabel.")
		return
	}

	context.DeclaredGlobals[node.Name] = true
}

func (c *Checker) checkCondition(expression ast.Expr, scope *Scope, context *Context) {
	c.checkExpression(expression, scope, context)

	if c.err != nil {
		return
	}

	static := c.staticType(expression, scope)

	if static != "" && static != "boolean" {
		c.fail(expressionPosition(expression),
			fmt.Sprintf("Kondisi harus bertipe boolean, bukan %s.", static),
			"Gunakan perbandingan seperti x > 0.")
	}
}

func (c *Checker) checkExpression(expression ast.Expr, scope *Scope, context *Context) {
	if c.err != nil {
		return
	}

	switch node := expression.(type) {
	case *ast.NumberLit, *ast.BoolLit, *ast.NullLit:
		return

	case *ast.StringLit:
		for _, part := range node.Parts {
			if part.IsVar {
				c.checkVariable(part.Text, node.Pos, scope)
			}
		}

	case *ast.ListLit:
		for _, element := range node.Elements {
			c.checkExpression(element, scope, context)
		}

	case *ast.VarRef:
		c.checkVariable(node.Name, node.Pos, scope)

	case *ast.Unary:
		c.checkExpression(node.Operand, scope, context)

		if c.err != nil {
			return
		}

		static := c.staticType(node.Operand, scope)

		if node.Operator == "-" && static != "" && static != "number" {
			c.fail(node.Pos, fmt.Sprintf("Operator - hanya berlaku untuk number, bukan %s.", static), "")
		}

		if (node.Operator == "!" || node.Operator == "tidak") && static != "" && static != "boolean" {
			c.fail(node.Pos, fmt.Sprintf("Operator %s hanya berlaku untuk boolean, bukan %s.", node.Operator, static), "")
		}

	case *ast.Binary:
		c.checkExpression(node.Left, scope, context)
		c.checkExpression(node.Right, scope, context)

		if c.err != nil {
			return
		}

		c.checkBinary(node, scope)

	case *ast.RangeExpr:
		c.checkExpression(node.Start, scope, context)
		c.checkExpression(node.End, scope, context)

		if c.err != nil {
			return
		}

		c.checkRangeEndpoint(node.Start, scope)
		c.checkRangeEndpoint(node.End, scope)

	case *ast.Call:
		for _, argument := range node.Args {
			c.checkExpression(argument, scope, context)
		}

		if c.err != nil {
			return
		}

		c.checkCall(node, scope)

	case *ast.MethodCall:
		c.checkExpression(node.Object, scope, context)

		for _, argument := range node.Args {
			c.checkExpression(argument, scope, context)
		}

		if c.err != nil {
			return
		}

		switch node.Name {
		case "tambah":
			if len(node.Args) != 1 {
				c.fail(node.Pos, fmt.Sprintf("Method tambah membutuhkan 1 argumen, bukan %d.", len(node.Args)), "")
				return
			}
		case "ganti":
			if len(node.Args) != 2 {
				c.fail(node.Pos,
					fmt.Sprintf("Method ganti membutuhkan 2 argumen, bukan %d.", len(node.Args)),
					"Berikan indeks dan nilai_baru.")
				return
			}

			indexType := c.staticType(node.Args[0], scope)

			if indexType != "" && indexType != "number" {
				c.fail(expressionPosition(node.Args[0]),
					fmt.Sprintf("Indeks ganti harus number, bukan %s.", indexType),
					"Gunakan indeks bertipe number.")
				return
			}
		default:
			c.fail(node.Pos, fmt.Sprintf("Method %q tidak dikenal.", node.Name),
				"Gunakan method tambah atau ganti untuk list.")
			return
		}

		static := c.staticType(node.Object, scope)

		if static != "" && static != "list" {
			c.fail(expressionPosition(node.Object),
				fmt.Sprintf("Method %s hanya berlaku untuk list, bukan %s.", node.Name, static), "")
		}

	case *ast.Index:
		c.checkExpression(node.Object, scope, context)
		c.checkExpression(node.Index, scope, context)

		if c.err != nil {
			return
		}

		objectType := c.staticType(node.Object, scope)

		if objectType != "" && objectType != "list" && objectType != "string" {
			c.fail(expressionPosition(node.Object),
				fmt.Sprintf("Indeks hanya berlaku untuk list atau string, bukan %s.", objectType), "")
		}

		indexType := c.staticType(node.Index, scope)

		if indexType != "" && indexType != "number" {
			c.fail(expressionPosition(node.Index),
				fmt.Sprintf("Indeks harus number, bukan %s.", indexType), "")
		}
	}
}

func (c *Checker) checkBinary(node *ast.Binary, scope *Scope) {
	left := c.staticType(node.Left, scope)
	right := c.staticType(node.Right, scope)

	if node.Operator == "==" || node.Operator == "!=" {
		return
	}

	if node.Operator == "+" {
		if left == "" || right == "" {
			// A known operand that cannot participate in + is invalid even when
			// the other side has no static type. Defer only when the known side
			// is number or string and the other side could still match it.
			if left != "" && left != "number" && left != "string" {
				c.fail(node.Pos,
					fmt.Sprintf("Operator + tidak dapat menggabungkan %s dengan operand yang tipenya belum diketahui.", left),
					"Gunakan interpolasi seperti \"Halo {nama}\" untuk mencampur teks dan nilai.")
			} else if right != "" && right != "number" && right != "string" {
				c.fail(node.Pos,
					fmt.Sprintf("Operator + tidak dapat menggabungkan operand yang tipenya belum diketahui dengan %s.", right),
					"Gunakan interpolasi seperti \"Halo {nama}\" untuk mencampur teks dan nilai.")
			}

			return
		}

		valid := (left == "number" && right == "number") ||
			(left == "string" && right == "string")

		if !valid {
			c.fail(node.Pos,
				fmt.Sprintf("Operator + tidak dapat menggabungkan %s dengan %s.", left, right),
				"Gunakan interpolasi seperti \"Halo {nama}\" untuk mencampur teks dan nilai.")
		}

		return
	}

	if node.Operator == "dan" || node.Operator == "&&" ||
		node.Operator == "atau" || node.Operator == "||" {
		if left != "" && left != "boolean" {
			c.fail(node.Pos, fmt.Sprintf("Operator %s hanya menerima boolean, bukan %s.", node.Operator, left), "")
			return
		}

		if right != "" && right != "boolean" {
			c.fail(node.Pos, fmt.Sprintf("Operator %s hanya menerima boolean, bukan %s.", node.Operator, right), "")
		}

		return
	}

	if node.Operator == "<" || node.Operator == ">" || node.Operator == "<=" || node.Operator == ">=" {
		if left == "" || right == "" {
			if left != "" && left != "number" && left != "string" {
				c.fail(node.Pos,
					fmt.Sprintf("Operator %s tidak dapat membandingkan %s dengan operand yang tipenya belum diketahui.", node.Operator, left), "")
			} else if right != "" && right != "number" && right != "string" {
				c.fail(node.Pos,
					fmt.Sprintf("Operator %s tidak dapat membandingkan operand yang tipenya belum diketahui dengan %s.", node.Operator, right), "")
			}

			return
		}

		valid := (left == "number" && right == "number") ||
			(left == "string" && right == "string")

		if !valid {
			c.fail(node.Pos,
				fmt.Sprintf("Operator %s tidak dapat membandingkan %s dengan %s.", node.Operator, left, right), "")
		}

		return
	}

	if left != "" && left != "number" {
		c.fail(node.Pos, fmt.Sprintf("Operator %s hanya berlaku untuk number, bukan %s.", node.Operator, left), "")
		return
	}

	if right != "" && right != "number" {
		c.fail(node.Pos, fmt.Sprintf("Operator %s hanya berlaku untuk number, bukan %s.", node.Operator, right), "")
	}
}

func (c *Checker) checkRangeEndpoint(expression ast.Expr, scope *Scope) {
	static := c.staticType(expression, scope)

	if static != "" && static != "number" {
		c.fail(expressionPosition(expression),
			fmt.Sprintf("Ujung range harus number, bukan %s.", static), "")
	}
}

func (c *Checker) checkCall(call *ast.Call, scope *Scope) {
	if arity, exists := c.hostFunctionArity(call.Name); exists {
		if len(call.Args) != arity {
			c.fail(call.Pos,
				fmt.Sprintf("Fungsi host %s membutuhkan %d argumen, bukan %d.",
					call.Name, arity, len(call.Args)), "")
		}

		return
	}

	if params, exists := c.functionParams(call.Name); exists {
		if len(call.Args) != len(params) {
			c.fail(call.Pos,
				fmt.Sprintf("Fungsi %s membutuhkan %d argumen, bukan %d.",
					call.Name, len(params), len(call.Args)), "")
			return
		}

		for index, param := range params {
			if param.TypeName == "" {
				continue
			}

			argumentType := c.staticType(call.Args[index], scope)
			if argumentType != "" && argumentType != param.TypeName {
				c.fail(expressionPosition(call.Args[index]),
					fmt.Sprintf("Parameter %q pada fungsi %s harus %s, bukan %s.",
						param.Name, call.Name, param.TypeName, argumentType),
					fmt.Sprintf("Berikan nilai bertipe %s.", param.TypeName))
				return
			}
		}

		return
	}

	if builtins.IsBuiltin(call.Name) {
		arity := builtins.Arity[call.Name]

		if len(call.Args) != arity {
			suggestion := ""

			if (call.Name == "tampilkan" || call.Name == "print") && len(call.Args) > 1 {
				suggestion = "Gunakan interpolasi seperti \"Halo {nama}\" untuk mencampur teks dan nilai."
			}

			c.fail(call.Pos,
				fmt.Sprintf("Fungsi %s membutuhkan %d argumen, bukan %d.",
					call.Name, arity, len(call.Args)), suggestion)
			return
		}

		if call.Name == "tanya" || call.Name == "tanyaAngka" {
			promptType := c.staticType(call.Args[0], scope)

			if promptType != "" && promptType != "string" {
				c.fail(expressionPosition(call.Args[0]),
					fmt.Sprintf("Prompt %s harus string, bukan %s.", call.Name, promptType),
					"Berikan string sebagai prompt.")
			}
		}

		if call.Name == "panjang" || call.Name == "angka" || call.Name == "salin" {
			argumentType := c.staticType(call.Args[0], scope)

			if argumentType != "" {
				valid := false

				switch call.Name {
				case "panjang":
					valid = argumentType == "list" || argumentType == "string"
				case "angka":
					valid = argumentType == "number" || argumentType == "string"
				case "salin":
					valid = argumentType == "list"
				}

				if !valid {
					c.fail(expressionPosition(call.Args[0]),
						fmt.Sprintf("%s tidak berlaku untuk %s.", call.Name, argumentType),
						"Periksa tipe argumen yang diberikan.")
					return
				}
			}
		}

		return
	}

	if call.Name == "tambah" {
		c.fail(call.Pos, "Tambah adalah method, bukan fungsi global.",
			"Tulis nilai.tambah(x).")
		return
	}

	if _, _, found := scope.lookup(call.Name); found {
		c.fail(call.Pos, fmt.Sprintf("%q adalah variabel, bukan fungsi.", call.Name), "")
		return
	}

	c.fail(call.Pos, fmt.Sprintf("Fungsi %q tidak dikenal.", call.Name),
		"Periksa nama fungsi atau gunakan fungsi bawaan.")
}

func (c *Checker) checkVariable(name string, pos ast.Position, scope *Scope) {
	if _, ok := c.hostFunctionArity(name); ok {
		c.fail(pos, fmt.Sprintf("%q adalah fungsi host dan tidak dapat dipakai sebagai nilai.", name),
			"Panggil dengan tanda kurung, misalnya nama(...).")
		return
	}

	if c.functionExists(name) {
		c.fail(pos, fmt.Sprintf("Nama fungsi %q tidak dapat dipakai sebagai nilai.", name),
			"Panggil dengan tanda kurung, misalnya nama(...).")
		return
	}

	if builtins.IsBuiltin(name) || typeNames[name] {
		c.fail(pos, fmt.Sprintf("%q adalah nama bawaan dan tidak dapat dipakai sebagai variabel.", name), "")
		return
	}

	if methodNames[name] {
		c.fail(pos, fmt.Sprintf("%q adalah nama method bawaan dan tidak dapat dipakai sebagai variabel.", name), "")
		return
	}

	if reserved[name] {
		c.fail(pos, fmt.Sprintf("%q adalah kata kunci dan tidak dapat dipakai sebagai variabel.", name), "")
		return
	}

	if _, _, found := scope.lookup(name); !found {
		c.fail(pos, fmt.Sprintf("Variabel %q belum dideklarasikan.", name),
			fmt.Sprintf("Deklarasikan dengan simpan %s = ... terlebih dahulu.", name))
	}
}

func (c *Checker) ensureNameAllowed(name string, pos ast.Position) {
	if c.err != nil {
		return
	}

	if _, ok := c.hostFunctionArity(name); ok {
		c.fail(pos, fmt.Sprintf("%q adalah nama fungsi host dan tidak dapat dipakai sebagai nama sendiri.", name), "")
		return
	}

	if builtins.IsBuiltin(name) || typeNames[name] {
		c.fail(pos, fmt.Sprintf("%q adalah nama bawaan dan tidak dapat dipakai sebagai nama sendiri.", name), "")
		return
	}

	if methodNames[name] {
		c.fail(pos, fmt.Sprintf("%q adalah nama method bawaan dan tidak dapat dipakai sebagai nama sendiri.", name), "")
		return
	}

	if reserved[name] {
		c.fail(pos, fmt.Sprintf("%q adalah kata kunci dan tidak dapat dipakai sebagai nama sendiri.", name), "")
	}
}

func (c *Checker) checkAnnotation(
	typeName string,
	value ast.Expr,
	pos ast.Position,
	scope *Scope,
) {
	if typeName == "" || c.err != nil {
		return
	}

	valueType := c.staticType(value, scope)

	if valueType != "" && valueType != typeName {
		c.fail(pos,
			fmt.Sprintf("Anotasi %s tidak cocok dengan nilai bertipe %s.", typeName, valueType),
			fmt.Sprintf("Berikan nilai bertipe %s.", typeName))
	}
}

func (c *Checker) staticType(expression ast.Expr, scope *Scope) string {
	switch node := expression.(type) {
	case *ast.NumberLit:
		return "number"
	case *ast.StringLit:
		return "string"
	case *ast.BoolLit:
		return "boolean"
	case *ast.NullLit:
		return "null"
	case *ast.ListLit:
		return "list"
	case *ast.RangeExpr:
		return "list"
	case *ast.VarRef:
		_, binding, found := scope.lookup(node.Name)
		if found {
			return binding.TypeName
		}
		return ""
	case *ast.Unary:
		if node.Operator == "!" || node.Operator == "tidak" {
			return "boolean"
		}
		return c.staticType(node.Operand, scope)
	case *ast.Binary:
		switch node.Operator {
		case "==", "!=", "<", ">", "<=", ">=", "dan", "&&", "atau", "||":
			return "boolean"
		}

		left := c.staticType(node.Left, scope)
		right := c.staticType(node.Right, scope)

		if node.Operator == "+" {
			if left == "number" && right == "number" {
				return "number"
			}
			if left == "string" && right == "string" {
				return "string"
			}
			return ""
		}

		if left == "number" && right == "number" {
			return "number"
		}

		return ""
	case *ast.Call:
		switch node.Name {
		case "panjang", "angka", "tanyaAngka":
			return "number"
		case "teks", "tanya":
			return "string"
		case "salin":
			return "list"
		default:
			return ""
		}
	case *ast.MethodCall:
		return ""
	case *ast.Index:
		if c.staticType(node.Object, scope) == "string" {
			return "string"
		}
		return ""
	default:
		return ""
	}
}

func (c *Checker) fail(pos ast.Position, message, suggestion string) {
	if c.err != nil {
		return
	}

	c.err = basaerr.New(basaerr.Semantic, message, pos.Line, pos.Column, suggestion, c.file)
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
