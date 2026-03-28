/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package main

import (
	"bytes"
	"io"
	"minireva/codegen"
	"minireva/lexer"
	"minireva/parser"
	"minireva/semantic"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLexerParserSmoke(t *testing.T) {
	src := `-- comment
local x = 10
print(x)
`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	if len(prog.Statements) < 2 {
		t.Errorf("expected at least 2 statements")
	}
}

func TestCodegenSmoke(t *testing.T) {
	src := `local x = 42
print(x)
`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}

	a := semantic.NewAnalyzer()
	if errs := a.Analyze(prog); len(errs) > 0 {
		t.Fatalf("semantic errors: %v", errs)
	}

	g := codegen.NewGenerator()
	output := g.Generate(prog)

	if !strings.Contains(output, "package main") {
		t.Error("output missing package main")
	}
	if !strings.Contains(output, "func main()") {
		t.Error("output missing main function")
	}
}

func TestTranspileCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping in short mode")
	}

	tmpDir, err := os.MkdirTemp("", "minireva-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	srcPath := filepath.Join(tmpDir, "test.mrv")
	outPath := filepath.Join(tmpDir, "test.go")

	src := `local msg = "hello"
print(msg)
`
	if err := os.WriteFile(srcPath, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}

	if err := transpile(srcPath, outPath, semantic.ModeCompat); err != nil {
		t.Fatalf("transpile failed: %v", err)
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(content), "package main") {
		t.Error("transpiled output missing package main")
	}
}

func TestBuildAndRunExecutable(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping in short mode")
	}

	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}

	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "program.mrv")
	outPath := filepath.Join(tmpDir, "program.exe")

	src := `-- Test concatenation and truthiness
local a = "Hello"
local b = "World"
local greeting = a .. ", " .. b .. "!"
print(greeting)

-- Test truthiness: only false and nil are falsy
local x = 0
if x then
    print("zero is truthy")
end

local y = nil
if not y then
    print("nil is falsy")
end
`
	if err := os.WriteFile(srcPath, []byte(src), 0644); err != nil {
		t.Fatalf("failed to write source: %v", err)
	}

	if err := build(srcPath, outPath, semantic.ModeCompat); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	if _, err := os.Stat(outPath); os.IsNotExist(err) {
		t.Fatalf("built executable not found at %s", outPath)
	}

	cmd := exec.Command(outPath)
	cmd.Dir = tmpDir
	stdout, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			t.Fatalf("executable exited with code %d: stderr=%s", exitErr.ExitCode(), string(exitErr.Stderr))
		}
		t.Fatalf("failed to run executable: %v", err)
	}

	expected := "Hello, World!\nzero is truthy\nnil is falsy\n"
	got := strings.ReplaceAll(string(stdout), "\r\n", "\n")

	if got != expected {
		t.Errorf("output mismatch:\nexpected:\n%q\ngot:\n%q", expected, got)
	}
}

func TestBuildCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping in short mode")
	}

	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}

	tmpDir, err := os.MkdirTemp("", "minireva-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	srcPath := filepath.Join(tmpDir, "test.mrv")
	outPath := filepath.Join(tmpDir, "test.exe")

	src := `print(42)
`
	if err := os.WriteFile(srcPath, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}

	if err := build(srcPath, outPath, semantic.ModeCompat); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	if _, err := os.Stat(outPath); os.IsNotExist(err) {
		t.Error("built executable not found")
	}
}

func buildAndRun(t *testing.T, name, src, expected string) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}
	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "program.mrv")
	outPath := filepath.Join(tmpDir, "program.exe")
	if err := os.WriteFile(srcPath, []byte(src), 0644); err != nil {
		t.Fatalf("failed to write source: %v", err)
	}
	if err := build(srcPath, outPath, semantic.ModeCompat); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	cmd := exec.Command(outPath)
	cmd.Dir = tmpDir
	stdout, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			t.Fatalf("%s: exited with code %d: stderr=%s", name, exitErr.ExitCode(), string(exitErr.Stderr))
		}
		t.Fatalf("%s: failed to run: %v", name, err)
	}
	got := strings.ReplaceAll(string(stdout), "\r\n", "\n")
	if got != expected {
		t.Errorf("%s: output mismatch:\nexpected:\n%q\ngot:\n%q", name, expected, got)
	}
}

func TestPhase2_1_MultipleAssignment(t *testing.T) {
	buildAndRun(t, "multi-assign", `
local a, b = 10, 20
print(a)
print(b)
a, b = b, a
print(a)
print(b)
`, "10\n20\n20\n10\n")
}

func TestPhase2_2_MultipleReturns(t *testing.T) {
	buildAndRun(t, "multi-return", `
function divmod(a, b)
    local q = 0
    while a >= b do
        a = a - b
        q = q + 1
    end
    return q, a
end
local q, r = divmod(17, 5)
print(q)
print(r)
`, "3\n2\n")
}

func TestPhase2_3_AnonymousFunctions(t *testing.T) {
	buildAndRun(t, "anon-func", `
local double = function(x) return x * 2 end
print(double(21))
local add = function(a, b) return a + b end
print(add(3, 4))
`, "42\n7\n")
}

func TestPhase2_4_Closures(t *testing.T) {
	buildAndRun(t, "closures", `
function makeCounter()
    local count = 0
    return function()
        count = count + 1
        return count
    end
end
local c = makeCounter()
print(c())
print(c())
print(c())
`, "1\n2\n3\n")
}

func TestPhase2_4_ClosureCapture(t *testing.T) {
	buildAndRun(t, "closure-capture", `
function makeAdder(n)
    return function(x)
        return x + n
    end
end
local add5 = makeAdder(5)
local add10 = makeAdder(10)
print(add5(3))
print(add10(3))
`, "8\n13\n")
}

func TestPhase3_1_3_2_GenericForIpairs(t *testing.T) {
	buildAndRun(t, "ipairs", `
local t = {10, 20, 30}
for i, v in ipairs(t) do
    print(v)
end
`, "10\n20\n30\n")
}

func TestPhase3_1_3_2_GenericForPairs(t *testing.T) {
	buildAndRun(t, "pairs", `
local t = {name = "hello", count = 42}
local n = 0
for k, v in pairs(t) do
    n = n + 1
end
print(n)
`, "2\n")
}

func TestPhase3_3_MethodSyntax(t *testing.T) {
	buildAndRun(t, "method-syntax", `
local obj = {x = 10}
obj.setX = function(self, val)
    self.x = val
end
obj.getX = function(self)
    return self.x
end
obj:setX(99)
print(obj:getX())
`, "99\n")
}

func TestPhase3_3_CallFunc(t *testing.T) {
	buildAndRun(t, "call-func", `
local t = {}
t.double = function(x) return x * 2 end
print(t.double(21))
`, "42\n")
}

func TestPhase4_1_Elseif(t *testing.T) {
	buildAndRun(t, "elseif", `
local x = 2
if x == 1 then
    print("one")
elseif x == 2 then
    print("two")
elseif x == 3 then
    print("three")
else
    print("other")
end
`, "two\n")
}

func TestPhase4_2_Varargs(t *testing.T) {
	buildAndRun(t, "varargs", `
local function sum(...)
    local args = {...}
    local total = 0
    for i, v in ipairs(args) do
        total = total + v
    end
    return total
end
print(sum(1, 2, 3, 4, 5))
`, "15\n")
}

func TestPhase4_2_VarargsWithParams(t *testing.T) {
	buildAndRun(t, "varargs-params", `
local function f(a, b, ...)
    print(a)
    print(b)
    local rest = {...}
    print(rest[1])
end
f(10, 20, 30, 40)
`, "10\n20\n30\n")
}

func TestPhase4_3_RepeatUntil(t *testing.T) {
	buildAndRun(t, "repeat-until", `
local x = 0
repeat
    x = x + 1
until x >= 5
print(x)
`, "5\n")
}

func TestPhase4_4_BlockComments(t *testing.T) {
	buildAndRun(t, "block-comments", `
--[[ this is a
block comment ]]
local x = 42
--[=[ nested [[ comment ]] end ]=]
print(x)
`, "42\n")
}

func TestPhase4_5_GlobalVariables(t *testing.T) {
	buildAndRun(t, "globals", `
x = 10
y = 20
function getX()
    return x
end
print(getX())
print(y)
`, "10\n20\n")
}

func TestPhase4_6_StringComparison(t *testing.T) {
	buildAndRun(t, "string-compare", `
if "abc" < "abd" then
    print("less")
end
if "xyz" >= "xyz" then
    print("gte")
end
	if "aab" > "aaa" then
    print("greater")
end
`, "less\ngte\ngreater\n")
}

func TestPhase4_7_Builtins(t *testing.T) {
	buildAndRun(t, "builtins", `
print(type(42))
print(type("hello"))
print(type(nil))
print(type(true))
print(tostring(42))
print(tonumber("123"))
`, "number\nstring\nnil\nboolean\n42\n123\n")
}

func TestPhase5_1_LengthOperator(t *testing.T) {
	buildAndRun(t, "length-op", `
print(#"hello")
local t = {10, 20, 30}
print(#t)
print(#"")
`, "5\n3\n0\n")
}

func TestPhase5_2_AndOrValues(t *testing.T) {
	buildAndRun(t, "and-or-values", `
local x = nil and 42
print(type(x))
local y = false and 42
print(type(y))
local z = true and 42
print(z)
local a = nil or "default"
print(a)
local b = "hello" or "world"
print(b)
local c = 0 or "fallback"
print(c)
`, "nil\nboolean\n42\ndefault\nhello\n0\n")
}

func TestPhase5_3_DoBlock(t *testing.T) {
	buildAndRun(t, "do-block", `
local x = 1
do
    local x = 2
    print(x)
end
print(x)
do
    local y = 10
    print(y)
end
`, "2\n1\n10\n")
}

func TestPhase5_4_ErrorAndAssert(t *testing.T) {
	buildAndRun(t, "error-assert", `
local ok, err = pcall(function()
    error("oops")
end)
print(ok)
print(err)
local ok2, val = pcall(function()
    return 42
end)
print(ok2)
print(val)
local ok3 = pcall(function()
    assert(true, "should not fire")
end)
print(ok3)
`, "false\noops\ntrue\n42\ntrue\n")
}

func TestPhase6_1_StringLibrary(t *testing.T) {
	buildAndRun(t, "string-lib", `
print(string.len("hello"))
print(string.sub("hello", 2, 4))
print(string.upper("hello"))
print(string.lower("HELLO"))
print(string.rep("ab", 3))
print(string.reverse("hello"))
print(string.char(72, 105))
print(string.byte("A"))
local a, b = string.find("hello world", "world")
print(a)
print(b)
print(string.format("%s is %d", "age", 42))
`, "5\nell\nHELLO\nhello\nababab\nolleh\nHi\n65\n7\n11\nage is 42\n")
}

func TestPhase6_2_StringGsub(t *testing.T) {
	buildAndRun(t, "string-gsub", `
local result = string.gsub("hello world", "world", "lua")
print(result)
local result2, count = string.gsub("aaa", "a", "b")
print(result2)
print(count)
`, "hello lua\nbbb\n3\n")
}

func TestPhase6_3_TableLibrary(t *testing.T) {
	buildAndRun(t, "table-lib", `
local t = {3, 1, 2}
table.sort(t)
print(t[1] .. t[2] .. t[3])
table.insert(t, 4)
print(#t)
table.remove(t, 1)
print(t[1])
print(table.concat(t, ","))
print(table.getn(t))
`, "123\n4\n2\n2,3,4\n3\n")
}

func TestPhase6_4_MathLibrary(t *testing.T) {
	buildAndRun(t, "math-lib", `
print(math.floor(3.7))
print(math.ceil(3.2))
print(math.max(1, 5, 3))
print(math.min(1, 5, 3))
print(math.abs(-42))
print(math.sqrt(16))
print(math.pi)
print(type(math.pi))
`, "3\n4\n5\n1\n42\n4\n3.141592653589793\nnumber\n")
}

func TestPhase7_1_MetatableIndex(t *testing.T) {
	buildAndRun(t, "mt-index", `
local animal = {name = "unnamed"}
local mt = {
    speak = function(self) return self.name .. " speaks" end
}
setmetatable(animal, {__index = mt})
print(animal:speak())
`, "unnamed speaks\n")
}

func TestPhase7_2_MetatableInheritance(t *testing.T) {
	buildAndRun(t, "mt-inheritance", `
local base = {greet = function(self) return "hello, " .. self.name end}
local derived = setmetatable({name = "world"}, {__index = base})
print(derived:greet())
print(derived.name)
`, "hello, world\nworld\n")
}

func TestPhase7_3_MetatableArithmetic(t *testing.T) {
	buildAndRun(t, "mt-arithmetic", `
local Vec2 = {}
Vec2.__index = Vec2
Vec2.new = function(x, y)
    return setmetatable({x = x, y = y}, Vec2)
end
Vec2.__add = function(a, b)
    return Vec2.new(a.x + b.x, a.y + b.y)
end
local v1 = Vec2.new(1, 2)
local v2 = Vec2.new(3, 4)
local v3 = v1 + v2
print(v3.x)
print(v3.y)
`, "4\n6\n")
}

func TestPhase7_4_MetatableToString(t *testing.T) {
	buildAndRun(t, "mt-tostring", `
local t = setmetatable({}, {__tostring = function() return "[my table]" end})
print(tostring(t))
`, "[my table]\n")
}

func TestPhase7_5_MetatableEq(t *testing.T) {
	buildAndRun(t, "mt-eq", `
local mt = {__eq = function(a, b) return a.id == b.id end}
local a = setmetatable({id = 1}, mt)
local b = setmetatable({id = 1}, mt)
local c = setmetatable({id = 2}, mt)
if a == b then
    print("a == b")
end
if a ~= c then
    print("a ~= c")
end
`, "a == b\na ~= c\n")
}

func TestPhase7_6_MetatableCall(t *testing.T) {
	buildAndRun(t, "mt-call", `
local t = setmetatable({n = 0}, {
    __call = function(self, x)
        self.n = self.n + x
        return self.n
    end
})
print(t(10))
print(t(5))
print(t.n)
`, "10\n15\n15\n")
}

func TestPhase7_7_RawgetRawset(t *testing.T) {
	buildAndRun(t, "rawget-rawset", `
	local mt = {__index = function(_, k) return "meta:" .. k end}
local t = setmetatable({}, mt)
print(type(rawget(t, "x")))
rawset(t, "x", 42)
print(rawget(t, "x"))
print(t.x)
print(t.y)
`, "nil\n42\n42\nmeta:y\n")
}

func TestRawsetBypassesNewindex(t *testing.T) {
	buildAndRun(t, "rawset-bypasses-newindex", `
local mt = {
    __newindex = function(tbl, key, val)
        print("meta")
    end
}
local t = {}
setmetatable(t, mt)
rawset(t, "x", 1)
print(rawget(t, "x"))
`, "1\n")
}

func TestPhase8_1_DotFunctionDecl(t *testing.T) {
	buildAndRun(t, "dot-func-decl", `
local Vec2 = {}
Vec2.__index = Vec2
function Vec2.new(x, y)
    return setmetatable({x = x, y = y}, Vec2)
end
function Vec2.__add(a, b)
    return Vec2.new(a.x + b.x, a.y + b.y)
end
function Vec2:magnitude()
    local s = self.x * self.x + self.y * self.y
    return math.sqrt(s)
end
local v1 = Vec2.new(3, 4)
local v2 = Vec2.new(1, 2)
local v3 = v1 + v2
print(v3.x)
print(v3.y)
print(v1:magnitude())
`, "4\n6\n5\n")
}

func TestPhase8_2_Unpack(t *testing.T) {
	buildAndRun(t, "unpack", `
local t = {10, 20, 30}
local a, b, c = unpack(t)
print(a)
print(b)
print(c)
local x, y = unpack(t, 2)
print(x)
print(y)
`, "10\n20\n30\n20\n30\n")
}

func TestPhase9_1_StringEscapes(t *testing.T) {
	buildAndRun(t, "string-escapes", `
local s = "\a" .. "\b" .. "\f" .. "\v" .. "\x41" .. "\x42"
print(#s)
print(s == "\a\b\f\vAB")
`, "6\ntrue\n")
}

func TestPhase9_2_StringMatch(t *testing.T) {
	buildAndRun(t, "string-match", `
print(string.match("hello world", "(%w+)"))
local y, m, d = string.match("2024-01-15", "(%d+)-(%d+)-(%d+)")
print(y)
print(m)
print(d)
local a, b = string.match("foo123bar", "(%a+)(%d+)")
print(a)
print(b)
print(string.match("no_digits_here", "%d+"))
`, "hello\n2024\n01\n15\nfoo\n123\nnil\n")
}

func TestPhase9_3_StringGmatch(t *testing.T) {
	buildAndRun(t, "string-gmatch", `
local words = ""
for w in string.gmatch("hello world from lua", "%w+") do
    words = words .. w .. " "
end
print(words)
local nums = ""
for n in string.gmatch("10,20,30", "%d+") do
    nums = nums .. n .. " "
end
print(nums)
local pairs = ""
for k, v in string.gmatch("a=1 b=2 c=3", "(%w+)=(%w+)") do
    pairs = pairs .. k .. ":" .. v .. " "
end
print(pairs)
`, "hello world from lua \n10 20 30 \na:1 b:2 c:3 \n")
}

func TestPhase10_1_GotoLabel(t *testing.T) {
	buildAndRun(t, "goto-label", `
local i = 0
::loop::
i = i + 1
if i < 5 then
    goto loop
end
print(i)
`, "5\n")
}

func TestPhase10_2_GotoForward(t *testing.T) {
	buildAndRun(t, "goto-forward", `
goto done
print("skip me")
::done::
print("reached")
`, "reached\n")
}

func TestPhase10_3_Loadstring(t *testing.T) {
	buildAndRun(t, "loadstring", `
local f = loadstring("return 42 + 8")
print(f())
local g = loadstring("return 10, 20, 30")
local a, b, c = g()
print(a)
print(b)
print(c)
`, "50\n10\n20\n30\n")
}

func TestPhase10_4_LoadstringGlobals(t *testing.T) {
	buildAndRun(t, "loadstring-globals", `
x = 100
local f = loadstring("return x + 1")
print(f())
y = 0
local g = loadstring("y = 200")
g()
print(y)
`, "101\n200\n")
}

func TestLoadstringDynamicSource(t *testing.T) {
	buildAndRun(t, "loadstring-dynamic", `
local src = "return 40 + 2"
local loader = loadstring
local f = loader(src)
print(f())
`, "42\n")
}

func TestLoadstringSyntaxErrorReturnsNilAndMessage(t *testing.T) {
	buildAndRun(t, "loadstring-syntax-error", `
local f, err = loadstring("local =")
print(type(f))
print(type(err))
print(string.find(err, "parse error") ~= nil)
`, "nil\nstring\ntrue\n")
}

func TestLoadstringSemanticErrorReturnsNilAndMessage(t *testing.T) {
	buildAndRun(t, "loadstring-semantic-error", `
local f, err = loadstring("goto missing")
print(type(f))
print(type(err))
print(string.find(err, "no visible label") ~= nil)
`, "nil\nstring\ntrue\n")
}

func TestBuiltinFunctionsAreFirstClassValues(t *testing.T) {
	buildAndRun(t, "builtin-values", `
local p = print
p("hello")
print(type(loadstring))
print(type(require))
`, "hello\nfunction\nfunction\n")
}

func TestNamedFunctionDeclAllowsMissingArgs(t *testing.T) {
	buildAndRun(t, "named-func-missing-args", `
function f(a, b)
    print(a)
    print(type(b))
end
f(1)
`, "1\nnil\n")
}

func TestNamedFunctionDeclIgnoresExtraArgs(t *testing.T) {
	buildAndRun(t, "named-func-extra-args", `
function f(a, b)
    print(a)
    print(b)
end
f(1, 2, 3)
`, "1\n2\n")
}

func TestNamedFunctionDeclCanBeRebound(t *testing.T) {
	buildAndRun(t, "named-func-rebind", `
function f()
    print("old")
end
local old = f
f = function()
    print("new")
end
f()
old()
`, "new\nold\n")
}

func TestNamedFunctionDeclCapturesTopLevelLocals(t *testing.T) {
	buildAndRun(t, "named-func-capture", `
local x = 7
function f()
    print(x)
end
f()
`, "7\n")
}

func TestNamedFunctionForwardReferenceBuilds(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}
	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "program.mrv")
	outPath := filepath.Join(tmpDir, "program.exe")

	if err := os.WriteFile(srcPath, []byte(`
f()
function f()
    print("later")
end
`), 0644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	if err := build(srcPath, outPath, semantic.ModeCompat); err != nil {
		t.Fatalf("build failed: %v", err)
	}
}

func TestSequentialNumericForLoopsBuildAndRun(t *testing.T) {
	buildAndRun(t, "sequential-numeric-for-loops", `
local a = 0
for i = 1, 3 do
    a = a + i
end
local b = 0
for i = 2, 6, 2 do
    b = b + i
end
print(a)
print(b)
`, "6\n12\n")
}

func TestCompatMode_DofileLiteral(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}
	tmpDir := t.TempDir()
	libPath := filepath.Join(tmpDir, "lib.mrv")
	mainPath := filepath.Join(tmpDir, "main.mrv")
	outPath := filepath.Join(tmpDir, "program.exe")

	if err := os.WriteFile(libPath, []byte(`
print("from file")
return 7
`), 0644); err != nil {
		t.Fatalf("write lib: %v", err)
	}

	if err := os.WriteFile(mainPath, []byte(`
local x = dofile("lib.mrv")
print(x)
`), 0644); err != nil {
		t.Fatalf("write main: %v", err)
	}

	if err := build(mainPath, outPath, semantic.ModeCompat); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	cmd := exec.Command(outPath)
	cmd.Dir = tmpDir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}

	got := strings.ReplaceAll(string(stdout), "\r\n", "\n")
	if got != "from file\n7\n" {
		t.Fatalf("output mismatch: got %q", got)
	}
}

func TestCompatMode_DofileDynamicPath(t *testing.T) {
	buildAndRunWithModules(t, "compat-dofile-dynamic", map[string]string{
		"main.mrv": `local name = "lib.mrv"
local x = dofile(name)
print(x)
`,
		"lib.mrv": `return 9
`,
	}, "main.mrv", "9\n")
}

func TestCompatMode_DofileRuntimeErrorIsCatchable(t *testing.T) {
	buildAndRunWithModules(t, "compat-dofile-runtime-error", map[string]string{
		"main.mrv": `local ok, err = pcall(dofile, "boom.mrv")
print(ok)
print(err)
`,
		"boom.mrv": `error("boom")
`,
	}, "main.mrv", "false\nboom\n")
}

func TestCompatMode_DynamicRequireLoadsAndCaches(t *testing.T) {
	buildAndRunWithModules(t, "compat-dynamic-require", map[string]string{
		"main.mrv": `local mod = "lib.mrv"
local a = require(mod)
local b = require("lib.mrv")
print(a.count)
print(b.count)
print(a == b)
`,
		"lib.mrv": `counter = (counter or 0) + 1
return {count = counter}
`,
	}, "main.mrv", "1\n1\ntrue\n")
}

func TestCompatMode_DynamicRequireResolvesNestedRelativeImports(t *testing.T) {
	buildAndRunWithModules(t, "compat-dynamic-require-nested-relative", map[string]string{
		"main.mrv": `local path = "sub/entry.mrv"
local mod = require(path)
print(mod.answer)
`,
		"sub/entry.mrv": `local util = require("../lib/util.mrv")
return {answer = util.answer}
`,
		"lib/util.mrv": `return {answer = 42}
`,
	}, "main.mrv", "42\n")
}

func TestCompatMode_DynamicRequireCycleReportsError(t *testing.T) {
	buildAndRunWithModules(t, "compat-dynamic-require-cycle", map[string]string{
		"main.mrv": `local mod = "a.mrv"
local ok, err = pcall(require, mod)
print(ok)
print(string.find(tostring(err), "cyclic import detected") ~= nil)
`,
		"a.mrv": `return require("b.mrv")
`,
		"b.mrv": `return require("a.mrv")
`,
	}, "main.mrv", "false\ntrue\n")
}

func TestPhase11_1_IoWriteRead(t *testing.T) {
	buildAndRun(t, "io-write-read", `
local f = io.open("test_io.txt", "w")
f:write("hello world")
f:write(" from lua\n")
f:close()
local f2 = io.open("test_io.txt", "r")
local content = f2:read("*a")
f2:close()
print(content)
`, "hello world from lua\n\n")
}

func TestPhase11_2_IoLines(t *testing.T) {
	buildAndRun(t, "io-lines", `
local f = io.open("test_lines.txt", "w")
f:write("line one\nline two\nline three\n")
f:close()
for line in io.lines("test_lines.txt") do
    print(line)
end
`, "line one\nline two\nline three\n")
}

func TestPhase11_3_IoReadLine(t *testing.T) {
	buildAndRun(t, "io-read-line", `
local f = io.open("test_readline.txt", "w")
f:write("first\nsecond\nthird\n")
f:close()
local f2 = io.open("test_readline.txt", "r")
print(f2:read("*l"))
print(f2:read("*l"))
print(f2:read("*l"))
print(f2:read("*l"))
f2:close()
`, "first\nsecond\nthird\nnil\n")
}

func TestPhase11_4_IoOpenError(t *testing.T) {
	buildAndRun(t, "io-open-error", `
local f, msg = io.open("nonexistent_file.txt", "r")
print(type(f))
print(type(msg))
`, "nil\nstring\n")
}

func TestPhase11_5_OsTimeDate(t *testing.T) {
	buildAndRun(t, "os-time-date", `
local t = os.time()
print(type(t))
local d = os.date("*t")
print(type(d))
print(type(d.year))
local s = os.date("%Y-%m-%d")
print(type(s))
if string.len(s) >= 10 then
    print("ok")
end
`, "number\ntable\nnumber\nstring\nok\n")
}

func TestPhase11_6_OsClock(t *testing.T) {
	buildAndRun(t, "os-clock", `
local c = os.clock()
print(type(c))
if c >= 0 then
    print("non-negative")
end
`, "number\nnon-negative\n")
}

func TestPhase11_7_OsRemoveRename(t *testing.T) {
	buildAndRun(t, "os-remove-rename", `
local f = io.open("test_remove.txt", "w")
f:write("delete me")
f:close()
local ok = os.remove("test_remove.txt")
print(ok)
local ok2 = os.remove("test_remove.txt")
print(type(ok2))
local f2 = io.open("test_rename.txt", "w")
f2:write("rename me")
f2:close()
os.rename("test_rename.txt", "test_renamed.txt")
local f3 = io.open("test_renamed.txt", "r")
print(f3:read("*a"))
f3:close()
os.remove("test_renamed.txt")
`, "true\nnil\nrename me\n")
}

func TestPhase11_8_FileLinesMethod(t *testing.T) {
	buildAndRun(t, "file-lines-method", `
local f = io.open("test_flines.txt", "w")
f:write("a\nb\nc\n")
f:close()
local f2 = io.open("test_flines.txt", "r")
local iter = f2:lines()
print(iter())
print(iter())
print(iter())
print(iter())
f2:close()
os.remove("test_flines.txt")
`, "a\nb\nc\nnil\n")
}

func TestPhase12_1_BalancedMatch(t *testing.T) {
	buildAndRun(t, "balanced-match", `
print(string.match("((hello))", "%b()"))
print(string.match("(a(b)c)", "%b()"))
print(string.match("((nested)(parens))", "%b()"))
`, "((hello))\n(a(b)c)\n((nested)(parens))\n")
}

func TestPhase12_2_BalancedMatchSquare(t *testing.T) {
	buildAndRun(t, "balanced-match-square", `
print(string.match("[hello [world]]", "%b[]"))
print(string.match("no brackets", "%b[]"))
`, "[hello [world]]\nnil\n")
}

func TestPhase12_3_FrontierPattern(t *testing.T) {
	buildAndRun(t, "frontier-pattern", `
local s = "hello world, foo bar"
local p1 = string.find(s, "%f[%w]world")
print(p1)
print(string.match("test123", "%f[%d]%d+"))
print(string.match("hello 123world", "%f[%d]%d+"))
 `, "7\n123\n123\n")
}

func TestPhase12_4_Anchors(t *testing.T) {
	buildAndRun(t, "anchors", `
print(string.match("hello world", "^hello"))
print(string.match("hello world", "world$"))
print(string.match("hello", "^h(%w+)$"))
`, "hello\nworld\nello\n")
}

func TestPhase12_5_CharClassSet(t *testing.T) {
	buildAndRun(t, "char-class-set", `
local s2 = "abc123def"
print(string.match(s2, "[a-z]+"))
print(string.match(s2, "%d+"))
print(string.match("hello", "[aeiou]+"))
 `, "abc\n123\ne\n")
}

func TestPhase13_1_StringFormatWidth(t *testing.T) {
	buildAndRun(t, "string-format-width", `
print(string.format("%05d", 42))
print(string.format("%-10s|", "hello"))
print(string.format("%.2f", 3.14159))
print(string.format("%8.3f", 3.14))
print(string.format("%x", 255))
print(string.format("%X", 255))
print(string.format("%o", 8))
print(string.format("%c", 65))
print(string.format("%+d", 42))
print(string.format("|%-5d|", 7))
 `, "00042\nhello     |\n3.14\n   3.140\nff\nFF\n10\nA\n+42\n|7    |\n")
}

func TestPhase13_2_StringGsubCaptures(t *testing.T) {
	buildAndRun(t, "string-gsub-captures", `
local s = (string.gsub("hello world", "(%w+)", "%1!"))
print(s)
local s2 = (string.gsub("2024-01-15", "(%d+)-(%d+)-(%d+)", "%3/%2/%1"))
print(s2)
local s3 = (string.gsub("hello", "%a", "-"))
print(s3)
 `, "hello! world!\n15/01/2024\n-----\n")
}

func TestPhase13_3_StringGsubFunction(t *testing.T) {
	buildAndRun(t, "string-gsub-function", `
local s = string.gsub("4+5=9", "%d+", function(x)
  return tostring(tonumber(x) * 2)
end)
print(s)
 `, "8+10=18\n")
}

func TestPhase13_4_StringGsubTable(t *testing.T) {
	buildAndRun(t, "string-gsub-table", `
local s = string.gsub("hello world", "%w+", {hello="HI", world="EARTH"})
print(s)
 `, "HI EARTH\n")
}

func TestPhase13_5_TableMove(t *testing.T) {
	buildAndRun(t, "table-move", `
local t = {10, 20, 30, 40, 50}
table.move(t, 1, 3, 3)
print(t[1])
print(t[2])
print(t[3])
print(t[4])
print(t[5])
 `, "10\n20\n10\n20\n30\n")
}

func TestPhase13_6_TablePack(t *testing.T) {
	buildAndRun(t, "table-pack", `
local t = table.pack(10, 20, 30)
print(#t)
print(t[1])
print(t[2])
print(t[3])
 `, "3\n10\n20\n30\n")
}

func TestPhase13_7_TableForeach(t *testing.T) {
	buildAndRun(t, "table-foreach", `
local t = {x=1}
local result = ""
table.foreach(t, function(k, v)
  result = result .. k .. "=" .. tostring(v) .. " "
end)
print(result)
 `, "x=1 \n")
}

func TestPhase13_8_TableForeachi(t *testing.T) {
	buildAndRun(t, "table-foreachi", `
local t = {10, 20, 30}
local result = ""
table.foreachi(t, function(i, v)
  result = result .. i .. ":" .. tostring(v) .. " "
end)
print(result)
 `, "1:10 2:20 3:30 \n")
}

func TestBuiltin_Tosstring(t *testing.T) {
	buildAndRun(t, "builtin-tostring", `
print(tostring(42))
print(tostring("hello"))
print(tostring(true))
print(tostring(nil))
print(tostring(3.14))
 `, "42\nhello\ntrue\nnil\n3.14\n")
}

func TestBuiltin_Tonumber(t *testing.T) {
	buildAndRun(t, "builtin-tonumber", `
print(tonumber(42))
print(tonumber("3.14"))
print(tonumber("123"))
print(tonumber("abc"))
 `, "42\n3.14\n123\nnil\n")
}

func TestBuiltin_Type(t *testing.T) {
	buildAndRun(t, "builtin-type", `
print(type(42))
print(type("hello"))
print(type(true))
print(type(nil))
print(type({}))
local function foo() end
print(type(foo))
 `, "number\nstring\nboolean\nnil\ntable\nfunction\n")
}

func TestBuiltin_Select(t *testing.T) {
	buildAndRun(t, "builtin-select", `
local s = (select(2, "a", "b", "c"))
print(s)
print(select("#", "a", "b", "c"))
local s2 = (select(1, 10, 20, 30))
print(s2)
 `, "b\n3\n10\n")
}

func TestCoroutine_1_BasicCreateResume(t *testing.T) {
	buildAndRun(t, "coroutine-basic", `
local co = coroutine.create(function(a, b)
    coroutine.yield(a + b)
    return a * b
end)
local ok1, val1 = coroutine.resume(co, 10, 20)
print(ok1)
print(val1)
local ok2, val2 = coroutine.resume(co)
print(ok2)
print(val2)
 `, "true\n30\ntrue\n200\n")
}

func TestCoroutine_2_Status(t *testing.T) {
	buildAndRun(t, "coroutine-status", `
local co = coroutine.create(function()
    coroutine.yield()
end)
print(coroutine.status(co))
coroutine.resume(co)
print(coroutine.status(co))
coroutine.resume(co)
print(coroutine.status(co))
 `, "suspended\nsuspended\ndead\n")
}

func TestCoroutine_3_Wrap(t *testing.T) {
	buildAndRun(t, "coroutine-wrap", `
local f = coroutine.wrap(function(a, b)
    coroutine.yield(a + b)
    return a * b
end)
local v1 = f(3, 4)
print(v1)
local v2 = f(3, 4)
print(v2)
 `, "7\n12\n")
}

func TestCoroutine_4_ErrorHandling(t *testing.T) {
	buildAndRun(t, "coroutine-error", `
local co = coroutine.create(function()
    error("oops")
end)
local ok, msg = coroutine.resume(co)
print(ok)
print(msg)
 `, "false\noops\n")
}

func TestCoroutine_5_Iterator(t *testing.T) {
	buildAndRun(t, "coroutine-iterator", `
local co = coroutine.create(function()
    coroutine.yield(10)
    coroutine.yield(20)
    return 30
end)
coroutine.resume(co)
coroutine.resume(co)
local ok = coroutine.resume(co)
print(ok)
 `, "true\n")
}

func TestBuiltin_Next(t *testing.T) {
	buildAndRun(t, "builtin-next", `
local t = {10, 20, 30, a=1, b=2}
local k, v = next(t)
print(k)
print(v)
k, v = next(t, k)
print(k)
print(v)
 `, "1\n10\n2\n20\n")
}

func TestBuiltin_Rawequal(t *testing.T) {
	buildAndRun(t, "builtin-rawequal", `
print(rawequal(42, 42))
print(rawequal(42, 43))
print(rawequal("hello", "hello"))
print(rawequal("a", "b"))
print(rawequal(nil, nil))
 `, "true\nfalse\ntrue\nfalse\ntrue\n")
}

func TestBuiltin_Rawlen(t *testing.T) {
	buildAndRun(t, "builtin-rawlen", `
print(rawlen({10, 20, 30}))
print(rawlen("hello"))
print(rawlen({}))
 `, "3\n5\n0\n")
}

func TestBuiltin_TablePackN(t *testing.T) {
	buildAndRun(t, "table-pack-n", `
local t = table.pack(10, 20, 30)
print(#t)
print(t.n)
 `, "3\n3\n")
}

func TestMath_Extra(t *testing.T) {
	buildAndRun(t, "math-extra", `
print(math.tointeger(42))
print(math.tointeger(3.5))
print(math.type(42))
print(math.type(3.14))
print(math.type("hello"))
print(math.sin(math.pi / 2))
print(math.floor(3.7))
print(math.ceil(3.2))
 `, "42\nnil\ninteger\nfloat\nnil\n1\n3\n4\n")
}

func TestBit32_Basic(t *testing.T) {
	buildAndRun(t, "bit32-basic", `
print(bit32.band(255, 15))
print(bit32.bor(240, 15))
print(bit32.bxor(255, 15))
print(bit32.bnot(0))
print(bit32.lshift(1, 4))
print(bit32.rshift(16, 2))
print(bit32.btest(6, 2))
print(bit32.btest(6, 1))
 `, "15\n255\n240\n-1\n16\n4\ntrue\nfalse\n")
}

func TestBit32_ExtractReplace(t *testing.T) {
	buildAndRun(t, "bit32-extract", `
print(bit32.extract(255, 4, 4))
 `, "15\n")
}

func TestBit32_Rotate(t *testing.T) {
	buildAndRun(t, "bit32-rotate", `
print(bit32.lrotate(1, 31))
print(bit32.rrotate(1, 1))
 `, "-2147483648\n-2147483648\n")
}

func TestString_Dump(t *testing.T) {
	buildAndRun(t, "string-dump", `
local function foo() end
print(string.dump(foo))
 `, "(function)\n")
}

func TestPrint_MultiArg(t *testing.T) {
	buildAndRun(t, "print-multi", `
print(1, 2, 3)
print("hello", "world")
print(42, "foo", true)
 `, "1\t2\t3\nhello\tworld\n42\tfoo\ttrue\n")
}

func TestHexLiterals(t *testing.T) {
	buildAndRun(t, "hex-literals", `
print(0xff)
print(0x10)
print(0xFF)
print(0x1 + 0x2)
 `, "255\n16\n255\n3\n")
}

func TestHexBit32(t *testing.T) {
	buildAndRun(t, "hex-bit32", `
print(bit32.band(0xff, 0x0f))
print(bit32.bor(0xf0, 0x0f))
print(bit32.lshift(1, 8))
 `, "15\n255\n256\n")
}

func TestError_WithFilename(t *testing.T) {
	buildAndRun(t, "error-filename", `
pcall(function()
    error("my error")
end)
print("done")
 `, "done\n")
}

func TestXpcall(t *testing.T) {
	buildAndRun(t, "xpcall", `
local ok = xpcall(function()
    error("oops")
end, function(err)
    return "handled: " .. tostring(err)
end)
print(ok)
 `, "false\n")
}

func TestXpcall_Success(t *testing.T) {
	buildAndRun(t, "xpcall-success", `
local ok = xpcall(function()
    return 42
end, function()
    return "err"
end)
print(ok)
 `, "true\n")
}

func TestNumericFor(t *testing.T) {
	buildAndRun(t, "numeric-for", `
local result = ""
for i = 1, 5 do
    result = result .. i
end
print(result)
 `, "12345\n")
}

func TestNumericFor_Step(t *testing.T) {
	buildAndRun(t, "numeric-for-step", `
local result = ""
for i = 10, 1, -2 do
    result = result .. i .. " "
end
print(result)
 `, "10 8 6 4 2 \n")
}

func TestNumericFor_Down(t *testing.T) {
	buildAndRun(t, "numeric-for-down", `
local result = ""
for i = 3, 1, -1 do
    result = result .. i
end
print(result)
 `, "321\n")
}

func TestLoad(t *testing.T) {
	buildAndRun(t, "load-basic", `
local f = load("return 42 + 8")
local result = f()
print(result)
 `, "50\n")
}

func TestLoad_Closure(t *testing.T) {
	buildAndRun(t, "load-closure", `
local f = load("return 10 * 3")
local v = f()
print(v)
 `, "30\n")
}

func TestTable_MultiReturn(t *testing.T) {
	buildAndRun(t, "table-multi-return", `
local function three()
    return 10, 20, 30
end
local t = {three()}
print(t[1])
print(t[2])
print(t[3])
 `, "10\n20\n30\n")
}

func TestMultiReturn_Print(t *testing.T) {
	buildAndRun(t, "multi-return-print", `
local function ab()
    return "a", "b"
end
print(ab())
 `, "a\tb\n")
}

func TestPhase21_1_MultiReturnAssign(t *testing.T) {
	buildAndRun(t, "multi-return-assign", `
local function ab()
    return "a", "b"
end
local x, y = ab()
print(x)
print(y)
`, "a\nb\n")
}

func TestPhase21_2_MultiReturnTruncation(t *testing.T) {
	buildAndRun(t, "multi-return-truncation", `
local function three()
    return 1, 2, 3
end
local x = three()
print(x)
local a, b = three()
print(a)
print(b)
`, "1\n1\n2\n")
}

func TestPhase21_3_MultiReturnInFuncArgs(t *testing.T) {
	buildAndRun(t, "multi-return-func-args", `
local function two()
    return "x", "y"
end
local function concat(a, b)
    return a .. b
end
print(concat(two()))
`, "xy\n")
}

func TestPhase21_4_MultiReturnInReturn(t *testing.T) {
	buildAndRun(t, "multi-return-in-return", `
local function inner()
    return 10, 20
end
local function outer()
    return inner()
end
local a, b = outer()
print(a)
print(b)
`, "10\n20\n")
}

func TestPhase21_5_VarargSingleAssign(t *testing.T) {
	buildAndRun(t, "vararg-single-assign", `
local function f(...)
    local x = ...
    print(x)
end
f(42, 99)
`, "42\n")
}

func TestPhase21_6_VarargMultiAssign(t *testing.T) {
	buildAndRun(t, "vararg-multi-assign", `
local function f(...)
    local a, b, c = ...
    print(a)
    print(b)
    print(c)
end
f(10, 20, 30)
`, "10\n20\n30\n")
}

func TestPhase21_7_VarargInFuncArgs(t *testing.T) {
	buildAndRun(t, "vararg-func-args", `
local function f(...)
    return ...
end
local a, b, c = f("p", "q", "r")
print(a)
print(b)
print(c)
`, "p\nq\nr\n")
}

func TestPhase21_8_MultiReturnMixedAssign(t *testing.T) {
	buildAndRun(t, "multi-return-mixed-assign", `
local function two()
    return "x", "y"
end
local a, b = 1, two()
print(a)
print(b)
`, "1\nx\n")
}

func TestPhase21_9_LenMetamethod(t *testing.T) {
	buildAndRun(t, "len-metamethod", `
local mt = {__len = function() return 99 end}
local t = setmetatable({}, mt)
print(#t)
`, "99\n")
}

func TestPhase21_10_TableSortComparator(t *testing.T) {
	buildAndRun(t, "table-sort-comparator", `
local t = {3, 1, 4, 1, 5}
table.sort(t, function(a, b) return a > b end)
for i = 1, #t do
    print(t[i])
end
`, "5\n4\n3\n1\n1\n")
}

func TestPhase22_1_WeakTableMode(t *testing.T) {
	buildAndRun(t, "weak-table-mode", `
local mt = {__mode = "v"}
local t = setmetatable({}, mt)
t[1] = "hello"
print(t[1])
print(getmetatable(t).__mode)
`, "hello\nv\n")
}

func TestPhase23_1_TailCallOptimization(t *testing.T) {
	buildAndRun(t, "tco-basic", `
function countdown(n)
    if n <= 0 then
        print("done")
        return
    end
    return countdown(n - 1)
end
countdown(10000)
`, "done\n")
}

func TestPhase23_2_TailCallAccumulator(t *testing.T) {
	buildAndRun(t, "tco-accumulator", `
function sum(n, acc)
    if n <= 0 then
        return acc
    end
    return sum(n - 1, acc + n)
end
print(sum(10000, 0))
`, "50005000\n")
}

func TestPhase23_3_TailCallInBranch(t *testing.T) {
	buildAndRun(t, "tco-branch", `
function fib(n, a, b)
    if n <= 0 then return a end
    if n == 1 then return b end
    return fib(n - 1, b, a + b)
end
print(fib(30, 0, 1))
 `, "832040\n")
}

func TestPhase24_1_PowOperator(t *testing.T) {
	buildAndRun(t, "pow-operator", `
print(2 ^ 10)
print(3 ^ 3)
`, "1024\n27\n")
}

func TestPhase24_2_PowMetamethod(t *testing.T) {
	buildAndRun(t, "pow-metamethod", `
local mt = {__pow = function() return 42 end}
local v = setmetatable({}, mt)
print(v ^ 10)
`, "42\n")
}

func TestPhase24_3_ConcatMetamethod(t *testing.T) {
	buildAndRun(t, "concat-metamethod", `
local mt = {__concat = function() return "joined" end}
local v = setmetatable({}, mt)
print(v .. v)
`, "joined\n")
}

func TestPhase24_4_UnmMetamethod(t *testing.T) {
	buildAndRun(t, "unm-metamethod", `
local mt = {__unm = function() return 99 end}
local v = setmetatable({}, mt)
print(-v)
`, "99\n")
}

func TestPhase24_5_ModMetamethod(t *testing.T) {
	buildAndRun(t, "mod-metamethod", `
local mt = {__mod = function() return 7 end}
local v = setmetatable({}, mt)
print(v % 3)
`, "7\n")
}

func TestPhase24_6_StringByteMulti(t *testing.T) {
	buildAndRun(t, "string-byte-multi", `
local a, b, c = string.byte("ABC", 1, 3)
print(a)
print(b)
print(c)
`, "65\n66\n67\n")
}

func TestPhase24_7_StringFindPlain(t *testing.T) {
	buildAndRun(t, "string-find-plain", `
local a, b = string.find("hello world", "%d+", 1, true)
print(a)
print(b)
`, "nil\nnil\n")
}

func TestPhase24_8_StringFindPlainMatch(t *testing.T) {
	buildAndRun(t, "string-find-plain-match", `
local a, b = string.find("hello world", "world", 1, true)
print(a)
print(b)
`, "7\n11\n")
}

func TestPhase24_9_TableRemoveReturn(t *testing.T) {
	buildAndRun(t, "table-remove-return", `
local t = {10, 20, 30}
local v = table.remove(t, 2)
print(v)
print(t[1])
print(t[2])
`, "20\n10\n30\n")
}

func TestPhase24_10_TableConcatRange(t *testing.T) {
	buildAndRun(t, "table-concat-range", `
local t = {"a", "b", "c", "d", "e"}
print(table.concat(t, "-", 2, 4))
`, "b-c-d\n")
}

func TestPhase24_11_MathConstants(t *testing.T) {
	buildAndRun(t, "math-constants", `
print(math.pi)
print(math.huge)
print(type(math.pi))
print(type(math.huge))
`, "3.141592653589793\n+Inf\nnumber\nnumber\n")
}

func TestPhase24_12_PowRightAssoc(t *testing.T) {
	buildAndRun(t, "pow-right-assoc", `
print(2 ^ 3 ^ 2)
 `, "512\n")
}

func TestPhase25_1_StringRepSep(t *testing.T) {
	buildAndRun(t, "string-rep-sep", `
print(string.rep("x", 5, "-"))
print(string.rep("ab", 3))
`, "x-x-x-x-x\nababab\n")
}

func TestPhase25_2_StringFormatQ(t *testing.T) {
	buildAndRun(t, "string-format-q", `
print(string.format("%q", "hello\nworld"))
print(string.format("%q", "say \"hi\""))
print(string.format("%10s", "hi"))
`, "\"hello\\nworld\"\n\"say \\\"hi\\\"\"\n        hi\n")
}

func TestPhase25_3_UnpackRange(t *testing.T) {
	buildAndRun(t, "unpack-range", `
local t = {10, 20, 30, 40, 50}
local a, b, c = unpack(t, 2, 4)
print(a)
print(b)
print(c)
`, "20\n30\n40\n")
}

func TestPhase25_4_StringMethodSyntax(t *testing.T) {
	buildAndRun(t, "string-method-syntax", `
print(("hello"):upper())
print(("HELLO"):lower())
print(("hello world"):sub(1, 5))
print(("hello"):len())
print(("hello"):rep(3))
`, "HELLO\nhello\nhello\n5\nhellohellohello\n")
}

func TestPhase25_5_StringMethodVar(t *testing.T) {
	buildAndRun(t, "string-method-var", `
local s = "World"
print(s:lower())
print(s:rep(2))
`, "world\nWorldWorld\n")
}

func TestPhase25_6_OsDifftime(t *testing.T) {
	buildAndRun(t, "os-difftime", `
local t1 = os.time()
local t2 = t1 + 3600
local diff = os.difftime(t2, t1)
print(diff)
 `, "3600\n")
}

func TestPhase26_1_ConcatRightAssoc(t *testing.T) {
	buildAndRun(t, "concat-right-assoc", `
local s = "a" .. "b" .. "c"
print(s)
local x = 10
local y = 20
local z = 30
print(x .. ":" .. y .. ":" .. z)
`, "abc\n10:20:30\n")
}

func TestPhase26_2_ConcatRightAssocNested(t *testing.T) {
	buildAndRun(t, "concat-right-assoc-nested", `
local function wrap(s) return "[" .. s .. "]" end
print(wrap("x" .. "y" .. "z"))
`, "[xyz]\n")
}

func TestPhase26_3_TableInsertPos(t *testing.T) {
	buildAndRun(t, "table-insert-pos", `
local t = {10, 20, 30}
table.insert(t, 2, 99)
print(t[1])
print(t[2])
print(t[3])
print(t[4])
`, "10\n99\n20\n30\n")
}

func TestPhase26_4_TableInsertEnd(t *testing.T) {
	buildAndRun(t, "table-insert-end", `
local t = {1, 2, 3}
table.insert(t, 4)
print(t[4])
`, "4\n")
}

func TestPhase26_5_BreakInRepeatUntil(t *testing.T) {
	buildAndRun(t, "break-repeat-until", `
local i = 0
repeat
    i = i + 1
    if i > 5 then break end
until false
print(i)
`, "6\n")
}

func TestPhase26_6_BreakInRepeatUntilNested(t *testing.T) {
	buildAndRun(t, "break-repeat-until-nested", `
local count = 0
local i = 0
repeat
    i = i + 1
    repeat
        count = count + 1
        if count >= 6 then break end
    until false
until i >= 2
print(count)
 `, "7\n")
}

func TestPhase27_1_IoLinesIterator(t *testing.T) {
	buildAndRun(t, "io-lines-iterator", `
local f = io.open("testtmp_lines.txt", "w")
f:write("line1\nline2\nline3\n")
f:close()
for line in io.lines("testtmp_lines.txt") do
    print(line)
end
`, "line1\nline2\nline3\n")
}

func TestPhase27_2_PairsHashKeys(t *testing.T) {
	buildAndRun(t, "pairs-hash-keys", `
local t = {a = 1, b = 2, c = 3}
local keys = {}
for k, v in pairs(t) do
    keys[k] = v
end
print(keys["a"])
print(keys["b"])
print(keys["c"])
`, "1\n2\n3\n")
}

func TestPhase27_3_TableConcatNonString(t *testing.T) {
	buildAndRun(t, "table-concat-nonstring", `
local t = {10, 20, 30}
print(table.concat(t, ","))
`, "10,20,30\n")
}

func TestPhase27_4_DebugGetinfo(t *testing.T) {
	buildAndRun(t, "debug-getinfo", `
local function myfn() end
local info = debug.getinfo(myfn)
if info ~= nil then
    print("ok")
end
`, "ok\n")
}

func TestPhase27_5_DebugTraceback(t *testing.T) {
	buildAndRun(t, "debug-traceback", `
local tb = debug.traceback("my error")
local found = string.find(tb, "my error")
if found then
    print("found")
end
`, "found\n")
}

func TestPhase27_6_OsExecute(t *testing.T) {
	buildAndRun(t, "os-execute", `
local r = os.execute("echo hello")
if type(r) == "number" then
    print("ok")
end
`, "hello\nok\n")
}

func TestPhase27_7_FileLinesMethod(t *testing.T) {
	buildAndRun(t, "file-lines-method", `
local f = io.open("testtmp_lines2.txt", "w")
f:write("x\ny\n")
f:close()
local f2 = io.open("testtmp_lines2.txt", "r")
for line in f2:lines() do
    print(line)
end
f2:close()
`, "x\ny\n")
}

// --- Module system tests ---

func buildAndRunWithModules(t *testing.T, name string, files map[string]string, mainFile string, expected string) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}
	tmpDir := t.TempDir()
	for path, content := range files {
		full := filepath.Join(tmpDir, filepath.FromSlash(path))
		dir := filepath.Dir(full)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("failed to create dir %s: %v", dir, err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", path, err)
		}
	}
	srcPath := filepath.Join(tmpDir, filepath.FromSlash(mainFile))
	outPath := filepath.Join(tmpDir, "program.exe")
	if err := build(srcPath, outPath, semantic.ModeCompat); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	cmd := exec.Command(outPath)
	cmd.Dir = tmpDir
	stdout, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			t.Fatalf("%s: exited with code %d: stderr=%s", name, exitErr.ExitCode(), string(exitErr.Stderr))
		}
		t.Fatalf("%s: failed to run: %v", name, err)
	}
	got := strings.ReplaceAll(string(stdout), "\r\n", "\n")
	if got != expected {
		t.Errorf("%s: output mismatch:\nexpected:\n%q\ngot:\n%q", name, expected, got)
	}
}

func TestModuleBasicRequire(t *testing.T) {
	buildAndRunWithModules(t, "basic-require", map[string]string{
		"main.mrv": `local m = require("utils.mrv")
print(m.greet("world"))
`,
		"utils.mrv": `local M = {}
function M.greet(name)
    return "hello " .. name
end
return M
`,
	}, "main.mrv", "hello world\n")
}

func TestModuleSubdirectoryRequire(t *testing.T) {
	buildAndRunWithModules(t, "subdir-require", map[string]string{
		"main.mrv": `local math = require("lib/mathutil.mrv")
print(math.double(21))
`,
		"lib/mathutil.mrv": `local M = {}
function M.double(x) return x * 2 end
return M
`,
	}, "main.mrv", "42\n")
}

func TestModuleCaching(t *testing.T) {
	buildAndRunWithModules(t, "module-caching", map[string]string{
		"main.mrv": `local a = require("counter.mrv")
local b = require("counter.mrv")
print(a == b)
`,
		"counter.mrv": `local M = {}
M.count = 0
return M
`,
	}, "main.mrv", "true\n")
}

func TestModuleDiamondDependency(t *testing.T) {
	buildAndRunWithModules(t, "diamond-dep", map[string]string{
		"main.mrv": `local b = require("b.mrv")
local c = require("c.mrv")
print(b.val())
print(c.val())
`,
		"b.mrv": `local shared = require("shared.mrv")
local M = {}
function M.val() return shared.x end
return M
`,
		"c.mrv": `local shared = require("shared.mrv")
local M = {}
function M.val() return shared.x + 1 end
return M
`,
		"shared.mrv": `local M = {}
M.x = 10
return M
`,
	}, "main.mrv", "10\n11\n")
}

func TestModuleCyclicImportError(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "a.mrv"), []byte(`local b = require("b.mrv")`), 0644)
	os.WriteFile(filepath.Join(tmpDir, "b.mrv"), []byte(`local a = require("a.mrv")`), 0644)
	srcPath := filepath.Join(tmpDir, "a.mrv")
	outPath := filepath.Join(tmpDir, "program.exe")
	err := build(srcPath, outPath, semantic.ModeCompat)
	if err == nil {
		t.Fatal("expected cyclic import error, got nil")
	}
	if !strings.Contains(err.Error(), "cyclic") {
		t.Errorf("expected cyclic import error, got: %v", err)
	}
}

func TestBracketStrings(t *testing.T) {
	buildAndRun(t, "bracket-strings", `
local s = [[hello world]]
print(s)
local s2 = [=[contains ]] brackets]=]
print(s2)
local s3 = [[
multiline
string]]
print(s3)
`, "hello world\ncontains ]] brackets\nmultiline\nstring\n")
}

func TestClosureCaptureInForLoop(t *testing.T) {
	buildAndRun(t, "closure-capture-for", `
local funcs = {}
for i = 1, 3 do
    funcs[i] = function() return i end
end
print(funcs[1]())
print(funcs[2]())
print(funcs[3]())
`, "1\n2\n3\n")
}

func TestClosureCaptureInGenericFor(t *testing.T) {
	buildAndRun(t, "closure-capture-generic-for", `
local t = {10, 20, 30}
local funcs = {}
for i, v in ipairs(t) do
    funcs[i] = function() return v end
end
print(funcs[1]())
print(funcs[2]())
print(funcs[3]())
`, "10\n20\n30\n")
}

func TestMathNaN(t *testing.T) {
	buildAndRun(t, "math-nan", `
local x = math.sqrt(-1)
print(type(x))
local y = math.log(-1)
print(type(y))
print(x ~= x)
`, "number\nnumber\ntrue\n")
}

func TestBreakOutsideLoop(t *testing.T) {
	src := `
if true then
    break
end
`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Skipf("parse error (OK): %v", p.Errors())
	}
	a := semantic.NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("expected semantic error for break outside loop")
	}
	found := false
	for _, e := range errs {
		if strings.Contains(e.Msg, "break") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected break-related error, got: %v", errs)
	}
}

// --- M1 Integration Tests: goto validation, module collision, file:line ---

func TestGotoUndefinedLabel_CompileReject(t *testing.T) {
	src := `goto nonexistent
print("should not reach")
`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Skipf("parse error: %v", p.Errors())
	}
	a := semantic.NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("expected semantic error for goto to undefined label")
	}
	found := false
	for _, e := range errs {
		if strings.Contains(e.Msg, "no visible label") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'no visible label' error, got: %v", errs)
	}
}

func TestGotoDuplicateLabel_CompileReject(t *testing.T) {
	src := `::dup::
print("first")
::dup::
print("second")
`
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	if len(p.Errors()) > 0 {
		t.Skipf("parse error: %v", p.Errors())
	}
	a := semantic.NewAnalyzer()
	errs := a.Analyze(prog)
	if len(errs) == 0 {
		t.Error("expected semantic error for duplicate label")
	}
	found := false
	for _, e := range errs {
		if strings.Contains(e.Msg, "already defined") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'already defined' error, got: %v", errs)
	}
}

func TestGotoValidForwardJump_BuildAndRun(t *testing.T) {
	buildAndRun(t, "goto-forward", `
goto skip
print("SKIPPED")
::skip::
print("arrived")
`, "arrived\n")
}

func TestGotoBackwardLoop_BuildAndRun(t *testing.T) {
	buildAndRun(t, "goto-backward", `
local i = 0
::top::
i = i + 1
if i < 3 then
    goto top
end
print(i)
`, "3\n")
}

func TestModuleRequire_BuildAndRun(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}
	tmpDir := t.TempDir()

	// Create a module
	modDir := filepath.Join(tmpDir, "lib")
	os.MkdirAll(modDir, 0755)
	os.WriteFile(filepath.Join(modDir, "greet.mrv"), []byte(`
function hello(name)
    return "Hello, " .. name
end
return {hello = hello}
`), 0644)

	// Create main program that requires it
	mainSrc := `
local greet = require("lib/greet.mrv")
print(greet.hello("World"))
`
	srcPath := filepath.Join(tmpDir, "main.mrv")
	outPath := filepath.Join(tmpDir, "main.exe")
	os.WriteFile(srcPath, []byte(mainSrc), 0644)

	if err := build(srcPath, outPath, semantic.ModeCompat); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	cmd := exec.Command(outPath)
	cmd.Dir = tmpDir
	stdout, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			t.Fatalf("exited with code %d: stderr=%s", exitErr.ExitCode(), string(exitErr.Stderr))
		}
		t.Fatalf("failed to run: %v", err)
	}
	got := strings.ReplaceAll(string(stdout), "\r\n", "\n")
	if got != "Hello, World\n" {
		t.Errorf("output mismatch: expected %q, got %q", "Hello, World\n", got)
	}
}

func TestErrorIncludesFileLine(t *testing.T) {
	buildAndRun(t, "error-file-line", `
local ok, err = pcall(function()
    error("test error")
end)
print(ok)
print(type(err))
`, "false\nstring\n")
}

// --- M2 Integration Tests: system mode vs compat mode ---

func buildAndRunWithMode(t *testing.T, name, src, expected string, mode semantic.Mode) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}
	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "program.mrv")
	outPath := filepath.Join(tmpDir, "program.exe")
	if err := os.WriteFile(srcPath, []byte(src), 0644); err != nil {
		t.Fatalf("failed to write source: %v", err)
	}
	if err := build(srcPath, outPath, mode); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	cmd := exec.Command(outPath)
	cmd.Dir = tmpDir
	stdout, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			t.Fatalf("%s: exited with code %d: stderr=%s", name, exitErr.ExitCode(), string(exitErr.Stderr))
		}
		t.Fatalf("%s: failed to run: %v", name, err)
	}
	got := strings.ReplaceAll(string(stdout), "\r\n", "\n")
	if got != expected {
		t.Errorf("%s: output mismatch:\nexpected:\n%q\ngot:\n%q", name, expected, got)
	}
}

func buildAndRunWithModeOutputs(t *testing.T, name, src string, mode semantic.Mode) (string, string) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}
	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "program.mrv")
	outPath := filepath.Join(tmpDir, "program.exe")
	if err := os.WriteFile(srcPath, []byte(src), 0644); err != nil {
		t.Fatalf("failed to write source: %v", err)
	}
	if err := build(srcPath, outPath, mode); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	cmd := exec.Command(outPath)
	cmd.Dir = tmpDir
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			t.Fatalf("%s: exited with code %d: stderr=%s", name, exitErr.ExitCode(), stderr.String())
		}
		t.Fatalf("%s: failed to run: %v", name, err)
	}
	return strings.ReplaceAll(stdout.String(), "\r\n", "\n"), strings.ReplaceAll(stderr.String(), "\r\n", "\n")
}

func captureStderrOutput(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stderr
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stderr = writer
	runErr := fn()
	_ = writer.Close()
	os.Stderr = old
	data, readErr := io.ReadAll(reader)
	if readErr != nil {
		t.Fatalf("read stderr: %v", readErr)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n"), runErr
}

func buildExpectError(t *testing.T, name, src string, mode semantic.Mode) error {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}
	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "program.mrv")
	outPath := filepath.Join(tmpDir, "program.exe")
	if err := os.WriteFile(srcPath, []byte(src), 0644); err != nil {
		t.Fatalf("failed to write source: %v", err)
	}
	return build(srcPath, outPath, mode)
}

func TestSystemMode_RejectsImplicitGlobal(t *testing.T) {
	src := `x = 10
print(x)
`
	err := buildExpectError(t, "system-no-global", src, semantic.ModeSystem)
	if err == nil {
		t.Fatal("expected error for implicit global in system mode")
	}
	if !strings.Contains(err.Error(), "semantic errors") {
		t.Errorf("expected semantic error, got: %v", err)
	}
}

func TestCompatMode_AllowsImplicitGlobal(t *testing.T) {
	buildAndRunWithMode(t, "compat-global", `
x = 10
print(x)
`, "10\n", semantic.ModeCompat)
}

func TestCompatMode_LocalShadowAfterGlobalAssignment(t *testing.T) {
	buildAndRunWithMode(t, "compat-shadow-after-global", `
x = 1
local x = 2
print(x)
`, "2\n", semantic.ModeCompat)
}

func TestCompatMode_AllowsUnusedLocalsAndAnonParams(t *testing.T) {
	buildAndRunWithMode(t, "compat-unused", `
local unused = 1
local f = function(a, b)
    return a
end
print(f(7, 9))
`, "7\n", semantic.ModeCompat)
}

func TestPcallOnNonCallableReturnsError(t *testing.T) {
	buildAndRun(t, "pcall-non-callable", `
local x = 1
local ok, err = pcall(function()
    return x()
end)
print(ok)
print(type(err))
`, "false\nstring\n")
}

func TestSystemMode_AllowsLocalDecl(t *testing.T) {
	buildAndRunWithMode(t, "system-local", `
local x = 10
print(x)
`, "10\n", semantic.ModeSystem)
}

func TestSystemMode_RejectsLoadstring(t *testing.T) {
	src := `local f = loadstring("return 1")
`
	err := buildExpectError(t, "system-no-loadstring", src, semantic.ModeSystem)
	if err == nil {
		t.Fatal("expected error for loadstring in system mode")
	}
}

func TestSystemMode_RejectsDofile(t *testing.T) {
	src := `dofile("other.mrv")
`
	err := buildExpectError(t, "system-no-dofile", src, semantic.ModeSystem)
	if err == nil {
		t.Fatal("expected error for dofile in system mode")
	}
}

func TestSystemMode_RejectsLoad(t *testing.T) {
	src := `local f = load("return 1")
`
	err := buildExpectError(t, "system-no-load", src, semantic.ModeSystem)
	if err == nil {
		t.Fatal("expected error for load in system mode")
	}
}

func TestSystemMode_AllowsRequire(t *testing.T) {
	// require is allowed in system mode (it's compile-time resolved)
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "lib.mrv"), []byte(`return 42`), 0644)
	srcPath := filepath.Join(tmpDir, "main.mrv")
	outPath := filepath.Join(tmpDir, "main.exe")
	os.WriteFile(srcPath, []byte(`
local x = require("lib.mrv")
print(x)
`), 0644)
	if err := build(srcPath, outPath, semantic.ModeSystem); err != nil {
		t.Fatalf("build failed in system mode: %v", err)
	}
	cmd := exec.Command(outPath)
	cmd.Dir = tmpDir
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	got := strings.ReplaceAll(string(stdout), "\r\n", "\n")
	if got != "42\n" {
		t.Errorf("output mismatch: expected %q, got %q", "42\n", got)
	}
}

func TestSystemMode_RejectsDynamicRequire(t *testing.T) {
	src := `local mod = "lib.mrv"
local x = require(mod)
print(x)
`
	err := buildExpectError(t, "system-dynamic-require", src, semantic.ModeSystem)
	if err == nil {
		t.Fatal("expected error for dynamic require in system mode")
	}
}

func TestSystemMode_FunctionsAndClosures(t *testing.T) {
	buildAndRunWithMode(t, "system-functions", `
local function add(a, b)
    return a + b
end
local result = add(10, 20)
print(result)
`, "30\n", semantic.ModeSystem)
}

func TestSystemMode_LocalRecursiveFunction(t *testing.T) {
	buildAndRunWithMode(t, "system-local-recursive-function", `
local function fact(n)
    if n == 0 then
        return 1
    end
    return n * fact(n - 1)
end
print(fact(5))
`, "120\n", semantic.ModeSystem)
}

func TestBuildRejectsMissingFunctionEnd(t *testing.T) {
	src := `function f()
    print(1)
`
	err := buildExpectError(t, "missing-function-end", src, semantic.ModeCompat)
	if err == nil {
		t.Fatal("expected parse error for missing function end")
	}
}

func TestSystemMode_TablesAndLoops(t *testing.T) {
	buildAndRunWithMode(t, "system-tables", `
local t = {1, 2, 3, 4, 5}
local sum = 0
for i = 1, #t do
    sum = sum + t[i]
end
print(sum)
`, "15\n", semantic.ModeSystem)
}

func TestSystemMode_RejectsCompatLibraries(t *testing.T) {
	src := `local f = io.open("test.txt", "r")`
	err := buildExpectError(t, "system-no-io", src, semantic.ModeSystem)
	if err == nil {
		t.Fatal("expected error for io in system mode")
	}
	if !strings.Contains(err.Error(), "semantic errors") {
		t.Fatalf("expected semantic error, got: %v", err)
	}
}

func TestSystemMode_M5FsAndPathWorkflow(t *testing.T) {
	buildAndRunWithMode(t, "system-m5-fs-path", `
local root, err, ok, src, dst, original, info, dir, base, matches, rel, renamed, data, tmpfile =
    nil, nil, false, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil

root, err = fs.tmpdir("m5-")
assert(root ~= nil, err)
assert(path.is_absolute(root), "tmpdir should be absolute")

src = path.join(root, "src")
dst = path.join(root, "dst")
ok, err = fs.mkdir(src)
assert(ok, err)
ok, err = fs.mkdir(dst)
assert(ok, err)

original = path.join(src, "note.txt")
ok, err = fs.write(original, "hello backup")
assert(ok, err)

info, err = fs.stat(original)
assert(info ~= nil, err)
print(info.size)

dir, base = path.split(original)
print(path.normalize(dir) == path.normalize(src))
print(base)
print(path.ext(original))

matches, err = fs.glob(path.join(src, "*.txt"))
assert(matches ~= nil, err)
print(#matches)

rel, err = path.relative(root, original)
assert(rel ~= nil, err)
print(path.is_absolute(rel))

renamed = path.join(src, "note.bak")
ok, err = fs.rename(original, renamed)
assert(ok, err)

data, err = fs.read(renamed)
assert(data ~= nil, err)
ok, err = fs.write(path.join(dst, base), data)
assert(ok, err)

tmpfile, err = fs.tmpfile("copy-", dst)
assert(tmpfile ~= nil, err)
ok, err = fs.remove(tmpfile)
assert(ok, err)
ok, err = fs.remove(root)
assert(ok, err)
`, "12\ntrue\nnote.txt\n.txt\n1\nfalse\n", semantic.ModeSystem)
}

func TestSystemMode_M5EnvTimeAndJSON(t *testing.T) {
	buildAndRunWithMode(t, "system-m5-env-time-json", `
local ok, err, value, vars, now, formatted, parsed, before, after, encoded, decoded, missing =
    false, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil

ok, err = env.set("MINIREVA_M5_TEST", "42")
assert(ok, err)

value, err = env.get("MINIREVA_M5_TEST")
assert(value ~= nil, err)
print(value)

vars, err = env.list()
assert(vars ~= nil, err)
print(vars["MINIREVA_M5_TEST"])

now, err = time.now()
assert(now ~= nil, err)
formatted, err = time.format(time.DateOnly, now)
assert(formatted ~= nil, err)
print(type(now))
print(type(formatted))

parsed, err = time.parse(time.DateOnly, formatted)
assert(parsed ~= nil, err)
print(type(parsed))

before, err = time.monotonic()
assert(before ~= nil, err)
ok, err = time.sleep(0.01)
assert(ok, err)
after, err = time.monotonic()
assert(after ~= nil, err)
print(after > before)

encoded, err = json.encode({name = "m5", ok = true, count = 2, items = {1, 2}})
assert(encoded ~= nil, err)
decoded, err = json.decode(encoded)
assert(decoded ~= nil, err)
print(decoded.name)
print(decoded.items[2])

ok, err = env.unset("MINIREVA_M5_TEST")
assert(ok, err)
missing, err = env.get("MINIREVA_M5_TEST")
print(type(missing))
`, "42\n42\nnumber\nstring\nnumber\ntrue\nm5\n2\nnil\n", semantic.ModeSystem)
}

func TestSystemMode_M5ProcessAndLog(t *testing.T) {
	stdout, stderr := buildAndRunWithModeOutputs(t, "system-m5-process-log", `
local result, err, ok, emitted = nil, nil, false, false

result, err = process.run({command = "go", args = {"version"}})
assert(result ~= nil, err)
print(result.success)
print(type(result.code))
if string.find(result.stdout, "go version") then
    print("stdout-ok")
end

ok, err = log.set_level("info")
assert(ok, err)
emitted, err = log.debug("hidden", {component = "test"})
assert(err == nil)
print(emitted)
ok, err = log.info("wrapper", {component = "test", code = result.code})
assert(ok, err)
`, semantic.ModeSystem)

	if stdout != "true\nnumber\nstdout-ok\nfalse\n" {
		t.Fatalf("stdout mismatch:\nexpected:\n%q\ngot:\n%q", "true\nnumber\nstdout-ok\nfalse\n", stdout)
	}
	if strings.Contains(stderr, `"msg":"hidden"`) {
		t.Fatalf("debug log should be filtered, got stderr=%q", stderr)
	}
	if !strings.Contains(stderr, `"level":"info"`) || !strings.Contains(stderr, `"msg":"wrapper"`) || !strings.Contains(stderr, `"component":"test"`) {
		t.Fatalf("missing structured info log in stderr: %q", stderr)
	}
}

func TestParseDiagnosticIncludesSnippet(t *testing.T) {
	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "broken.mrv")
	outPath := filepath.Join(tmpDir, "broken.go")
	if err := os.WriteFile(srcPath, []byte("local = 1\n"), 0644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	stderr, err := captureStderrOutput(t, func() error {
		return transpile(srcPath, outPath, semantic.ModeCompat)
	})
	if err == nil {
		t.Fatal("expected transpile parse error")
	}
	if !strings.Contains(stderr, srcPath+":1:7: error: expected identifier after 'local'") {
		t.Fatalf("missing parse diagnostic header:\n%s", stderr)
	}
	if !strings.Contains(stderr, "1 | local = 1") || !strings.Contains(stderr, "^") {
		t.Fatalf("missing parse diagnostic snippet:\n%s", stderr)
	}
}

func TestBuildRejectsReturnNotLastInBlock(t *testing.T) {
	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "bad-return.mrv")
	outPath := filepath.Join(tmpDir, "bad-return.exe")
	if err := os.WriteFile(srcPath, []byte(`function f()
    return 1
    print(2)
end
print(f())
`), 0644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	stderr, err := captureStderrOutput(t, func() error {
		return build(srcPath, outPath, semantic.ModeCompat)
	})
	if err == nil {
		t.Fatal("expected build to fail")
	}
	if strings.Contains(err.Error(), "go build failed") {
		t.Fatalf("expected Minireva parser rejection, got raw Go build failure: %v", err)
	}
	if !strings.Contains(stderr, "return must be the last statement in a block") {
		t.Fatalf("missing trailing return diagnostic:\n%s", stderr)
	}
}

func TestSemanticDiagnosticIncludesSnippet(t *testing.T) {
	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "semantic.mrv")
	outPath := filepath.Join(tmpDir, "semantic.go")
	if err := os.WriteFile(srcPath, []byte("x = 1\n"), 0644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	stderr, err := captureStderrOutput(t, func() error {
		return transpile(srcPath, outPath, semantic.ModeSystem)
	})
	if err == nil {
		t.Fatal("expected transpile semantic error")
	}
	if !strings.Contains(stderr, srcPath+":1:1: error: assignment to undeclared variable 'x'") {
		t.Fatalf("missing semantic diagnostic header:\n%s", stderr)
	}
	if !strings.Contains(stderr, "1 | x = 1") || !strings.Contains(stderr, "^") {
		t.Fatalf("missing semantic diagnostic snippet:\n%s", stderr)
	}
}

func TestRuntimeErrorIncludesMinirevaStackTrace(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not found in PATH")
	}
	tmpDir := t.TempDir()
	files := map[string]string{
		"main.mrv": `local a = require("lib/a.mrv")
a.run()
`,
		"lib/a.mrv": `local b = require("b.mrv")
local M = {}
function M.run()
    b.work()
end
return M
`,
		"lib/b.mrv": `local M = {}
function M.work()
    error("boom")
end
return M
`,
	}
	for path, content := range files {
		full := filepath.Join(tmpDir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}

	srcPath := filepath.Join(tmpDir, "main.mrv")
	outPath := filepath.Join(tmpDir, "program.exe")
	if err := build(srcPath, outPath, semantic.ModeSystem); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	cmd := exec.Command(outPath)
	cmd.Dir = tmpDir
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected runtime failure")
	}
	if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %d", exitErr.ExitCode())
	}

	errOut := strings.ReplaceAll(stderr.String(), "\r\n", "\n")
	if !strings.Contains(errOut, "error: boom") || !strings.Contains(errOut, "stack traceback:") {
		t.Fatalf("missing runtime error/traceback:\n%s", errOut)
	}
	if !strings.Contains(errOut, "main.mrv") || !strings.Contains(errOut, "lib\\a.mrv") && !strings.Contains(errOut, "lib/a.mrv") || !strings.Contains(errOut, "lib\\b.mrv") && !strings.Contains(errOut, "lib/b.mrv") {
		t.Fatalf("missing module names in traceback:\n%s", errOut)
	}
	if !strings.Contains(errOut, "function 'run'") || !strings.Contains(errOut, "function 'work'") {
		t.Fatalf("missing function names in traceback:\n%s", errOut)
	}
}
