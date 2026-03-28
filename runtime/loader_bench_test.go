/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkLoadstringCompileAndCall(b *testing.B) {
	ResetState()
	src := String("local x = 40\nreturn x + 2\n")

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		fn := LibBuiltinLoadstring([]Value{src})
		if _, ok := fn.(*MultiVal); ok {
			b.Fatalf("loadstring returned error: %s", ToString(Unpack(fn, 1)))
		}
		if got := CallValue(fn, nil); ToString(got) != "42" {
			b.Fatalf("unexpected result: %s", ToString(got))
		}
	}
}

func BenchmarkDofileCompileAndRun(b *testing.B) {
	ResetState()
	tmpDir := b.TempDir()
	chunkPath := filepath.Join(tmpDir, "chunk.mrv")
	if err := os.WriteFile(chunkPath, []byte("return 40 + 2\n"), 0644); err != nil {
		b.Fatalf("write chunk: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if got := LibBuiltinDofile([]Value{String(chunkPath)}); ToString(got) != "42" {
			b.Fatalf("unexpected result: %s", ToString(got))
		}
	}
}

func BenchmarkRequireModuleCold(b *testing.B) {
	ResetState()
	tmpDir := b.TempDir()
	modulePath := filepath.Join(tmpDir, "lib.mrv")
	if err := os.WriteFile(modulePath, []byte("return {answer = 42}\n"), 0644); err != nil {
		b.Fatalf("write module: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		resetModuleState()
		val := RequireModule(modulePath)
		tbl, ok := val.(*TableVal)
		if !ok {
			b.Fatalf("expected table, got %T", val)
		}
		if got := TableGet(tbl, String("answer")); ToString(got) != "42" {
			b.Fatalf("unexpected result: %s", ToString(got))
		}
	}
}

func BenchmarkRequireModuleWarm(b *testing.B) {
	ResetState()
	tmpDir := b.TempDir()
	modulePath := filepath.Join(tmpDir, "lib.mrv")
	if err := os.WriteFile(modulePath, []byte("return {answer = 42}\n"), 0644); err != nil {
		b.Fatalf("write module: %v", err)
	}

	resetModuleState()
	val := RequireModule(modulePath)
	tbl, ok := val.(*TableVal)
	if !ok {
		b.Fatalf("expected table, got %T", val)
	}
	if got := TableGet(tbl, String("answer")); ToString(got) != "42" {
		b.Fatalf("unexpected warmup result: %s", ToString(got))
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		val := RequireModule(modulePath)
		tbl, ok := val.(*TableVal)
		if !ok {
			b.Fatalf("expected table, got %T", val)
		}
		if got := TableGet(tbl, String("answer")); ToString(got) != "42" {
			b.Fatalf("unexpected result: %s", ToString(got))
		}
	}
}
