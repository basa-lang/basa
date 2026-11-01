package ast

// Position is a 1-based source location.
type Position struct {
	Line   int
	Column int
}

type Program struct {
	Statements []Stmt
}

type Stmt interface {
	isStmt()
}

type Expr interface {
	isExpr()
}

type VarDecl struct {
	Pos      Position
	Name     string
	TypeName string
	Value    Expr
}

func (*VarDecl) isStmt() {}

type Assign struct {
	Pos   Position
	Name  string
	Value Expr
}

func (*Assign) isStmt() {}

type ExprStmt struct {
	Pos   Position
	Value Expr
}

func (*ExprStmt) isStmt() {}

type IfBranch struct {
	Condition Expr
	Block     []Stmt
}

type If struct {
	Pos      Position
	Branches []IfBranch
	Else     []Stmt
}

func (*If) isStmt() {}

type ForEach struct {
	Pos    Position
	Name   string
	Source Expr
	Block  []Stmt
}

func (*ForEach) isStmt() {}

type While struct {
	Pos       Position
	Condition Expr
	Block     []Stmt
}

func (*While) isStmt() {}

type Continue struct {
	Pos Position
}

func (*Continue) isStmt() {}

type Break struct {
	Pos Position
}

func (*Break) isStmt() {}

type Param struct {
	Pos      Position
	Name     string
	TypeName string
}

type FuncDecl struct {
	Pos    Position
	Name   string
	Params []Param
	Body   []Stmt
}

func (*FuncDecl) isStmt() {}

type Return struct {
	Pos   Position
	Value Expr
}

func (*Return) isStmt() {}

type Global struct {
	Pos  Position
	Name string
}

func (*Global) isStmt() {}

type NumberLit struct {
	Pos   Position
	Value float64
}

func (*NumberLit) isExpr() {}

type StringPart struct {
	IsVar bool
	Text  string
}

type StringLit struct {
	Pos   Position
	Parts []StringPart
}

func (*StringLit) isExpr() {}

type BoolLit struct {
	Pos   Position
	Value bool
}

func (*BoolLit) isExpr() {}

type NullLit struct {
	Pos Position
}

func (*NullLit) isExpr() {}

type ListLit struct {
	Pos      Position
	Elements []Expr
}

func (*ListLit) isExpr() {}

type VarRef struct {
	Pos  Position
	Name string
}

func (*VarRef) isExpr() {}

type Binary struct {
	Pos         Position
	Operator    string
	Left, Right Expr
}

func (*Binary) isExpr() {}

type Unary struct {
	Pos      Position
	Operator string
	Operand  Expr
}

func (*Unary) isExpr() {}

type Call struct {
	Pos  Position
	Name string
	Args []Expr
}

func (*Call) isExpr() {}

type MethodCall struct {
	Pos    Position
	Object Expr
	Name   string
	Args   []Expr
}

func (*MethodCall) isExpr() {}

type Index struct {
	Pos           Position
	Object, Index Expr
}

func (*Index) isExpr() {}

type RangeExpr struct {
	Pos        Position
	Start, End Expr
}

func (*RangeExpr) isExpr() {}
