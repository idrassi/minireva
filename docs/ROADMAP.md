# Minireva 1.0 Roadmap

**Last updated:** 2026-03-27
**Target:** 1.0 release after completing all milestones below.

## Frozen 1.0 Scope

The 1.0 release will include:

- Stable language syntax (Lua-inspired with documented departures)
- Two execution modes: system (default) and compat
- Compiler: `minireva check`, `build`, `run`, `transpile`
- Formatter: `minireva fmt`
- Standard library: `fs`, `path`, `process`, `env`, `time`, `json`, `log`, `string`, `table`, `math`
- Package management: `minireva.mod`, lockfile, local/git dependencies
- Tier-1 CI for Windows and Linux (amd64)
- Three reference applications
- Language specification document
- Migration guide (compat -> system mode)
- Compatibility promise

## Milestones

### M0: Scope Lock and Cleanup (Weeks 0-1) -- DONE

**Deliverables:**
- [x] Language charter (`docs/CHARTER.md`)
- [x] Supported-platform policy
- [x] Non-goals documented
- [x] README corrected to reflect actual capabilities

**Exit criteria:** Frozen 1.0 target and prioritized backlog exist.

---

### M1: Trust-Breaking Correctness Bugs (Weeks 1-3) -- DONE

**Deliverables:**
- [x] Semantic goto/label validation (label tables, duplicate detection, scope checks)
- [x] Canonical module IDs (absolute paths in require dispatcher)
- [x] `runtime.SourceFile` emission alongside `runtime.SourceLine`
- [x] Integration tests for goto validation edge cases (compile-time reject)
- [x] Integration tests for module collision scenarios
- [x] Integration test for file:line in error messages
- [x] Fix: function references in module bodies now properly prefixed (genFuncRef)

**Exit criteria:** Invalid gotos fail before codegen. Module-collision repros pass.
Runtime errors print `file:line`.

---

### M2: System Mode (Weeks 2-4) -- DONE

**Deliverables:**
- [x] `--mode system` flag
- [x] `--mode compat` flag (default, preserves current behavior)
- [x] Compiler enforces: no implicit globals, no undeclared assignment in system mode
- [x] Compiler enforces: no runtime load/loadstring/dofile in system mode
- [x] New integration tests for system mode restrictions
- [x] Existing tests remain passing in compat mode
- [x] System mode programs build and run (local decls, functions, tables, require)

**Exit criteria:** Every new test uses system mode. Existing behavior available
via `--mode compat`.

---

### M3: Language Specification (Weeks 3-6) -- DONE

**Deliverables:**
- [x] `docs/SPEC.md` covering: syntax, module resolution, global rules, error
      semantics, numeric semantics (int64/float64), table behavior, string
      semantics (byte sequences), pattern matching, stdlib contracts
- [x] Cross-platform behavior documented (path handling, line endings, process)
- [x] Overflow and edge-case behavior documented (int64 wrap, IEEE 754 float)

**Exit criteria:** Team can point to one spec document for language truth.

---

### M4: Compiler Architecture (Weeks 4-8) -- DONE

**Deliverables:**
- [x] Normalized IR between AST and Go codegen (`ir/` package):
  - Resolved names and scope info (VarInfo with VarKind)
  - Canonical module IDs (RequireExpr with resolved paths)
  - Control-flow annotations (all stmt/expr types)
  - Source spans (file, line, column)
- [x] AST -> IR lowering pass (`ir/lower.go`)
- [x] IR unit tests
- [x] Golden tests for generated Go snapshots (`testdata/golden/`)
- [x] Codegen consuming IR instead of AST (`codegen/irgen.go`, CLI wired)

**Exit criteria:** Semantics live in the IR layer; codegen does not infer
semantics from raw AST shape.

---

### M5: Systems-App Standard Library (Weeks 5-10) -- DONE

**Deliverables (system mode APIs):**
- [x] `fs`: stat, read, write, mkdir, remove, rename, glob, temp dirs/files
- [x] `path`: join, split, ext, normalize, relative, is_absolute
- [x] `process`: subprocess launch, stdout/stderr/stdin capture, exit status
- [x] `env`: get, set, list, unset
- [x] `time`: wall clock, monotonic, sleep, format, parse
- [x] `json`: encode, decode
- [x] `log`: structured logging with levels

**Compat-mode libraries preserved:** `io`, `os`, `coroutine`, `bit32`, `debug`

**Exit criteria:** Minireva can implement backup scripts, process wrappers, and
file-manipulation tools without shelling out.

---

### M6: Error Handling and Diagnostics (Weeks 7-11)

**Deliverables:**
- [x] Stdlib follows consistent `value, err` return pattern
- [x] Compiler diagnostics include file, line, column, source snippet
- [x] Stack traces include module names
- [x] Traceback quality sufficient without reading generated Go

**Exit criteria:** Failures are actionable without reading generated Go.

---

### M7: Package and Dependency Workflow (Weeks 8-12)

**Deliverables:**
- [ ] `minireva.mod` file format
- [ ] Lockfile for reproducible builds
- [ ] Local path dependencies
- [ ] Git source dependencies
- [ ] Vendoring support
- [ ] `minireva mod init`, `mod tidy`

**Exit criteria:** Two machines build the same app and get the same dependency
graph.

---

### M8: Developer Tooling (Weeks 9-13)

**Deliverables:**
- [ ] `minireva fmt` (formatter)
- [ ] `minireva check` (linter + type checker)
- [ ] `minireva test` (test runner)
- [ ] `minireva run` (build + execute)
- [ ] `minireva build` (existing, enhanced)
- [ ] `--dump-go` and `--dump-ir` flags
- [ ] Module graph inspector
- [ ] API docs generated from library metadata

**Exit criteria:** Daily development does not require inspecting Go backend.

---

### M9: Quality Program (Weeks 10-14)

**Deliverables:**
- [ ] CI for Windows (tier-1) and Linux (tier-1)
- [ ] Unit, integration, golden, and cross-platform test suites
- [ ] Fuzzing for lexer, parser, and runtime boundaries
- [ ] Stress tests for module graphs and subprocess handling
- [ ] Benchmarks: compile time, binary size, runtime microbenchmarks
- [ ] Release gates: no release with failing tests

**Exit criteria:** Releases are blocked on failing gates, not judgment calls.

---

### M10: Reference Applications (Weeks 12-16)

**Deliverables:**
- [ ] File-tree synchronizer (demonstrates `fs`, `path`, `time`)
- [ ] Subprocess runner / log collector (demonstrates `process`, `log`, `json`)
- [ ] HTTP service utility (demonstrates networking, `json`, `env`)
- [ ] Each app: buildable, testable, runnable with public Minireva tooling only

**Exit criteria:** All three apps work end-to-end with no internal tooling.

---

### M11: Release Candidate and 1.0 Gate (Weeks 14-16)

**Deliverables:**
- [ ] Language changes frozen (bug fixes only)
- [ ] Complete documentation
- [ ] Migration guide: compat -> system mode
- [ ] Compatibility promise document
- [ ] At least one full sprint with zero critical correctness regressions
- [ ] 1.0 release cut

**Exit criteria:** 1.0 ships.

## Prioritized Backlog (Post-1.0)

These items are explicitly deferred from 1.0:

1. **REPL / interactive mode** - Nice to have, not blocking.
2. **Remote package registry** - Start with local/git deps; registry can follow.
3. **LSP server** - Editor integration after tooling stabilizes.
4. **Networking stdlib** (`http`, `tcp`, `tls`) - Only HTTP service utility in M10 uses Go interop.
5. **Concurrency primitives** - Goroutine-style concurrency needs careful design.
6. **Cross-compilation** - Go's cross-compile works, but needs testing and docs.
7. **Plugin / extension system** - Defer until use cases are clearer.
8. **Debugger** - After IR and source maps are solid.
9. **macOS tier-1 CI** - Promote from tier-2 post-1.0.
10. **ARM64 Linux CI** - Promote from tier-2 post-1.0.
