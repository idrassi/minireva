/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package semantic

import (
	"minireva/lexer"
	"minireva/parser"
	"strings"
	"testing"
)

func TestGlobalVariable(t *testing.T) {
	src := "x = 10"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) != 0 {
		t.Errorf("global variable assignment should not error, got: %v", errs)
	}
}

func TestDefinedVariable(t *testing.T) {
	src := "local x = 10\nx = 20"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("unexpected errors: %v", errs)
	}
}

func TestUndefinedFunction(t *testing.T) {
	src := "foo()"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("expected error for undefined function")
	}
}

func TestDefinedFunction(t *testing.T) {
	src := "function foo() return nil end\nfoo()"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("unexpected errors: %v", errs)
	}
}

func TestPrintBuiltin(t *testing.T) {
	src := `print("hello")`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("unexpected errors for print builtin: %v", errs)
	}
}

func TestNestedScope(t *testing.T) {
	src := `local x = 10
function foo()
    local y = 20
    return x + y
end`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("unexpected errors: %v", errs)
	}
}

func TestLocalFunctionRecursion(t *testing.T) {
	src := `local function fact(n)
    if n == 0 then
        return 1
    end
    return n * fact(n - 1)
end
print(fact(3))`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("unexpected errors for local recursive function: %v", errs)
	}
}

func TestForLoopScope(t *testing.T) {
	src := "for i = 1, 10 do print(i) end"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("unexpected errors in for scope: %v", errs)
	}
}

func TestForLoopVariableIsReadOnly(t *testing.T) {
	src := `for i = 1, 3 do
    i = 99
end`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Fatal("expected error for assignment to numeric for-loop variable")
	}
	found := false
	for _, err := range errs {
		if strings.Contains(err.Msg, "loop variable") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected loop variable error, got %v", errs)
	}
}

func TestWhileScope(t *testing.T) {
	src := "while true do local x = 1 end"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("unexpected errors in while scope: %v", errs)
	}
}

func TestTableLiteral(t *testing.T) {
	src := "local t = {1, 2, 3}"
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("unexpected errors for table literal: %v", errs)
	}
}

func TestGotoValidLabel(t *testing.T) {
	src := `goto done
print("skipped")
::done::
print("arrived")`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("unexpected errors for valid goto: %v", errs)
	}
}

func TestGotoUndefinedLabel(t *testing.T) {
	src := `goto missing`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("expected error for goto to undefined label")
	}
}

func TestDuplicateLabel(t *testing.T) {
	src := `::dup::
::dup::`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("expected error for duplicate label")
	}
}

func TestGotoBackwardJump(t *testing.T) {
	src := `::top::
local x = 1
goto top`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("unexpected errors for backward goto: %v", errs)
	}
}

func TestGotoInsideFunction(t *testing.T) {
	src := `function foo()
    goto done
    local x = 1
    ::done::
end`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	// goto jumps over local x at same scope depth
	if len(errs) == 0 {
		t.Error("expected error for goto jumping over local variable")
	}
}

func TestGotoCannotEscapeFunction(t *testing.T) {
	src := `::outside::
function foo()
    goto outside
end`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("expected error for goto targeting label outside function")
	}
}

func TestBreakOutsideLoop(t *testing.T) {
	src := `break`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("expected error for break outside loop")
	}
}

func TestBreakInsideLoop(t *testing.T) {
	src := `while true do break end`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("unexpected errors for break inside loop: %v", errs)
	}
}

// --- System mode tests ---

func TestSystemMode_UndeclaredAssignment(t *testing.T) {
	src := `x = 10`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzerWithMode(ModeSystem)
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("system mode should reject undeclared assignment")
	}
	found := false
	for _, e := range errs {
		if strings.Contains(e.Msg, "undeclared variable") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'undeclared variable' error, got: %v", errs)
	}
}

func TestSystemMode_LocalDeclAllowed(t *testing.T) {
	src := `local x = 10
x = 20`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzerWithMode(ModeSystem)
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("system mode should allow local decl and reassignment: %v", errs)
	}
}

func TestSystemMode_RejectsLoadstring(t *testing.T) {
	src := `local f = loadstring("return 1")`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzerWithMode(ModeSystem)
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("system mode should reject loadstring")
	}
}

func TestSystemMode_RejectsLoad(t *testing.T) {
	src := `local f = load("return 1")`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzerWithMode(ModeSystem)
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("system mode should reject load")
	}
}

func TestSystemMode_RejectsDofile(t *testing.T) {
	src := `dofile("test.mrv")`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzerWithMode(ModeSystem)
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("system mode should reject dofile")
	}
}

func TestSystemMode_RejectsDynamicRequire(t *testing.T) {
	src := `local mod = "lib.mrv"
local x = require(mod)`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzerWithMode(ModeSystem)
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Fatal("system mode should reject dynamic require")
	}
	found := false
	for _, e := range errs {
		if strings.Contains(e.Msg, "string literal") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected string literal require error, got: %v", errs)
	}
}

func TestSystemMode_AllowsM5Libraries(t *testing.T) {
	src := `local libs = {fs, path, process, env, time, json, log}`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzerWithMode(ModeSystem)
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("system mode should allow M5 libraries: %v", errs)
	}
}

func TestSystemMode_RejectsCompatLibraryGlobals(t *testing.T) {
	src := `local f = io.open("test.txt", "r")
local t = os.time()`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzerWithMode(ModeSystem)
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Fatal("system mode should reject compat-only libraries")
	}
	found := false
	for _, e := range errs {
		if strings.Contains(e.Msg, "not available in system mode") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected compat-library system mode error, got: %v", errs)
	}
}

func TestSystemMode_AllowsShadowedCompatLibraryName(t *testing.T) {
	src := `local os = 1
print(os)`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzerWithMode(ModeSystem)
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("system mode should allow shadowed compat-library name: %v", errs)
	}
}

func TestCompatMode_AllowsUndeclaredAssignment(t *testing.T) {
	src := `x = 10`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzerWithMode(ModeCompat)
	errs := a.Analyze(prog)
	if len(errs) != 0 {
		t.Errorf("compat mode should allow undeclared assignment: %v", errs)
	}
}

func TestCompatMode_AllowsLoadstring(t *testing.T) {
	src := `local f = loadstring("return 1")`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	a := NewAnalyzerWithMode(ModeCompat)
	errs := a.Analyze(prog)
	if len(errs) > 0 {
		t.Errorf("compat mode should allow loadstring: %v", errs)
	}
}
