/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package codegen

import (
	"minireva/lexer"
	"minireva/parser"
	"strings"
	"testing"
)

func TestGenerateNumber(t *testing.T) {
	src := "42"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "package main") {
		t.Error("output should contain package main")
	}
}

func TestGenerateLocalDecl(t *testing.T) {
	src := "local x = 10"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "var x runtime.Value =") {
		t.Error("output should contain variable declaration")
	}
	if !strings.Contains(output, "runtime.Integer") && !strings.Contains(output, "runtime.Number") {
		t.Error("output should contain runtime.Integer or runtime.Number")
	}
}

func TestGenerateFunction(t *testing.T) {
	src := "function add(a, b) return a + b end"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "func mrv_add") {
		t.Error("output should contain function definition")
	}
}

func TestGenerateIf(t *testing.T) {
	src := "if true then local x = 1 end"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "if runtime.IsTruthy") {
		t.Error("output should contain if statement")
	}
}

func TestGeneratePrint(t *testing.T) {
	src := `print("hello")`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.BuiltinPrint") {
		t.Error("output should contain runtime.BuiltinPrint")
	}
}

func TestGenerateConcat(t *testing.T) {
	src := `"a" .. "b"`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.Concat") {
		t.Error("output should contain runtime.Concat")
	}
}

func TestGenerateLogicalOperators(t *testing.T) {
	src := "true and false or true"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.IsTruthy") {
		t.Error("output should contain runtime.IsTruthy for short-circuit evaluation")
	}
	if !strings.Contains(output, "_mrv_and_") {
		t.Error("output should contain short-circuit and variable")
	}
	if !strings.Contains(output, "_mrv_or_") {
		t.Error("output should contain short-circuit or variable")
	}
}

func TestGenerateTableLiteral(t *testing.T) {
	src := "local t = {1, 2, 3}"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.Table()") {
		t.Error("output should contain runtime.Table()")
	}
	if !strings.Contains(output, "t.Arr = append(t.Arr,") {
		t.Error("output should contain array append")
	}
}

func TestGenerateTableKeyedFields(t *testing.T) {
	src := `local t = {name = "x", count = 1}`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.TableSet") {
		t.Error("output should contain runtime.TableSet")
	}
}

func TestGenerateIndexExpr(t *testing.T) {
	src := "local t = {10, 20}\nprint(t[1])"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.TableGet") {
		t.Error("output should contain runtime.TableGet")
	}
}

func TestGenerateWhile(t *testing.T) {
	src := "local x = 0\nwhile x < 10 do x = x + 1 end"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "for runtime.IsTruthy") {
		t.Error("output should contain while loop")
	}
}

func TestGenerateFor(t *testing.T) {
	src := "local sum = 0\nfor i = 1, 5 do sum = sum + i end"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.Less") {
		t.Error("output should contain for loop with runtime.Less")
	}
	if !strings.Contains(output, "runtime.Add(_mrv_i_ctrl_") {
		t.Error("output should contain for loop increment")
	}
}

func TestGenerateForWithStep(t *testing.T) {
	src := "for i = 1, 10, 2 do print(i) end"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "_mrv_i_step_") {
		t.Error("output should contain step increment")
	}
}

func TestGenerateIndexAssign(t *testing.T) {
	src := "local t = {1, 2, 3}\nt[2] = 99"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.TableSet") {
		t.Error("output should contain runtime.TableSet for index assign")
	}
}

func TestStripTopReturn(t *testing.T) {
	src := "local x = 1\nreturn x"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.GenerateWithOpts(prog, true)
	if strings.Contains(output, "return") {
		t.Error("top-level return should be stripped in main program")
	}
}

func TestKeepTopReturnInModule(t *testing.T) {
	src := "local x = 1\nreturn x"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.GenerateWithOpts(prog, false)
	if !strings.Contains(output, "return") {
		t.Error("top-level return should be kept in module")
	}
}

func TestGenerateMultiLocalDecl(t *testing.T) {
	src := "local a, b = 1, 2"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.PackExpand(") {
		t.Error("output should contain runtime.PackExpand for multi-value")
	}
	if !strings.Contains(output, "runtime.Unpack(") {
		t.Error("output should contain runtime.Unpack for multi-value")
	}
}

func TestGenerateMultiReturn(t *testing.T) {
	src := "function swap(a, b) return b, a end"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.PackExpand(") {
		t.Error("output should contain runtime.PackExpand for multi-return")
	}
}

func TestGenerateFunctionLiteral(t *testing.T) {
	src := "local f = function(x) return x * 2 end"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "FuncVal") {
		t.Error("output should contain FuncVal for anonymous function")
	}
	if !strings.Contains(output, "_mrv_args") {
		t.Error("output should contain _mrv_args parameter for FuncVal")
	}
}

func TestGenerateGenericFor(t *testing.T) {
	src := "local t = {1, 2, 3}\nfor k, v in pairs(t) do print(v) end"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.StartIterator") {
		t.Error("output should contain StartIterator for generic for")
	}
	if !strings.Contains(output, "runtime.Next(") {
		t.Error("output should contain Next for generic for")
	}
	if !strings.Contains(output, "runtime.GetIteratorValue") {
		t.Error("output should contain GetIteratorValue for generic for")
	}
}

func TestGenerateMethodCall(t *testing.T) {
	src := "local t = {}\nprint(t)"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.BuiltinPrint") {
		t.Error("output should contain runtime.BuiltinPrint for print call")
	}
}

func TestGenerateCallValue(t *testing.T) {
	src := "local f = function(x) return x end\nf(42)"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	g := NewGenerator()
	output := g.Generate(prog)
	if !strings.Contains(output, "runtime.CallValue(") {
		t.Error("output should contain runtime.CallValue for variable function call")
	}
}
