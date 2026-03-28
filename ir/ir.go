/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

// Package ir defines the intermediate representation for Minireva programs.
//
// The IR sits between the AST (syntax) and Go codegen (output). It captures
// resolved names, scope information, canonical module paths, control-flow
// structure, and source spans. The goal is to make codegen a mechanical
// translation from IR to Go, with all semantic decisions already made.
package ir

// SourceSpan tracks the origin of an IR node in the source file.
type SourceSpan struct {
	File   string // absolute path to source file
	Line   int    // 1-based line number
	Column int    // 1-based column (0 if unknown)
}

// Program is the top-level IR node for a compilation unit.
type Program struct {
	Modules []*Module // dependency order (entry module last)
}

// Module represents a single .mrv file in the compilation.
type Module struct {
	Path      string            // canonical absolute path
	Functions []*Function       // top-level function declarations
	Body      []Stmt            // module body statements (executed at load time)
	Requires  map[string]string // raw require string -> canonical path
	Span      SourceSpan
}

// VarKind describes how a variable was declared.
type VarKind int

const (
	VarLocal  VarKind = iota // declared with 'local'
	VarGlobal                // global (compat mode implicit or explicit)
	VarParam                 // function parameter
	VarLoop                  // for-loop variable
)

// VarInfo describes a resolved variable reference.
type VarInfo struct {
	Name  string
	Kind  VarKind
	Scope int // scope depth at declaration (0 = global)
}

// Function represents a resolved function declaration.
type Function struct {
	Name   string
	Params []string
	VarArg bool
	Body   []Stmt
	Locals []*VarInfo // all locals declared in this function
	Span   SourceSpan
}

// Stmt is the interface for all IR statements.
type Stmt interface {
	irStmt()
	GetSpan() SourceSpan
}

// Expr is the interface for all IR expressions.
type Expr interface {
	irExpr()
	GetSpan() SourceSpan
}

// --- Statements ---

type LocalDeclStmt struct {
	Names  []string
	Vars   []*VarInfo // resolved variable info for each name
	Values []Expr
	Span   SourceSpan
}

func (s *LocalDeclStmt) irStmt()             {}
func (s *LocalDeclStmt) GetSpan() SourceSpan { return s.Span }

type AssignStmt struct {
	Targets []Expr // Identifier or IndexExpr
	Values  []Expr
	Span    SourceSpan
}

func (s *AssignStmt) irStmt()             {}
func (s *AssignStmt) GetSpan() SourceSpan { return s.Span }

type IndexAssignStmt struct {
	Table Expr
	Index Expr
	Value Expr
	Span  SourceSpan
}

func (s *IndexAssignStmt) irStmt()             {}
func (s *IndexAssignStmt) GetSpan() SourceSpan { return s.Span }

type IfStmt struct {
	Condition  Expr
	ThenBlock  []Stmt
	ElsifChain []ElsifBranch
	ElseBlock  []Stmt
	Span       SourceSpan
}

type ElsifBranch struct {
	Condition Expr
	Body      []Stmt
	Span      SourceSpan
}

func (s *IfStmt) irStmt()             {}
func (s *IfStmt) GetSpan() SourceSpan { return s.Span }

type WhileStmt struct {
	Condition Expr
	Body      []Stmt
	Span      SourceSpan
}

func (s *WhileStmt) irStmt()             {}
func (s *WhileStmt) GetSpan() SourceSpan { return s.Span }

type RepeatStmt struct {
	Body      []Stmt
	Condition Expr
	Span      SourceSpan
}

func (s *RepeatStmt) irStmt()             {}
func (s *RepeatStmt) GetSpan() SourceSpan { return s.Span }

type ForStmt struct {
	VarName string
	Var     *VarInfo
	Start   Expr
	End     Expr
	Step    Expr // nil if no step specified
	Body    []Stmt
	Span    SourceSpan
}

func (s *ForStmt) irStmt()             {}
func (s *ForStmt) GetSpan() SourceSpan { return s.Span }

type GenericForStmt struct {
	VarNames []string
	Vars     []*VarInfo
	Iterator Expr
	Body     []Stmt
	Span     SourceSpan
}

func (s *GenericForStmt) irStmt()             {}
func (s *GenericForStmt) GetSpan() SourceSpan { return s.Span }

type ReturnStmt struct {
	Values []Expr
	Span   SourceSpan
}

func (s *ReturnStmt) irStmt()             {}
func (s *ReturnStmt) GetSpan() SourceSpan { return s.Span }

type ExprStmt struct {
	Expr Expr
	Span SourceSpan
}

func (s *ExprStmt) irStmt()             {}
func (s *ExprStmt) GetSpan() SourceSpan { return s.Span }

type DoBlockStmt struct {
	Body []Stmt
	Span SourceSpan
}

func (s *DoBlockStmt) irStmt()             {}
func (s *DoBlockStmt) GetSpan() SourceSpan { return s.Span }

type BreakStmt struct {
	Span SourceSpan
}

func (s *BreakStmt) irStmt()             {}
func (s *BreakStmt) GetSpan() SourceSpan { return s.Span }

type LabelStmt struct {
	Name string
	Span SourceSpan
}

func (s *LabelStmt) irStmt()             {}
func (s *LabelStmt) GetSpan() SourceSpan { return s.Span }

type GotoStmt struct {
	Label string
	Span  SourceSpan
}

func (s *GotoStmt) irStmt()             {}
func (s *GotoStmt) GetSpan() SourceSpan { return s.Span }

// FuncDeclStmt is a reference to a top-level function declaration in the
// module body. The actual function is stored in Module.Functions.
type FuncDeclStmt struct {
	Name string
	Span SourceSpan
}

func (s *FuncDeclStmt) irStmt()             {}
func (s *FuncDeclStmt) GetSpan() SourceSpan { return s.Span }

// --- Expressions ---

type NumberLiteral struct {
	FloatValue float64
	IntValue   int64
	IsInteger  bool
	Span       SourceSpan
}

func (e *NumberLiteral) irExpr()             {}
func (e *NumberLiteral) GetSpan() SourceSpan { return e.Span }

type StringLiteral struct {
	Value string
	Span  SourceSpan
}

func (e *StringLiteral) irExpr()             {}
func (e *StringLiteral) GetSpan() SourceSpan { return e.Span }

type BoolLiteral struct {
	Value bool
	Span  SourceSpan
}

func (e *BoolLiteral) irExpr()             {}
func (e *BoolLiteral) GetSpan() SourceSpan { return e.Span }

type NilLiteral struct {
	Span SourceSpan
}

func (e *NilLiteral) irExpr()             {}
func (e *NilLiteral) GetSpan() SourceSpan { return e.Span }

type VarRef struct {
	Name string
	Var  *VarInfo // resolved variable (nil for builtins)
	Span SourceSpan
}

func (e *VarRef) irExpr()             {}
func (e *VarRef) GetSpan() SourceSpan { return e.Span }

type UnaryExpr struct {
	Op    string
	Right Expr
	Span  SourceSpan
}

func (e *UnaryExpr) irExpr()             {}
func (e *UnaryExpr) GetSpan() SourceSpan { return e.Span }

type BinaryExpr struct {
	Left  Expr
	Op    string
	Right Expr
	Span  SourceSpan
}

func (e *BinaryExpr) irExpr()             {}
func (e *BinaryExpr) GetSpan() SourceSpan { return e.Span }

type CallExpr struct {
	Function  Expr
	Args      []Expr
	Method    bool
	MethodObj Expr
	Span      SourceSpan
}

func (e *CallExpr) irExpr()             {}
func (e *CallExpr) GetSpan() SourceSpan { return e.Span }

type FunctionLiteral struct {
	Name   string
	Params []string
	VarArg bool
	Body   []Stmt
	Span   SourceSpan
}

func (e *FunctionLiteral) irExpr()             {}
func (e *FunctionLiteral) GetSpan() SourceSpan { return e.Span }

type TableLiteral struct {
	Entries []TableEntry
	Span    SourceSpan
}

type TableEntry struct {
	Key   Expr // nil for positional entries
	Value Expr
}

func (e *TableLiteral) irExpr()             {}
func (e *TableLiteral) GetSpan() SourceSpan { return e.Span }

type IndexExpr struct {
	Table Expr
	Index Expr
	Span  SourceSpan
}

func (e *IndexExpr) irExpr()             {}
func (e *IndexExpr) GetSpan() SourceSpan { return e.Span }

type VarArgExpr struct {
	Span SourceSpan
}

func (e *VarArgExpr) irExpr()             {}
func (e *VarArgExpr) GetSpan() SourceSpan { return e.Span }

// RequireExpr is a resolved require() call. The path is the canonical
// absolute path to the target module.
type RequireExpr struct {
	CanonicalPath string // resolved absolute path
	RawPath       string // original string from source
	Span          SourceSpan
}

func (e *RequireExpr) irExpr()             {}
func (e *RequireExpr) GetSpan() SourceSpan { return e.Span }
