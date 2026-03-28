/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package ast

type Node interface {
	node()
	GetLine() int
}

type Expr interface {
	Node
	exprNode()
}

type Stmt interface {
	Node
	stmtNode()
}

type Program struct {
	Statements []Stmt
}

func (p *Program) node()        {}
func (p *Program) GetLine() int { return 0 }

type NumberLiteral struct {
	Value     float64
	IsInteger bool
	IntVal    int64
	Line      int
}

func (n *NumberLiteral) node()        {}
func (n *NumberLiteral) exprNode()    {}
func (n *NumberLiteral) GetLine() int { return n.Line }

type StringLiteral struct {
	Value string
	Line  int
}

func (s *StringLiteral) node()        {}
func (s *StringLiteral) exprNode()    {}
func (s *StringLiteral) GetLine() int { return s.Line }

type BoolLiteral struct {
	Value bool
	Line  int
}

func (b *BoolLiteral) node()        {}
func (b *BoolLiteral) exprNode()    {}
func (b *BoolLiteral) GetLine() int { return b.Line }

type NilLiteral struct {
	Line int
}

func (n *NilLiteral) node()        {}
func (n *NilLiteral) exprNode()    {}
func (n *NilLiteral) GetLine() int { return n.Line }

type Identifier struct {
	Name string
	Line int
}

func (i *Identifier) node()        {}
func (i *Identifier) exprNode()    {}
func (i *Identifier) GetLine() int { return i.Line }

type UnaryExpr struct {
	Op    string
	Right Expr
	Line  int
}

func (u *UnaryExpr) node()        {}
func (u *UnaryExpr) exprNode()    {}
func (u *UnaryExpr) GetLine() int { return u.Line }

type BinaryExpr struct {
	Left  Expr
	Op    string
	Right Expr
	Line  int
}

func (b *BinaryExpr) node()        {}
func (b *BinaryExpr) exprNode()    {}
func (b *BinaryExpr) GetLine() int { return b.Line }

type CallExpr struct {
	Function  Expr
	Args      []Expr
	Method    bool
	MethodObj Expr
	Line      int
}

func (c *CallExpr) node()        {}
func (c *CallExpr) exprNode()    {}
func (c *CallExpr) GetLine() int { return c.Line }

type VarArgExpr struct {
	Line int
}

func (v *VarArgExpr) node()        {}
func (v *VarArgExpr) exprNode()    {}
func (v *VarArgExpr) GetLine() int { return v.Line }

type LocalDecl struct {
	Names  []string
	Values []Expr
	Line   int
}

func (l *LocalDecl) node()        {}
func (l *LocalDecl) stmtNode()    {}
func (l *LocalDecl) GetLine() int { return l.Line }

type Assignment struct {
	Targets []Expr
	Values  []Expr
	Line    int
}

func (a *Assignment) node()        {}
func (a *Assignment) stmtNode()    {}
func (a *Assignment) GetLine() int { return a.Line }

type IfStmt struct {
	Condition  Expr
	ThenBlock  []Stmt
	ElsifChain []ElsifBranch
	ElseBlock  []Stmt
	Line       int
}

type ElsifBranch struct {
	Condition Expr
	Body      []Stmt
	Line      int
}

func (e *ElsifBranch) node()        {}
func (e *ElsifBranch) GetLine() int { return e.Line }

func (i *IfStmt) node()        {}
func (i *IfStmt) stmtNode()    {}
func (i *IfStmt) GetLine() int { return i.Line }

type FunctionDecl struct {
	Name   string
	Params []string
	VarArg bool
	Body   []Stmt
	Line   int
}

func (f *FunctionDecl) node()        {}
func (f *FunctionDecl) stmtNode()    {}
func (f *FunctionDecl) GetLine() int { return f.Line }

type FunctionLiteral struct {
	Name   string
	Params []string
	VarArg bool
	Body   []Stmt
	Env    []string
	Line   int
}

func (f *FunctionLiteral) node()        {}
func (f *FunctionLiteral) exprNode()    {}
func (f *FunctionLiteral) GetLine() int { return f.Line }

type ReturnStmt struct {
	Values []Expr
	Line   int
}

func (r *ReturnStmt) node()        {}
func (r *ReturnStmt) stmtNode()    {}
func (r *ReturnStmt) GetLine() int { return r.Line }

type ExprStmt struct {
	Expr Expr
	Line int
}

func (e *ExprStmt) node()        {}
func (e *ExprStmt) stmtNode()    {}
func (e *ExprStmt) GetLine() int { return e.Line }

type TableEntry struct {
	Key   Expr
	Value Expr
}

type TableLiteral struct {
	Entries []TableEntry
	Line    int
}

func (t *TableLiteral) node()        {}
func (t *TableLiteral) exprNode()    {}
func (t *TableLiteral) GetLine() int { return t.Line }

type IndexExpr struct {
	Table Expr
	Index Expr
	Line  int
}

func (i *IndexExpr) node()        {}
func (i *IndexExpr) exprNode()    {}
func (i *IndexExpr) GetLine() int { return i.Line }

type IndexAssign struct {
	Table Expr
	Index Expr
	Value Expr
	Line  int
}

func (i *IndexAssign) node()        {}
func (i *IndexAssign) stmtNode()    {}
func (i *IndexAssign) GetLine() int { return i.Line }

type WhileStmt struct {
	Condition Expr
	Body      []Stmt
	Line      int
}

func (w *WhileStmt) node()        {}
func (w *WhileStmt) stmtNode()    {}
func (w *WhileStmt) GetLine() int { return w.Line }

type RepeatStmt struct {
	Body      []Stmt
	Condition Expr
	Line      int
}

func (r *RepeatStmt) node()        {}
func (r *RepeatStmt) stmtNode()    {}
func (r *RepeatStmt) GetLine() int { return r.Line }

type ForStmt struct {
	VarName string
	Start   Expr
	End     Expr
	Step    Expr
	Body    []Stmt
	Line    int
}

func (f *ForStmt) node()        {}
func (f *ForStmt) stmtNode()    {}
func (f *ForStmt) GetLine() int { return f.Line }

type GenericForStmt struct {
	VarNames []string
	Iterator Expr
	Body     []Stmt
	Line     int
}

func (g *GenericForStmt) node()        {}
func (g *GenericForStmt) stmtNode()    {}
func (g *GenericForStmt) GetLine() int { return g.Line }

type RequireExpr struct {
	ModulePath string
	Line       int
}

func (r *RequireExpr) node()        {}
func (r *RequireExpr) exprNode()    {}
func (r *RequireExpr) GetLine() int { return r.Line }

type DoBlock struct {
	Body []Stmt
	Line int
}

func (d *DoBlock) node()        {}
func (d *DoBlock) stmtNode()    {}
func (d *DoBlock) GetLine() int { return d.Line }

type BreakStmt struct {
	Line int
}

func (b *BreakStmt) node()        {}
func (b *BreakStmt) stmtNode()    {}
func (b *BreakStmt) GetLine() int { return b.Line }

type LabelStmt struct {
	Name string
	Line int
}

func (l *LabelStmt) node()        {}
func (l *LabelStmt) stmtNode()    {}
func (l *LabelStmt) GetLine() int { return l.Line }

type GotoStmt struct {
	Label string
	Line  int
}

func (g *GotoStmt) node()        {}
func (g *GotoStmt) stmtNode()    {}
func (g *GotoStmt) GetLine() int { return g.Line }
