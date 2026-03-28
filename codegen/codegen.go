/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package codegen

import (
	"fmt"
	"minireva/ast"
	"minireva/lexer"
	"minireva/parser"
	"strings"
)

type Generator struct {
	output        strings.Builder
	indent        int
	needsPrint    bool
	anonCount     int
	functions     map[string]bool
	funcParams    map[string]int
	globals       map[string]bool
	sourceName    string
	tailCallFunc  string
	tailCallNames []string
	funcPrefix    string
	requireMap    map[string]string // raw require string -> canonical absolute path
}

func NewGenerator() *Generator {
	return &Generator{
		functions:  make(map[string]bool),
		funcParams: make(map[string]int),
		globals:    make(map[string]bool),
		funcPrefix: "mrv_",
	}
}

func (g *Generator) SetSourceName(name string) {
	g.sourceName = name
}

func (g *Generator) SetFuncPrefix(prefix string) {
	g.funcPrefix = prefix
}

// SetRequireMap provides a mapping from raw require strings to canonical
// absolute paths. When set, require("foo") calls in generated code will
// use the canonical path, enabling correct dispatch in multi-module builds.
func (g *Generator) SetRequireMap(m map[string]string) {
	g.requireMap = m
}

func (g *Generator) Generate(program *ast.Program) string {
	return g.GenerateWithOpts(program, false)
}

func (g *Generator) GenerateWithOpts(program *ast.Program, stripTopReturn bool) string {
	g.output.Reset()
	g.indent = 0
	g.needsPrint = false
	g.anonCount = 0
	g.functions = make(map[string]bool)
	g.funcParams = make(map[string]int)

	for _, stmt := range program.Statements {
		if fn, ok := stmt.(*ast.FunctionDecl); ok {
			g.functions[fn.Name] = true
			g.funcParams[fn.Name] = len(fn.Params)
		}
	}

	g.collectGlobals(program.Statements)

	for name := range ast.BuiltinLibraries {
		g.globals[name] = true
	}
	g.globals["next"] = true
	g.globals["rawequal"] = true
	g.globals["rawlen"] = true

	WriteGeneratedFileHeader(&g.output)
	g.writeln("package main")
	g.writeln("")
	g.writeln("import (")
	g.indent++
	g.writeln("\"minireva/runtime\"")
	g.indent--
	g.writeln(")")
	g.writeln("")
	g.writeln("func main() {")
	g.indent++
	g.writeln("defer runtime.HandlePanic()")
	g.writeln(fmt.Sprintf("runtime.PushStackFrame(%q, %q)", g.sourceName, "<module>"))
	g.writeln("defer runtime.PopStackFrame()")
	g.writeln(fmt.Sprintf("runtime.SetLocation(%q, 0, 0)", g.sourceName))

	for _, stmt := range program.Statements {
		if stripTopReturn {
			if _, ok := stmt.(*ast.ReturnStmt); ok {
				continue
			}
		}
		g.genStmt(stmt)
	}

	g.indent--
	g.writeln("}")
	g.writeln("")

	g.genFunctions(program)

	return g.output.String()
}

func (g *Generator) GenerateBody(program *ast.Program) string {
	g.output.Reset()
	g.indent = 0

	for _, stmt := range program.Statements {
		if _, ok := stmt.(*ast.ReturnStmt); ok {
			g.genStmt(stmt)
			continue
		}
		g.genStmt(stmt)
	}

	return g.output.String()
}

func (g *Generator) GenerateModuleBody(program *ast.Program) string {
	g.output.Reset()
	g.indent = 0
	g.funcParams = make(map[string]int)
	g.functions = make(map[string]bool)
	for _, stmt := range program.Statements {
		if fn, ok := stmt.(*ast.FunctionDecl); ok {
			g.funcParams[fn.Name] = len(fn.Params)
			g.functions[fn.Name] = true
		}
	}

	for _, stmt := range program.Statements {
		if ret, ok := stmt.(*ast.ReturnStmt); ok {
			if len(ret.Values) > 0 {
				if len(ret.Values) == 1 {
					g.writeln(fmt.Sprintf("__mrv_return(%s)", g.genExpr(ret.Values[0])))
				} else {
					g.writeln(fmt.Sprintf("__mrv_return(runtime.Pack(%s))", g.genExprList(ret.Values)))
				}
			} else {
				g.writeln("__mrv_return(runtime.Nil)")
			}
			g.writeln("return")
			continue
		}
		g.genStmt(stmt)
	}

	return g.output.String()
}

func (g *Generator) GenerateFunctions(program *ast.Program) string {
	g.output.Reset()
	g.indent = 0
	g.genFunctions(program)
	return g.output.String()
}

func (g *Generator) checkNeedsFmt(program *ast.Program) bool {
	for _, stmt := range program.Statements {
		if g.usesFmt(stmt) {
			return true
		}
	}
	return false
}

func (g *Generator) usesFmt(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.ExprStmt:
		return g.usesFmtExpr(s.Expr)
	case *ast.LocalDecl:
		for _, v := range s.Values {
			if g.usesFmtExpr(v) {
				return true
			}
		}
	case *ast.Assignment:
		for _, v := range s.Values {
			if g.usesFmtExpr(v) {
				return true
			}
		}
	case *ast.IndexAssign:
		return g.usesFmtExpr(s.Table) || g.usesFmtExpr(s.Index) || g.usesFmtExpr(s.Value)
	case *ast.IfStmt:
		for _, st := range s.ThenBlock {
			if g.usesFmt(st) {
				return true
			}
		}
		for _, st := range s.ElseBlock {
			if g.usesFmt(st) {
				return true
			}
		}
	case *ast.WhileStmt:
		return g.usesFmtExpr(s.Condition)
	case *ast.RepeatStmt:
		return g.usesFmtExpr(s.Condition)
	case *ast.ForStmt:
		if s.Step != nil && g.usesFmtExpr(s.Step) {
			return true
		}
	case *ast.GenericForStmt:
		return g.usesFmtExpr(s.Iterator)
	}
	return false
}

func (g *Generator) usesFmtExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.CallExpr:
		if idx, ok := e.Function.(*ast.IndexExpr); ok {
			if tbl, ok := idx.Table.(*ast.Identifier); ok && tbl.Name == "string" {
				if key, ok := idx.Index.(*ast.StringLiteral); ok && key.Value == "format" {
					return true
				}
			}
		}
		for _, arg := range e.Args {
			if g.usesFmtExpr(arg) {
				return true
			}
		}
	case *ast.BinaryExpr:
		return g.usesFmtExpr(e.Left) || g.usesFmtExpr(e.Right)
	case *ast.UnaryExpr:
		return g.usesFmtExpr(e.Right)
	case *ast.TableLiteral:
		for _, entry := range e.Entries {
			if g.usesFmtExpr(entry.Value) {
				return true
			}
			if entry.Key != nil && g.usesFmtExpr(entry.Key) {
				return true
			}
		}
	case *ast.FunctionLiteral:
		for _, st := range e.Body {
			if g.usesFmt(st) {
				return true
			}
		}
	}
	return false
}

func (g *Generator) hasCall(stmt ast.Stmt, name string) bool {
	switch s := stmt.(type) {
	case *ast.ExprStmt:
		return g.hasCallInExpr(s.Expr, name)
	case *ast.LocalDecl:
		for _, v := range s.Values {
			if g.hasCallInExpr(v, name) {
				return true
			}
		}
	case *ast.Assignment:
		for _, v := range s.Values {
			if g.hasCallInExpr(v, name) {
				return true
			}
		}
	case *ast.IndexAssign:
		return g.hasCallInExpr(s.Table, name) || g.hasCallInExpr(s.Index, name) || g.hasCallInExpr(s.Value, name)
	case *ast.IfStmt:
		for _, st := range s.ThenBlock {
			if g.hasCall(st, name) {
				return true
			}
		}
		for _, ec := range s.ElsifChain {
			for _, st := range ec.Body {
				if g.hasCall(st, name) {
					return true
				}
			}
		}
		for _, st := range s.ElseBlock {
			if g.hasCall(st, name) {
				return true
			}
		}
	case *ast.WhileStmt:
		if g.hasCallInExpr(s.Condition, name) {
			return true
		}
		for _, st := range s.Body {
			if g.hasCall(st, name) {
				return true
			}
		}
	case *ast.RepeatStmt:
		for _, st := range s.Body {
			if g.hasCall(st, name) {
				return true
			}
		}
		if g.hasCallInExpr(s.Condition, name) {
			return true
		}
	case *ast.ForStmt:
		if g.hasCallInExpr(s.Start, name) || g.hasCallInExpr(s.End, name) {
			return true
		}
		if s.Step != nil && g.hasCallInExpr(s.Step, name) {
			return true
		}
		for _, st := range s.Body {
			if g.hasCall(st, name) {
				return true
			}
		}
	case *ast.GenericForStmt:
		if g.hasCallInExpr(s.Iterator, name) {
			return true
		}
		for _, st := range s.Body {
			if g.hasCall(st, name) {
				return true
			}
		}
	case *ast.FunctionDecl:
		for _, st := range s.Body {
			if g.hasCall(st, name) {
				return true
			}
		}
	case *ast.ReturnStmt:
		for _, v := range s.Values {
			if g.hasCallInExpr(v, name) {
				return true
			}
		}
	case *ast.BreakStmt:
	case *ast.DoBlock:
		for _, st := range s.Body {
			if g.hasCall(st, name) {
				return true
			}
		}
	}
	return false
}

func (g *Generator) hasCallInExpr(expr ast.Expr, name string) bool {
	switch e := expr.(type) {
	case *ast.CallExpr:
		if ident, ok := e.Function.(*ast.Identifier); ok && ident.Name == name {
			return true
		}
		for _, arg := range e.Args {
			if g.hasCallInExpr(arg, name) {
				return true
			}
		}
	case *ast.BinaryExpr:
		return g.hasCallInExpr(e.Left, name) || g.hasCallInExpr(e.Right, name)
	case *ast.UnaryExpr:
		return g.hasCallInExpr(e.Right, name)
	case *ast.TableLiteral:
		for _, entry := range e.Entries {
			if g.hasCallInExpr(entry.Value, name) {
				return true
			}
			if entry.Key != nil && g.hasCallInExpr(entry.Key, name) {
				return true
			}
		}
	case *ast.IndexExpr:
		return g.hasCallInExpr(e.Table, name) || g.hasCallInExpr(e.Index, name)
	case *ast.FunctionLiteral:
	}
	return false
}

func (g *Generator) genFunctions(program *ast.Program) {
	for _, stmt := range program.Statements {
		if fn, ok := stmt.(*ast.FunctionDecl); ok {
			g.genFunctionDecl(fn)
		}
	}
}

func (g *Generator) collectGlobals(stmts []ast.Stmt) {
	g.collectGlobalsInner(stmts, stmts)
}

func (g *Generator) collectGlobalsInner(stmts []ast.Stmt, allSiblings []ast.Stmt) {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.Assignment:
			for _, t := range s.Targets {
				if ident, ok := t.(*ast.Identifier); ok {
					if !g.functions[ident.Name] && !g.isLocallyDeclared(allSiblings, ident.Name) {
						g.globals[ident.Name] = true
					}
				}
			}
		case *ast.IfStmt:
			g.collectGlobalsInner(s.ThenBlock, allSiblings)
			for _, ec := range s.ElsifChain {
				g.collectGlobalsInner(ec.Body, allSiblings)
			}
			g.collectGlobalsInner(s.ElseBlock, allSiblings)
		case *ast.WhileStmt:
			g.collectGlobalsInner(s.Body, allSiblings)
		case *ast.RepeatStmt:
			g.collectGlobalsInner(s.Body, allSiblings)
		case *ast.ForStmt:
			g.collectGlobalsInner(s.Body, allSiblings)
		case *ast.GenericForStmt:
			g.collectGlobalsInner(s.Body, allSiblings)
		case *ast.DoBlock:
			g.collectGlobalsInner(s.Body, allSiblings)
		}
	}
}

func (g *Generator) isLocallyDeclared(stmts []ast.Stmt, name string) bool {
	for _, stmt := range stmts {
		if ld, ok := stmt.(*ast.LocalDecl); ok {
			for _, n := range ld.Names {
				if n == name {
					return true
				}
			}
		}
	}
	return false
}

func (g *Generator) writeln(s string) {
	for i := 0; i < g.indent; i++ {
		g.output.WriteString("    ")
	}
	g.output.WriteString(s)
	g.output.WriteString("\n")
}

func (g *Generator) emitLocation(line int) {
	g.writeln(fmt.Sprintf("runtime.SetLocation(%q, %d, 0)", g.sourceName, line))
}

func (g *Generator) locationCode(line int, indentLevel int) string {
	indent := strings.Repeat("    ", indentLevel)
	return fmt.Sprintf("%sruntime.SetLocation(%q, %d, 0)\n", indent, g.sourceName, line)
}

// genFuncRef wraps a top-level function name as a runtime.FuncVal so it
// can be stored in tables, passed as a value, etc.
func (g *Generator) genFuncRef(name string) string {
	paramCount := g.funcParams[name]
	var b strings.Builder
	b.WriteString("&runtime.FuncVal{Fn: func(_mrv_args []runtime.Value) runtime.Value {\n")
	params := make([]string, paramCount)
	for i := 0; i < paramCount; i++ {
		params[i] = fmt.Sprintf("runtime.Unpack(runtime.Pack(_mrv_args...), %d)", i)
	}
	b.WriteString(fmt.Sprintf("\treturn %s%s(%s)\n", g.funcPrefix, name, strings.Join(params, ", ")))
	b.WriteString("}}")
	return b.String()
}

func (g *Generator) genStmt(stmt ast.Stmt) {
	if _, ok := stmt.(*ast.FunctionDecl); ok {
		g.writeln(fmt.Sprintf("// function %s declared", stmt.(*ast.FunctionDecl).Name))
		return
	}
	g.emitLocation(stmt.GetLine())
	code := g.genStmtCode(stmt, g.indent)
	g.output.WriteString(code)
}

func (g *Generator) genFunctionDecl(f *ast.FunctionDecl) {
	params := make([]string, len(f.Params))
	for i, p := range f.Params {
		params[i] = g.escapeIdent(p) + " runtime.Value"
	}
	if f.VarArg {
		params = append(params, "_mrv_varargs ...runtime.Value")
	}
	paramStr := strings.Join(params, ", ")

	hasTCO := detectTailCall(f.Name, f.Body)

	g.writeln(fmt.Sprintf("func %s%s(%s) runtime.Value {", g.funcPrefix, f.Name, paramStr))
	g.indent++
	g.writeln(fmt.Sprintf("runtime.PushStackFrame(%q, %q)", g.sourceName, f.Name))
	g.writeln("defer runtime.PopStackFrame()")
	g.writeln(fmt.Sprintf("runtime.SetLocation(%q, %d, 0)", g.sourceName, f.Line))
	for _, p := range f.Params {
		g.writeln(fmt.Sprintf("_ = %s", g.escapeIdent(p)))
	}

	if hasTCO {
		g.writeln("for {")
		g.indent++
		g.tailCallFunc = f.Name
		g.tailCallNames = make([]string, len(f.Params))
		for i, p := range f.Params {
			g.tailCallNames[i] = g.escapeIdent(p)
		}
	}

	for _, stmt := range f.Body {
		g.genStmt(stmt)
	}

	if hasTCO {
		g.writeln("return runtime.Nil")
		g.indent--
		g.writeln("}")
		g.tailCallFunc = ""
		g.tailCallNames = nil
	} else {
		g.writeln("return runtime.Nil")
	}
	g.indent--
	g.writeln("}")
	g.writeln("")
}

func detectTailCall(funcName string, body []ast.Stmt) bool {
	if len(body) == 0 {
		return false
	}
	return isTailCall(funcName, body[len(body)-1])
}

func isTailCall(funcName string, stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.ReturnStmt:
		if len(s.Values) == 1 {
			if call, ok := s.Values[0].(*ast.CallExpr); ok {
				if ident, ok := call.Function.(*ast.Identifier); ok {
					return ident.Name == funcName
				}
			}
		}
	case *ast.IfStmt:
		if len(s.ThenBlock) > 0 && isTailCall(funcName, s.ThenBlock[len(s.ThenBlock)-1]) {
			return true
		}
		for _, ec := range s.ElsifChain {
			if len(ec.Body) > 0 && isTailCall(funcName, ec.Body[len(ec.Body)-1]) {
				return true
			}
		}
		if len(s.ElseBlock) > 0 && isTailCall(funcName, s.ElseBlock[len(s.ElseBlock)-1]) {
			return true
		}
	}
	return false
}

func (g *Generator) genExpr(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.NumberLiteral:
		if e.IsInteger {
			return fmt.Sprintf("runtime.Integer(%d)", e.IntVal)
		}
		return fmt.Sprintf("runtime.Number(%.17g)", e.Value)
	case *ast.StringLiteral:
		return fmt.Sprintf("runtime.String(%q)", e.Value)
	case *ast.BoolLiteral:
		if e.Value {
			return "runtime.Bool(true)"
		}
		return "runtime.Bool(false)"
	case *ast.NilLiteral:
		return "runtime.Nil"
	case *ast.Identifier:
		if g.globals[e.Name] {
			return fmt.Sprintf("runtime.GetGlobal(%q)", e.Name)
		}
		if g.functions[e.Name] {
			// Wrap top-level function reference as a FuncVal so it can be
			// stored in tables and called via runtime.CallValue.
			return g.genFuncRef(e.Name)
		}
		return g.escapeIdent(e.Name)
	case *ast.UnaryExpr:
		return g.genUnaryExpr(e)
	case *ast.BinaryExpr:
		return g.genBinaryExpr(e)
	case *ast.CallExpr:
		return g.genCallExpr(e)
	case *ast.TableLiteral:
		return g.genTableLiteral(e)
	case *ast.IndexExpr:
		return g.genIndexExpr(e)
	case *ast.FunctionLiteral:
		return g.genFunctionLiteral(e)
	case *ast.VarArgExpr:
		return "&runtime.MultiVal{Vals: _mrv_varargs}"
	default:
		return "runtime.Nil"
	}
}

func (g *Generator) genExprList(exprs []ast.Expr) string {
	parts := make([]string, len(exprs))
	for i, e := range exprs {
		parts[i] = g.genExpr(e)
	}
	return strings.Join(parts, ", ")
}

func (g *Generator) buildArgsSlice(argExprs []ast.Expr, argCodes []string) string {
	if len(argExprs) == 0 {
		return "[]runtime.Value{}"
	}
	lastExpr := argExprs[len(argExprs)-1]
	_, lastIsCall := lastExpr.(*ast.CallExpr)
	_, lastIsVarArg := lastExpr.(*ast.VarArgExpr)
	if lastIsCall || lastIsVarArg {
		if len(argExprs) == 1 {
			return fmt.Sprintf("runtime.UnpackAll(%s)", argCodes[0])
		}
		return fmt.Sprintf("append([]runtime.Value{%s}, runtime.UnpackAll(%s)...)", strings.Join(argCodes[:len(argCodes)-1], ", "), argCodes[len(argCodes)-1])
	}
	return fmt.Sprintf("[]runtime.Value{%s}", strings.Join(argCodes, ", "))
}

func (g *Generator) genFunctionLiteral(f *ast.FunctionLiteral) string {
	g.anonCount++
	anonName := fmt.Sprintf("<anon:%d>", g.anonCount)
	if f.Name != "" {
		anonName = f.Name
	}

	var b strings.Builder
	b.WriteString("&runtime.FuncVal{Fn: func(_mrv_args []runtime.Value) runtime.Value {\n")
	b.WriteString(fmt.Sprintf("\truntime.PushStackFrame(%q, %q)\n", g.sourceName, anonName))
	b.WriteString("\tdefer runtime.PopStackFrame()\n")
	b.WriteString(fmt.Sprintf("\truntime.SetLocation(%q, %d, 0)\n", g.sourceName, f.Line))

	if f.VarArg {
		b.WriteString("\tvar _mrv_varargs []runtime.Value\n")
		nparams := len(f.Params)
		if nparams == 0 {
			b.WriteString("\t_mrv_varargs = _mrv_args\n")
		} else {
			b.WriteString(fmt.Sprintf("\tif len(_mrv_args) > %d { _mrv_varargs = _mrv_args[%d:] }\n", nparams, nparams))
		}
		b.WriteString("\t_ = _mrv_varargs\n")
	}

	for i, p := range f.Params {
		b.WriteString(fmt.Sprintf("\tvar %s runtime.Value = runtime.Nil\n", g.escapeIdent(p)))
		b.WriteString(fmt.Sprintf("\tif len(_mrv_args) > %d { %s = _mrv_args[%d] }\n", i, g.escapeIdent(p), i))
		b.WriteString(fmt.Sprintf("\t_ = %s\n", g.escapeIdent(p)))
	}

	for _, stmt := range f.Body {
		b.WriteString(g.locationCode(stmt.GetLine(), 1))
		lines := g.genStmtCode(stmt, 1)
		b.WriteString(lines)
	}

	if !astStmtAlwaysReturns(f.Body) {
		b.WriteString("\treturn runtime.Nil\n")
	}
	b.WriteString("}}")
	return b.String()
}

func astStmtAlwaysReturns(stmts []ast.Stmt) bool {
	if len(stmts) == 0 {
		return false
	}
	return astSingleStmtAlwaysReturns(stmts[len(stmts)-1])
}

func astSingleStmtAlwaysReturns(stmt ast.Stmt) bool {
	switch s := stmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.DoBlock:
		return astStmtAlwaysReturns(s.Body)
	case *ast.IfStmt:
		if len(s.ThenBlock) == 0 || len(s.ElseBlock) == 0 {
			return false
		}
		if !astStmtAlwaysReturns(s.ThenBlock) || !astStmtAlwaysReturns(s.ElseBlock) {
			return false
		}
		for _, branch := range s.ElsifChain {
			if len(branch.Body) == 0 || !astStmtAlwaysReturns(branch.Body) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func (g *Generator) genStmtCode(stmt ast.Stmt, indentLevel int) string {
	var b strings.Builder
	indent := strings.Repeat("    ", indentLevel)

	switch s := stmt.(type) {
	case *ast.LocalDecl:
		if len(s.Names) == 0 {
			return ""
		}
		if len(s.Values) == 0 {
			for _, name := range s.Names {
				b.WriteString(fmt.Sprintf("%svar %s runtime.Value = runtime.Nil\n", indent, g.escapeIdent(name)))
				b.WriteString(fmt.Sprintf("%s_ = %s\n", indent, g.escapeIdent(name)))
			}
			return b.String()
		}
		if len(s.Names) == 1 && len(s.Values) == 1 {
			if fn, ok := s.Values[0].(*ast.FunctionLiteral); ok && fn.Name == s.Names[0] {
				name := g.escapeIdent(s.Names[0])
				b.WriteString(fmt.Sprintf("%svar %s runtime.Value = runtime.Nil\n", indent, name))
				b.WriteString(fmt.Sprintf("%s_ = %s\n", indent, name))
				b.WriteString(fmt.Sprintf("%s%s = %s\n", indent, name, g.genExpr(s.Values[0])))
				return b.String()
			}
			val := g.genExpr(s.Values[0])
			if _, ok := s.Values[0].(*ast.CallExpr); ok {
				val = fmt.Sprintf("runtime.FirstValue(%s)", val)
			}
			if _, ok := s.Values[0].(*ast.VarArgExpr); ok {
				val = fmt.Sprintf("runtime.FirstValue(%s)", val)
			}
			b.WriteString(fmt.Sprintf("%svar %s runtime.Value = %s\n", indent, g.escapeIdent(s.Names[0]), val))
			b.WriteString(fmt.Sprintf("%s_ = %s\n", indent, g.escapeIdent(s.Names[0])))
			return b.String()
		}
		g.anonCount++
		valsVar := fmt.Sprintf("_mrv_vals_%d", g.anonCount)
		if len(s.Values) == 1 {
			b.WriteString(fmt.Sprintf("%s%s := %s\n", indent, valsVar, g.genExpr(s.Values[0])))
		} else {
			b.WriteString(fmt.Sprintf("%s%s := runtime.PackExpand(%s)\n", indent, valsVar, g.genExprList(s.Values)))
		}
		for i, name := range s.Names {
			b.WriteString(fmt.Sprintf("%svar %s runtime.Value = runtime.Unpack(%s, %d)\n", indent, g.escapeIdent(name), valsVar, i))
			b.WriteString(fmt.Sprintf("%s_ = %s\n", indent, g.escapeIdent(name)))
		}
		return b.String()
	case *ast.Assignment:
		if len(s.Targets) == 0 || len(s.Values) == 0 {
			return ""
		}
		if len(s.Targets) == 1 && len(s.Values) == 1 {
			switch t := s.Targets[0].(type) {
			case *ast.Identifier:
				val := g.genExpr(s.Values[0])
				if _, ok := s.Values[0].(*ast.CallExpr); ok {
					val = fmt.Sprintf("runtime.FirstValue(%s)", val)
				}
				if _, ok := s.Values[0].(*ast.VarArgExpr); ok {
					val = fmt.Sprintf("runtime.FirstValue(%s)", val)
				}
				if g.globals[t.Name] {
					b.WriteString(fmt.Sprintf("%sruntime.SetGlobal(%q, %s)\n", indent, t.Name, val))
				} else {
					b.WriteString(fmt.Sprintf("%s%s = %s\n", indent, g.escapeIdent(t.Name), val))
				}
			case *ast.IndexExpr:
				b.WriteString(fmt.Sprintf("%sruntime.TableSet(%s, %s, %s)\n", indent, g.genExpr(t.Table), g.genExpr(t.Index), g.genExpr(s.Values[0])))
			}
			return b.String()
		}
		g.anonCount++
		valsVar := fmt.Sprintf("_mrv_vals_%d", g.anonCount)
		if len(s.Values) == 1 {
			b.WriteString(fmt.Sprintf("%s%s := %s\n", indent, valsVar, g.genExpr(s.Values[0])))
		} else {
			b.WriteString(fmt.Sprintf("%s%s := runtime.PackExpand(%s)\n", indent, valsVar, g.genExprList(s.Values)))
		}
		for i, target := range s.Targets {
			switch t := target.(type) {
			case *ast.Identifier:
				if g.globals[t.Name] {
					b.WriteString(fmt.Sprintf("%sruntime.SetGlobal(%q, runtime.Unpack(%s, %d))\n", indent, t.Name, valsVar, i))
				} else {
					b.WriteString(fmt.Sprintf("%s%s = runtime.Unpack(%s, %d)\n", indent, g.escapeIdent(t.Name), valsVar, i))
				}
			case *ast.IndexExpr:
				b.WriteString(fmt.Sprintf("%sruntime.TableSet(%s, %s, runtime.Unpack(%s, %d))\n", indent, g.genExpr(t.Table), g.genExpr(t.Index), valsVar, i))
			}
		}
		return b.String()
	case *ast.ReturnStmt:
		if g.tailCallFunc != "" && len(s.Values) == 1 {
			if call, ok := s.Values[0].(*ast.CallExpr); ok {
				if ident, ok := call.Function.(*ast.Identifier); ok {
					if ident.Name == g.tailCallFunc {
						g.anonCount++
						tmplen := len(call.Args)
						tmps := make([]string, tmplen)
						for i, arg := range call.Args {
							tmps[i] = fmt.Sprintf("_mrv_tco_%d_%d", g.anonCount, i)
							b.WriteString(fmt.Sprintf("%svar %s runtime.Value = %s\n", indent, tmps[i], g.genExpr(arg)))
						}
						for i := 0; i < tmplen && i < len(g.tailCallNames); i++ {
							b.WriteString(fmt.Sprintf("%s%s = %s\n", indent, g.tailCallNames[i], tmps[i]))
						}
						b.WriteString(fmt.Sprintf("%scontinue\n", indent))
						return b.String()
					}
				}
			}
		}
		if len(s.Values) == 0 {
			b.WriteString(fmt.Sprintf("%sreturn runtime.Nil\n", indent))
		} else if len(s.Values) == 1 {
			b.WriteString(fmt.Sprintf("%sreturn %s\n", indent, g.genExpr(s.Values[0])))
		} else {
			b.WriteString(fmt.Sprintf("%sreturn runtime.PackExpand(%s)\n", indent, g.genExprList(s.Values)))
		}
		return b.String()
	case *ast.ExprStmt:
		exprCode := g.genExpr(s.Expr)
		if _, ok := s.Expr.(*ast.CallExpr); !ok {
			b.WriteString(fmt.Sprintf("%s_ = %s\n", indent, exprCode))
		} else {
			b.WriteString(fmt.Sprintf("%s%s\n", indent, exprCode))
		}
		return b.String()
	case *ast.BreakStmt:
		b.WriteString(fmt.Sprintf("%sbreak\n", indent))
		return b.String()
	case *ast.LabelStmt:
		b.WriteString(fmt.Sprintf("%s_mrv_label_%s:\n", indent, g.escapeIdent(s.Name)))
		return b.String()
	case *ast.GotoStmt:
		b.WriteString(fmt.Sprintf("%sgoto _mrv_label_%s\n", indent, g.escapeIdent(s.Label)))
		return b.String()
	case *ast.DoBlock:
		b.WriteString(fmt.Sprintf("%s{\n", indent))
		for _, st := range s.Body {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		return b.String()
	case *ast.IndexAssign:
		b.WriteString(fmt.Sprintf("%sruntime.TableSet(%s, %s, %s)\n", indent, g.genExpr(s.Table), g.genExpr(s.Index), g.genExpr(s.Value)))
		return b.String()
	case *ast.IfStmt:
		b.WriteString(fmt.Sprintf("%sif runtime.IsTruthy(%s) {\n", indent, g.genExpr(s.Condition)))
		for _, st := range s.ThenBlock {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		for _, ec := range s.ElsifChain {
			b.WriteString(fmt.Sprintf("%s} else if runtime.IsTruthy(%s) {\n", indent, g.genExpr(ec.Condition)))
			for _, st := range ec.Body {
				b.WriteString(g.genStmtCode(st, indentLevel+1))
			}
		}
		if len(s.ElseBlock) > 0 {
			b.WriteString(fmt.Sprintf("%s} else {\n", indent))
			for _, st := range s.ElseBlock {
				b.WriteString(g.genStmtCode(st, indentLevel+1))
			}
		}
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		return b.String()
	case *ast.WhileStmt:
		b.WriteString(fmt.Sprintf("%sfor runtime.IsTruthy(%s) {\n", indent, g.genExpr(s.Condition)))
		for _, st := range s.Body {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		return b.String()
	case *ast.RepeatStmt:
		b.WriteString(fmt.Sprintf("%sfor {\n", indent))
		for _, st := range s.Body {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		b.WriteString(fmt.Sprintf("%s\tif runtime.IsTruthy(%s) { break }\n", indent, g.genExpr(s.Condition)))
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		return b.String()
	case *ast.ForStmt:
		varName := g.escapeIdent(s.VarName)
		start := g.genExpr(s.Start)
		end := g.genExpr(s.End)
		step := "runtime.Integer(1)"
		if s.Step != nil {
			step = g.genExpr(s.Step)
		}
		g.anonCount++
		loopID := g.anonCount
		ctrlVar := fmt.Sprintf("_mrv_%s_ctrl_%d", varName, loopID)
		stepVar := fmt.Sprintf("_mrv_%s_step_%d", varName, loopID)
		endVar := fmt.Sprintf("_mrv_%s_end_%d", varName, loopID)
		b.WriteString(fmt.Sprintf("%svar %s runtime.Value = %s\n", indent, ctrlVar, start))
		b.WriteString(fmt.Sprintf("%svar %s runtime.Value = %s\n", indent, stepVar, step))
		b.WriteString(fmt.Sprintf("%svar %s runtime.Value = %s\n", indent, endVar, end))
		b.WriteString(fmt.Sprintf("%sfor {\n", indent))
		b.WriteString(fmt.Sprintf("%s\tif runtime.Less(%s, runtime.Number(0)) {\n", indent, stepVar))
		b.WriteString(fmt.Sprintf("%s\t\tif runtime.Less(%s, %s) { break }\n", indent, ctrlVar, endVar))
		b.WriteString(fmt.Sprintf("%s\t} else {\n", indent))
		b.WriteString(fmt.Sprintf("%s\t\tif runtime.Greater(%s, %s) { break }\n", indent, ctrlVar, endVar))
		b.WriteString(fmt.Sprintf("%s\t}\n", indent))
		b.WriteString(fmt.Sprintf("%s\t%s := %s; _ = %s\n", indent, varName, ctrlVar, varName))
		for _, st := range s.Body {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		b.WriteString(fmt.Sprintf("%s\t%s = runtime.Add(%s, %s)\n", indent, ctrlVar, ctrlVar, stepVar))
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		return b.String()
	case *ast.GenericForStmt:
		g.anonCount++
		iterVar := fmt.Sprintf("_mrv_iter_%d", g.anonCount)
		stateVar := fmt.Sprintf("_mrv_state_%d", g.anonCount)
		valsVar := fmt.Sprintf("_mrv_vals_%d", g.anonCount)
		b.WriteString(fmt.Sprintf("%s%s := %s\n", indent, iterVar, g.genExpr(s.Iterator)))
		b.WriteString(fmt.Sprintf("%s%s := runtime.StartIterator(%s)\n", indent, stateVar, iterVar))
		b.WriteString(fmt.Sprintf("%sfor {\n", indent))
		b.WriteString(fmt.Sprintf("%s\t%s := runtime.Next(%s)\n", indent, valsVar, stateVar))
		b.WriteString(fmt.Sprintf("%s\tif %s == nil { break }\n", indent, valsVar))
		idx := 0
		for _, name := range s.VarNames {
			useName := g.escapeIdent(name)
			b.WriteString(fmt.Sprintf("%s\t%s := runtime.GetIteratorValue(%s, %d); _ = %s\n", indent, useName, valsVar, idx, useName))
			idx++
		}
		for _, st := range s.Body {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		return b.String()
	}
	return ""
}

func (g *Generator) genTableLiteral(t *ast.TableLiteral) string {
	var b strings.Builder
	b.WriteString("func() runtime.Value {\n")
	b.WriteString("t := runtime.Table()\n")
	nextIdx := 1
	for i, entry := range t.Entries {
		if _, isVarArg := entry.Value.(*ast.VarArgExpr); isVarArg {
			b.WriteString("for _, _va := range _mrv_varargs {\n")
			b.WriteString("t.Arr = append(t.Arr, _va)\n")
			b.WriteString("}\n")
			continue
		}
		if call, ok := entry.Value.(*ast.CallExpr); ok {
			isLast := (i == len(t.Entries)-1)
			if isLast {
				g.anonCount++
				tmpVar := fmt.Sprintf("_mrv_tblcall_%d", g.anonCount)
				callCode := g.genExpr(call)
				b.WriteString(fmt.Sprintf("_mrv_%s := %s\n", tmpVar, callCode))
				b.WriteString(fmt.Sprintf("if _mv, ok := _mrv_%s.(*runtime.MultiVal); ok {\n", tmpVar))
				b.WriteString("for _, _mv_v := range _mv.Vals {\n")
				b.WriteString("t.Arr = append(t.Arr, _mv_v)\n")
				b.WriteString("}\n")
				b.WriteString("} else {\n")
				b.WriteString(fmt.Sprintf("t.Arr = append(t.Arr, _mrv_%s)\n", tmpVar))
				b.WriteString("}\n")
			} else {
				val := g.genExpr(entry.Value)
				b.WriteString(fmt.Sprintf("t.Arr = append(t.Arr, %s)\n", val))
			}
			continue
		}
		val := g.genExpr(entry.Value)
		if n, ok := entry.Key.(*ast.NumberLiteral); ok && n.IsInteger && n.IntVal == int64(nextIdx) {
			b.WriteString(fmt.Sprintf("t.Arr = append(t.Arr, %s)\n", val))
			nextIdx++
		} else if entry.Key != nil {
			key := g.genExpr(entry.Key)
			b.WriteString(fmt.Sprintf("runtime.TableSet(t, %s, %s)\n", key, val))
			if n, ok := entry.Key.(*ast.NumberLiteral); ok && n.IsInteger && n.IntVal >= int64(nextIdx) {
				nextIdx = int(n.IntVal) + 1
			}
		} else {
			b.WriteString(fmt.Sprintf("t.Arr = append(t.Arr, %s)\n", val))
		}
	}
	b.WriteString("return t\n")
	b.WriteString("}()")
	return b.String()
}

func isNumericKey(e ast.Expr) bool {
	n, ok := e.(*ast.NumberLiteral)
	if !ok {
		return false
	}
	return n.IsInteger && n.IntVal == int64(n.Value) && n.Value >= 1
}

func (g *Generator) genIndexExpr(e *ast.IndexExpr) string {
	return fmt.Sprintf("runtime.TableGet(%s, %s)", g.genExpr(e.Table), g.genExpr(e.Index))
}

func (g *Generator) genUnaryExpr(e *ast.UnaryExpr) string {
	right := g.genExpr(e.Right)
	switch e.Op {
	case "-":
		return fmt.Sprintf("runtime.Neg(%s)", right)
	case "not":
		return fmt.Sprintf("runtime.Bool(!runtime.IsTruthy(%s))", right)
	case "#":
		return fmt.Sprintf("runtime.Len(%s)", right)
	default:
		return right
	}
}

func (g *Generator) genBinaryExpr(e *ast.BinaryExpr) string {
	left := g.genExpr(e.Left)
	right := g.genExpr(e.Right)
	switch e.Op {
	case "+":
		return fmt.Sprintf("runtime.Add(%s, %s)", left, right)
	case "-":
		return fmt.Sprintf("runtime.Sub(%s, %s)", left, right)
	case "*":
		return fmt.Sprintf("runtime.Mul(%s, %s)", left, right)
	case "/":
		return fmt.Sprintf("runtime.Div(%s, %s)", left, right)
	case "%":
		return fmt.Sprintf("runtime.Mod(%s, %s)", left, right)
	case "^":
		return fmt.Sprintf("runtime.Pow(%s, %s)", left, right)
	case "//":
		return fmt.Sprintf("runtime.IDiv(%s, %s)", left, right)
	case "..":
		return fmt.Sprintf("runtime.Concat(%s, %s)", left, right)
	case "==":
		return fmt.Sprintf("runtime.Bool(runtime.Equals(%s, %s))", left, right)
	case "~=":
		return fmt.Sprintf("runtime.Bool(!runtime.Equals(%s, %s))", left, right)
	case "<":
		return fmt.Sprintf("runtime.Bool(runtime.Less(%s, %s))", left, right)
	case "<=":
		return fmt.Sprintf("runtime.Bool(runtime.LessEq(%s, %s))", left, right)
	case ">":
		return fmt.Sprintf("runtime.Bool(runtime.Greater(%s, %s))", left, right)
	case ">=":
		return fmt.Sprintf("runtime.Bool(runtime.GreaterEq(%s, %s))", left, right)
	case "and":
		g.anonCount++
		tmpVar := fmt.Sprintf("_mrv_and_%d", g.anonCount)
		return fmt.Sprintf("func() runtime.Value { %s := %s; if !runtime.IsTruthy(%s) { return %s }; return %s }()", tmpVar, left, tmpVar, tmpVar, right)
	case "or":
		g.anonCount++
		tmpVar := fmt.Sprintf("_mrv_or_%d", g.anonCount)
		return fmt.Sprintf("func() runtime.Value { %s := %s; if runtime.IsTruthy(%s) { return %s }; return %s }()", tmpVar, left, tmpVar, tmpVar, right)
	default:
		return "runtime.Nil"
	}
}

func (g *Generator) genCallExpr(e *ast.CallExpr) string {
	args := make([]string, len(e.Args))
	for i, arg := range e.Args {
		args[i] = g.genExpr(arg)
	}
	argsSlice := g.buildArgsSlice(e.Args, args)

	if ident, ok := e.Function.(*ast.Identifier); ok {
		if ident.Name == "pairs" || ident.Name == "ipairs" {
			if len(args) > 0 {
				fnName := "Pairs"
				if ident.Name == "ipairs" {
					fnName = "Ipairs"
				}
				return fmt.Sprintf("runtime.%s(%s)", fnName, args[0])
			}
			return "runtime.Nil"
		}
		if ident.Name == "print" {
			if len(args) > 0 {
				return fmt.Sprintf("runtime.BuiltinPrint(%s)", argsSlice)
			}
			return "runtime.BuiltinPrint(nil)"
		}
		if ident.Name == "tostring" {
			if len(args) > 0 {
				return fmt.Sprintf("runtime.BuiltinTostring(%s)", args[0])
			}
			return fmt.Sprintf("runtime.BuiltinTostring(runtime.Nil)")
		}
		if ident.Name == "tonumber" {
			if len(args) > 0 {
				return fmt.Sprintf("runtime.BuiltinTonumber(%s)", args[0])
			}
			return "runtime.Nil"
		}
		if ident.Name == "type" {
			if len(args) > 0 {
				return fmt.Sprintf("runtime.BuiltinType(%s)", args[0])
			}
			return fmt.Sprintf("runtime.BuiltinType(runtime.Nil)")
		}
		if ident.Name == "rawget" && len(args) >= 2 {
			return fmt.Sprintf("runtime.BuiltinRawget(%s, %s)", args[0], args[1])
		}
		if ident.Name == "rawset" && len(args) >= 3 {
			return fmt.Sprintf("runtime.BuiltinRawset(%s, %s, %s)", args[0], args[1], args[2])
		}
		if ident.Name == "select" {
			return fmt.Sprintf("runtime.BuiltinSelect([]runtime.Value{%s})", strings.Join(args, ", "))
		}
		if ident.Name == "error" {
			if len(args) > 0 {
				return fmt.Sprintf("runtime.BuiltinError(%s, 1)", args[0])
			}
			return "runtime.BuiltinError(runtime.Nil, 1)"
		}
		if ident.Name == "assert" {
			if len(args) >= 2 {
				return fmt.Sprintf("runtime.BuiltinAssert(%s, %s)", args[0], args[1])
			}
			if len(args) == 1 {
				return fmt.Sprintf("runtime.BuiltinAssert(%s, nil)", args[0])
			}
			return "runtime.Nil"
		}
		if ident.Name == "pcall" {
			if len(args) >= 1 {
				allArgs := "nil"
				if len(args) > 1 {
					allArgs = fmt.Sprintf("[]runtime.Value{%s}", strings.Join(args[1:], ", "))
				}
				return fmt.Sprintf("runtime.BuiltinPcallWithError(%s, %s)", args[0], allArgs)
			}
			return "runtime.Nil"
		}
		if ident.Name == "require" {
			if len(e.Args) == 1 {
				if sl, ok := e.Args[0].(*ast.StringLiteral); ok {
					reqPath := sl.Value
					if g.requireMap != nil {
						if canonical, ok := g.requireMap[reqPath]; ok {
							reqPath = canonical
						}
					}
					return fmt.Sprintf("runtime.RequireModule(%q)", reqPath)
				}
			}
			return fmt.Sprintf("runtime.CallValue(runtime.GetGlobal(%q), %s)", "require", argsSlice)
		}
		if ident.Name == "xpcall" {
			if len(args) >= 2 {
				allArgs := "nil"
				if len(args) > 2 {
					allArgs = fmt.Sprintf("[]runtime.Value{%s}", strings.Join(args[2:], ", "))
				}
				return fmt.Sprintf("runtime.BuiltinXpcallWithError(%s, %s, %s)", args[0], allArgs, args[1])
			}
			return "runtime.Nil"
		}
		if ident.Name == "setmetatable" {
			if len(args) >= 2 {
				return fmt.Sprintf("runtime.SetMetatable(%s, %s)", args[0], args[1])
			}
			return "runtime.Nil"
		}
		if ident.Name == "getmetatable" {
			if len(args) >= 1 {
				return fmt.Sprintf("runtime.GetMetatable(%s)", args[0])
			}
			return "runtime.Nil"
		}
		if ident.Name == "unpack" {
			return fmt.Sprintf("runtime.GetGlobal(\"unpack\").(*runtime.FuncVal).Fn(%s)", argsSlice)
		}
		if g.functions[ident.Name] {
			if len(e.Args) > 0 {
				lastExpr := e.Args[len(e.Args)-1]
				_, lastIsCall := lastExpr.(*ast.CallExpr)
				_, lastIsVarArg := lastExpr.(*ast.VarArgExpr)
				if lastIsCall || lastIsVarArg {
					paramCount := g.funcParams[ident.Name]
					paramRefs := make([]string, paramCount)
					for i := 0; i < paramCount; i++ {
						paramRefs[i] = fmt.Sprintf("_a[%d]", i)
					}
					return fmt.Sprintf("(func() runtime.Value { _a := %s; return %s%s(%s) })()", argsSlice, g.funcPrefix, ident.Name, strings.Join(paramRefs, ", "))
				}
			}
			return fmt.Sprintf("%s%s(%s)", g.funcPrefix, ident.Name, strings.Join(args, ", "))
		}
		if g.globals[ident.Name] {
			return fmt.Sprintf("runtime.CallValue(runtime.GetGlobal(%q), %s)", ident.Name, argsSlice)
		}
		return fmt.Sprintf("runtime.CallValue(%s, %s)", g.escapeIdent(ident.Name), argsSlice)
	}

	if e.Method && e.MethodObj != nil {
		obj := g.genExpr(e.MethodObj)
		if idx, ok := e.Function.(*ast.IndexExpr); ok {
			method := g.genExpr(idx.Index)
			return fmt.Sprintf("runtime.CallMethod(%s, %s, %s)", obj, method, argsSlice)
		}
	}

	if idx, ok := e.Function.(*ast.IndexExpr); ok {
		return fmt.Sprintf("runtime.CallFunc(%s, %s, %s)", g.genExpr(idx.Table), g.genExpr(idx.Index), argsSlice)
	}

	return fmt.Sprintf("runtime.CallValue(%s, %s)", g.genExpr(e.Function), argsSlice)
}

var goKeywords = map[string]bool{
	"break": true, "case": true, "chan": true, "const": true, "continue": true,
	"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
	"func": true, "go": true, "goto": true, "if": true, "import": true,
	"interface": true, "map": true, "package": true, "range": true, "return": true,
	"select": true, "struct": true, "switch": true, "type": true, "var": true,
	"any": true, "comparable": true, "complex64": true, "complex128": true,
	"error": true, "int": true, "int8": true, "int16": true, "int32": true,
	"int64": true, "uint": true, "uint8": true, "uint16": true, "uint32": true,
	"uint64": true, "uintptr": true, "string": true, "true": true, "false": true,
	"nil": true, "byte": true, "rune": true, "float32": true, "float64": true,
	"print": true, "println": true, "len": true, "cap": true, "new": true,
	"make": true, "append": true, "copy": true, "delete": true, "panic": true,
	"recover": true, "real": true, "imag": true, "close": true,
}

func (g *Generator) escapeIdent(name string) string {
	if name == "_" {
		return "_mrv_underscore"
	}
	if goKeywords[name] {
		return name + "_"
	}
	return name
}

func (g *Generator) genLoadstringWithGlobals(src string) (string, map[string]bool) {
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		return "", nil
	}
	sub := &Generator{
		anonCount:  g.anonCount,
		functions:  make(map[string]bool),
		funcParams: make(map[string]int),
		globals:    make(map[string]bool),
		funcPrefix: g.funcPrefix,
		sourceName: g.sourceName,
	}
	for _, stmt := range prog.Statements {
		if fn, ok := stmt.(*ast.FunctionDecl); ok {
			sub.functions[fn.Name] = true
			sub.funcParams[fn.Name] = len(fn.Params)
		}
	}
	sub.collectGlobals(prog.Statements)
	sub.collectExprGlobals(prog.Statements)
	for name := range ast.BuiltinLibraries {
		sub.globals[name] = true
	}
	for name := range ast.BuiltinFunctions {
		sub.globals[name] = true
	}
	sub.globals["next"] = true
	sub.globals["rawequal"] = true
	sub.globals["rawlen"] = true
	code := sub.genFunctionLiteral(&ast.FunctionLiteral{Body: prog.Statements})
	g.anonCount = sub.anonCount
	return code, sub.globals
}

func (g *Generator) collectExprGlobals(stmts []ast.Stmt) {
	declared := make(map[string]bool)
	for _, stmt := range stmts {
		if ld, ok := stmt.(*ast.LocalDecl); ok {
			for _, n := range ld.Names {
				declared[n] = true
			}
		}
		if fd, ok := stmt.(*ast.FunctionDecl); ok {
			declared[fd.Name] = true
		}
		if fl, ok := stmt.(*ast.ForStmt); ok {
			declared[fl.VarName] = true
		}
	}
	g.collectExprGlobalsInner(stmts, declared)
}

func (g *Generator) collectExprGlobalsInner(stmts []ast.Stmt, declared map[string]bool) {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.ExprStmt:
			g.collectExprFromExpr(s.Expr, declared)
		case *ast.LocalDecl:
			for _, val := range s.Values {
				g.collectExprFromExpr(val, declared)
			}
		case *ast.Assignment:
			for _, val := range s.Values {
				g.collectExprFromExpr(val, declared)
			}
			for _, t := range s.Targets {
				g.collectExprFromExpr(t, declared)
			}
		case *ast.IndexAssign:
			g.collectExprFromExpr(s.Table, declared)
			g.collectExprFromExpr(s.Index, declared)
			g.collectExprFromExpr(s.Value, declared)
		case *ast.IfStmt:
			g.collectExprFromExpr(s.Condition, declared)
			g.collectExprGlobalsInner(s.ThenBlock, declared)
			for _, ec := range s.ElsifChain {
				g.collectExprFromExpr(ec.Condition, declared)
				g.collectExprGlobalsInner(ec.Body, declared)
			}
			g.collectExprGlobalsInner(s.ElseBlock, declared)
		case *ast.WhileStmt:
			g.collectExprFromExpr(s.Condition, declared)
			g.collectExprGlobalsInner(s.Body, declared)
		case *ast.RepeatStmt:
			g.collectExprGlobalsInner(s.Body, declared)
			g.collectExprFromExpr(s.Condition, declared)
		case *ast.ForStmt:
			g.collectExprFromExpr(s.Start, declared)
			g.collectExprFromExpr(s.End, declared)
			if s.Step != nil {
				g.collectExprFromExpr(s.Step, declared)
			}
			g.collectExprGlobalsInner(s.Body, declared)
		case *ast.GenericForStmt:
			g.collectExprFromExpr(s.Iterator, declared)
			g.collectExprGlobalsInner(s.Body, declared)
		case *ast.ReturnStmt:
			for _, val := range s.Values {
				g.collectExprFromExpr(val, declared)
			}
		case *ast.DoBlock:
			g.collectExprGlobalsInner(s.Body, declared)
		}
	}
}

func (g *Generator) collectExprFromExpr(expr ast.Expr, declared map[string]bool) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.Identifier:
		if !declared[e.Name] && !g.functions[e.Name] {
			g.globals[e.Name] = true
		}
	case *ast.UnaryExpr:
		g.collectExprFromExpr(e.Right, declared)
	case *ast.BinaryExpr:
		g.collectExprFromExpr(e.Left, declared)
		g.collectExprFromExpr(e.Right, declared)
	case *ast.CallExpr:
		g.collectExprFromExpr(e.Function, declared)
		for _, arg := range e.Args {
			g.collectExprFromExpr(arg, declared)
		}
	case *ast.FunctionLiteral:
		funcDeclared := make(map[string]bool)
		for _, p := range e.Params {
			funcDeclared[p] = true
		}
		for k := range declared {
			funcDeclared[k] = true
		}
		g.collectExprGlobalsInner(e.Body, funcDeclared)
	case *ast.TableLiteral:
		for _, entry := range e.Entries {
			if entry.Key != nil {
				g.collectExprFromExpr(entry.Key, declared)
			}
			g.collectExprFromExpr(entry.Value, declared)
		}
	case *ast.IndexExpr:
		g.collectExprFromExpr(e.Table, declared)
		g.collectExprFromExpr(e.Index, declared)
	}
}
