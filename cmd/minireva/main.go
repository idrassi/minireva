/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package main

import (
	"fmt"
	"io/fs"
	"minireva/ast"
	"minireva/codegen"
	"minireva/ir"
	"minireva/lexer"
	"minireva/parser"
	"minireva/runtime"
	"minireva/semantic"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type moduleInfo struct {
	path       string
	src        string
	reqStrings []string
	prog       *ast.Program
	requireMap map[string]string // raw require string -> canonical absolute path (for this module)
}

func extractRequirePaths(prog *ast.Program) []string {
	seen := make(map[string]bool)
	for _, stmt := range prog.Statements {
		extractRequireFromStmt(stmt, seen)
	}
	paths := make([]string, 0, len(seen))
	for p := range seen {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	return paths
}

func extractRequireFromStmt(stmt ast.Stmt, seen map[string]bool) {
	switch s := stmt.(type) {
	case *ast.ExprStmt:
		extractRequireFromExpr(s.Expr, seen)
	case *ast.LocalDecl:
		for _, v := range s.Values {
			extractRequireFromExpr(v, seen)
		}
	case *ast.Assignment:
		for _, v := range s.Values {
			extractRequireFromExpr(v, seen)
		}
	case *ast.IfStmt:
		extractRequireFromExpr(s.Condition, seen)
		for _, st := range s.ThenBlock {
			extractRequireFromStmt(st, seen)
		}
		for _, br := range s.ElsifChain {
			extractRequireFromExpr(br.Condition, seen)
			for _, st := range br.Body {
				extractRequireFromStmt(st, seen)
			}
		}
		for _, st := range s.ElseBlock {
			extractRequireFromStmt(st, seen)
		}
	case *ast.WhileStmt:
		extractRequireFromExpr(s.Condition, seen)
		for _, st := range s.Body {
			extractRequireFromStmt(st, seen)
		}
	case *ast.RepeatStmt:
		for _, st := range s.Body {
			extractRequireFromStmt(st, seen)
		}
		extractRequireFromExpr(s.Condition, seen)
	case *ast.ForStmt:
		extractRequireFromExpr(s.Start, seen)
		extractRequireFromExpr(s.End, seen)
		if s.Step != nil {
			extractRequireFromExpr(s.Step, seen)
		}
		for _, st := range s.Body {
			extractRequireFromStmt(st, seen)
		}
	case *ast.GenericForStmt:
		extractRequireFromExpr(s.Iterator, seen)
		for _, st := range s.Body {
			extractRequireFromStmt(st, seen)
		}
	case *ast.FunctionDecl:
		for _, st := range s.Body {
			extractRequireFromStmt(st, seen)
		}
	case *ast.ReturnStmt:
		for _, v := range s.Values {
			extractRequireFromExpr(v, seen)
		}
	case *ast.DoBlock:
		for _, st := range s.Body {
			extractRequireFromStmt(st, seen)
		}
	}
}

func extractRequireFromExpr(expr ast.Expr, seen map[string]bool) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.CallExpr:
		if ident, ok := e.Function.(*ast.Identifier); ok && ident.Name == "require" {
			if len(e.Args) > 0 {
				if sl, ok := e.Args[0].(*ast.StringLiteral); ok {
					seen[sl.Value] = true
				}
			}
		}
		for _, arg := range e.Args {
			extractRequireFromExpr(arg, seen)
		}
	case *ast.BinaryExpr:
		extractRequireFromExpr(e.Left, seen)
		extractRequireFromExpr(e.Right, seen)
	case *ast.UnaryExpr:
		extractRequireFromExpr(e.Right, seen)
	case *ast.TableLiteral:
		for _, entry := range e.Entries {
			if entry.Key != nil {
				extractRequireFromExpr(entry.Key, seen)
			}
			extractRequireFromExpr(entry.Value, seen)
		}
	case *ast.FunctionLiteral:
		for _, st := range e.Body {
			extractRequireFromStmt(st, seen)
		}
	case *ast.IndexExpr:
		extractRequireFromExpr(e.Table, seen)
		extractRequireFromExpr(e.Index, seen)
	}
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	switch cmd {
	case "transpile":
		if len(os.Args) < 4 {
			fmt.Println("Usage: minireva transpile <src> -o <output.go> [--mode system|compat]")
			os.Exit(1)
		}
		srcPath, outPath, mode := parseBuildArgs(os.Args[2:])
		if err := transpile(srcPath, outPath, mode); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "build":
		if len(os.Args) < 4 {
			fmt.Println("Usage: minireva build <src> -o <output.exe> [--mode system|compat]")
			os.Exit(1)
		}
		srcPath, outPath, mode := parseBuildArgs(os.Args[2:])
		if err := build(srcPath, outPath, mode); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "help":
		printUsage()
	default:
		fmt.Printf("Unknown command: %s\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("minireva - minimal Lua-inspired language compiler")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  transpile <src> -o <output>   Transpile .mrv source to Go")
	fmt.Println("  build <src> -o <output>       Build executable from .mrv source")
	fmt.Println("  help                          Show this help")
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("  --mode system|compat          Set language mode (default: compat)")
}

func parseBuildArgs(args []string) (src, out string, mode semantic.Mode) {
	src = args[0]
	mode = semantic.ModeCompat // default
	for i := 1; i < len(args); i++ {
		if args[i] == "-o" && i+1 < len(args) {
			out = args[i+1]
			i++
		} else if args[i] == "--mode" && i+1 < len(args) {
			switch args[i+1] {
			case "system":
				mode = semantic.ModeSystem
			case "compat":
				mode = semantic.ModeCompat
			default:
				fmt.Fprintf(os.Stderr, "Unknown mode: %s (use 'system' or 'compat')\n", args[i+1])
				os.Exit(1)
			}
			i++
		}
	}
	return src, out, mode
}

func resolveModulePath(importerDir, modPath string) (string, error) {
	if !strings.HasSuffix(modPath, ".mrv") {
		modPath = modPath + ".mrv"
	}
	full := filepath.Join(importerDir, modPath)
	abs, err := filepath.Abs(full)
	if err != nil {
		return "", fmt.Errorf("failed to resolve module path %q: %w", modPath, err)
	}
	return abs, nil
}

func parseAndExtract(src string) (*ast.Program, []string, []error) {
	l := lexer.New(src)
	p := parser.New(l)
	prog := p.Parse()
	requirePaths := extractRequirePaths(prog)
	return prog, requirePaths, p.Errors()
}

func renderCompilerDiagnostic(file, src string, line, col int, msg string) string {
	if line <= 0 {
		return fmt.Sprintf("%s: error: %s", file, msg)
	}
	if col <= 0 {
		col = 1
	}
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	if line < 1 || line > len(lines) {
		return fmt.Sprintf("%s:%d:%d: error: %s", file, line, col, msg)
	}
	text := lines[line-1]
	if col > len(text)+1 {
		col = len(text) + 1
	}
	width := len(strconv.Itoa(line))
	return fmt.Sprintf(
		"%s:%d:%d: error: %s\n%*d | %s\n%s | %s^",
		file,
		line,
		col,
		msg,
		width,
		line,
		text,
		strings.Repeat(" ", width),
		strings.Repeat(" ", col-1),
	)
}

func parseErrorDetails(err error) (line, col int, msg string) {
	if pe, ok := err.(*parser.ParseError); ok {
		return pe.Line, pe.Col, pe.Msg
	}
	return 0, 0, err.Error()
}

func quotedToken(msg string) string {
	start := strings.Index(msg, "'")
	if start < 0 {
		return ""
	}
	end := strings.Index(msg[start+1:], "'")
	if end < 0 {
		return ""
	}
	return msg[start+1 : start+1+end]
}

func inferSemanticColumn(srcLine string, err semantic.Error) int {
	if err.Column > 0 {
		return err.Column
	}
	token := quotedToken(err.Msg)
	if token == "" {
		switch {
		case strings.HasPrefix(err.Msg, "undefined variable: "):
			token = strings.TrimSpace(strings.TrimPrefix(err.Msg, "undefined variable: "))
		case strings.HasPrefix(err.Msg, "undefined function: "):
			token = strings.TrimSpace(strings.TrimPrefix(err.Msg, "undefined function: "))
		}
	}
	if token == "" && strings.Contains(err.Msg, "break") {
		token = "break"
	}
	if token == "" {
		return 1
	}
	idx := strings.Index(srcLine, token)
	if idx < 0 {
		return 1
	}
	return idx + 1
}

func printParseDiagnostics(file, src string, errs []error) {
	for _, err := range errs {
		line, col, msg := parseErrorDetails(err)
		fmt.Fprintln(os.Stderr, renderCompilerDiagnostic(file, src, line, col, msg))
	}
}

func printSemanticDiagnostics(file, src string, errs []semantic.Error) {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	for _, err := range errs {
		col := err.Column
		if err.Line > 0 && err.Line <= len(lines) {
			col = inferSemanticColumn(lines[err.Line-1], err)
		}
		fmt.Fprintln(os.Stderr, renderCompilerDiagnostic(file, src, err.Line, col, err.Msg))
	}
}

func collectModules(entryPath string) ([]moduleInfo, error) {
	visited := make(map[string]bool)
	inStack := make(map[string]bool)
	order := make([]moduleInfo, 0)
	// Per-module: raw require string -> canonical absolute path of the target
	perModuleReqMap := make(map[string]map[string]string)

	var walk func(absPath string) error
	walk = func(absPath string) error {
		absPath = filepath.Clean(absPath)
		if visited[absPath] {
			return nil
		}
		if inStack[absPath] {
			return fmt.Errorf("cyclic import detected: %s", absPath)
		}
		inStack[absPath] = true
		defer func() { delete(inStack, absPath) }()

		src, err := os.ReadFile(absPath)
		if err != nil {
			return fmt.Errorf("failed to read module %s: %w", absPath, err)
		}

		prog, reqPaths, parseErrs := parseAndExtract(string(src))
		if len(parseErrs) > 0 {
			printParseDiagnostics(absPath, string(src), parseErrs)
			return fmt.Errorf("parse errors in %s", absPath)
		}

		dir := filepath.Dir(absPath)
		reqMap := make(map[string]string)
		for _, rp := range reqPaths {
			resolved, err := resolveModulePath(dir, rp)
			if err != nil {
				return fmt.Errorf("failed to resolve require %q in %s: %w", rp, absPath, err)
			}
			reqMap[rp] = resolved
			if err := walk(resolved); err != nil {
				return err
			}
		}
		perModuleReqMap[absPath] = reqMap

		visited[absPath] = true
		order = append(order, moduleInfo{path: absPath, src: string(src), prog: prog, requireMap: reqMap})
		return nil
	}

	if err := walk(entryPath); err != nil {
		return nil, err
	}

	return order, nil
}

func transpile(srcPath, outPath string, mode semantic.Mode) error {
	absPath, err := filepath.Abs(srcPath)
	if err != nil {
		return fmt.Errorf("failed to resolve source path: %w", err)
	}

	modules, err := collectModules(absPath)
	if err != nil {
		return err
	}

	outDir := filepath.Dir(outPath)
	if outDir != "" && outDir != "." {
		if err := os.MkdirAll(outDir, 0755); err != nil {
			return fmt.Errorf("failed to create output directory: %w", err)
		}
	}

	if len(modules) == 1 {
		goSrc, err := compileSingleProgram(modules[0].prog, modules[0].path, modules[0].src, false, mode)
		if err != nil {
			return err
		}
		if err := os.WriteFile(outPath, []byte(goSrc), 0644); err != nil {
			return fmt.Errorf("failed to write output: %w", err)
		}
		fmt.Printf("Transpiled %s -> %s\n", srcPath, outPath)
		return nil
	}

	goSrc, err := compileModuleGraph(modules, mode)
	if err != nil {
		return err
	}
	if err := os.WriteFile(outPath, []byte(goSrc), 0644); err != nil {
		return fmt.Errorf("failed to write output: %w", err)
	}
	fmt.Printf("Transpiled %s -> %s (%d modules)\n", srcPath, outPath, len(modules))
	return nil
}

func compileSingleProgram(prog *ast.Program, sourceName, source string, isModule bool, mode semantic.Mode) (string, error) {
	a := semantic.NewAnalyzerWithMode(mode)
	if errs := a.Analyze(prog); len(errs) > 0 {
		printSemanticDiagnostics(sourceName, source, errs)
		return "", fmt.Errorf("semantic errors in %s", sourceName)
	}

	mod := ir.Lower(prog, sourceName, nil)
	g := codegen.NewIRGenerator()
	g.SetSourceName(sourceName)
	return g.GenerateProgram(mod, !isModule), nil
}

func compileModuleGraph(modules []moduleInfo, mode semantic.Mode) (string, error) {
	// Lower all modules to IR first
	irModules := make([]*ir.Module, len(modules))
	for i, mod := range modules {
		a := semantic.NewAnalyzerWithMode(mode)
		if errs := a.Analyze(mod.prog); len(errs) > 0 {
			printSemanticDiagnostics(mod.path, mod.src, errs)
			return "", fmt.Errorf("semantic errors in module %s", mod.path)
		}
		irModules[i] = ir.Lower(mod.prog, mod.path, mod.requireMap)
	}

	var b strings.Builder
	codegen.WriteGeneratedFileHeader(&b)
	b.WriteString("package main\n\n")
	b.WriteString("import (\n")
	b.WriteString("\t\"minireva/runtime\"\n")
	b.WriteString(")\n\n")

	modVarMap := make(map[string]string) // canonical absolute path -> function name
	for i, mod := range modules {
		modVarMap[mod.path] = fmt.Sprintf("mrv_mod_%d", i)
	}

	for i, mod := range modules {
		modVar := modVarMap[mod.path]
		b.WriteString(fmt.Sprintf("func %s() runtime.Value {\n", modVar))

		g := codegen.NewIRGenerator()
		g.SetSourceName(mod.path)
		g.SetFuncPrefix(fmt.Sprintf("%s_", modVar))
		body := g.GenerateModuleBody(irModules[i])

		b.WriteString(fmt.Sprintf("\truntime.PushStackFrame(%q, %q)\n", mod.path, "<module>"))
		b.WriteString("\tdefer runtime.PopStackFrame()\n")
		b.WriteString(fmt.Sprintf("\truntime.SetLocation(%q, 0, 0)\n", mod.path))
		b.WriteString("\tvar __mrv_mod_return runtime.Value\n")
		b.WriteString("\tfunc() {\n")
		b.WriteString("\t\t__mrv_return := func(v runtime.Value) { __mrv_mod_return = v }\n")
		b.WriteString("\t\t_ = __mrv_return\n")
		for _, line := range strings.Split(body, "\n") {
			b.WriteString("\t\t" + line + "\n")
		}
		b.WriteString("\t}()\n")
		b.WriteString("\treturn __mrv_mod_return\n")
		b.WriteString("}\n\n")
	}

	entryMod := modules[len(modules)-1]

	b.WriteString("func init() {\n")
	for _, mod := range modules {
		modVar := modVarMap[mod.path]
		b.WriteString(fmt.Sprintf("\truntime.RegisterModuleLoader(%q, %s)\n", mod.path, modVar))
	}
	b.WriteString("}\n\n")

	b.WriteString("func main() {\n")
	b.WriteString("\tdefer runtime.HandlePanic()\n")
	b.WriteString(fmt.Sprintf("\truntime.RequireModule(%q)\n", entryMod.path))
	b.WriteString("}\n\n")

	for i, mod := range modules[:len(modules)-1] {
		g := codegen.NewIRGenerator()
		g.SetSourceName(mod.path)
		g.SetFuncPrefix(fmt.Sprintf("%s_", modVarMap[mod.path]))
		b.WriteString(g.GenerateFunctions(irModules[i]))
	}

	lastIdx := len(modules) - 1
	g := codegen.NewIRGenerator()
	g.SetSourceName(entryMod.path)
	g.SetFuncPrefix(fmt.Sprintf("%s_", modVarMap[entryMod.path]))
	b.WriteString(g.GenerateFunctions(irModules[lastIdx]))

	return b.String(), nil
}

func build(srcPath, outPath string, mode semantic.Mode) error {
	if _, err := exec.LookPath("go"); err != nil {
		return fmt.Errorf("Go compiler not found in PATH: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "minireva-build-*")
	if err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	goPath := filepath.Join(tmpDir, "main.go")
	if err := transpile(srcPath, goPath, mode); err != nil {
		return err
	}

	runtimeDir := filepath.Join(tmpDir, "runtime")
	if err := copyRuntimeDir(runtimeDir); err != nil {
		return fmt.Errorf("failed to copy runtime: %w", err)
	}
	for _, pkg := range []struct {
		name string
		fs   fs.FS
	}{
		{name: "ast", fs: ast.PackageSources},
		{name: "lexer", fs: lexer.PackageSources},
		{name: "parser", fs: parser.PackageSources},
		{name: "ir", fs: ir.PackageSources},
		{name: "semantic", fs: semantic.PackageSources},
	} {
		if err := copyEmbeddedPackage(tmpDir, pkg.name, pkg.fs); err != nil {
			return fmt.Errorf("failed to copy %s package: %w", pkg.name, err)
		}
	}

	goMod := fmt.Sprintf("module minireva\n\ngo 1.21\n")
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0644); err != nil {
		return fmt.Errorf("failed to write go.mod: %w", err)
	}

	absOut, err := filepath.Abs(outPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	buildCmd := exec.Command("go", "build", "-o", absOut, ".")
	buildCmd.Dir = tmpDir
	buildCmd.Stdout = os.Stdout
	buildCmd.Stderr = os.Stderr

	if err := buildCmd.Run(); err != nil {
		return fmt.Errorf("go build failed: %w", err)
	}

	fmt.Printf("Built %s -> %s\n", srcPath, outPath)
	return nil
}

func copyRuntimeDir(destDir string) error {
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}
	entries, err := fs.ReadDir(runtime.RuntimeSources, ".")
	if err == nil {
		copied := false
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "embedded.go" {
				continue
			}
			data, err := runtime.RuntimeSources.ReadFile(entry.Name())
			if err != nil {
				continue
			}
			if err := os.WriteFile(filepath.Join(destDir, entry.Name()), data, 0644); err != nil {
				return err
			}
			copied = true
		}
		if copied {
			return nil
		}
	}
	candidates := make([]string, 0, 8)
	candidates = append(candidates, "runtime")
	candidates = append(candidates, filepath.Join("..", "..", "runtime"))
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "runtime"))
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			candidates = append(candidates, filepath.Join(filepath.Dir(resolved), "runtime"))
		}
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "runtime"))
	}
	for _, dir := range candidates {
		dir = filepath.Clean(dir)
		abs, err := filepath.Abs(dir)
		if err != nil {
			continue
		}
		fsentries, err := os.ReadDir(abs)
		if err != nil {
			continue
		}
		for _, entry := range fsentries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "embedded.go" {
				continue
			}
			src, err := os.ReadFile(filepath.Join(abs, entry.Name()))
			if err != nil {
				continue
			}
			if err := os.WriteFile(filepath.Join(destDir, entry.Name()), src, 0644); err != nil {
				return err
			}
		}
		return nil
	}
	fmt.Fprintf(os.Stderr, "Warning: could not find runtime directory\n")
	return nil
}

func copyEmbeddedPackage(destRoot, pkgName string, srcFS fs.FS) error {
	destDir := filepath.Join(destRoot, pkgName)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}
	entries, err := fs.ReadDir(srcFS, ".")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "embedded.go" {
			continue
		}
		data, err := fs.ReadFile(srcFS, name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(destDir, name), data, 0644); err != nil {
			return err
		}
	}
	return nil
}
