/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package parser

import (
	"minireva/ast"
	"minireva/lexer"
	"strings"
	"testing"
)

func TestNumberLiteral(t *testing.T) {
	l := lexer.New("42")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	if len(prog.Statements) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(prog.Statements))
	}
	exprStmt, ok := prog.Statements[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt")
	}
	num, ok := exprStmt.Expr.(*ast.NumberLiteral)
	if !ok || num.Value != 42 {
		t.Errorf("expected NumberLiteral(42)")
	}
}

func TestStringLiteral(t *testing.T) {
	l := lexer.New(`"hello"`)
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	exprStmt, ok := prog.Statements[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt")
	}
	str, ok := exprStmt.Expr.(*ast.StringLiteral)
	if !ok || str.Value != "hello" {
		t.Errorf("expected StringLiteral(hello)")
	}
}

func TestLocalDecl(t *testing.T) {
	l := lexer.New("local x = 10")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	decl, ok := prog.Statements[0].(*ast.LocalDecl)
	if !ok || len(decl.Names) != 1 || decl.Names[0] != "x" {
		t.Errorf("expected LocalDecl(x)")
	}
}

func TestAssignment(t *testing.T) {
	l := lexer.New("x = 20")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	assign, ok := prog.Statements[0].(*ast.Assignment)
	if !ok || len(assign.Targets) != 1 {
		t.Errorf("expected Assignment with 1 target")
	}
	if ident, ok := assign.Targets[0].(*ast.Identifier); !ok || ident.Name != "x" {
		t.Errorf("expected Assignment target to be Identifier(x)")
	}
}

func TestBinaryExpr(t *testing.T) {
	l := lexer.New("1 + 2 * 3")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	exprStmt, ok := prog.Statements[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt")
	}
	bin, ok := exprStmt.Expr.(*ast.BinaryExpr)
	if !ok || bin.Op != "+" {
		t.Errorf("expected BinaryExpr(+)")
	}
}

func TestIfStmt(t *testing.T) {
	l := lexer.New("if true then local x = 1 end")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	ifStmt, ok := prog.Statements[0].(*ast.IfStmt)
	if !ok {
		t.Errorf("expected IfStmt")
	}
	if len(ifStmt.ThenBlock) != 1 {
		t.Errorf("expected 1 statement in then block")
	}
}

func TestFunctionDecl(t *testing.T) {
	l := lexer.New("function add(a, b) return a + b end")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	fn, ok := prog.Statements[0].(*ast.FunctionDecl)
	if !ok || fn.Name != "add" {
		t.Errorf("expected FunctionDecl(add)")
	}
	if len(fn.Params) != 2 {
		t.Errorf("expected 2 params, got %d", len(fn.Params))
	}
}

func TestFunctionDeclRequiresEnd(t *testing.T) {
	l := lexer.New("function add(a, b)\nreturn a + b")
	p := New(l)
	_ = p.Parse()
	if len(p.Errors()) == 0 {
		t.Fatal("expected parse error for missing function end")
	}
}

func TestCallExpr(t *testing.T) {
	l := lexer.New("print(42)")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	exprStmt, ok := prog.Statements[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt")
	}
	call, ok := exprStmt.Expr.(*ast.CallExpr)
	if !ok {
		t.Errorf("expected CallExpr")
	}
	if len(call.Args) != 1 {
		t.Errorf("expected 1 arg")
	}
}

func TestConcat(t *testing.T) {
	l := lexer.New(`"a" .. "b"`)
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	exprStmt, ok := prog.Statements[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt")
	}
	bin, ok := exprStmt.Expr.(*ast.BinaryExpr)
	if !ok || bin.Op != ".." {
		t.Errorf("expected BinaryExpr(..)")
	}
}

func TestParseTableLiteralPositional(t *testing.T) {
	l := lexer.New("{1, 2, 3}")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	exprStmt, ok := prog.Statements[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt")
	}
	tbl, ok := exprStmt.Expr.(*ast.TableLiteral)
	if !ok {
		t.Fatalf("expected TableLiteral")
	}
	if len(tbl.Entries) != 3 {
		t.Errorf("expected 3 entries, got %d", len(tbl.Entries))
	}
}

func TestParseTableLiteralKeyed(t *testing.T) {
	l := lexer.New(`{name = "x", count = 1}`)
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	exprStmt, ok := prog.Statements[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt")
	}
	tbl, ok := exprStmt.Expr.(*ast.TableLiteral)
	if !ok {
		t.Fatalf("expected TableLiteral")
	}
	if len(tbl.Entries) != 2 {
		t.Errorf("expected 2 entries, got %d", len(tbl.Entries))
	}
}

func TestParseWhile(t *testing.T) {
	l := lexer.New("while x > 0 do x = x - 1 end")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	ws, ok := prog.Statements[0].(*ast.WhileStmt)
	if !ok {
		t.Fatalf("expected WhileStmt")
	}
	if len(ws.Body) != 1 {
		t.Errorf("expected 1 statement in while body")
	}
}

func TestParseFor(t *testing.T) {
	l := lexer.New("for i = 1, 10 do print(i) end")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	fs, ok := prog.Statements[0].(*ast.ForStmt)
	if !ok {
		t.Fatalf("expected ForStmt")
	}
	if fs.VarName != "i" {
		t.Errorf("expected VarName 'i', got %q", fs.VarName)
	}
	if fs.Step != nil {
		t.Error("expected nil step")
	}
}

func TestParseForWithStep(t *testing.T) {
	l := lexer.New("for i = 1, 10, 2 do print(i) end")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	fs, ok := prog.Statements[0].(*ast.ForStmt)
	if !ok {
		t.Fatalf("expected ForStmt")
	}
	if fs.Step == nil {
		t.Error("expected non-nil step")
	}
}

func TestParseIndexExpr(t *testing.T) {
	l := lexer.New("t[1]")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	exprStmt, ok := prog.Statements[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt")
	}
	idx, ok := exprStmt.Expr.(*ast.IndexExpr)
	if !ok {
		t.Fatalf("expected IndexExpr")
	}
	_ = idx
}

func TestParseIndexAssign(t *testing.T) {
	l := lexer.New("t[1] = 42")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	ia, ok := prog.Statements[0].(*ast.IndexAssign)
	if !ok {
		t.Fatalf("expected IndexAssign")
	}
	_ = ia
}

func TestParseRequire(t *testing.T) {
	l := lexer.New(`require("utils")`)
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	exprStmt, ok := prog.Statements[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt")
	}
	call, ok := exprStmt.Expr.(*ast.CallExpr)
	if !ok {
		t.Fatalf("expected CallExpr")
	}
	ident, ok := call.Function.(*ast.Identifier)
	if !ok || ident.Name != "require" {
		t.Fatalf("expected Identifier 'require'")
	}
	if len(call.Args) != 1 {
		t.Fatalf("expected 1 arg")
	}
	sl, ok := call.Args[0].(*ast.StringLiteral)
	if !ok || sl.Value != "utils" {
		t.Errorf("expected StringLiteral 'utils', got %v", call.Args[0])
	}
}

func TestParseDotAccess(t *testing.T) {
	l := lexer.New("math.add(10, 20)")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	exprStmt, ok := prog.Statements[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt")
	}
	call, ok := exprStmt.Expr.(*ast.CallExpr)
	if !ok {
		t.Fatalf("expected CallExpr")
	}
	idx, ok := call.Function.(*ast.IndexExpr)
	if !ok {
		t.Fatalf("expected IndexExpr as call function")
	}
	str, ok := idx.Index.(*ast.StringLiteral)
	if !ok || str.Value != "add" {
		t.Errorf("expected IndexExpr with StringLiteral key 'add'")
	}
	ident, ok := idx.Table.(*ast.Identifier)
	if !ok || ident.Name != "math" {
		t.Errorf("expected table to be Identifier 'math'")
	}
}

func TestParseMultiLocalDecl(t *testing.T) {
	l := lexer.New("local a, b, c = 1, 2, 3")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	decl, ok := prog.Statements[0].(*ast.LocalDecl)
	if !ok {
		t.Fatalf("expected LocalDecl")
	}
	if len(decl.Names) != 3 {
		t.Errorf("expected 3 names, got %d", len(decl.Names))
	}
	if len(decl.Values) != 3 {
		t.Errorf("expected 3 values, got %d", len(decl.Values))
	}
}

func TestParseMultiAssignment(t *testing.T) {
	l := lexer.New("a, b = 10, 20")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	assign, ok := prog.Statements[0].(*ast.Assignment)
	if !ok {
		t.Fatalf("expected Assignment")
	}
	if len(assign.Targets) != 2 {
		t.Errorf("expected 2 targets, got %d", len(assign.Targets))
	}
	if len(assign.Values) != 2 {
		t.Errorf("expected 2 values, got %d", len(assign.Values))
	}
}

func TestParseMultiReturn(t *testing.T) {
	l := lexer.New("return 1, 2, 3")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	ret, ok := prog.Statements[0].(*ast.ReturnStmt)
	if !ok {
		t.Fatalf("expected ReturnStmt")
	}
	if len(ret.Values) != 3 {
		t.Errorf("expected 3 return values, got %d", len(ret.Values))
	}
}

func TestParseFunctionLiteral(t *testing.T) {
	l := lexer.New("local f = function(x) return x * 2 end")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	decl, ok := prog.Statements[0].(*ast.LocalDecl)
	if !ok {
		t.Fatalf("expected LocalDecl")
	}
	if _, ok := decl.Values[0].(*ast.FunctionLiteral); !ok {
		t.Errorf("expected FunctionLiteral as value")
	}
}

func TestParseMethodCall(t *testing.T) {
	l := lexer.New("obj:method(1, 2)")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	exprStmt, ok := prog.Statements[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt")
	}
	call, ok := exprStmt.Expr.(*ast.CallExpr)
	if !ok {
		t.Fatalf("expected CallExpr")
	}
	if !call.Method {
		t.Error("expected Method to be true")
	}
	if len(call.Args) != 3 {
		t.Errorf("expected 3 args (receiver + 2), got %d", len(call.Args))
	}
}

func TestParseGenericFor(t *testing.T) {
	l := lexer.New("for k, v in pairs(t) do print(k, v) end")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	gf, ok := prog.Statements[0].(*ast.GenericForStmt)
	if !ok {
		t.Fatalf("expected GenericForStmt")
	}
	if len(gf.VarNames) != 2 {
		t.Errorf("expected 2 variables, got %d", len(gf.VarNames))
	}
	if gf.VarNames[0] != "k" || gf.VarNames[1] != "v" {
		t.Errorf("expected variables k, v")
	}
}

func TestGotoIsReservedKeyword(t *testing.T) {
	l := lexer.New("local goto = 1")
	p := New(l)
	_ = p.Parse()
	if len(p.Errors()) == 0 {
		t.Fatal("expected parse error when using goto as an identifier")
	}
}

func TestASTLineNumbers(t *testing.T) {
	l := lexer.New("local x = 42")
	p := New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	decl, ok := prog.Statements[0].(*ast.LocalDecl)
	if !ok {
		t.Fatalf("expected LocalDecl")
	}
	if decl.Line != 1 {
		t.Errorf("expected line 1, got %d", decl.Line)
	}
	if len(decl.Values) > 0 {
		if num, ok := decl.Values[0].(*ast.NumberLiteral); ok {
			if num.Line != 1 {
				t.Errorf("expected number literal at line 1, got %d", num.Line)
			}
			if !num.IsInteger {
				t.Error("expected integer literal")
			}
			if num.IntVal != 42 {
				t.Errorf("expected IntVal 42, got %d", num.IntVal)
			}
		}
	}
}

func TestReturnMustBeLastInBlock(t *testing.T) {
	l := lexer.New("function f() return 1 print(2) end")
	p := New(l)
	_ = p.Parse()
	if len(p.Errors()) == 0 {
		t.Fatal("expected parse error for statements after return")
	}
	found := false
	for _, err := range p.Errors() {
		if strings.Contains(err.Error(), "return must be the last statement in a block") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected trailing return error, got %v", p.Errors())
	}
}
