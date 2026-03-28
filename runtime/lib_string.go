/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"fmt"
	"math"
	"strings"
)

func strVal(v Value) string {
	if s, ok := v.(*StringVal); ok {
		return s.V
	}
	return ToString(v)
}

func luaStringQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\a':
			b.WriteString(`\a`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\v':
			b.WriteString(`\v`)
		case 0:
			b.WriteString(`\0`)
		default:
			if c < 32 || c == 127 {
				fmt.Fprintf(&b, "\\%d", c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func numArg(v Value) float64 {
	if n, ok := v.(*NumberVal); ok {
		return n.V
	}
	if n, ok := v.(*IntegerVal); ok {
		return float64(n.V)
	}
	return 0
}

func LibStringLen(args []Value) Value {
	if len(args) < 1 {
		return Number(0)
	}
	return Number(float64(len(strVal(args[0]))))
}

func LibStringSub(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	s := strVal(args[0])
	n := len(s)
	i := int(numArg(args[1]))
	j := n
	if len(args) >= 3 {
		j = int(numArg(args[2]))
	}
	if i < 0 {
		i = n + i + 1
	}
	if i < 1 {
		i = 1
	}
	if j < 0 {
		j = n + j + 1
	}
	if j > n {
		j = n
	}
	if i > j {
		return String("")
	}
	return String(s[i-1 : j])
}

func LibStringRep(args []Value) Value {
	if len(args) < 2 {
		return String("")
	}
	s := strVal(args[0])
	count := int(numArg(args[1]))
	if count < 0 {
		count = 0
	}
	sep := ""
	if len(args) >= 3 {
		sep = strVal(args[2])
	}
	if sep == "" {
		return String(strings.Repeat(s, count))
	}
	parts := make([]string, count)
	for i := range parts {
		parts[i] = s
	}
	return String(strings.Join(parts, sep))
}

func LibStringUpper(args []Value) Value {
	if len(args) < 1 {
		return String("")
	}
	return String(strings.ToUpper(strVal(args[0])))
}

func LibStringLower(args []Value) Value {
	if len(args) < 1 {
		return String("")
	}
	return String(strings.ToLower(strVal(args[0])))
}

func LibStringReverse(args []Value) Value {
	if len(args) < 1 {
		return String("")
	}
	s := strVal(args[0])
	bytes := []byte(s)
	for i, j := 0, len(bytes)-1; i < j; i, j = i+1, j-1 {
		bytes[i], bytes[j] = bytes[j], bytes[i]
	}
	return String(string(bytes))
}

func LibStringByte(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	s := strVal(args[0])
	i := 1
	if len(args) >= 2 {
		i = int(numArg(args[1]))
	}
	if len(args) >= 3 {
		j := int(numArg(args[2]))
		vals := make([]Value, 0)
		for idx := i; idx <= j; idx++ {
			if idx >= 1 && idx <= len(s) {
				vals = append(vals, Number(float64(s[idx-1])))
			}
		}
		return Pack(vals...)
	}
	if i < 1 || i > len(s) {
		return Nil
	}
	return Number(float64(s[i-1]))
}

func LibStringChar(args []Value) Value {
	bytes := make([]byte, 0, len(args))
	for _, a := range args {
		bytes = append(bytes, byte(numArg(a)))
	}
	return String(string(bytes))
}

func LibStringFormat(args []Value) Value {
	if len(args) < 1 {
		return String("")
	}
	format := strVal(args[0])
	goFormat, specs := luaFormatToGo(format)
	goArgs := make([]interface{}, 0, len(args)-1)
	for i, a := range args[1:] {
		spec := ""
		if i < len(specs) {
			spec = specs[i]
		}
		goArgs = append(goArgs, valueToGoInterfaceForFormat(a, spec))
	}
	return String(fmt.Sprintf(goFormat, goArgs...))
}

func valueToGoInterface(v Value) interface{} {
	switch val := v.(type) {
	case *NumberVal:
		return val.V
	case *StringVal:
		return val.V
	case *BoolVal:
		return val.V
	default:
		return ToString(v)
	}
}

func valueToGoInterfaceForFormat(v Value, spec string) interface{} {
	switch spec {
	case "d", "i", "u":
		return int(numArg(v))
	case "x", "X", "o":
		return int(numArg(v))
	case "c":
		return rune(numArg(v))
	case "q":
		return luaStringQuote(strVal(v))
	default:
		return valueToGoInterface(v)
	}
}

func luaFormatToGo(s string) (string, []string) {
	var b strings.Builder
	var specs []string
	i := 0
	for i < len(s) {
		if s[i] == '%' {
			i++
			if i >= len(s) {
				break
			}
			if s[i] == '%' {
				b.WriteString("%%")
				i++
				continue
			}
			flags := ""
			for i < len(s) {
				ch := s[i]
				if ch == '-' || ch == '+' || ch == ' ' || ch == '0' || ch == '#' {
					flags += string(ch)
					i++
				} else {
					break
				}
			}
			width := ""
			for i < len(s) && s[i] >= '0' && s[i] <= '9' {
				width += string(s[i])
				i++
			}
			precision := ""
			if i < len(s) && s[i] == '.' {
				precision = "."
				i++
				for i < len(s) && s[i] >= '0' && s[i] <= '9' {
					precision += string(s[i])
					i++
				}
			}
			if i >= len(s) {
				break
			}
			spec := s[i]
			i++
			switch spec {
			case 'd', 'i', 'u':
				fmt.Fprintf(&b, "%%%s%s%sd", flags, width, precision)
				specs = append(specs, "d")
			case 'f', 'e', 'E', 'g', 'G':
				fmt.Fprintf(&b, "%%%s%s%s%c", flags, width, precision, spec)
				specs = append(specs, "f")
			case 'x', 'X', 'o':
				fmt.Fprintf(&b, "%%%s%s%s%c", flags, width, precision, spec)
				specs = append(specs, "x")
			case 's':
				fmt.Fprintf(&b, "%%%s%s%s%c", flags, width, precision, spec)
				specs = append(specs, "s")
			case 'q':
				fmt.Fprintf(&b, "%%%s%ss", flags, width)
				specs = append(specs, "q")
			case 'c':
				fmt.Fprintf(&b, "%%%s%sc", flags, width)
				specs = append(specs, "c")
			default:
				fmt.Fprintf(&b, "%%%s%s%s%c", flags, width, precision, spec)
				specs = append(specs, "s")
			}
		} else {
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String(), specs
}

func LibStringFind(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	s := strVal(args[0])
	pattern := strVal(args[1])
	n := len(s)
	init := 1
	plain := false
	if len(args) >= 3 {
		init = int(numArg(args[2]))
	}
	if len(args) >= 4 {
		plain = IsTruthy(args[3])
	}
	if init < 0 {
		init = n + init + 1
	}
	if init < 1 {
		init = 1
	}
	if plain {
		idx := strings.Index(s[init-1:], pattern)
		if idx < 0 {
			return Nil
		}
		start := init + idx
		end := start + len(pattern) - 1
		return Pack(Number(float64(start)), Number(float64(end)))
	}
	start, end := simpleMatchByte(s, pattern, init-1)
	if start < 0 {
		return Nil
	}
	luaStart := start + 1
	luaEnd := end
	captures := extractCapturesByte(s, pattern, start, end)
	if len(captures) > 0 {
		vals := []Value{Number(float64(luaStart)), Number(float64(luaEnd))}
		for _, c := range captures {
			if c == nil {
				vals = append(vals, Nil)
			} else {
				vals = append(vals, String(string(c)))
			}
		}
		return Pack(vals...)
	}
	return Pack(Number(float64(luaStart)), Number(float64(luaEnd)))
}

func LibStringGsub(args []Value) Value {
	if len(args) < 3 {
		return String(strVal(args[0]))
	}
	s := strVal(args[0])
	pattern := strVal(args[1])
	repl := args[2]
	maxN := -1
	if len(args) >= 4 {
		maxN = int(numArg(args[3]))
	}
	var b strings.Builder
	count := 0
	i := 0
	for i < len(s) {
		if maxN >= 0 && count >= maxN {
			break
		}
		start, end := simpleMatchByte(s[i:], pattern, 0)
		if start >= 0 {
			for j := 0; j < start; j++ {
				b.WriteByte(s[i+j])
			}
			matched := s[i+start : i+end]
			captures := extractCapturesByte(s, pattern, i+start, i+end)
			replStr := getGsubReplacementByte(repl, matched, captures)
			b.WriteString(replStr)
			i += end
			count++
			if start == end {
				if i < len(s) {
					b.WriteByte(s[i])
					i++
				} else {
					break
				}
			}
		} else {
			b.WriteByte(s[i])
			i++
		}
	}
	for i < len(s) {
		b.WriteByte(s[i])
		i++
	}
	return &MultiVal{Vals: []Value{String(b.String()), Number(float64(count))}}
}

func getGsubReplacementByte(repl Value, matched string, captures [][]byte) string {
	if fn, ok := repl.(*FuncVal); ok {
		if len(captures) > 0 {
			vals := make([]Value, len(captures))
			for i, c := range captures {
				if c == nil {
					vals[i] = Nil
				} else {
					vals[i] = String(string(c))
				}
			}
			result := fn.Fn(vals)
			return strVal(result)
		}
		result := fn.Fn([]Value{String(matched)})
		return strVal(result)
	}
	if tbl, ok := repl.(*TableVal); ok {
		key := String(matched)
		if len(captures) > 0 && captures[0] != nil {
			key = String(string(captures[0]))
		}
		val := TableGet(tbl, key)
		if val == Nil {
			return matched
		}
		return strVal(val)
	}
	r := strVal(repl)
	var b strings.Builder
	for i := 0; i < len(r); i++ {
		if r[i] == '%' && i+1 < len(r) {
			switch r[i+1] {
			case '0':
				b.WriteString(matched)
				i++
			case '1', '2', '3', '4', '5', '6', '7', '8', '9':
				idx := int(r[i+1] - '1')
				if idx < len(captures) && captures[idx] != nil {
					b.Write(captures[idx])
				}
				i++
			case '%':
				b.WriteByte('%')
				i++
			default:
				b.WriteByte(r[i])
			}
		} else {
			b.WriteByte(r[i])
		}
	}
	return b.String()
}

func LibStringDump(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	if _, ok := args[0].(*FuncVal); ok {
		return String("(function)")
	}
	return Nil
}

func LibLoad(args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("load: no argument provided"))
	}
	src, ok := args[0].(*StringVal)
	if !ok {
		return Pack(Nil, String("load: argument must be a string"))
	}
	fn, err := compileChunk(src.V, callerSourceFile())
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return fn
}

func registerStdLibs() {
	strLib := Table()
	TableSet(strLib, String("len"), &FuncVal{Fn: LibStringLen})
	TableSet(strLib, String("sub"), &FuncVal{Fn: LibStringSub})
	TableSet(strLib, String("rep"), &FuncVal{Fn: LibStringRep})
	TableSet(strLib, String("upper"), &FuncVal{Fn: LibStringUpper})
	TableSet(strLib, String("lower"), &FuncVal{Fn: LibStringLower})
	TableSet(strLib, String("reverse"), &FuncVal{Fn: LibStringReverse})
	TableSet(strLib, String("byte"), &FuncVal{Fn: LibStringByte})
	TableSet(strLib, String("char"), &FuncVal{Fn: LibStringChar})
	TableSet(strLib, String("format"), &FuncVal{Fn: LibStringFormat})
	TableSet(strLib, String("find"), &FuncVal{Fn: LibStringFind})
	TableSet(strLib, String("gsub"), &FuncVal{Fn: LibStringGsub})
	TableSet(strLib, String("match"), &FuncVal{Fn: LibStringMatch})
	TableSet(strLib, String("gmatch"), &FuncVal{Fn: LibStringGmatch})
	TableSet(strLib, String("gfind"), &FuncVal{Fn: LibStringGmatch})
	TableSet(strLib, String("dump"), &FuncVal{Fn: LibStringDump})
	setGlobalDirect("string", strLib)

	tblLib := Table()
	TableSet(tblLib, String("insert"), &FuncVal{Fn: LibTableInsert})
	TableSet(tblLib, String("remove"), &FuncVal{Fn: LibTableRemove})
	TableSet(tblLib, String("sort"), &FuncVal{Fn: LibTableSort})
	TableSet(tblLib, String("concat"), &FuncVal{Fn: LibTableConcat})
	TableSet(tblLib, String("unpack"), &FuncVal{Fn: LibTableUnpack})
	TableSet(tblLib, String("getn"), &FuncVal{Fn: LibTableGetn})
	TableSet(tblLib, String("maxn"), &FuncVal{Fn: LibTableMaxn})
	TableSet(tblLib, String("move"), &FuncVal{Fn: LibTableMove})
	TableSet(tblLib, String("pack"), &FuncVal{Fn: LibTablePack})
	TableSet(tblLib, String("foreach"), &FuncVal{Fn: LibTableForeach})
	TableSet(tblLib, String("foreachi"), &FuncVal{Fn: LibTableForeachi})
	setGlobalDirect("table", tblLib)
	setGlobalDirect("unpack", &FuncVal{Fn: LibTableUnpack})

	mathLib := Table()
	TableSet(mathLib, String("floor"), &FuncVal{Fn: LibMathFloor})
	TableSet(mathLib, String("ceil"), &FuncVal{Fn: LibMathCeil})
	TableSet(mathLib, String("max"), &FuncVal{Fn: LibMathMax})
	TableSet(mathLib, String("min"), &FuncVal{Fn: LibMathMin})
	TableSet(mathLib, String("sqrt"), &FuncVal{Fn: LibMathSqrt})
	TableSet(mathLib, String("abs"), &FuncVal{Fn: LibMathAbs})
	TableSet(mathLib, String("random"), &FuncVal{Fn: LibMathRandom})
	TableSet(mathLib, String("randomseed"), &FuncVal{Fn: LibMathRandomSeed})
	TableSet(mathLib, String("pi"), Number(math.Pi))
	TableSet(mathLib, String("huge"), Number(math.Inf(1)))
	TableSet(mathLib, String("tointeger"), &FuncVal{Fn: LibMathTointeger})
	TableSet(mathLib, String("type"), &FuncVal{Fn: LibMathType})
	TableSet(mathLib, String("ult"), &FuncVal{Fn: LibMathUlt})
	TableSet(mathLib, String("log"), &FuncVal{Fn: LibMathLog})
	TableSet(mathLib, String("exp"), &FuncVal{Fn: LibMathExp})
	TableSet(mathLib, String("fmod"), &FuncVal{Fn: LibMathFmod})
	TableSet(mathLib, String("pow"), &FuncVal{Fn: LibMathPow})
	TableSet(mathLib, String("sin"), &FuncVal{Fn: LibMathSin})
	TableSet(mathLib, String("cos"), &FuncVal{Fn: LibMathCos})
	TableSet(mathLib, String("tan"), &FuncVal{Fn: LibMathTan})
	TableSet(mathLib, String("asin"), &FuncVal{Fn: LibMathAsin})
	TableSet(mathLib, String("acos"), &FuncVal{Fn: LibMathAcos})
	TableSet(mathLib, String("atan"), &FuncVal{Fn: LibMathAtan})
	TableSet(mathLib, String("modf"), &FuncVal{Fn: LibMathModf})
	TableSet(mathLib, String("maxinteger"), Integer(int64(1<<63-1)))
	TableSet(mathLib, String("mininteger"), Integer(int64(-(1 << 63))))
	setGlobalDirect("math", mathLib)

	setGlobalDirect("next", &FuncVal{Fn: LibNext})
	setGlobalDirect("rawequal", &FuncVal{Fn: LibRawequal})
	setGlobalDirect("rawlen", &FuncVal{Fn: LibRawlen})
	registerBuiltinFunctions()
}
