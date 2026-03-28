/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package codegen

import (
	"fmt"
	"minireva/ast"
	"minireva/ir"
	"strings"
)

// IRGenerator produces Go source code from IR modules.
// It is the IR-based replacement for Generator, which operates on AST nodes.
type IRGenerator struct {
	output        strings.Builder
	indent        int
	anonCount     int
	functions     map[string]bool
	funcParams    map[string]int
	globals       map[string]bool
	scopes        []map[string]bool
	sourceName    string
	tailCallFunc  string
	tailCallNames []string
	funcPrefix    string
}

// NewIRGenerator creates an IR-based code generator.
func NewIRGenerator() *IRGenerator {
	return &IRGenerator{
		functions:  make(map[string]bool),
		funcParams: make(map[string]int),
		globals:    make(map[string]bool),
		funcPrefix: "mrv_",
	}
}

func (g *IRGenerator) SetSourceName(name string)   { g.sourceName = name }
func (g *IRGenerator) SetFuncPrefix(prefix string) { g.funcPrefix = prefix }

func (g *IRGenerator) resetScopes() {
	g.scopes = []map[string]bool{{}}
}

func (g *IRGenerator) pushScope() {
	g.scopes = append(g.scopes, make(map[string]bool))
}

func (g *IRGenerator) popScope() {
	if len(g.scopes) > 1 {
		g.scopes = g.scopes[:len(g.scopes)-1]
	}
}

func (g *IRGenerator) declareLocal(name string) {
	if len(g.scopes) == 0 {
		g.resetScopes()
	}
	g.scopes[len(g.scopes)-1][name] = true
}

func (g *IRGenerator) isLocalName(name string) bool {
	for i := len(g.scopes) - 1; i >= 0; i-- {
		if g.scopes[i][name] {
			return true
		}
	}
	return false
}

func (g *IRGenerator) shouldUseBuiltinCall(name string) bool {
	return !g.isLocalName(name) && !g.functions[name]
}

// GenerateProgram generates a complete Go program from a single IR module.
func (g *IRGenerator) GenerateProgram(mod *ir.Module, stripTopReturn bool) string {
	g.output.Reset()
	g.indent = 0
	g.anonCount = 0
	g.functions = make(map[string]bool)
	g.funcParams = make(map[string]int)
	g.resetScopes()

	for _, fn := range mod.Functions {
		g.functions[fn.Name] = true
		g.funcParams[fn.Name] = len(fn.Params)
	}

	g.collectGlobals(mod.Body)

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

	for _, stmt := range mod.Body {
		if stripTopReturn {
			if _, ok := stmt.(*ir.ReturnStmt); ok {
				continue
			}
		}
		g.genStmt(stmt)
	}

	g.indent--
	g.writeln("}")
	g.writeln("")

	for _, fn := range mod.Functions {
		g.genFunctionDecl(fn)
	}

	return g.output.String()
}

// GenerateModuleBody generates the body of a module function for multi-module builds.
func (g *IRGenerator) GenerateModuleBody(mod *ir.Module) string {
	g.output.Reset()
	g.indent = 0
	g.funcParams = make(map[string]int)
	g.functions = make(map[string]bool)
	g.resetScopes()
	for _, fn := range mod.Functions {
		g.funcParams[fn.Name] = len(fn.Params)
		g.functions[fn.Name] = true
	}

	for _, stmt := range mod.Body {
		if ret, ok := stmt.(*ir.ReturnStmt); ok {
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

// GenerateFunctions generates top-level function declarations for a module.
func (g *IRGenerator) GenerateFunctions(mod *ir.Module) string {
	g.output.Reset()
	g.indent = 0
	for _, fn := range mod.Functions {
		g.genFunctionDecl(fn)
	}
	return g.output.String()
}

// --- helpers ---

func (g *IRGenerator) writeln(s string) {
	for i := 0; i < g.indent; i++ {
		g.output.WriteString("    ")
	}
	g.output.WriteString(s)
	g.output.WriteString("\n")
}

func (g *IRGenerator) locationFile(span ir.SourceSpan) string {
	if span.File != "" {
		return span.File
	}
	return g.sourceName
}

func (g *IRGenerator) emitLocation(span ir.SourceSpan) {
	g.writeln(fmt.Sprintf("runtime.SetLocation(%q, %d, %d)", g.locationFile(span), span.Line, span.Column))
}

func (g *IRGenerator) locationCode(span ir.SourceSpan, indentLevel int) string {
	indent := strings.Repeat("    ", indentLevel)
	return fmt.Sprintf("%sruntime.SetLocation(%q, %d, %d)\n", indent, g.locationFile(span), span.Line, span.Column)
}

func (g *IRGenerator) escapeIdent(name string) string {
	if name == "_" {
		return "_mrv_underscore"
	}
	if goKeywords[name] {
		return name + "_"
	}
	return name
}

func (g *IRGenerator) genFuncRef(name string) string {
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

// --- statement generation ---

func (g *IRGenerator) genStmt(stmt ir.Stmt) {
	if fd, ok := stmt.(*ir.FuncDeclStmt); ok {
		g.writeln(fmt.Sprintf("// function %s declared", fd.Name))
		return
	}
	g.emitLocation(stmt.GetSpan())
	code := g.genStmtCode(stmt, g.indent)
	g.output.WriteString(code)
}

func (g *IRGenerator) genFunctionDecl(f *ir.Function) {
	savedScopes := g.scopes
	g.resetScopes()
	for _, p := range f.Params {
		g.declareLocal(p)
	}
	params := make([]string, len(f.Params))
	for i, p := range f.Params {
		params[i] = g.escapeIdent(p) + " runtime.Value"
	}
	if f.VarArg {
		params = append(params, "_mrv_varargs ...runtime.Value")
	}
	paramStr := strings.Join(params, ", ")

	hasTCO := detectIRTailCall(f.Name, f.Body)

	g.writeln(fmt.Sprintf("func %s%s(%s) runtime.Value {", g.funcPrefix, f.Name, paramStr))
	g.indent++
	g.writeln(fmt.Sprintf("runtime.PushStackFrame(%q, %q)", g.sourceName, f.Name))
	g.writeln("defer runtime.PopStackFrame()")
	g.writeln(fmt.Sprintf("runtime.SetLocation(%q, %d, %d)", g.sourceName, f.Span.Line, f.Span.Column))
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
	g.scopes = savedScopes
}

func detectIRTailCall(funcName string, body []ir.Stmt) bool {
	if len(body) == 0 {
		return false
	}
	return isIRTailCall(funcName, body[len(body)-1])
}

func isIRTailCall(funcName string, stmt ir.Stmt) bool {
	switch s := stmt.(type) {
	case *ir.ReturnStmt:
		if len(s.Values) == 1 {
			if call, ok := s.Values[0].(*ir.CallExpr); ok {
				if vr, ok := call.Function.(*ir.VarRef); ok {
					return vr.Name == funcName
				}
			}
		}
	case *ir.IfStmt:
		if len(s.ThenBlock) > 0 && isIRTailCall(funcName, s.ThenBlock[len(s.ThenBlock)-1]) {
			return true
		}
		for _, ec := range s.ElsifChain {
			if len(ec.Body) > 0 && isIRTailCall(funcName, ec.Body[len(ec.Body)-1]) {
				return true
			}
		}
		if len(s.ElseBlock) > 0 && isIRTailCall(funcName, s.ElseBlock[len(s.ElseBlock)-1]) {
			return true
		}
	}
	return false
}

func (g *IRGenerator) genStmtCode(stmt ir.Stmt, indentLevel int) string {
	var b strings.Builder
	indent := strings.Repeat("    ", indentLevel)

	switch s := stmt.(type) {
	case *ir.LocalDeclStmt:
		if len(s.Names) == 0 {
			return ""
		}
		predeclaredLocalFunc := false
		if len(s.Names) == 1 && len(s.Values) == 1 {
			if fn, ok := s.Values[0].(*ir.FunctionLiteral); ok && fn.Name == s.Names[0] {
				g.declareLocal(s.Names[0])
				predeclaredLocalFunc = true
			}
		}
		if len(s.Values) == 0 {
			for _, name := range s.Names {
				b.WriteString(fmt.Sprintf("%svar %s runtime.Value = runtime.Nil\n", indent, g.escapeIdent(name)))
				b.WriteString(fmt.Sprintf("%s_ = %s\n", indent, g.escapeIdent(name)))
				g.declareLocal(name)
			}
			return b.String()
		}
		if len(s.Names) == 1 && len(s.Values) == 1 {
			if predeclaredLocalFunc {
				name := g.escapeIdent(s.Names[0])
				b.WriteString(fmt.Sprintf("%svar %s runtime.Value = runtime.Nil\n", indent, name))
				b.WriteString(fmt.Sprintf("%s_ = %s\n", indent, name))
				b.WriteString(fmt.Sprintf("%s%s = %s\n", indent, name, g.genExpr(s.Values[0])))
				return b.String()
			}
			val := g.genExpr(s.Values[0])
			if isIRCallExpr(s.Values[0]) {
				val = fmt.Sprintf("runtime.FirstValue(%s)", val)
			}
			if _, ok := s.Values[0].(*ir.VarArgExpr); ok {
				val = fmt.Sprintf("runtime.FirstValue(%s)", val)
			}
			b.WriteString(fmt.Sprintf("%svar %s runtime.Value = %s\n", indent, g.escapeIdent(s.Names[0]), val))
			b.WriteString(fmt.Sprintf("%s_ = %s\n", indent, g.escapeIdent(s.Names[0])))
			g.declareLocal(s.Names[0])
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
			g.declareLocal(name)
		}
		return b.String()

	case *ir.AssignStmt:
		if len(s.Targets) == 0 || len(s.Values) == 0 {
			return ""
		}
		if len(s.Targets) == 1 && len(s.Values) == 1 {
			switch t := s.Targets[0].(type) {
			case *ir.VarRef:
				val := g.genExpr(s.Values[0])
				if isIRCallExpr(s.Values[0]) {
					val = fmt.Sprintf("runtime.FirstValue(%s)", val)
				}
				if _, ok := s.Values[0].(*ir.VarArgExpr); ok {
					val = fmt.Sprintf("runtime.FirstValue(%s)", val)
				}
				if g.isLocalName(t.Name) {
					b.WriteString(fmt.Sprintf("%s%s = %s\n", indent, g.escapeIdent(t.Name), val))
				} else {
					b.WriteString(fmt.Sprintf("%sruntime.SetGlobal(%q, %s)\n", indent, t.Name, val))
				}
			case *ir.IndexExpr:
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
			case *ir.VarRef:
				if g.isLocalName(t.Name) {
					b.WriteString(fmt.Sprintf("%s%s = runtime.Unpack(%s, %d)\n", indent, g.escapeIdent(t.Name), valsVar, i))
				} else {
					b.WriteString(fmt.Sprintf("%sruntime.SetGlobal(%q, runtime.Unpack(%s, %d))\n", indent, t.Name, valsVar, i))
				}
			case *ir.IndexExpr:
				b.WriteString(fmt.Sprintf("%sruntime.TableSet(%s, %s, runtime.Unpack(%s, %d))\n", indent, g.genExpr(t.Table), g.genExpr(t.Index), valsVar, i))
			}
		}
		return b.String()

	case *ir.ReturnStmt:
		if g.tailCallFunc != "" && len(s.Values) == 1 {
			if call, ok := s.Values[0].(*ir.CallExpr); ok {
				if vr, ok := call.Function.(*ir.VarRef); ok {
					if vr.Name == g.tailCallFunc {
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

	case *ir.ExprStmt:
		exprCode := g.genExpr(s.Expr)
		if !isIRCallExpr(s.Expr) {
			b.WriteString(fmt.Sprintf("%s_ = %s\n", indent, exprCode))
		} else {
			b.WriteString(fmt.Sprintf("%s%s\n", indent, exprCode))
		}
		return b.String()

	case *ir.BreakStmt:
		b.WriteString(fmt.Sprintf("%sbreak\n", indent))
		return b.String()

	case *ir.LabelStmt:
		b.WriteString(fmt.Sprintf("%s_mrv_label_%s:\n", indent, g.escapeIdent(s.Name)))
		return b.String()

	case *ir.GotoStmt:
		b.WriteString(fmt.Sprintf("%sgoto _mrv_label_%s\n", indent, g.escapeIdent(s.Label)))
		return b.String()

	case *ir.DoBlockStmt:
		b.WriteString(fmt.Sprintf("%s{\n", indent))
		g.pushScope()
		for _, st := range s.Body {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		g.popScope()
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		return b.String()

	case *ir.IndexAssignStmt:
		b.WriteString(fmt.Sprintf("%sruntime.TableSet(%s, %s, %s)\n", indent, g.genExpr(s.Table), g.genExpr(s.Index), g.genExpr(s.Value)))
		return b.String()

	case *ir.IfStmt:
		b.WriteString(fmt.Sprintf("%sif runtime.IsTruthy(%s) {\n", indent, g.genExpr(s.Condition)))
		g.pushScope()
		for _, st := range s.ThenBlock {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		g.popScope()
		for _, ec := range s.ElsifChain {
			b.WriteString(fmt.Sprintf("%s} else if runtime.IsTruthy(%s) {\n", indent, g.genExpr(ec.Condition)))
			g.pushScope()
			for _, st := range ec.Body {
				b.WriteString(g.genStmtCode(st, indentLevel+1))
			}
			g.popScope()
		}
		if len(s.ElseBlock) > 0 {
			b.WriteString(fmt.Sprintf("%s} else {\n", indent))
			g.pushScope()
			for _, st := range s.ElseBlock {
				b.WriteString(g.genStmtCode(st, indentLevel+1))
			}
			g.popScope()
		}
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		return b.String()

	case *ir.WhileStmt:
		b.WriteString(fmt.Sprintf("%sfor runtime.IsTruthy(%s) {\n", indent, g.genExpr(s.Condition)))
		g.pushScope()
		for _, st := range s.Body {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		g.popScope()
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		return b.String()

	case *ir.RepeatStmt:
		g.pushScope()
		b.WriteString(fmt.Sprintf("%sfor {\n", indent))
		for _, st := range s.Body {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		condition := g.genExpr(s.Condition)
		b.WriteString(fmt.Sprintf("%s\tif runtime.IsTruthy(%s) { break }\n", indent, condition))
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		g.popScope()
		return b.String()

	case *ir.ForStmt:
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
		g.pushScope()
		g.declareLocal(s.VarName)
		for _, st := range s.Body {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		g.popScope()
		b.WriteString(fmt.Sprintf("%s\t%s = runtime.Add(%s, %s)\n", indent, ctrlVar, ctrlVar, stepVar))
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		return b.String()

	case *ir.GenericForStmt:
		g.anonCount++
		iterVar := fmt.Sprintf("_mrv_iter_%d", g.anonCount)
		stateVar := fmt.Sprintf("_mrv_state_%d", g.anonCount)
		valsVar := fmt.Sprintf("_mrv_vals_%d", g.anonCount)
		b.WriteString(fmt.Sprintf("%s%s := %s\n", indent, iterVar, g.genExpr(s.Iterator)))
		b.WriteString(fmt.Sprintf("%s%s := runtime.StartIterator(%s)\n", indent, stateVar, iterVar))
		b.WriteString(fmt.Sprintf("%sfor {\n", indent))
		b.WriteString(fmt.Sprintf("%s\t%s := runtime.Next(%s)\n", indent, valsVar, stateVar))
		b.WriteString(fmt.Sprintf("%s\tif %s == nil { break }\n", indent, valsVar))
		g.pushScope()
		idx := 0
		for _, name := range s.VarNames {
			useName := g.escapeIdent(name)
			b.WriteString(fmt.Sprintf("%s\t%s := runtime.GetIteratorValue(%s, %d); _ = %s\n", indent, useName, valsVar, idx, useName))
			g.declareLocal(name)
			idx++
		}
		for _, st := range s.Body {
			b.WriteString(g.genStmtCode(st, indentLevel+1))
		}
		g.popScope()
		b.WriteString(fmt.Sprintf("%s}\n", indent))
		return b.String()
	}
	return ""
}

// --- expression generation ---

func (g *IRGenerator) genExpr(expr ir.Expr) string {
	switch e := expr.(type) {
	case *ir.NumberLiteral:
		if e.IsInteger {
			return fmt.Sprintf("runtime.Integer(%d)", e.IntValue)
		}
		return fmt.Sprintf("runtime.Number(%.17g)", e.FloatValue)
	case *ir.StringLiteral:
		return fmt.Sprintf("runtime.String(%q)", e.Value)
	case *ir.BoolLiteral:
		if e.Value {
			return "runtime.Bool(true)"
		}
		return "runtime.Bool(false)"
	case *ir.NilLiteral:
		return "runtime.Nil"
	case *ir.VarRef:
		if g.isLocalName(e.Name) {
			return g.escapeIdent(e.Name)
		}
		if g.functions[e.Name] {
			return g.genFuncRef(e.Name)
		}
		return fmt.Sprintf("runtime.GetGlobal(%q)", e.Name)
	case *ir.UnaryExpr:
		return g.genUnaryExpr(e)
	case *ir.BinaryExpr:
		return g.genBinaryExpr(e)
	case *ir.CallExpr:
		return g.genCallExpr(e)
	case *ir.RequireExpr:
		return fmt.Sprintf("runtime.RequireModule(%q)", e.CanonicalPath)
	case *ir.TableLiteral:
		return g.genTableLiteral(e)
	case *ir.IndexExpr:
		return fmt.Sprintf("runtime.TableGet(%s, %s)", g.genExpr(e.Table), g.genExpr(e.Index))
	case *ir.FunctionLiteral:
		return g.genFunctionLiteral(e)
	case *ir.VarArgExpr:
		return "&runtime.MultiVal{Vals: _mrv_varargs}"
	default:
		return "runtime.Nil"
	}
}

func (g *IRGenerator) genExprList(exprs []ir.Expr) string {
	parts := make([]string, len(exprs))
	for i, e := range exprs {
		parts[i] = g.genExpr(e)
	}
	return strings.Join(parts, ", ")
}

func (g *IRGenerator) buildArgsSlice(argExprs []ir.Expr, argCodes []string) string {
	if len(argExprs) == 0 {
		return "[]runtime.Value{}"
	}
	lastExpr := argExprs[len(argExprs)-1]
	_, lastIsCall := lastExpr.(*ir.CallExpr)
	_, lastIsVarArg := lastExpr.(*ir.VarArgExpr)
	if lastIsCall || lastIsVarArg {
		if len(argExprs) == 1 {
			return fmt.Sprintf("runtime.UnpackAll(%s)", argCodes[0])
		}
		return fmt.Sprintf("append([]runtime.Value{%s}, runtime.UnpackAll(%s)...)", strings.Join(argCodes[:len(argCodes)-1], ", "), argCodes[len(argCodes)-1])
	}
	return fmt.Sprintf("[]runtime.Value{%s}", strings.Join(argCodes, ", "))
}

func (g *IRGenerator) genUnaryExpr(e *ir.UnaryExpr) string {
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

func (g *IRGenerator) genBinaryExpr(e *ir.BinaryExpr) string {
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

func (g *IRGenerator) genCallExpr(e *ir.CallExpr) string {
	args := make([]string, len(e.Args))
	for i, arg := range e.Args {
		args[i] = g.genExpr(arg)
	}
	argsSlice := g.buildArgsSlice(e.Args, args)

	if vr, ok := e.Function.(*ir.VarRef); ok {
		if g.isLocalName(vr.Name) {
			return fmt.Sprintf("runtime.CallValue(%s, %s)", g.escapeIdent(vr.Name), argsSlice)
		}
		builtinCall := g.shouldUseBuiltinCall(vr.Name)
		if builtinCall && (vr.Name == "pairs" || vr.Name == "ipairs") {
			if len(args) > 0 {
				fnName := "Pairs"
				if vr.Name == "ipairs" {
					fnName = "Ipairs"
				}
				return fmt.Sprintf("runtime.%s(%s)", fnName, args[0])
			}
			return "runtime.Nil"
		}
		if builtinCall && vr.Name == "print" {
			if len(args) > 0 {
				return fmt.Sprintf("runtime.BuiltinPrint(%s)", argsSlice)
			}
			return "runtime.BuiltinPrint(nil)"
		}
		if builtinCall && vr.Name == "tostring" {
			if len(args) > 0 {
				return fmt.Sprintf("runtime.BuiltinTostring(%s)", args[0])
			}
			return fmt.Sprintf("runtime.BuiltinTostring(runtime.Nil)")
		}
		if builtinCall && vr.Name == "tonumber" {
			if len(args) > 0 {
				return fmt.Sprintf("runtime.BuiltinTonumber(%s)", args[0])
			}
			return "runtime.Nil"
		}
		if builtinCall && vr.Name == "type" {
			if len(args) > 0 {
				return fmt.Sprintf("runtime.BuiltinType(%s)", args[0])
			}
			return fmt.Sprintf("runtime.BuiltinType(runtime.Nil)")
		}
		if builtinCall && vr.Name == "rawget" && len(args) >= 2 {
			return fmt.Sprintf("runtime.BuiltinRawget(%s, %s)", args[0], args[1])
		}
		if builtinCall && vr.Name == "rawset" && len(args) >= 3 {
			return fmt.Sprintf("runtime.BuiltinRawset(%s, %s, %s)", args[0], args[1], args[2])
		}
		if builtinCall && vr.Name == "select" {
			return fmt.Sprintf("runtime.BuiltinSelect([]runtime.Value{%s})", strings.Join(args, ", "))
		}
		if builtinCall && vr.Name == "error" {
			if len(args) > 0 {
				return fmt.Sprintf("runtime.BuiltinError(%s, 1)", args[0])
			}
			return "runtime.BuiltinError(runtime.Nil, 1)"
		}
		if builtinCall && vr.Name == "assert" {
			if len(args) >= 2 {
				return fmt.Sprintf("runtime.BuiltinAssert(%s, %s)", args[0], args[1])
			}
			if len(args) == 1 {
				return fmt.Sprintf("runtime.BuiltinAssert(%s, nil)", args[0])
			}
			return "runtime.Nil"
		}
		if builtinCall && vr.Name == "pcall" {
			if len(args) >= 1 {
				allArgs := "nil"
				if len(args) > 1 {
					allArgs = fmt.Sprintf("[]runtime.Value{%s}", strings.Join(args[1:], ", "))
				}
				return fmt.Sprintf("runtime.BuiltinPcallWithError(%s, %s)", args[0], allArgs)
			}
			return "runtime.Nil"
		}
		if builtinCall && vr.Name == "require" {
			// Unresolved require (dynamic argument) — call through global
			return fmt.Sprintf("runtime.CallValue(runtime.GetGlobal(%q), %s)", "require", argsSlice)
		}
		if builtinCall && vr.Name == "xpcall" {
			if len(args) >= 2 {
				allArgs := "nil"
				if len(args) > 2 {
					allArgs = fmt.Sprintf("[]runtime.Value{%s}", strings.Join(args[2:], ", "))
				}
				return fmt.Sprintf("runtime.BuiltinXpcallWithError(%s, %s, %s)", args[0], allArgs, args[1])
			}
			return "runtime.Nil"
		}
		if builtinCall && vr.Name == "setmetatable" {
			if len(args) >= 2 {
				return fmt.Sprintf("runtime.SetMetatable(%s, %s)", args[0], args[1])
			}
			return "runtime.Nil"
		}
		if builtinCall && vr.Name == "getmetatable" {
			if len(args) >= 1 {
				return fmt.Sprintf("runtime.GetMetatable(%s)", args[0])
			}
			return "runtime.Nil"
		}
		if builtinCall && vr.Name == "unpack" {
			return fmt.Sprintf("runtime.GetGlobal(\"unpack\").(*runtime.FuncVal).Fn(%s)", argsSlice)
		}
		if g.functions[vr.Name] {
			if len(e.Args) > 0 {
				lastExpr := e.Args[len(e.Args)-1]
				_, lastIsCall := lastExpr.(*ir.CallExpr)
				_, lastIsVarArg := lastExpr.(*ir.VarArgExpr)
				if lastIsCall || lastIsVarArg {
					paramCount := g.funcParams[vr.Name]
					paramRefs := make([]string, paramCount)
					for i := 0; i < paramCount; i++ {
						paramRefs[i] = fmt.Sprintf("_a[%d]", i)
					}
					return fmt.Sprintf("(func() runtime.Value { _a := %s; return %s%s(%s) })()", argsSlice, g.funcPrefix, vr.Name, strings.Join(paramRefs, ", "))
				}
			}
			return fmt.Sprintf("%s%s(%s)", g.funcPrefix, vr.Name, strings.Join(args, ", "))
		}
		return fmt.Sprintf("runtime.CallValue(runtime.GetGlobal(%q), %s)", vr.Name, argsSlice)
	}

	if e.Method && e.MethodObj != nil {
		obj := g.genExpr(e.MethodObj)
		if idx, ok := e.Function.(*ir.IndexExpr); ok {
			method := g.genExpr(idx.Index)
			return fmt.Sprintf("runtime.CallMethod(%s, %s, %s)", obj, method, argsSlice)
		}
	}

	if idx, ok := e.Function.(*ir.IndexExpr); ok {
		return fmt.Sprintf("runtime.CallFunc(%s, %s, %s)", g.genExpr(idx.Table), g.genExpr(idx.Index), argsSlice)
	}

	return fmt.Sprintf("runtime.CallValue(%s, %s)", g.genExpr(e.Function), argsSlice)
}

func (g *IRGenerator) genFunctionLiteral(f *ir.FunctionLiteral) string {
	g.anonCount++
	anonName := fmt.Sprintf("<anon:%d>", g.anonCount)
	if f.Name != "" {
		anonName = f.Name
	}
	g.pushScope()
	defer g.popScope()
	for _, p := range f.Params {
		g.declareLocal(p)
	}

	var b strings.Builder
	b.WriteString("&runtime.FuncVal{Fn: func(_mrv_args []runtime.Value) runtime.Value {\n")
	b.WriteString(fmt.Sprintf("\truntime.PushStackFrame(%q, %q)\n", g.sourceName, anonName))
	b.WriteString("\tdefer runtime.PopStackFrame()\n")
	b.WriteString(fmt.Sprintf("\truntime.SetLocation(%q, %d, %d)\n", g.sourceName, f.Span.Line, f.Span.Column))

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
		b.WriteString(g.locationCode(stmt.GetSpan(), 1))
		lines := g.genStmtCode(stmt, 1)
		b.WriteString(lines)
	}

	if !irStmtAlwaysReturns(f.Body) {
		b.WriteString("\treturn runtime.Nil\n")
	}
	b.WriteString("}}")
	return b.String()
}

func irStmtAlwaysReturns(stmts []ir.Stmt) bool {
	if len(stmts) == 0 {
		return false
	}
	return irSingleStmtAlwaysReturns(stmts[len(stmts)-1])
}

func irSingleStmtAlwaysReturns(stmt ir.Stmt) bool {
	switch s := stmt.(type) {
	case *ir.ReturnStmt:
		return true
	case *ir.DoBlockStmt:
		return irStmtAlwaysReturns(s.Body)
	case *ir.IfStmt:
		if len(s.ThenBlock) == 0 || len(s.ElseBlock) == 0 {
			return false
		}
		if !irStmtAlwaysReturns(s.ThenBlock) || !irStmtAlwaysReturns(s.ElseBlock) {
			return false
		}
		for _, branch := range s.ElsifChain {
			if len(branch.Body) == 0 || !irStmtAlwaysReturns(branch.Body) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func (g *IRGenerator) genTableLiteral(t *ir.TableLiteral) string {
	var b strings.Builder
	b.WriteString("func() runtime.Value {\n")
	b.WriteString("t := runtime.Table()\n")
	nextIdx := 1
	for i, entry := range t.Entries {
		if _, isVarArg := entry.Value.(*ir.VarArgExpr); isVarArg {
			b.WriteString("for _, _va := range _mrv_varargs {\n")
			b.WriteString("t.Arr = append(t.Arr, _va)\n")
			b.WriteString("}\n")
			continue
		}
		if call, ok := entry.Value.(*ir.CallExpr); ok {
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
		if n, ok := entry.Key.(*ir.NumberLiteral); ok && n.IsInteger && n.IntValue == int64(nextIdx) {
			b.WriteString(fmt.Sprintf("t.Arr = append(t.Arr, %s)\n", val))
			nextIdx++
		} else if entry.Key != nil {
			key := g.genExpr(entry.Key)
			b.WriteString(fmt.Sprintf("runtime.TableSet(t, %s, %s)\n", key, val))
			if n, ok := entry.Key.(*ir.NumberLiteral); ok && n.IsInteger && n.IntValue >= int64(nextIdx) {
				nextIdx = int(n.IntValue) + 1
			}
		} else {
			b.WriteString(fmt.Sprintf("t.Arr = append(t.Arr, %s)\n", val))
		}
	}
	b.WriteString("return t\n")
	b.WriteString("}()")
	return b.String()
}

// --- global collection ---
// Since the IR lowerer does not fully resolve VarRef.Var, we replicate the
// same global detection logic as the AST codegen but operating on IR types.

func (g *IRGenerator) collectGlobals(stmts []ir.Stmt) {
	g.collectGlobalsInner(stmts, stmts)
}

func (g *IRGenerator) collectGlobalsInner(stmts []ir.Stmt, allSiblings []ir.Stmt) {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ir.AssignStmt:
			for _, t := range s.Targets {
				if vr, ok := t.(*ir.VarRef); ok {
					if !g.functions[vr.Name] && !g.isLocallyDeclared(allSiblings, vr.Name) {
						g.globals[vr.Name] = true
					}
				}
			}
		case *ir.IfStmt:
			g.collectGlobalsInner(s.ThenBlock, allSiblings)
			for _, ec := range s.ElsifChain {
				g.collectGlobalsInner(ec.Body, allSiblings)
			}
			g.collectGlobalsInner(s.ElseBlock, allSiblings)
		case *ir.WhileStmt:
			g.collectGlobalsInner(s.Body, allSiblings)
		case *ir.RepeatStmt:
			g.collectGlobalsInner(s.Body, allSiblings)
		case *ir.ForStmt:
			g.collectGlobalsInner(s.Body, allSiblings)
		case *ir.GenericForStmt:
			g.collectGlobalsInner(s.Body, allSiblings)
		case *ir.DoBlockStmt:
			g.collectGlobalsInner(s.Body, allSiblings)
		}
	}
}

func (g *IRGenerator) isLocallyDeclared(stmts []ir.Stmt, name string) bool {
	for _, stmt := range stmts {
		if ld, ok := stmt.(*ir.LocalDeclStmt); ok {
			for _, n := range ld.Names {
				if n == name {
					return true
				}
			}
		}
	}
	return false
}

func (g *IRGenerator) collectExprGlobals(stmts []ir.Stmt) {
	declared := make(map[string]bool)
	for _, stmt := range stmts {
		if ld, ok := stmt.(*ir.LocalDeclStmt); ok {
			for _, n := range ld.Names {
				declared[n] = true
			}
		}
		if fd, ok := stmt.(*ir.FuncDeclStmt); ok {
			declared[fd.Name] = true
		}
		if fl, ok := stmt.(*ir.ForStmt); ok {
			declared[fl.VarName] = true
		}
	}
	g.collectExprGlobalsInner(stmts, declared)
}

func (g *IRGenerator) collectExprGlobalsInner(stmts []ir.Stmt, declared map[string]bool) {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ir.ExprStmt:
			g.collectExprFromExpr(s.Expr, declared)
		case *ir.LocalDeclStmt:
			for _, val := range s.Values {
				g.collectExprFromExpr(val, declared)
			}
		case *ir.AssignStmt:
			for _, val := range s.Values {
				g.collectExprFromExpr(val, declared)
			}
			for _, t := range s.Targets {
				g.collectExprFromExpr(t, declared)
			}
		case *ir.IndexAssignStmt:
			g.collectExprFromExpr(s.Table, declared)
			g.collectExprFromExpr(s.Index, declared)
			g.collectExprFromExpr(s.Value, declared)
		case *ir.IfStmt:
			g.collectExprFromExpr(s.Condition, declared)
			g.collectExprGlobalsInner(s.ThenBlock, declared)
			for _, ec := range s.ElsifChain {
				g.collectExprFromExpr(ec.Condition, declared)
				g.collectExprGlobalsInner(ec.Body, declared)
			}
			g.collectExprGlobalsInner(s.ElseBlock, declared)
		case *ir.WhileStmt:
			g.collectExprFromExpr(s.Condition, declared)
			g.collectExprGlobalsInner(s.Body, declared)
		case *ir.RepeatStmt:
			g.collectExprGlobalsInner(s.Body, declared)
			g.collectExprFromExpr(s.Condition, declared)
		case *ir.ForStmt:
			g.collectExprFromExpr(s.Start, declared)
			g.collectExprFromExpr(s.End, declared)
			if s.Step != nil {
				g.collectExprFromExpr(s.Step, declared)
			}
			g.collectExprGlobalsInner(s.Body, declared)
		case *ir.GenericForStmt:
			g.collectExprFromExpr(s.Iterator, declared)
			g.collectExprGlobalsInner(s.Body, declared)
		case *ir.ReturnStmt:
			for _, val := range s.Values {
				g.collectExprFromExpr(val, declared)
			}
		case *ir.DoBlockStmt:
			g.collectExprGlobalsInner(s.Body, declared)
		}
	}
}

func (g *IRGenerator) collectExprFromExpr(expr ir.Expr, declared map[string]bool) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ir.VarRef:
		if !declared[e.Name] && !g.functions[e.Name] {
			g.globals[e.Name] = true
		}
	case *ir.UnaryExpr:
		g.collectExprFromExpr(e.Right, declared)
	case *ir.BinaryExpr:
		g.collectExprFromExpr(e.Left, declared)
		g.collectExprFromExpr(e.Right, declared)
	case *ir.CallExpr:
		g.collectExprFromExpr(e.Function, declared)
		for _, arg := range e.Args {
			g.collectExprFromExpr(arg, declared)
		}
	case *ir.FunctionLiteral:
		funcDeclared := make(map[string]bool)
		for _, p := range e.Params {
			funcDeclared[p] = true
		}
		for k := range declared {
			funcDeclared[k] = true
		}
		g.collectExprGlobalsInner(e.Body, funcDeclared)
	case *ir.TableLiteral:
		for _, entry := range e.Entries {
			if entry.Key != nil {
				g.collectExprFromExpr(entry.Key, declared)
			}
			g.collectExprFromExpr(entry.Value, declared)
		}
	case *ir.IndexExpr:
		g.collectExprFromExpr(e.Table, declared)
		g.collectExprFromExpr(e.Index, declared)
	}
}

// isIRCallExpr returns true if the expression is a call (CallExpr or RequireExpr).
func isIRCallExpr(e ir.Expr) bool {
	switch e.(type) {
	case *ir.CallExpr:
		return true
	case *ir.RequireExpr:
		return true
	}
	return false
}
