# Minireva Language Specification

**Version:** 0.x (pre-1.0 draft)
**Last updated:** 2026-03-27

This document defines the Minireva programming language. It is the authoritative
reference for language behavior. Where this document and the implementation
disagree, this document is correct and the implementation should be fixed.

## 1. Lexical Structure

### 1.1 Source Encoding

Source files are sequences of bytes. The lexer operates on individual bytes.
Identifiers may contain UTF-8 multi-byte characters, but the language does not
require or validate UTF-8 encoding.

### 1.2 Comments

```
-- single line comment (to end of line)
--[[ block comment ]]
--[=[ block comment with matching level ]=]
```

Block comments use matching bracket levels (`[=[` matches `]=]`).

### 1.3 Tokens

#### Keywords
```
and       break     do        else      elseif    end
false     for       function  goto      if        in
local     nil       not       or        repeat    return
then      true      until     while
```

#### Operators and Punctuation
```
+   -   *   /   %   ^   //
==  ~=  <   <=  >   >=
#   ..  ...
(   )   {   }   [   ]
;   :   ,   .   =
```

#### Number Literals

```
42          -- integer
3.14        -- float
0xff        -- hexadecimal integer
0xFF        -- hexadecimal (case insensitive)
1e10        -- scientific notation
```

Integer literals that fit in int64 are stored as integers. All others are
stored as float64.

#### String Literals

Strings are delimited by matching single or double quotes:
```
"hello world"
'hello world'
```

Escape sequences:
| Sequence | Meaning |
|----------|---------|
| `\\` | Backslash |
| `\"` | Double quote |
| `\'` | Single quote |
| `\n` | Newline (LF) |
| `\t` | Horizontal tab |
| `\r` | Carriage return |
| `\a` | Bell |
| `\b` | Backspace |
| `\0` | Null byte |

Long strings (`[[...]]` with optional level) are not currently supported.

#### Identifiers

Identifiers start with a letter or underscore, followed by letters, digits,
or underscores. UTF-8 multi-byte characters are permitted.

```
x
_foo
myVar123
```

### 1.4 Whitespace

Spaces, tabs, carriage returns, and newlines are whitespace. Whitespace
separates tokens but is otherwise insignificant. Semicolons are optional
statement separators.

## 2. Types and Values

Minireva has seven fundamental types:

| Type | Description | Falsy? |
|------|-------------|--------|
| `nil` | Absence of value | Yes |
| `boolean` | `true` or `false` | `false` is falsy |
| `number` | int64 or float64 | No (0 is truthy) |
| `string` | Immutable byte sequence | No ("" is truthy) |
| `table` | Associative array | No |
| `function` | Callable | No |

### 2.1 Nil

`nil` represents the absence of a value. It is the default value for
uninitialized variables and missing table keys.

### 2.2 Booleans

`true` and `false`. Only `false` and `nil` are falsy; all other values
(including `0` and `""`) are truthy.

### 2.3 Numbers

Numbers have two internal representations:

- **Integer**: 64-bit signed integer (int64). Range: -2^63 to 2^63-1.
  Overflow wraps silently (Go behavior).
- **Float**: IEEE 754 double-precision (float64).

Arithmetic operations preserve integer type when both operands are integers,
except:
- Division (`/`) always returns float.
- Floor division (`//`) returns integer if both operands are integers.
- Power (`^`) always returns float.
- Mixed integer/float operations return float.

Special float values: `math.huge` (positive infinity), `-math.huge`,
`nan` (not directly constructable, result of `0/0` as floats).

### 2.4 Strings

Strings are immutable sequences of bytes. There is no separate character
type. The length operator `#` returns byte count, not character count.
Indexing via `string.sub` or `string.byte` is byte-based.

String comparison is lexicographic by byte value.

### 2.5 Tables

Tables are the sole compound data structure. A table has two parts:

- **Array part**: Indexed by consecutive integers starting at 1. The length
  operator `#` returns the count of the array part.
- **Hash part**: Indexed by string keys or other non-integer keys.

Tables are reference types. Assigning a table to a variable creates a
reference, not a copy.

Table constructors:
```lua
{}                          -- empty table
{1, 2, 3}                  -- array: t[1]=1, t[2]=2, t[3]=3
{x = 10, y = 20}           -- hash: t["x"]=10, t["y"]=20
{1, 2, x = 10}             -- mixed
```

Field access:
```lua
t[1]            -- integer index
t["key"]        -- string index
t.key           -- sugar for t["key"]
```

### 2.6 Functions

Functions are first-class values. They can be stored in variables, passed
as arguments, and returned from other functions.

Functions always return a single value (which may be a multi-value pack).
If no explicit return, functions return `nil`.

## 3. Expressions

### 3.1 Operator Precedence (lowest to highest)

| Precedence | Operators | Associativity |
|-----------|-----------|---------------|
| 1 | `or` | Left |
| 2 | `and` | Left |
| 3 | `<` `>` `<=` `>=` `~=` `==` | Left |
| 4 | `..` | Right |
| 5 | `+` `-` | Left |
| 6 | `*` `/` `//` `%` | Left |
| 7 | unary: `not` `#` `-` | Right |
| 8 | `^` | Right |

### 3.2 Arithmetic Operators

| Operator | Operation | Notes |
|----------|-----------|-------|
| `+` | Addition | |
| `-` | Subtraction (binary) or negation (unary) | |
| `*` | Multiplication | |
| `/` | Division | Always returns float |
| `//` | Floor division | Integer result if both operands integer |
| `%` | Modulo | |
| `^` | Exponentiation | Always returns float |

String operands are coerced to numbers for arithmetic operations. If
coercion fails, an error is raised.

### 3.3 Comparison Operators

| Operator | Meaning |
|----------|---------|
| `==` | Equal |
| `~=` | Not equal |
| `<` | Less than |
| `<=` | Less or equal |
| `>` | Greater than |
| `>=` | Greater or equal |

Equality comparison across types returns `false` (e.g., `1 == "1"` is false).
Numbers compare by value regardless of integer/float representation.

### 3.4 Logical Operators

- `and`: Returns first operand if falsy, otherwise second operand.
- `or`: Returns first operand if truthy, otherwise second operand.
- `not`: Returns `true` if operand is falsy, `false` otherwise.

These are short-circuit operators.

### 3.5 Concatenation

`..` concatenates two values as strings. Both operands are converted to
strings via `tostring()` semantics.

### 3.6 Length Operator

`#` returns:
- For strings: byte count.
- For tables: length of the array part (integer keys 1..n).

### 3.7 Function Calls

```lua
f(a, b, c)          -- positional arguments
obj:method(a, b)    -- method call: sugar for obj.method(obj, a, b)
```

Arguments are evaluated left to right. If the last argument is a function
call or varargs expression, its multiple return values are expanded.

### 3.8 Table Constructors

See Section 2.5.

## 4. Statements

### 4.1 Variable Declarations

```lua
local x = 10                 -- local variable
local a, b, c = 1, 2, 3     -- multiple declaration
local x                      -- declares x as nil
```

In **system mode**, all variables must be declared with `local`.
In **compat mode**, assigning to an undeclared name creates a global.

### 4.2 Assignment

```lua
x = 10                       -- simple assignment
a, b = b, a                  -- multiple assignment (swap)
t[1] = 42                    -- table index assignment
t.key = "value"              -- table field assignment
```

Multiple assignment evaluates all right-hand values before assigning.
Extra values are discarded; missing values become `nil`.

### 4.3 Control Flow

#### If-Elseif-Else
```lua
if condition then
    -- body
elseif condition then
    -- body
else
    -- body
end
```

#### While
```lua
while condition do
    -- body
end
```

#### Repeat-Until
```lua
repeat
    -- body
until condition
```

The condition can reference locals declared inside the loop body.

#### Numeric For
```lua
for var = start, limit [, step] do
    -- body (var is local to the loop)
end
```

`step` defaults to 1. The loop variable is local and must not be assigned.
Loop bounds are evaluated once before the first iteration.

#### Generic For
```lua
for k, v in pairs(t) do
    -- body
end

for i, v in ipairs(t) do
    -- body
end
```

The iterator function is called repeatedly until it returns `nil`.

#### Break
```lua
break  -- exits the innermost enclosing loop
```

`break` must be inside a `while`, `repeat`, `for`, or generic `for` loop.
Using `break` outside a loop is a compile-time error.

#### Goto and Labels
```lua
goto label_name
::label_name::
```

Constraints enforced at compile time:
- The target label must be visible in the same function scope.
- Duplicate labels in the same function are an error.
- A goto must not jump forward over a local variable declaration at the
  same scope depth.
- A goto must not jump into an inner block scope.

### 4.4 Do Block

```lua
do
    -- body (creates a new scope)
end
```

### 4.5 Function Declaration

```lua
function name(a, b, c)
    -- body
    return value
end

-- local function (system mode recommended)
local function name(a, b)
    return a + b
end
```

At top level, `function name(...) ... end` binds a first-class function value
to `name`. The binding may be rebound later and is visible to forward
references within the same chunk.

#### Varargs
```lua
function f(a, ...)
    local args = {...}     -- not yet supported; use select()
end
```

#### Multiple Return Values
```lua
function divmod(a, b)
    return a // b, a % b
end
local q, r = divmod(10, 3)
```

### 4.6 Return

```lua
return              -- returns nil
return value        -- returns single value
return a, b, c     -- returns multiple values
```

`return` must be the last statement in a block (parser enforced).

## 5. Modules

### 5.1 require()

```lua
local mod = require("path/to/module.mrv")
```

`require()` loads and executes a module file. The module's return value is
cached; subsequent calls return the cached value without re-execution. In
compat mode, static and dynamic `require()` calls share the same cache.

### 5.2 Module Resolution

1. The path argument is resolved relative to the directory of the
   **importing** file (not the working directory).
2. If the path does not end in `.mrv`, the extension is appended.
3. The resolved path is canonicalized to an absolute path.
4. Statically known cycles are detected at compile time and produce an error.
5. Compat-mode dynamic cycles are detected at runtime and raise an error.

### 5.3 Module Return Values

A module file may use a top-level `return` statement to export a value:

```lua
-- mymodule.mrv
local M = {}
function M.greet(name)
    return "Hello, " .. name
end
return M
```

If the module has no `return`, its value is `nil`.

### 5.4 System Mode Restrictions

In system mode, `require()` is the only way to load code. `loadstring()`,
`load()`, and `dofile()` are compile-time errors.

### 5.5 Compat-Mode Dynamic Loading

In compat mode:

- `loadstring(src)` and `load(src)` compile source text at runtime and return
  `fn` on success or `nil, err` on parse/semantic failure.
- `dofile(path)` resolves `path` relative to the calling source file, then
  reads, compiles, and executes that file.
- `require(path)` may take computed paths at runtime. Dynamic and statically
  compiled module loads share one cache.

## 6. Execution Modes

### 6.1 System Mode (`--mode system`)

- All variables must be declared with `local`.
- Assigning to an undeclared variable is a compile-time error.
- `loadstring()`, `load()`, and `dofile()` are compile-time errors.
- Module graph is fully determined at compile time.

### 6.2 Compat Mode (`--mode compat`, default)

- Assigning to an undeclared variable creates a global.
- `loadstring()`, `load()`, `dofile()`, and dynamic `require()` are available.
- This mode exists for Lua script migration.

## 7. Error Handling

### 7.1 error()

```lua
error(message [, level])
```

Raises an error. The message can be any value. The `level` parameter is
accepted but currently only used for source location tracking.

### 7.2 pcall() and xpcall()

```lua
local ok, result = pcall(function() ... end)
local ok, result = xpcall(function() ... end, error_handler)
```

`pcall` calls a function in protected mode. If the function succeeds,
returns `true` plus the return values. If it raises an error, returns
`false` plus the error value.

`xpcall` is similar but passes the error through a handler function before
returning.

### 7.3 assert()

```lua
assert(value [, message])
```

If `value` is falsy, raises an error with the given message (or
"assertion failed!").

### 7.4 Error Messages

Compiler diagnostics include file path, line, column, source snippet, and a
caret pointing at the reported position:
```
path/to/file.mrv:3:7: error: expected expression
local x =
      ^
```

Runtime errors include file path, line, and column when available, followed
by a Minireva traceback with module and function names:
```
path/to/file.mrv:42:5: error: something went wrong
stack traceback:
    path/to/lib.mrv:9 in function 'run'
    path/to/file.mrv:42 in function '<module>'
```

## 8. Metatables

Tables may have a metatable that customizes their behavior via metamethods.

```lua
setmetatable(t, mt)
getmetatable(t)
```

### 8.1 Supported Metamethods

| Metamethod | Triggered by |
|------------|-------------|
| `__add` | `+` operator |
| `__sub` | `-` operator (binary) |
| `__mul` | `*` operator |
| `__div` | `/` operator |
| `__mod` | `%` operator |
| `__pow` | `^` operator |
| `__unm` | unary `-` |
| `__concat` | `..` operator |
| `__eq` | `==` operator |
| `__lt` | `<` operator |
| `__le` | `<=` operator |
| `__index` | Table read with missing key |
| `__newindex` | Table write with missing key |
| `__call` | Calling a table as a function |
| `__tostring` | `tostring()` conversion |
| `__len` | `#` operator |

## 9. Standard Library

### 9.1 Global Functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `print` | `print(...)` | Print values to stdout, tab-separated, with newline |
| `type` | `type(v) -> string` | Return type name |
| `tostring` | `tostring(v) -> string` | Convert to string representation |
| `tonumber` | `tonumber(v) -> number\|nil` | Convert to number, or nil on failure |
| `pairs` | `pairs(t) -> iterator` | Iterate all table entries |
| `ipairs` | `ipairs(t) -> iterator` | Iterate array entries (1..n) |
| `next` | `next(t [, key]) -> key, value` | Raw table iteration |
| `error` | `error(msg [, level])` | Raise an error |
| `assert` | `assert(v [, msg]) -> v` | Assert truthy or error |
| `pcall` | `pcall(f, ...) -> ok, ...` | Protected call |
| `xpcall` | `xpcall(f, handler, ...) -> ok, ...` | Protected call with handler |
| `select` | `select(n, ...) -> ...` | Select from varargs; `select("#", ...)` returns count |
| `unpack` | `unpack(t) -> ...` | Unpack table array part |
| `setmetatable` | `setmetatable(t, mt) -> t` | Set metatable |
| `getmetatable` | `getmetatable(t) -> mt\|nil` | Get metatable |
| `rawget` | `rawget(t, k) -> v` | Get without metamethods |
| `rawset` | `rawset(t, k, v) -> t` | Set without metamethods |
| `rawequal` | `rawequal(a, b) -> bool` | Compare without metamethods |
| `rawlen` | `rawlen(t) -> int` | Length without metamethods |
| `require` | `require(path) -> value` | Load and cache a module |
| `loadstring` | `loadstring(src) -> fn \| nil, err` | Compat mode: compile source at runtime |
| `load` | `load(src) -> fn \| nil, err` | Compat mode: alias of `loadstring` |
| `dofile` | `dofile(path) -> ...` | Compat mode: load and execute a file relative to the caller |

### 9.2 string Library

| Function | Description |
|----------|-------------|
| `string.len(s)` | Byte length |
| `string.sub(s, i [, j])` | Substring (1-based, inclusive) |
| `string.rep(s, n)` | Repeat string n times |
| `string.upper(s)` | Convert to uppercase |
| `string.lower(s)` | Convert to lowercase |
| `string.reverse(s)` | Reverse bytes |
| `string.byte(s [, i])` | Byte value at position |
| `string.char(...)` | Bytes to string |
| `string.format(fmt, ...)` | Formatted string (C-style) |
| `string.find(s, pattern [, init [, plain]])` | Find pattern |
| `string.match(s, pattern)` | Match pattern, return captures |
| `string.gmatch(s, pattern)` | Global match iterator |
| `string.gsub(s, pattern, repl [, n])` | Global substitution |
| `string.dump(f)` | Not supported (returns error) |

Pattern matching uses Lua-style patterns (not regular expressions):
- `.` any byte
- `%a` letter, `%d` digit, `%l` lowercase, `%u` uppercase
- `%s` whitespace, `%w` alphanumeric, `%p` punctuation
- `%x` hexadecimal digit
- `[set]` character class, `[^set]` complement
- `*` 0 or more, `+` 1 or more, `-` 0 or more (lazy), `?` optional
- `^` anchor start, `$` anchor end
- `(...)` capture group

### 9.3 table Library

| Function | Description |
|----------|-------------|
| `table.insert(t [, pos], value)` | Insert value at position (default: end) |
| `table.remove(t [, pos])` | Remove and return element (default: last) |
| `table.sort(t [, comp])` | Sort array part in-place |
| `table.concat(t [, sep [, i [, j]]])` | Concatenate array elements |
| `table.unpack(t [, i [, j]])` | Unpack array range |
| `table.pack(...)` | Pack arguments into table with `n` field |
| `table.move(a, f, e, t [, dest])` | Move elements between positions/tables |
| `table.getn(t)` | Array length (compat) |
| `table.maxn(t)` | Largest positive integer key (compat) |
| `table.foreach(t, f)` | Call f(k,v) for each entry (compat) |
| `table.foreachi(t, f)` | Call f(i,v) for array entries (compat) |

### 9.4 math Library

| Function | Description |
|----------|-------------|
| `math.floor(x)` | Round toward negative infinity |
| `math.ceil(x)` | Round toward positive infinity |
| `math.abs(x)` | Absolute value |
| `math.sqrt(x)` | Square root |
| `math.max(...)` | Maximum of arguments |
| `math.min(...)` | Minimum of arguments |
| `math.random([m [, n]])` | Random number |
| `math.randomseed(x)` | Seed random generator |
| `math.log(x [, base])` | Logarithm (default: natural) |
| `math.exp(x)` | e^x |
| `math.pow(x, y)` | x^y |
| `math.fmod(x, y)` | Float modulo |
| `math.modf(x)` | Integer and fractional parts |
| `math.sin(x)` | Sine |
| `math.cos(x)` | Cosine |
| `math.tan(x)` | Tangent |
| `math.asin(x)` | Arc sine |
| `math.acos(x)` | Arc cosine |
| `math.atan(x)` | Arc tangent |
| `math.tointeger(x)` | Convert to integer or nil |
| `math.type(x)` | "integer", "float", or false |
| `math.ult(m, n)` | Unsigned less-than |

Constants:
- `math.pi` = 3.14159265358979323846
- `math.huge` = +Infinity
- `math.maxinteger` = 2^63 - 1
- `math.mininteger` = -2^63

### 9.5 io Library (compat mode)

| Function | Description |
|----------|-------------|
| `io.open(filename [, mode])` | Open file, return file handle |
| `io.close([file])` | Close file |
| `io.lines(filename)` | Iterator over file lines |
| `file:read(format)` | Read from file ("*l", "*n", "*a", number) |
| `file:write(...)` | Write to file |
| `file:close()` | Close file handle |
| `file:flush()` | Flush output buffer |
| `file:seek([whence [, offset]])` | Set/get file position |
| `file:lines()` | Iterator over file lines |
| `file:setvbuf(mode)` | Set buffering mode (stub) |

### 9.6 os Library (compat mode)

| Function | Description |
|----------|-------------|
| `os.time()` | Current time as integer |
| `os.date([format [, time]])` | Format date/time string |
| `os.difftime(t2, t1)` | Time difference in seconds |
| `os.clock()` | CPU time used (approximation) |
| `os.exit([code])` | Exit process |
| `os.getenv(name)` | Get environment variable |
| `os.execute(command)` | Execute shell command |
| `os.remove(filename)` | Remove file |
| `os.rename(oldname, newname)` | Rename file |

### 9.7 coroutine Library (compat mode)

| Function | Description |
|----------|-------------|
| `coroutine.create(f)` | Create coroutine |
| `coroutine.resume(co, ...)` | Resume coroutine |
| `coroutine.yield(...)` | Yield from coroutine |
| `coroutine.status(co)` | Get status ("running", "suspended", "dead") |
| `coroutine.wrap(f)` | Create wrapper function |
| `coroutine.running()` | Get current coroutine |
| `coroutine.isyieldable()` | Check if current coroutine can yield |

### 9.8 bit32 Library (compat mode)

| Function | Description |
|----------|-------------|
| `bit32.band(...)` | Bitwise AND |
| `bit32.bor(...)` | Bitwise OR |
| `bit32.bxor(...)` | Bitwise XOR |
| `bit32.bnot(x)` | Bitwise NOT |
| `bit32.lshift(x, n)` | Left shift |
| `bit32.rshift(x, n)` | Right shift (logical) |
| `bit32.arshift(x, n)` | Right shift (arithmetic) |
| `bit32.lrotate(x, n)` | Left rotate |
| `bit32.rrotate(x, n)` | Right rotate |
| `bit32.btest(...)` | Test if AND result is non-zero |
| `bit32.extract(n, field, width)` | Extract bit field |

All operations work on 32-bit unsigned integers.

### 9.9 debug Library (stubs)

| Function | Description |
|----------|-------------|
| `debug.getinfo(f)` | Returns minimal info table |
| `debug.traceback([msg])` | Returns traceback string |
| `debug.setlocal(...)` | Stub (no-op) |
| `debug.getlocal(...)` | Stub (returns nil) |

### 9.10 fs Library (system mode)

| Function | Description |
|----------|-------------|
| `fs.read(path)` | Read whole file, returns `string, err` |
| `fs.write(path, data)` | Write whole file, returns `ok, err` |
| `fs.stat(path)` | Returns `{name, path, size, is_dir, mode, mod_time}, err` |
| `fs.mkdir(path)` | Create directory tree, returns `ok, err` |
| `fs.remove(path)` | Remove file or directory tree, returns `ok, err` |
| `fs.rename(old, new)` | Rename path, returns `ok, err` |
| `fs.glob(pattern)` | Return array of matching paths, `err` on invalid pattern |
| `fs.tmpdir([prefix [, dir]])` | Create temp directory, returns `path, err` |
| `fs.tmpfile([prefix [, dir]])` | Create temp file, returns `path, err` |

Additional helpers:
- `fs.exists(path)` returns a boolean.
- `fs.list([dir])` returns directory entries as tables.
- `fs.append(path, data)` appends to a file.

### 9.11 path Library (system mode)

| Function | Description |
|----------|-------------|
| `path.join(...)` | Join path components using host OS rules |
| `path.split(path)` | Return `dir, base` |
| `path.ext(path)` | Return file extension |
| `path.normalize(path)` | Clean path (`.` / `..` collapse, separator normalization) |
| `path.relative(base, target)` | Return relative path from `base` to `target`, or `err` |
| `path.is_absolute(path)` | Return whether path is absolute |

Constants:
- `path.separator` = host path separator
- `path.list_separator` = host list separator

### 9.12 process Library (system mode)

| Function | Description |
|----------|-------------|
| `process.run(spec)` | Launch subprocess directly (no shell), capture `stdout`, `stderr`, `code`, `success` |

`spec` is a table with:
- `command` or `cmd` (string, required)
- `args` (array of strings)
- `stdin` (string)
- `cwd` (string)
- `env` (table of environment overrides)
- `inherit_env` (boolean, default true)

### 9.13 env Library (system mode)

| Function | Description |
|----------|-------------|
| `env.get(name)` | Return variable value or `nil`, plus `err` |
| `env.set(name, value)` | Set variable, returns `ok, err` |
| `env.list()` | Return table of environment variables, `err` |
| `env.unset(name)` | Remove variable, returns `ok, err` |

### 9.14 time Library (system mode)

| Function | Description |
|----------|-------------|
| `time.now()` | Current wall-clock Unix time in seconds, plus `err` |
| `time.monotonic()` | Seconds since program start, plus `err` |
| `time.sleep(seconds)` | Sleep for duration, returns `ok, err` |
| `time.format(layout [, when])` | Format Unix timestamp using Go-style layout |
| `time.parse(layout, value)` | Parse string using Go-style layout, returns Unix time |

Layout constants:
- `time.RFC3339`
- `time.RFC3339Nano`
- `time.DateOnly`
- `time.TimeOnly`
- `time.DateTime`

### 9.15 json Library (system mode)

| Function | Description |
|----------|-------------|
| `json.encode(value)` | Encode Minireva value as JSON string, returns `string, err` |
| `json.decode(string)` | Decode JSON string into Minireva values, returns `value, err` |

JSON objects decode to tables with string keys. JSON arrays decode to tables with
array entries. Mixed Minireva tables encode as JSON objects.

### 9.16 log Library (system mode)

| Function | Description |
|----------|-------------|
| `log.set_level(level)` | Set minimum emitted level (`debug`, `info`, `warn`, `error`) |
| `log.level()` | Return current minimum level |
| `log.log(level, msg [, fields])` | Emit structured log record |
| `log.debug(msg [, fields])` | Emit debug log |
| `log.info(msg [, fields])` | Emit info log |
| `log.warn(msg [, fields])` | Emit warning log |
| `log.error(msg [, fields])` | Emit error log |

Structured logs are written as JSON lines to standard error.

## 10. Cross-Platform Behavior

### 10.1 File Paths

- Source code uses forward slashes (`/`) in require paths.
- The compiler normalizes paths to the host OS convention internally.
- Generated binaries use OS-native path handling via Go's `filepath` package.

### 10.2 Line Endings

- The lexer accepts both LF (`\n`) and CRLF (`\r\n`).
- `print()` outputs using Go's `fmt.Fprintln`, which uses the OS newline.
- String literals use `\n` for newline regardless of platform.

### 10.3 Process Exit Codes

- `os.exit(0)` exits with code 0.
- Unhandled runtime errors exit with a non-zero code.
- `os.execute()` returns the exit status of the child process.

## 11. Compilation Model

### 11.1 Pipeline

```
Source (.mrv) -> Lexer -> Parser -> AST -> Semantic Analysis -> Go Codegen -> Go Compiler -> Binary
```

### 11.2 Output

- `minireva transpile` produces a standalone Go source file.
- `minireva build` produces a native executable via `go build`.
- Generated Go code depends on the `minireva/runtime` package.

### 11.3 Module Compilation

Multi-module programs are compiled into a single Go source file. Each
module becomes a Go function. Generated binaries register statically discovered
modules with the runtime loader so compat-mode runtime loads and statically
compiled imports share one module registry and cache.
