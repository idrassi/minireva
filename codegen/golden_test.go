/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package codegen

import (
	goparser "go/parser"
	"go/token"
	"minireva/ir"
	"minireva/lexer"
	"minireva/parser"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGoldenFiles compares generated Go code against stored snapshots.
// Set UPDATE_GOLDEN=1 to regenerate snapshots:
//
//	UPDATE_GOLDEN=1 go test ./codegen/ -run TestGoldenFiles

func TestGoldenFiles(t *testing.T) {
	goldenDir := filepath.Join("..", "testdata", "golden")
	entries, err := os.ReadDir(goldenDir)
	if err != nil {
		t.Fatalf("failed to read golden dir: %v", err)
	}

	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".mrv") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".mrv")
		t.Run(name, func(t *testing.T) {
			srcPath := filepath.Join(goldenDir, entry.Name())
			sourceName := filepath.ToSlash(srcPath)
			goldenPath := filepath.Join(goldenDir, name+".go.golden")

			src, err := os.ReadFile(srcPath)
			if err != nil {
				t.Fatalf("failed to read source: %v", err)
			}

			l := lexer.New(string(src))
			p := parser.New(l)
			prog := p.Parse()
			if len(p.Errors()) > 0 {
				t.Fatalf("parse errors: %v", p.Errors())
			}

			g := NewGenerator()
			g.SetSourceName(sourceName)
			got := g.GenerateWithOpts(prog, true)

			if os.Getenv("UPDATE_GOLDEN") == "1" {
				if err := os.WriteFile(goldenPath, []byte(got), 0644); err != nil {
					t.Fatalf("failed to write golden: %v", err)
				}
				t.Logf("updated golden file: %s", goldenPath)
				return
			}

			expected, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("golden file not found (run with -update to create): %v", err)
			}

			// Normalize line endings for cross-platform
			gotNorm := strings.ReplaceAll(got, "\r\n", "\n")
			expectedNorm := strings.ReplaceAll(string(expected), "\r\n", "\n")

			if gotNorm != expectedNorm {
				t.Errorf("output mismatch for %s\n--- expected ---\n%s\n--- got ---\n%s", name, expectedNorm, gotNorm)
			}
		})
	}
}

// TestIRGoldenFiles verifies that the IR-based code generator produces valid
// Go for all golden test cases.
func TestIRGoldenFiles(t *testing.T) {
	goldenDir := filepath.Join("..", "testdata", "golden")
	entries, err := os.ReadDir(goldenDir)
	if err != nil {
		t.Fatalf("failed to read golden dir: %v", err)
	}

	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".mrv") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".mrv")
		t.Run(name, func(t *testing.T) {
			srcPath := filepath.Join(goldenDir, entry.Name())
			sourceName := filepath.ToSlash(srcPath)

			src, err := os.ReadFile(srcPath)
			if err != nil {
				t.Fatalf("failed to read source: %v", err)
			}

			l := lexer.New(string(src))
			p := parser.New(l)
			prog := p.Parse()
			if len(p.Errors()) > 0 {
				t.Fatalf("parse errors: %v", p.Errors())
			}

			// IR path
			mod := ir.Lower(prog, sourceName, nil)
			irGen := NewIRGenerator()
			irGen.SetSourceName(sourceName)
			irOut := irGen.GenerateProgram(mod, true)

			irNorm := strings.ReplaceAll(irOut, "\r\n", "\n")
			if !strings.Contains(irNorm, "package main") {
				t.Fatalf("IR output missing package declaration for %s", name)
			}
			if _, err := goparser.ParseFile(token.NewFileSet(), name+".go", irNorm, 0); err != nil {
				t.Fatalf("IR output is not valid Go for %s: %v\n%s", name, err, irNorm)
			}
		})
	}
}
