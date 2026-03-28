/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package ir

import (
	"minireva/lexer"
	"minireva/parser"
	"testing"
)

func parse(src string) *parser.Parser {
	l := lexer.New(src)
	return parser.New(l)
}

func TestLowerSimpleProgram(t *testing.T) {
	p := parse(`local x = 10
print(x)
`)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}

	mod := Lower(prog, "/test.mrv", nil)

	if mod.Path != "/test.mrv" {
		t.Errorf("expected path /test.mrv, got %s", mod.Path)
	}

	if len(mod.Body) != 2 {
		t.Fatalf("expected 2 body statements, got %d", len(mod.Body))
	}

	// First statement: local declaration
	ld, ok := mod.Body[0].(*LocalDeclStmt)
	if !ok {
		t.Fatalf("expected LocalDeclStmt, got %T", mod.Body[0])
	}
	if len(ld.Names) != 1 || ld.Names[0] != "x" {
		t.Errorf("expected local x, got %v", ld.Names)
	}

	// Second statement: expression statement (print call)
	es, ok := mod.Body[1].(*ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt, got %T", mod.Body[1])
	}
	call, ok := es.Expr.(*CallExpr)
	if !ok {
		t.Fatalf("expected CallExpr, got %T", es.Expr)
	}
	vr, ok := call.Function.(*VarRef)
	if !ok {
		t.Fatalf("expected VarRef, got %T", call.Function)
	}
	if vr.Name != "print" {
		t.Errorf("expected print, got %s", vr.Name)
	}
}

func TestLowerFunction(t *testing.T) {
	p := parse(`function add(a, b)
    return a + b
end
`)
	prog := p.Parse()
	mod := Lower(prog, "/test.mrv", nil)

	if len(mod.Functions) != 0 {
		t.Fatalf("expected named functions to lower into body statements, got %d top-level functions", len(mod.Functions))
	}
	if len(mod.Body) != 1 {
		t.Fatalf("expected 1 body statement, got %d", len(mod.Body))
	}
	assign, ok := mod.Body[0].(*AssignStmt)
	if !ok {
		t.Fatalf("expected AssignStmt, got %T", mod.Body[0])
	}
	if len(assign.Targets) != 1 {
		t.Fatalf("expected single assignment target, got %d", len(assign.Targets))
	}
	target, ok := assign.Targets[0].(*VarRef)
	if !ok {
		t.Fatalf("expected VarRef target, got %T", assign.Targets[0])
	}
	if target.Name != "add" {
		t.Fatalf("expected assignment target add, got %s", target.Name)
	}
	fn, ok := assign.Values[0].(*FunctionLiteral)
	if !ok {
		t.Fatalf("expected FunctionLiteral value, got %T", assign.Values[0])
	}
	if fn.Name != "add" {
		t.Errorf("expected add, got %s", fn.Name)
	}
	if len(fn.Params) != 2 {
		t.Errorf("expected 2 params, got %d", len(fn.Params))
	}
}

func TestLowerRequire(t *testing.T) {
	p := parse(`local m = require("lib/foo.mrv")
`)
	prog := p.Parse()
	reqMap := map[string]string{
		"lib/foo.mrv": "/absolute/lib/foo.mrv",
	}
	mod := Lower(prog, "/test.mrv", reqMap)

	if len(mod.Body) != 1 {
		t.Fatalf("expected 1 body statement, got %d", len(mod.Body))
	}

	ld, ok := mod.Body[0].(*LocalDeclStmt)
	if !ok {
		t.Fatalf("expected LocalDeclStmt, got %T", mod.Body[0])
	}

	if len(ld.Values) != 1 {
		t.Fatalf("expected 1 value, got %d", len(ld.Values))
	}

	req, ok := ld.Values[0].(*RequireExpr)
	if !ok {
		t.Fatalf("expected RequireExpr, got %T", ld.Values[0])
	}
	if req.CanonicalPath != "/absolute/lib/foo.mrv" {
		t.Errorf("expected canonical path /absolute/lib/foo.mrv, got %s", req.CanonicalPath)
	}
	if req.RawPath != "lib/foo.mrv" {
		t.Errorf("expected raw path lib/foo.mrv, got %s", req.RawPath)
	}
}

func TestLowerControlFlow(t *testing.T) {
	p := parse(`
if true then
    local x = 1
end
while true do
    break
end
for i = 1, 10 do
    print(i)
end
::label::
goto label
`)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}

	mod := Lower(prog, "/test.mrv", nil)

	// Should have: if, while, for, label, goto = 5 statements
	if len(mod.Body) != 5 {
		t.Fatalf("expected 5 body statements, got %d", len(mod.Body))
	}

	if _, ok := mod.Body[0].(*IfStmt); !ok {
		t.Errorf("expected IfStmt, got %T", mod.Body[0])
	}
	if _, ok := mod.Body[1].(*WhileStmt); !ok {
		t.Errorf("expected WhileStmt, got %T", mod.Body[1])
	}
	if _, ok := mod.Body[2].(*ForStmt); !ok {
		t.Errorf("expected ForStmt, got %T", mod.Body[2])
	}
	if _, ok := mod.Body[3].(*LabelStmt); !ok {
		t.Errorf("expected LabelStmt, got %T", mod.Body[3])
	}
	if _, ok := mod.Body[4].(*GotoStmt); !ok {
		t.Errorf("expected GotoStmt, got %T", mod.Body[4])
	}
}

func TestLowerSourceSpans(t *testing.T) {
	p := parse(`local x = 10
local y = 20
`)
	prog := p.Parse()
	mod := Lower(prog, "/spans.mrv", nil)

	if mod.Body[0].GetSpan().File != "/spans.mrv" {
		t.Errorf("expected file /spans.mrv, got %s", mod.Body[0].GetSpan().File)
	}
	if mod.Body[0].GetSpan().Line != 1 {
		t.Errorf("expected line 1, got %d", mod.Body[0].GetSpan().Line)
	}
	if mod.Body[1].GetSpan().Line != 2 {
		t.Errorf("expected line 2, got %d", mod.Body[1].GetSpan().Line)
	}
}
