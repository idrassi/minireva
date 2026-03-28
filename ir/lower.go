/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package ir

import (
	"minireva/ast"
)

// Lower transforms an AST program into IR for a single module.
// The file parameter is the canonical absolute path of the source file.
// The requireMap maps raw require strings to canonical absolute paths.
func Lower(prog *ast.Program, file string, requireMap map[string]string) *Module {
	l := &lowerer{
		file:       file,
		requireMap: requireMap,
	}

	mod := &Module{
		Path:     file,
		Requires: requireMap,
		Span:     SourceSpan{File: file, Line: 1},
	}

	// Lower body statements
	for _, stmt := range prog.Statements {
		if fn, ok := stmt.(*ast.FunctionDecl); ok {
			mod.Body = append(mod.Body, l.lowerTopLevelFuncDecl(fn))
			continue
		}
		mod.Body = append(mod.Body, l.lowerStmt(stmt))
	}

	return mod
}

// LowerProgram lowers a complete multi-module program.
func LowerProgram(modules []ModuleInput) *Program {
	prog := &Program{}
	for _, m := range modules {
		prog.Modules = append(prog.Modules, Lower(m.Prog, m.Path, m.RequireMap))
	}
	return prog
}

// ModuleInput provides the inputs needed to lower a single module.
type ModuleInput struct {
	Path       string
	Prog       *ast.Program
	RequireMap map[string]string
}

type lowerer struct {
	file       string
	requireMap map[string]string
}

func (l *lowerer) span(line int) SourceSpan {
	return SourceSpan{File: l.file, Line: line}
}

func (l *lowerer) lowerTopLevelFuncDecl(fn *ast.FunctionDecl) Stmt {
	return &AssignStmt{
		Targets: []Expr{&VarRef{
			Name: fn.Name,
			Var:  &VarInfo{Name: fn.Name, Kind: VarGlobal},
			Span: l.span(fn.Line),
		}},
		Values: []Expr{&FunctionLiteral{
			Name:   fn.Name,
			Params: fn.Params,
			VarArg: fn.VarArg,
			Body:   l.lowerBody(fn.Body),
			Span:   l.span(fn.Line),
		}},
		Span: l.span(fn.Line),
	}
}

func (l *lowerer) lowerStmt(stmt ast.Stmt) Stmt {
	switch s := stmt.(type) {
	case *ast.LocalDecl:
		ld := &LocalDeclStmt{
			Names: s.Names,
			Span:  l.span(s.Line),
		}
		for _, name := range s.Names {
			ld.Vars = append(ld.Vars, &VarInfo{Name: name, Kind: VarLocal})
		}
		for _, val := range s.Values {
			ld.Values = append(ld.Values, l.lowerExpr(val))
		}
		return ld

	case *ast.Assignment:
		as := &AssignStmt{Span: l.span(s.Line)}
		for _, t := range s.Targets {
			as.Targets = append(as.Targets, l.lowerExpr(t))
		}
		for _, v := range s.Values {
			as.Values = append(as.Values, l.lowerExpr(v))
		}
		return as

	case *ast.IndexAssign:
		return &IndexAssignStmt{
			Table: l.lowerExpr(s.Table),
			Index: l.lowerExpr(s.Index),
			Value: l.lowerExpr(s.Value),
			Span:  l.span(s.Line),
		}

	case *ast.IfStmt:
		is := &IfStmt{
			Condition: l.lowerExpr(s.Condition),
			Span:      l.span(s.Line),
		}
		for _, st := range s.ThenBlock {
			is.ThenBlock = append(is.ThenBlock, l.lowerStmt(st))
		}
		for _, ec := range s.ElsifChain {
			branch := ElsifBranch{
				Condition: l.lowerExpr(ec.Condition),
				Span:      l.span(ec.Line),
			}
			for _, st := range ec.Body {
				branch.Body = append(branch.Body, l.lowerStmt(st))
			}
			is.ElsifChain = append(is.ElsifChain, branch)
		}
		for _, st := range s.ElseBlock {
			is.ElseBlock = append(is.ElseBlock, l.lowerStmt(st))
		}
		return is

	case *ast.WhileStmt:
		ws := &WhileStmt{
			Condition: l.lowerExpr(s.Condition),
			Span:      l.span(s.Line),
		}
		for _, st := range s.Body {
			ws.Body = append(ws.Body, l.lowerStmt(st))
		}
		return ws

	case *ast.RepeatStmt:
		rs := &RepeatStmt{
			Condition: l.lowerExpr(s.Condition),
			Span:      l.span(s.Line),
		}
		for _, st := range s.Body {
			rs.Body = append(rs.Body, l.lowerStmt(st))
		}
		return rs

	case *ast.ForStmt:
		fs := &ForStmt{
			VarName: s.VarName,
			Var:     &VarInfo{Name: s.VarName, Kind: VarLoop},
			Start:   l.lowerExpr(s.Start),
			End:     l.lowerExpr(s.End),
			Span:    l.span(s.Line),
		}
		if s.Step != nil {
			fs.Step = l.lowerExpr(s.Step)
		}
		for _, st := range s.Body {
			fs.Body = append(fs.Body, l.lowerStmt(st))
		}
		return fs

	case *ast.GenericForStmt:
		gf := &GenericForStmt{
			VarNames: s.VarNames,
			Iterator: l.lowerExpr(s.Iterator),
			Span:     l.span(s.Line),
		}
		for _, name := range s.VarNames {
			gf.Vars = append(gf.Vars, &VarInfo{Name: name, Kind: VarLoop})
		}
		for _, st := range s.Body {
			gf.Body = append(gf.Body, l.lowerStmt(st))
		}
		return gf

	case *ast.FunctionDecl:
		return &LocalDeclStmt{
			Names: []string{s.Name},
			Vars:  []*VarInfo{{Name: s.Name, Kind: VarLocal}},
			Values: []Expr{&FunctionLiteral{
				Name:   s.Name,
				Params: s.Params,
				VarArg: s.VarArg,
				Body:   l.lowerBody(s.Body),
				Span:   l.span(s.Line),
			}},
			Span: l.span(s.Line),
		}

	case *ast.ReturnStmt:
		rs := &ReturnStmt{Span: l.span(s.Line)}
		for _, v := range s.Values {
			rs.Values = append(rs.Values, l.lowerExpr(v))
		}
		return rs

	case *ast.ExprStmt:
		return &ExprStmt{
			Expr: l.lowerExpr(s.Expr),
			Span: l.span(s.Line),
		}

	case *ast.DoBlock:
		db := &DoBlockStmt{Span: l.span(s.Line)}
		for _, st := range s.Body {
			db.Body = append(db.Body, l.lowerStmt(st))
		}
		return db

	case *ast.BreakStmt:
		return &BreakStmt{Span: l.span(s.Line)}

	case *ast.LabelStmt:
		return &LabelStmt{Name: s.Name, Span: l.span(s.Line)}

	case *ast.GotoStmt:
		return &GotoStmt{Label: s.Label, Span: l.span(s.Line)}

	default:
		return &ExprStmt{
			Expr: &NilLiteral{Span: l.span(0)},
			Span: l.span(0),
		}
	}
}

func (l *lowerer) lowerBody(stmts []ast.Stmt) []Stmt {
	body := make([]Stmt, 0, len(stmts))
	for _, stmt := range stmts {
		body = append(body, l.lowerStmt(stmt))
	}
	return body
}

func (l *lowerer) lowerExpr(expr ast.Expr) Expr {
	if expr == nil {
		return &NilLiteral{}
	}
	switch e := expr.(type) {
	case *ast.NumberLiteral:
		return &NumberLiteral{
			FloatValue: e.Value,
			IntValue:   e.IntVal,
			IsInteger:  e.IsInteger,
			Span:       l.span(e.Line),
		}

	case *ast.StringLiteral:
		return &StringLiteral{Value: e.Value, Span: l.span(e.Line)}

	case *ast.BoolLiteral:
		return &BoolLiteral{Value: e.Value, Span: l.span(e.Line)}

	case *ast.NilLiteral:
		return &NilLiteral{Span: l.span(e.Line)}

	case *ast.Identifier:
		return &VarRef{Name: e.Name, Span: l.span(e.Line)}

	case *ast.UnaryExpr:
		return &UnaryExpr{
			Op:    e.Op,
			Right: l.lowerExpr(e.Right),
			Span:  l.span(e.Line),
		}

	case *ast.BinaryExpr:
		return &BinaryExpr{
			Left:  l.lowerExpr(e.Left),
			Op:    e.Op,
			Right: l.lowerExpr(e.Right),
			Span:  l.span(e.Line),
		}

	case *ast.CallExpr:
		// Check for require() calls and resolve them
		if ident, ok := e.Function.(*ast.Identifier); ok && ident.Name == "require" {
			if len(e.Args) == 1 {
				if sl, ok := e.Args[0].(*ast.StringLiteral); ok {
					rawPath := sl.Value
					canonPath := rawPath
					if l.requireMap != nil {
						if resolved, ok := l.requireMap[rawPath]; ok {
							canonPath = resolved
						}
					}
					return &RequireExpr{
						CanonicalPath: canonPath,
						RawPath:       rawPath,
						Span:          l.span(e.Line),
					}
				}
			}
		}
		ce := &CallExpr{
			Method: e.Method,
			Span:   l.span(e.Line),
		}
		ce.Function = l.lowerExpr(e.Function)
		if e.MethodObj != nil {
			ce.MethodObj = l.lowerExpr(e.MethodObj)
		}
		for _, arg := range e.Args {
			ce.Args = append(ce.Args, l.lowerExpr(arg))
		}
		return ce

	case *ast.FunctionLiteral:
		return &FunctionLiteral{
			Name:   e.Name,
			Params: e.Params,
			VarArg: e.VarArg,
			Body:   l.lowerBody(e.Body),
			Span:   l.span(e.Line),
		}

	case *ast.TableLiteral:
		tl := &TableLiteral{Span: l.span(e.Line)}
		for _, entry := range e.Entries {
			te := TableEntry{Value: l.lowerExpr(entry.Value)}
			if entry.Key != nil {
				te.Key = l.lowerExpr(entry.Key)
			}
			tl.Entries = append(tl.Entries, te)
		}
		return tl

	case *ast.IndexExpr:
		return &IndexExpr{
			Table: l.lowerExpr(e.Table),
			Index: l.lowerExpr(e.Index),
			Span:  l.span(e.Line),
		}

	case *ast.VarArgExpr:
		return &VarArgExpr{Span: l.span(e.Line)}

	default:
		return &NilLiteral{}
	}
}
