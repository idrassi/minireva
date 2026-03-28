/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package semantic

import (
	"fmt"
	"minireva/ast"
)

type Error struct {
	Line   int
	Column int
	Msg    string
}

// labelInfo tracks a label declaration within a function body.
type labelInfo struct {
	line       int
	scopeDepth int
	localCount int // number of locals declared before this label in the block
}

// gotoInfo tracks a goto statement awaiting resolution.
type gotoInfo struct {
	label      string
	line       int
	scopeDepth int
	localCount int // number of locals at the point of the goto
}

// Mode controls the strictness level of the semantic analyzer.
type Mode int

const (
	ModeCompat Mode = iota // Lua-compatible: implicit globals, runtime load
	ModeSystem             // Strict: no implicit globals, no runtime load
)

type Analyzer struct {
	errors     []Error
	scopes     []map[string]scopeEntry
	loopDepth  int
	labels     map[string]labelInfo // labels in the current function
	gotos      []gotoInfo           // pending gotos in the current function
	localCount int                  // running count of locals in current function
	mode       Mode
}

type scopeEntry struct {
	readOnly bool
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		errors: make([]Error, 0),
		scopes: []map[string]scopeEntry{{}},
		labels: make(map[string]labelInfo),
		mode:   ModeCompat,
	}
}

// NewAnalyzerWithMode creates an analyzer with the specified strictness mode.
func NewAnalyzerWithMode(mode Mode) *Analyzer {
	a := NewAnalyzer()
	a.mode = mode
	return a
}

func (a *Analyzer) Errors() []Error {
	return a.errors
}

func (a *Analyzer) Analyze(program *ast.Program) []Error {
	for _, stmt := range program.Statements {
		if fn, ok := stmt.(*ast.FunctionDecl); ok {
			if !a.isDeclaredInCurrentScope(fn.Name) {
				a.declare(fn.Name)
			}
		}
	}
	for _, stmt := range program.Statements {
		a.analyzeStmt(stmt)
	}
	// Resolve any remaining gotos at the top-level function scope
	a.resolveGotos()
	return a.errors
}

func (a *Analyzer) addError(msg string) {
	a.errors = append(a.errors, Error{Msg: msg})
}

func (a *Analyzer) addErrorAt(line int, msg string) {
	a.errors = append(a.errors, Error{Line: line, Msg: msg})
}

func (a *Analyzer) pushScope() {
	a.scopes = append(a.scopes, make(map[string]scopeEntry))
}

func (a *Analyzer) popScope() {
	if len(a.scopes) > 1 {
		a.scopes = a.scopes[:len(a.scopes)-1]
	}
}

func (a *Analyzer) scopeDepth() int {
	return len(a.scopes)
}

func (a *Analyzer) declare(name string) {
	a.scopes[len(a.scopes)-1][name] = scopeEntry{}
	a.localCount++
}

func (a *Analyzer) declareReadOnly(name string) {
	a.scopes[len(a.scopes)-1][name] = scopeEntry{readOnly: true}
	a.localCount++
}

func (a *Analyzer) declareGlobal(name string) {
	if len(a.scopes) > 0 {
		a.scopes[0][name] = scopeEntry{}
	}
}

func (a *Analyzer) lookup(name string) (scopeEntry, bool) {
	for i := len(a.scopes) - 1; i >= 0; i-- {
		if entry, ok := a.scopes[i][name]; ok {
			return entry, true
		}
	}
	return scopeEntry{}, false
}

func (a *Analyzer) isDeclared(name string) bool {
	_, ok := a.lookup(name)
	return ok
}

func (a *Analyzer) isDeclaredInCurrentScope(name string) bool {
	_, ok := a.scopes[len(a.scopes)-1][name]
	return ok
}

func (a *Analyzer) isReadOnly(name string) bool {
	entry, ok := a.lookup(name)
	return ok && entry.readOnly
}

// enterFunction saves and resets label/goto tracking for a new function scope.
func (a *Analyzer) enterFunction() (map[string]labelInfo, []gotoInfo, int) {
	savedLabels := a.labels
	savedGotos := a.gotos
	savedLocalCount := a.localCount
	a.labels = make(map[string]labelInfo)
	a.gotos = nil
	a.localCount = 0
	return savedLabels, savedGotos, savedLocalCount
}

// exitFunction resolves gotos in the current function and restores saved state.
func (a *Analyzer) exitFunction(savedLabels map[string]labelInfo, savedGotos []gotoInfo, savedLocalCount int) {
	a.resolveGotos()
	a.labels = savedLabels
	a.gotos = savedGotos
	a.localCount = savedLocalCount
}

// resolveGotos checks that every goto in the current function targets a known label.
// It also validates that a goto does not jump forward into the scope of a new local
// variable (Lua 5.2+ rule).
func (a *Analyzer) resolveGotos() {
	for _, g := range a.gotos {
		lbl, ok := a.labels[g.label]
		if !ok {
			a.addErrorAt(g.line, fmt.Sprintf("no visible label '%s' for goto", g.label))
			continue
		}
		// A goto jumping forward must not skip over a local variable declaration
		// that is visible at the label's scope. We approximate this: if the label
		// is after the goto (by local count) and at the same or outer scope depth,
		// the goto is valid. If the label is at a deeper scope, the goto jumps
		// into a block, which is invalid.
		if lbl.scopeDepth > g.scopeDepth {
			a.addErrorAt(g.line, fmt.Sprintf("goto '%s' jumps into the scope of local variable", g.label))
			continue
		}
		// Forward jump past new locals: if goto is before the label and the label
		// has more locals accumulated, the goto would skip their initialization.
		if lbl.localCount > g.localCount && lbl.scopeDepth == g.scopeDepth {
			a.addErrorAt(g.line, fmt.Sprintf("goto '%s' jumps over local variable declaration", g.label))
		}
	}
}

func (a *Analyzer) analyzeStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.LocalDecl:
		if len(s.Names) == 1 && len(s.Values) == 1 {
			if fn, ok := s.Values[0].(*ast.FunctionLiteral); ok && fn.Name == s.Names[0] {
				a.declare(s.Names[0])
				a.analyzeExpr(s.Values[0])
				return
			}
		}
		for _, val := range s.Values {
			a.analyzeExpr(val)
		}
		for _, name := range s.Names {
			a.declare(name)
		}
	case *ast.Assignment:
		for _, target := range s.Targets {
			if ident, ok := target.(*ast.Identifier); ok {
				if a.isReadOnly(ident.Name) {
					a.addErrorAt(s.Line, fmt.Sprintf("cannot assign to loop variable '%s'", ident.Name))
					continue
				}
				if !a.isDeclared(ident.Name) {
					if a.mode == ModeSystem {
						a.addErrorAt(s.Line, fmt.Sprintf("assignment to undeclared variable '%s' (use 'local' to declare)", ident.Name))
					} else {
						a.declareGlobal(ident.Name)
					}
				}
			} else {
				a.analyzeExpr(target)
			}
		}
		for _, val := range s.Values {
			a.analyzeExpr(val)
		}
	case *ast.IndexAssign:
		a.analyzeExpr(s.Table)
		a.analyzeExpr(s.Index)
		a.analyzeExpr(s.Value)
	case *ast.IfStmt:
		a.analyzeExpr(s.Condition)
		a.pushScope()
		for _, st := range s.ThenBlock {
			a.analyzeStmt(st)
		}
		a.popScope()
		for _, ec := range s.ElsifChain {
			a.analyzeExpr(ec.Condition)
			a.pushScope()
			for _, st := range ec.Body {
				a.analyzeStmt(st)
			}
			a.popScope()
		}
		if len(s.ElseBlock) > 0 {
			a.pushScope()
			for _, st := range s.ElseBlock {
				a.analyzeStmt(st)
			}
			a.popScope()
		}
	case *ast.WhileStmt:
		a.analyzeExpr(s.Condition)
		a.pushScope()
		a.loopDepth++
		for _, st := range s.Body {
			a.analyzeStmt(st)
		}
		a.loopDepth--
		a.popScope()
	case *ast.RepeatStmt:
		a.pushScope()
		a.loopDepth++
		for _, st := range s.Body {
			a.analyzeStmt(st)
		}
		a.loopDepth--
		a.analyzeExpr(s.Condition)
		a.popScope()
	case *ast.ForStmt:
		a.analyzeExpr(s.Start)
		a.analyzeExpr(s.End)
		if s.Step != nil {
			a.analyzeExpr(s.Step)
		}
		a.pushScope()
		a.declareReadOnly(s.VarName)
		a.loopDepth++
		for _, st := range s.Body {
			a.analyzeStmt(st)
		}
		a.loopDepth--
		a.popScope()
	case *ast.GenericForStmt:
		a.analyzeExpr(s.Iterator)
		a.pushScope()
		for _, name := range s.VarNames {
			a.declare(name)
		}
		a.loopDepth++
		for _, st := range s.Body {
			a.analyzeStmt(st)
		}
		a.loopDepth--
		a.popScope()
	case *ast.FunctionDecl:
		if !a.isDeclaredInCurrentScope(s.Name) {
			a.declare(s.Name)
		}
		a.pushScope()
		savedLabels, savedGotos, savedLocalCount := a.enterFunction()
		for _, param := range s.Params {
			a.declare(param)
		}
		for _, st := range s.Body {
			a.analyzeStmt(st)
		}
		a.exitFunction(savedLabels, savedGotos, savedLocalCount)
		a.popScope()
	case *ast.ReturnStmt:
		for _, val := range s.Values {
			a.analyzeExpr(val)
		}
	case *ast.ExprStmt:
		a.analyzeExpr(s.Expr)
	case *ast.DoBlock:
		a.pushScope()
		for _, st := range s.Body {
			a.analyzeStmt(st)
		}
		a.popScope()
	case *ast.BreakStmt:
		if a.loopDepth == 0 {
			a.addErrorAt(s.Line, "'break' outside loop")
		}
	case *ast.LabelStmt:
		if prev, exists := a.labels[s.Name]; exists {
			a.addErrorAt(s.Line, fmt.Sprintf("label '%s' already defined at line %d", s.Name, prev.line))
		} else {
			a.labels[s.Name] = labelInfo{
				line:       s.Line,
				scopeDepth: a.scopeDepth(),
				localCount: a.localCount,
			}
		}
	case *ast.GotoStmt:
		a.gotos = append(a.gotos, gotoInfo{
			label:      s.Label,
			line:       s.Line,
			scopeDepth: a.scopeDepth(),
			localCount: a.localCount,
		})
	}
}

func (a *Analyzer) analyzeExpr(expr ast.Expr) {
	switch e := expr.(type) {
	case *ast.NumberLiteral, *ast.StringLiteral, *ast.BoolLiteral, *ast.NilLiteral:
	case *ast.Identifier:
		if a.isDeclared(e.Name) {
			return
		}
		if a.mode == ModeSystem && ast.CompatOnlyLibraries[e.Name] {
			a.addErrorAt(e.Line, fmt.Sprintf("'%s' is not available in system mode (use --mode compat)", e.Name))
			return
		}
		if !ast.BuiltinLibraries[e.Name] && !ast.BuiltinFunctions[e.Name] {
			a.addErrorAt(e.Line, fmt.Sprintf("undefined variable: %s", e.Name))
		}
	case *ast.UnaryExpr:
		a.analyzeExpr(e.Right)
	case *ast.BinaryExpr:
		a.analyzeExpr(e.Left)
		a.analyzeExpr(e.Right)
	case *ast.CallExpr:
		if ident, ok := e.Function.(*ast.Identifier); ok {
			isBuiltinCall := !a.isDeclared(ident.Name)
			if a.mode == ModeSystem && isBuiltinCall {
				switch ident.Name {
				case "loadstring", "load", "dofile":
					a.addErrorAt(ident.Line, fmt.Sprintf("'%s' is not available in system mode (use --mode compat)", ident.Name))
				case "require":
					if len(e.Args) != 1 {
						a.addErrorAt(ident.Line, "'require' expects exactly one string literal argument in system mode")
					} else {
						if _, ok := e.Args[0].(*ast.StringLiteral); !ok {
							a.addErrorAt(ident.Line, "'require' path must be a string literal in system mode")
						}
					}
				}
			}
			if !ast.BuiltinFunctions[ident.Name] && !a.isDeclared(ident.Name) {
				a.addErrorAt(ident.Line, fmt.Sprintf("undefined function: %s", ident.Name))
			}
		} else {
			a.analyzeExpr(e.Function)
		}
		for _, arg := range e.Args {
			a.analyzeExpr(arg)
		}
	case *ast.FunctionLiteral:
		a.pushScope()
		savedLabels, savedGotos, savedLocalCount := a.enterFunction()
		for _, param := range e.Params {
			a.declare(param)
		}
		for _, st := range e.Body {
			a.analyzeStmt(st)
		}
		a.exitFunction(savedLabels, savedGotos, savedLocalCount)
		a.popScope()
	case *ast.TableLiteral:
		for _, entry := range e.Entries {
			if entry.Key != nil {
				a.analyzeExpr(entry.Key)
			}
			a.analyzeExpr(entry.Value)
		}
	case *ast.IndexExpr:
		a.analyzeExpr(e.Table)
		a.analyzeExpr(e.Index)
	}
}
