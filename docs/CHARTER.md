# Minireva Language Charter

**Version:** 0.x (pre-1.0)
**Last updated:** 2026-03-27

## What Minireva Is

Minireva is a **systems scripting and application language** for building:

- Command-line tools and utilities
- Automation scripts (file manipulation, build tasks, deployments)
- Background services and daemons
- Local agents and process orchestrators

It compiles to standalone Go executables via transpilation. Programs are single
binaries with no external runtime dependency.

The language uses Lua-inspired syntax with pragmatic departures where they serve
the systems-scripting use case better than strict Lua compatibility.

## What Minireva Is Not

These are explicit **non-goals** for the 1.0 release and foreseeable future:

- **Not a low-level native systems language.** Minireva does not expose raw
  pointers, manual memory management, inline assembly, or OS syscalls. Use C,
  Rust, or Zig for that work.
- **Not a Lua implementation.** Minireva borrows Lua's syntax and some
  semantics, but it is not a conforming Lua 5.x implementation. Code that
  depends on Lua-specific runtime behavior (C API, `debug` library internals,
  `loadstring` sandboxing) will not work.
- **Not a general-purpose VM or interpreter.** Minireva compiles to Go source
  and then to native code. There is no bytecode VM, no REPL runtime, and no
  eval-at-runtime capability in system mode.
- **Not a web framework or frontend language.** Minireva targets server-side
  and local workloads, not browsers or UI.
- **Not an embeddable scripting engine.** Unlike Lua, Minireva is not designed
  to be embedded into a host application via a C API.

## Execution Modes

### System Mode (default for new code)

System mode enforces stricter rules for reliability:

- No implicit globals: all variables must be declared with `local` or an
  explicit `global` statement.
- No undeclared assignment: assigning to an undeclared name is a compile error.
- Deterministic module graph: `require()` is resolved at compile time; no
  runtime `load`, `loadstring`, or `dofile`.
- All imports are importer-relative or use module identifiers.

### Compat Mode (`--mode compat`)

Compat mode preserves Lua-like behavior for porting existing scripts:

- Implicit globals are allowed.
- Undeclared assignment creates a global.
- Runtime `loadstring`, `load`, and `dofile` are available.
- Dynamic `require()` is available and resolves paths relative to the calling
  source file.

Compat mode exists to ease migration. New projects should use system mode.

## Supported Platforms

### Tier 1 (tested in CI, release-blocking)

| Platform | Architecture | Notes |
|----------|-------------|-------|
| Windows 11 | amd64 | Primary development platform |
| Linux (Ubuntu 22.04+) | amd64 | CI and server target |

### Tier 2 (best-effort, community-supported)

| Platform | Architecture | Notes |
|----------|-------------|-------|
| macOS 13+ | amd64/arm64 | Expected to work, not CI-tested |
| Linux | arm64 | Expected to work via Go cross-compilation |

### Platform Requirements

- Go 1.21 or later must be installed for `minireva build`.
- `minireva transpile` produces portable Go source requiring only the Minireva
  runtime package.
- File paths use forward slashes in source code; the runtime normalizes to the
  host OS convention.

## Language Guarantees (1.0 Target)

These properties will be guaranteed at 1.0 and maintained under semantic
versioning:

1. **Integer arithmetic** uses int64. Overflow wraps silently (Go behavior).
2. **Float arithmetic** uses float64 (IEEE 754 double precision).
3. **Strings** are immutable byte sequences. Length is byte count. Indexing is
   byte-based. No implicit UTF-8 decoding.
4. **Tables** are the sole compound type: ordered array part (1-based) plus
   unordered hash part.
5. **Truthiness**: only `false` and `nil` are falsy. Zero and empty string are
   truthy.
6. **Module caching**: each canonical module path is evaluated once per
   process. Static imports and compat-mode dynamic imports share the same
   `require()` cache.
7. **Error model**: stdlib functions return `value, err` pairs. Programmer
   errors (type mismatches, nil dereference) raise exceptions catchable with
   `pcall`/`xpcall`.

## Standard Library Scope (1.0 Target)

The 1.0 standard library will cover:

| Module | Purpose |
|--------|---------|
| `fs` | File stat, read, write, mkdir, remove, rename, glob, temp |
| `path` | Path join, split, extension, normalize, relative |
| `process` | Subprocess launch, stdout/stderr/stdin capture, exit status |
| `env` | Environment variable get/set/list |
| `time` | Wall clock, monotonic, sleep, timers, formatting |
| `json` | Encode/decode JSON values |
| `log` | Structured logging with levels |
| `string` | String manipulation (Lua-compatible) |
| `table` | Table manipulation (Lua-compatible) |
| `math` | Mathematical functions (Lua-compatible) |

### Compat-mode-only libraries

These exist for migration and are not available in system mode:

| Module | Purpose |
|--------|---------|
| `io` | Lua-style file I/O |
| `os` | Lua-style OS interface |
| `debug` | Debug hooks (stubs only) |
| `bit32` | Bitwise operations (use native operators in system mode) |
| `coroutine` | Coroutine create/resume/yield |

## Versioning Policy

- **0.x releases**: Breaking changes are allowed with changelog notice.
- **1.0 release**: Language syntax, module resolution, and stdlib APIs are
  frozen. Only backwards-compatible additions and bug fixes.
- **Post-1.0**: New stdlib modules can be added. Existing API signatures and
  behavior are immutable. Deprecation requires a full major version cycle.
