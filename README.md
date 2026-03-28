# minireva

A Lua-inspired systems scripting language that compiles to standalone Go executables.

Minireva targets CLI tools, automation scripts, services, and local agents. It is
**not** a Lua implementation, a low-level systems language, or an embeddable VM.
See [docs/CHARTER.md](docs/CHARTER.md) for the full language charter and non-goals.

## Status

Minireva is pre-1.0. The language syntax is mostly stable but the standard library
and tooling are incomplete. Breaking changes may occur in 0.x releases.

### What works today

- Core language: variables, functions, closures, tables, loops, conditionals, goto/labels
- Operators: arithmetic (`+` `-` `*` `/` `%` `^` `//`), comparison, logical, concatenation (`..`), length (`#`)
- Module system: importer-relative `require()` with shared caching for static and dynamic loads
- System-mode standard libraries: `fs`, `path`, `process`, `env`, `time`, `json`, `log`
- Compat-mode libraries: `io`, `os`, `coroutine`, `bit32`, `debug`
- Compat-mode dynamic loading: `loadstring()`, `load()`, `dofile()`, and dynamic `require()`
- Core libraries: `string`, `table`, `math`
- Metatables and metamethods
- Multi-return values and varargs
- Transpile to Go source or build standalone executables
- GitHub Actions test matrix on Windows, Linux, and macOS

### What is planned but not yet implemented

- Package manager and dependency files (`minireva.mod`)
- Developer tooling: `fmt`, `check`, `test`, `run`, `build` subcommands

## Language Syntax

## Execution Modes

- `--mode system`: explicit locals only, compile-time module graph, no runtime `loadstring`, `load`, or `dofile`
- `--mode compat`: implicit globals allowed, runtime `loadstring`, `load`, `dofile`, and dynamic `require` enabled

### Comments
```lua
-- this is a comment
--[[ this is a
     block comment ]]
```

### Literals
- **Numbers**: `42`, `3.14`, `-10`, `0xFF`
- **Strings**: `"hello"`, `'world'` with escape sequences `\n`, `\t`, `\\`, `\"`, `\'`
- **Booleans**: `true`, `false`
- **Nil**: `nil`

### Operators
- **Unary**: `-` (negation), `not` (logical not), `#` (length)
- **Arithmetic**: `+`, `-`, `*`, `/`, `%`, `^` (power), `//` (floor division)
- **Comparison**: `==`, `~=`, `<`, `<=`, `>`, `>=`
- **Logical**: `and`, `or`
- **Concatenation**: `..`

### Variables
```lua
local x = 10        -- local variable
x = 20              -- reassignment
y = 30              -- global (implicit in compat mode)
```

### Conditionals
```lua
if x > 10 then
    print("greater")
elseif x == 10 then
    print("equal")
else
    print("less")
end
```

### Functions
```lua
function add(a, b)
    return a + b
end

-- anonymous function
local double = function(x) return x * 2 end

-- varargs
function printf(fmt, ...)
    -- ...
end

-- multi-return
function divmod(a, b)
    return a // b, a % b
end
```

### Tables and Arrays
```lua
-- Array (1-based indexing)
local arr = {10, 20, 30}
print(arr[1])        -- 10

-- Keyed fields
local person = {name = "Alice", age = 30}
print(person.name)   -- Alice
print(person["age"]) -- 30

-- Assignment
arr[2] = 99
```

### Loops
```lua
-- while
local i = 1
while i <= 5 do
    print(i)
    i = i + 1
end

-- numeric for
for i = 1, 10 do
    print(i)
end

-- with step
for i = 10, 1, -1 do
    print(i)
end

-- generic for
for k, v in pairs(t) do
    print(k, v)
end

-- repeat-until
repeat
    x = x - 1
until x == 0
```

### Modules
Use `require` to load local `.mrv` modules relative to the importing file. Modules are evaluated once per canonical path and cached, whether they were discovered at build time or loaded dynamically in compat mode. A module can return a value via top-level `return`:

```lua
-- modules/mathutils.mrv
function add(a, b)
    return a + b
end
return {add = add}
```

```lua
-- main.mrv
local math = require("modules/mathutils.mrv")
local result = math.add(10, 20)
print(result)  -- 30
```

### Goto and Labels
```lua
goto skip
print("this is skipped")
::skip::
print("jumped here")
```

### Error Handling
```lua
local ok, err = pcall(function()
    error("something went wrong")
end)

if not ok then
    print("caught: " .. tostring(err))
end
```

## Builtins

| Function | Description |
|----------|-------------|
| `print(...)` | Print values to stdout (tab-separated) |
| `type(v)` | Return type name as string |
| `tostring(v)` | Convert to string |
| `tonumber(v)` | Convert to number |
| `pairs(t)` | Iterate all table entries |
| `ipairs(t)` | Iterate array entries |
| `error(msg)` | Raise an error |
| `assert(v, msg)` | Assert truthy or error |
| `pcall(fn, ...)` | Protected call |
| `xpcall(fn, handler, ...)` | Protected call with error handler |
| `select(n, ...)` | Select from varargs |
| `unpack(t)` | Unpack table to multiple values |
| `setmetatable(t, mt)` | Set metatable |
| `getmetatable(t)` | Get metatable |
| `rawget(t, k)` | Get without metamethods |
| `rawset(t, k, v)` | Set without metamethods |
| `rawequal(a, b)` | Compare without metamethods |
| `rawlen(t)` | Length without metamethods |
| `next(t, k)` | Next table key |
| `require(path)` | Load and cache a module |
| `loadstring(src)` | Compat mode: compile source at runtime and return `fn` or `nil, err` |
| `load(src)` | Compat mode: alias of `loadstring` |
| `dofile(path)` | Compat mode: read, compile, and execute a file relative to the caller |

## Standard Libraries

| Library | Coverage | Notes |
|---------|----------|-------|
| `fs` | Good | `stat`, `read`, `write`, `mkdir`, `remove`, `rename`, `glob`, temp paths |
| `path` | Good | `join`, `split`, `ext`, `normalize`, `relative`, `is_absolute` |
| `process` | Good | Direct subprocess launch with stdout/stderr/stdin capture |
| `env` | Good | `get`, `set`, `list`, `unset` |
| `time` | Good | Wall clock, monotonic time, `sleep`, `format`, `parse` |
| `json` | Good | `encode`, `decode` |
| `log` | Good | Structured JSON logging with levels |
| `string` | Good | `format`, `sub`, `find`, `gsub`, `match`, `rep`, `reverse`, `upper`, `lower`, `byte`, `char`, `len` |
| `table` | Good | `insert`, `remove`, `concat`, `sort`, `pack`, `unpack`, `move` |
| `math` | Good | Trig, rounding, `min`, `max`, `random`, constants |
| `io` | Basic | Compat mode only: `open`, `read`, `write`, `close`, `lines`, `flush`, `seek` |
| `os` | Basic | Compat mode only: `time`, `date`, `exit`, `getenv`, `execute`, `remove`, `rename` |
| `coroutine` | Basic | `create`, `resume`, `yield`, `status`, `wrap` |
| `bit32` | Complete | All bitwise operations |
| `debug` | Basic | `traceback` returns Minireva stack frames, `getinfo` remains minimal |

## Project Layout

```
minireva/
├── ast/           - Abstract Syntax Tree types
├── lexer/         - Lexer/tokenizer
├── parser/        - Parser (recursive descent)
├── semantic/      - Semantic analyzer
├── codegen/       - Go code generator
├── runtime/       - Runtime library (compiled into output binaries)
├── cmd/minireva/  - CLI tool
├── docs/          - Language charter, roadmap
└── examples/      - Example programs
```

## Usage

### Build the compiler
```bash
go build -o minireva.exe ./cmd/minireva
```

### Transpile to Go
```bash
minireva transpile examples/hello.mrv -o output/main.go
```

### Build executable
```bash
minireva build examples/hello.mrv -o hello.exe
```

### Build with modules
```bash
minireva build examples/combined.mrv -o combined.exe
```

## Design Notes

- Compiles to standalone Go source code, then to native binaries via `go build`
- Generated code uses a runtime package for Lua-like value semantics
- Truthiness: only `false` and `nil` are falsy; zero and empty string are truthy
- String concatenation with `..` converts both operands to strings
- Table/array indexing is 1-based
- Integer arithmetic uses int64; float uses float64 (IEEE 754)
- Strings are byte sequences; `#str` returns byte count
- Module loading resolves paths relative to the importing file
- Static and dynamic module loads share one cache; static cycles fail at build time and dynamic cycles raise a runtime error

## License

MIT. See [LICENSE](LICENSE).
