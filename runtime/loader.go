/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"minireva/ir"
	"minireva/lexer"
	"minireva/parser"
	"minireva/semantic"
)

var moduleMu sync.Mutex
var moduleCache = make(map[string]Value)
var moduleLoaders = make(map[string]func() Value)
var moduleLoading = make(map[string]bool)

func resetModuleState() {
	moduleMu.Lock()
	moduleCache = make(map[string]Value)
	moduleLoading = make(map[string]bool)
	moduleMu.Unlock()
}

func RegisterModuleLoader(path string, loader func() Value) {
	moduleMu.Lock()
	moduleLoaders[filepath.Clean(path)] = loader
	moduleMu.Unlock()
}

func RequireModule(path string) Value {
	canonical := filepath.Clean(path)

	moduleMu.Lock()
	if v, ok := moduleCache[canonical]; ok {
		moduleMu.Unlock()
		return v
	}
	if moduleLoading[canonical] {
		moduleMu.Unlock()
		return BuiltinError(String(fmt.Sprintf("cyclic import detected: %s", canonical)), 1)
	}
	loader := moduleLoaders[canonical]
	moduleLoading[canonical] = true
	moduleMu.Unlock()

	var result Value
	func() {
		defer func() {
			moduleMu.Lock()
			delete(moduleLoading, canonical)
			if r := recover(); r != nil {
				moduleMu.Unlock()
				panic(r)
			}
			moduleCache[canonical] = result
			moduleMu.Unlock()
		}()

		if loader != nil {
			result = loader()
			return
		}

		data, err := os.ReadFile(canonical)
		if err != nil {
			result = BuiltinError(String(fmt.Sprintf("failed to read module %s: %v", canonical, err)), 1)
			return
		}

		chunk, err := compileChunk(string(data), canonical)
		if err != nil {
			result = BuiltinError(String(err.Error()), 1)
			return
		}

		result = CallValue(chunk, []Value{})
	}()

	return result
}

func callerSourceFile() string {
	stack := snapshotStack()
	if n := len(stack); n > 0 && stack[n-1].File != "" {
		return stack[n-1].File
	}
	return SourceFile
}

func resolveRuntimeModulePath(importerFile, modPath string) (string, error) {
	if !strings.HasSuffix(modPath, ".mrv") {
		modPath += ".mrv"
	}
	if filepath.IsAbs(modPath) {
		return filepath.Clean(modPath), nil
	}
	baseDir := "."
	if importerFile != "" {
		baseDir = filepath.Dir(importerFile)
	}
	abs, err := filepath.Abs(filepath.Join(baseDir, modPath))
	if err != nil {
		return "", fmt.Errorf("failed to resolve module path %q: %w", modPath, err)
	}
	return filepath.Clean(abs), nil
}

func compileChunk(src, sourceName string) (Value, error) {
	if sourceName == "" {
		sourceName = "<dynamic>"
	}
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if errs := p.Errors(); len(errs) > 0 {
		return nil, fmt.Errorf("parse error: %s", errs[0])
	}

	a := semantic.NewAnalyzerWithMode(semantic.ModeCompat)
	if errs := a.Analyze(prog); len(errs) > 0 {
		filtered := make([]semantic.Error, 0, len(errs))
		for _, err := range errs {
			if strings.HasPrefix(err.Msg, "undefined variable: ") || strings.HasPrefix(err.Msg, "undefined function: ") {
				continue
			}
			filtered = append(filtered, err)
		}
		if len(filtered) == 0 {
			goto buildChunk
		}
		err := filtered[0]
		if err.Line > 0 {
			return nil, fmt.Errorf("%s:%d: error: %s", sourceName, err.Line, err.Msg)
		}
		return nil, fmt.Errorf("error: %s", err.Msg)
	}

buildChunk:
	mod := ir.Lower(prog, sourceName, nil)
	interp := &chunkInterpreter{sourceName: sourceName}
	chunk := &ir.FunctionLiteral{
		Body: mod.Body,
		Span: ir.SourceSpan{File: sourceName, Line: 1},
	}
	return interp.makeFunction(chunk, nil), nil
}

type cell struct {
	value Value
}

type evalEnv struct {
	parent  *evalEnv
	vars    map[string]*cell
	varargs []Value
}

func newEvalEnv(parent *evalEnv) *evalEnv {
	return &evalEnv{
		parent: parent,
		vars:   make(map[string]*cell),
	}
}

func (e *evalEnv) declare(name string, value Value) *cell {
	c := &cell{value: value}
	e.vars[name] = c
	return c
}

func (e *evalEnv) declareCell(name string, c *cell) {
	e.vars[name] = c
}

func (e *evalEnv) lookup(name string) (*cell, bool) {
	for cur := e; cur != nil; cur = cur.parent {
		if c, ok := cur.vars[name]; ok {
			return c, true
		}
	}
	return nil, false
}

type flowKind int

const (
	flowNone flowKind = iota
	flowReturn
	flowBreak
	flowGoto
)

type flow struct {
	kind  flowKind
	value Value
	label string
}

type chunkInterpreter struct {
	sourceName string
}

func (i *chunkInterpreter) makeFunction(fn *ir.FunctionLiteral, closure *evalEnv) Value {
	name := fn.Name
	if name == "" {
		name = "<anon>"
	}

	return &FuncVal{Fn: func(args []Value) Value {
		env := newEvalEnv(closure)
		for idx, param := range fn.Params {
			value := Value(Nil)
			if idx < len(args) {
				value = args[idx]
			}
			env.declare(param, value)
		}
		if fn.VarArg && len(args) > len(fn.Params) {
			env.varargs = append([]Value(nil), args[len(fn.Params):]...)
		}

		PushStackFrame(i.sourceName, name)
		defer PopStackFrame()
		SetLocation(i.sourceName, fn.Span.Line, fn.Span.Column)

		result := i.execBlock(fn.Body, env)
		switch result.kind {
		case flowReturn:
			return result.value
		case flowGoto:
			return BuiltinError(String(fmt.Sprintf("no visible label '%s' for goto", result.label)), 1)
		default:
			return Nil
		}
	}}
}

func (i *chunkInterpreter) execBlock(stmts []ir.Stmt, env *evalEnv) flow {
	labels := make(map[string]int)
	localNames := make([][]string, len(stmts))
	for idx, stmt := range stmts {
		if label, ok := stmt.(*ir.LabelStmt); ok {
			labels[label.Name] = idx
		}
		if decl, ok := stmt.(*ir.LocalDeclStmt); ok {
			localNames[idx] = append(localNames[idx], decl.Names...)
		}
	}

	rewindLocals := func(target int) {
		for idx := target; idx < len(localNames); idx++ {
			for _, name := range localNames[idx] {
				delete(env.vars, name)
			}
		}
	}

	for pc := 0; pc < len(stmts); {
		stmt := stmts[pc]
		SetLocation(i.sourceName, stmt.GetSpan().Line, stmt.GetSpan().Column)

		result := i.execStmt(stmt, env)
		if result.kind == flowGoto {
			if target, ok := labels[result.label]; ok {
				rewindLocals(target)
				pc = target
				continue
			}
			return result
		}
		if result.kind != flowNone {
			return result
		}
		pc++
	}

	return flow{}
}

func (i *chunkInterpreter) execStmt(stmt ir.Stmt, env *evalEnv) flow {
	switch s := stmt.(type) {
	case *ir.LocalDeclStmt:
		if len(s.Names) == 1 && len(s.Values) == 1 {
			if fn, ok := s.Values[0].(*ir.FunctionLiteral); ok && fn.Name == s.Names[0] {
				c := env.declare(s.Names[0], Nil)
				c.value = i.evalExpr(fn, env)
				return flow{}
			}
		}
		values := i.evalExpandedValues(s.Values, env)
		for idx, name := range s.Names {
			value := Value(Nil)
			if idx < len(values) {
				value = values[idx]
			}
			env.declare(name, value)
		}
		return flow{}

	case *ir.AssignStmt:
		values := i.evalExpandedValues(s.Values, env)
		for idx, target := range s.Targets {
			value := Value(Nil)
			if idx < len(values) {
				value = values[idx]
			}
			switch t := target.(type) {
			case *ir.VarRef:
				if c, ok := env.lookup(t.Name); ok {
					c.value = value
				} else {
					SetGlobal(t.Name, value)
				}
			case *ir.IndexExpr:
				TableSet(i.evalExpr(t.Table, env), i.evalExpr(t.Index, env), value)
			}
		}
		return flow{}

	case *ir.IndexAssignStmt:
		TableSet(i.evalExpr(s.Table, env), i.evalExpr(s.Index, env), i.evalExpr(s.Value, env))
		return flow{}

	case *ir.IfStmt:
		if IsTruthy(i.evalExpr(s.Condition, env)) {
			return i.execBlock(s.ThenBlock, newEvalEnv(env))
		}
		for _, branch := range s.ElsifChain {
			if IsTruthy(i.evalExpr(branch.Condition, env)) {
				return i.execBlock(branch.Body, newEvalEnv(env))
			}
		}
		if len(s.ElseBlock) > 0 {
			return i.execBlock(s.ElseBlock, newEvalEnv(env))
		}
		return flow{}

	case *ir.WhileStmt:
		for IsTruthy(i.evalExpr(s.Condition, env)) {
			result := i.execBlock(s.Body, newEvalEnv(env))
			switch result.kind {
			case flowNone:
			case flowBreak:
				return flow{}
			default:
				return result
			}
		}
		return flow{}

	case *ir.RepeatStmt:
		for {
			loopEnv := newEvalEnv(env)
			result := i.execBlock(s.Body, loopEnv)
			switch result.kind {
			case flowNone:
			case flowBreak:
				return flow{}
			default:
				return result
			}
			if IsTruthy(i.evalExpr(s.Condition, loopEnv)) {
				return flow{}
			}
		}

	case *ir.ForStmt:
		ctrl := i.evalSingleValue(s.Start, env)
		end := i.evalSingleValue(s.End, env)
		step := Value(Integer(1))
		if s.Step != nil {
			step = i.evalSingleValue(s.Step, env)
		}
		for {
			if Less(step, Number(0)) {
				if Less(ctrl, end) {
					return flow{}
				}
			} else if Greater(ctrl, end) {
				return flow{}
			}

			loopEnv := newEvalEnv(env)
			loopEnv.declare(s.VarName, ctrl)
			result := i.execBlock(s.Body, loopEnv)
			switch result.kind {
			case flowNone:
			case flowBreak:
				return flow{}
			default:
				return result
			}
			ctrl = Add(ctrl, step)
		}

	case *ir.GenericForStmt:
		state := StartIterator(i.evalExpr(s.Iterator, env))
		for {
			values := Next(state)
			if values == nil {
				return flow{}
			}

			loopEnv := newEvalEnv(env)
			for idx, name := range s.VarNames {
				loopEnv.declare(name, GetIteratorValue(values, idx))
			}

			result := i.execBlock(s.Body, loopEnv)
			switch result.kind {
			case flowNone:
			case flowBreak:
				return flow{}
			default:
				return result
			}
		}

	case *ir.ReturnStmt:
		switch len(s.Values) {
		case 0:
			return flow{kind: flowReturn, value: Nil}
		case 1:
			return flow{kind: flowReturn, value: i.evalExpr(s.Values[0], env)}
		default:
			return flow{kind: flowReturn, value: Pack(i.evalExpandedValues(s.Values, env)...)}
		}

	case *ir.ExprStmt:
		_ = i.evalExpr(s.Expr, env)
		return flow{}

	case *ir.DoBlockStmt:
		return i.execBlock(s.Body, newEvalEnv(env))

	case *ir.BreakStmt:
		return flow{kind: flowBreak}

	case *ir.LabelStmt:
		return flow{}

	case *ir.GotoStmt:
		return flow{kind: flowGoto, label: s.Label}

	default:
		return flow{}
	}
}

func (i *chunkInterpreter) evalExpandedValues(exprs []ir.Expr, env *evalEnv) []Value {
	if len(exprs) == 0 {
		return nil
	}
	values := make([]Value, 0, len(exprs)+2)
	for idx, expr := range exprs {
		value := i.evalExpr(expr, env)
		if idx == len(exprs)-1 {
			values = append(values, UnpackAll(value)...)
		} else {
			values = append(values, FirstValue(value))
		}
	}
	return values
}

func (i *chunkInterpreter) buildArgs(exprs []ir.Expr, env *evalEnv) []Value {
	if len(exprs) == 0 {
		return nil
	}
	args := make([]Value, 0, len(exprs)+2)
	for idx, expr := range exprs {
		value := i.evalExpr(expr, env)
		if idx == len(exprs)-1 {
			args = append(args, UnpackAll(value)...)
		} else {
			args = append(args, FirstValue(value))
		}
	}
	return args
}

func (i *chunkInterpreter) evalSingleValue(expr ir.Expr, env *evalEnv) Value {
	return FirstValue(i.evalExpr(expr, env))
}

func (i *chunkInterpreter) evalExpr(expr ir.Expr, env *evalEnv) Value {
	switch e := expr.(type) {
	case *ir.NumberLiteral:
		if e.IsInteger {
			return Integer(e.IntValue)
		}
		return Number(e.FloatValue)

	case *ir.StringLiteral:
		return String(e.Value)

	case *ir.BoolLiteral:
		return Bool(e.Value)

	case *ir.NilLiteral:
		return Nil

	case *ir.VarRef:
		if c, ok := env.lookup(e.Name); ok {
			return c.value
		}
		return GetGlobal(e.Name)

	case *ir.UnaryExpr:
		right := i.evalExpr(e.Right, env)
		switch e.Op {
		case "-":
			return Neg(right)
		case "not":
			return Bool(!IsTruthy(right))
		case "#":
			return Len(right)
		default:
			return right
		}

	case *ir.BinaryExpr:
		switch e.Op {
		case "and":
			left := i.evalExpr(e.Left, env)
			if !IsTruthy(left) {
				return left
			}
			return i.evalExpr(e.Right, env)
		case "or":
			left := i.evalExpr(e.Left, env)
			if IsTruthy(left) {
				return left
			}
			return i.evalExpr(e.Right, env)
		}

		left := i.evalExpr(e.Left, env)
		right := i.evalExpr(e.Right, env)
		switch e.Op {
		case "+":
			return Add(left, right)
		case "-":
			return Sub(left, right)
		case "*":
			return Mul(left, right)
		case "/":
			return Div(left, right)
		case "%":
			return Mod(left, right)
		case "^":
			return Pow(left, right)
		case "//":
			return IDiv(left, right)
		case "..":
			return Concat(left, right)
		case "==":
			return Bool(Equals(left, right))
		case "~=":
			return Bool(!Equals(left, right))
		case "<":
			return Bool(Less(left, right))
		case "<=":
			return Bool(LessEq(left, right))
		case ">":
			return Bool(Greater(left, right))
		case ">=":
			return Bool(GreaterEq(left, right))
		default:
			return Nil
		}

	case *ir.CallExpr:
		args := i.buildArgs(e.Args, env)
		if e.Method && e.MethodObj != nil {
			if idx, ok := e.Function.(*ir.IndexExpr); ok {
				return CallMethod(i.evalExpr(e.MethodObj, env), i.evalExpr(idx.Index, env), args)
			}
		}
		if idx, ok := e.Function.(*ir.IndexExpr); ok {
			return CallFunc(i.evalExpr(idx.Table, env), i.evalExpr(idx.Index, env), args)
		}
		return CallValue(i.evalExpr(e.Function, env), args)

	case *ir.RequireExpr:
		path := e.CanonicalPath
		if !filepath.IsAbs(path) {
			resolved, err := resolveRuntimeModulePath(i.sourceName, path)
			if err != nil {
				return BuiltinError(String(err.Error()), 1)
			}
			path = resolved
		}
		return RequireModule(path)

	case *ir.FunctionLiteral:
		return i.makeFunction(e, env)

	case *ir.TableLiteral:
		tbl := Table()
		nextIdx := 1
		for idx, entry := range e.Entries {
			if _, ok := entry.Value.(*ir.VarArgExpr); ok {
				for _, value := range env.varargs {
					tbl.Arr = append(tbl.Arr, value)
				}
				continue
			}

			keyIsSequential := false
			if n, ok := entry.Key.(*ir.NumberLiteral); ok && n.IsInteger && int(n.IntValue) == nextIdx {
				keyIsSequential = true
			}

			if keyIsSequential {
				if call, ok := entry.Value.(*ir.CallExpr); ok && idx == len(e.Entries)-1 {
					for _, value := range UnpackAll(i.evalExpr(call, env)) {
						tbl.Arr = append(tbl.Arr, value)
					}
				} else {
					tbl.Arr = append(tbl.Arr, FirstValue(i.evalExpr(entry.Value, env)))
				}
				nextIdx++
				continue
			}

			if entry.Key != nil {
				TableSet(tbl, i.evalExpr(entry.Key, env), FirstValue(i.evalExpr(entry.Value, env)))
				if n, ok := entry.Key.(*ir.NumberLiteral); ok && n.IsInteger && int(n.IntValue) >= nextIdx {
					nextIdx = int(n.IntValue) + 1
				}
				continue
			}

			tbl.Arr = append(tbl.Arr, FirstValue(i.evalExpr(entry.Value, env)))
		}
		return tbl

	case *ir.IndexExpr:
		return TableGet(i.evalExpr(e.Table, env), i.evalExpr(e.Index, env))

	case *ir.VarArgExpr:
		return &MultiVal{Vals: append([]Value(nil), env.varargs...)}

	default:
		return Nil
	}
}
