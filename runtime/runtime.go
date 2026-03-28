/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Value interface {
	value()
}

type NumberVal struct {
	V float64
}

func (n *NumberVal) value() {}

type IntegerVal struct {
	V int64
}

func (n *IntegerVal) value() {}

type StringVal struct {
	V string
}

func (s *StringVal) value() {}

type BoolVal struct {
	V bool
}

func (b *BoolVal) value() {}

type NilVal struct{}

func (n *NilVal) value() {}

type HashEntry struct {
	Key   Value
	Value Value
}

type TableVal struct {
	Arr       []Value
	Map       map[string]Value
	HashKeys  []HashEntry
	Metatable *TableVal
	WeakMode  string
}

func (t *TableVal) value() {}

func TableCount(tbl *TableVal) int {
	return len(tbl.Arr) + len(tbl.Map) + len(tbl.HashKeys)
}

var Nil = &NilVal{}

func Number(v float64) *NumberVal {
	return &NumberVal{V: v}
}

func Integer(v int64) *IntegerVal {
	return &IntegerVal{V: v}
}

func String(v string) *StringVal {
	return &StringVal{V: v}
}

func Bool(v bool) *BoolVal {
	return &BoolVal{V: v}
}

func Table() *TableVal {
	return &TableVal{
		Arr: make([]Value, 0),
		Map: make(map[string]Value),
	}
}

func IsTruthy(v Value) bool {
	switch val := v.(type) {
	case *BoolVal:
		return val.V
	case *NilVal:
		return false
	default:
		return true
	}
}

func TableLen(t *TableVal) int {
	return len(t.Arr)
}

func And(a, b Value) Value {
	if !IsTruthy(a) {
		return a
	}
	return b
}

func Or(a, b Value) Value {
	if IsTruthy(a) {
		return a
	}
	return b
}

type MultiVal struct {
	Vals []Value
}

func (m *MultiVal) value() {}

func Pack(vals ...Value) Value {
	return &MultiVal{Vals: vals}
}

func Unpack(v Value, i int) Value {
	if m, ok := v.(*MultiVal); ok {
		if i >= 0 && i < len(m.Vals) {
			return m.Vals[i]
		}
		return Nil
	}
	if i == 0 {
		return v
	}
	return Nil
}

func UnpackAll(v Value) []Value {
	if m, ok := v.(*MultiVal); ok {
		return m.Vals
	}
	return []Value{v}
}

func FirstValue(v Value) Value {
	if m, ok := v.(*MultiVal); ok {
		if len(m.Vals) > 0 {
			return m.Vals[0]
		}
		return Nil
	}
	return v
}

func PackExpand(vals ...Value) Value {
	if len(vals) == 0 {
		return &MultiVal{}
	}
	result := make([]Value, 0, len(vals)+4)
	for i, v := range vals {
		if i == len(vals)-1 {
			if m, ok := v.(*MultiVal); ok {
				result = append(result, m.Vals...)
			} else {
				result = append(result, v)
			}
		} else {
			result = append(result, FirstValue(v))
		}
	}
	return &MultiVal{Vals: result}
}

type FuncVal struct {
	Fn func([]Value) Value
}

func (f *FuncVal) value() {}

func valueTypeName(v Value) string {
	switch v.(type) {
	case *NilVal:
		return "nil"
	case *BoolVal:
		return "boolean"
	case *StringVal:
		return "string"
	case *TableVal:
		return "table"
	case *FuncVal:
		return "function"
	case *IntegerVal, *NumberVal:
		return "number"
	case *MultiVal:
		return "multi"
	default:
		return "unknown"
	}
}

func callError(v Value) Value {
	BuiltinError(String(fmt.Sprintf("attempt to call a %s value", valueTypeName(v))), 1)
	return Nil
}

func CallValue(fn Value, args []Value) Value {
	if f, ok := fn.(*FuncVal); ok {
		return f.Fn(args)
	}
	if tbl, ok := fn.(*TableVal); ok {
		mm := getMetamethod(tbl, "__call")
		if mm != Nil {
			if f, ok := mm.(*FuncVal); ok {
				callArgs := make([]Value, 0, len(args)+1)
				callArgs = append(callArgs, tbl)
				callArgs = append(callArgs, args...)
				return f.Fn(callArgs)
			}
		}
	}
	return callError(fn)
}

func CallMethod(obj, method Value, args []Value) Value {
	if tbl, ok := obj.(*TableVal); ok {
		return CallValue(TableGet(tbl, method), args)
	}
	if _, ok := obj.(*StringVal); ok {
		strLib := GetGlobal("string")
		if strTbl, ok := strLib.(*TableVal); ok {
			if fn := RawGet(strTbl, method); fn != Nil {
				return CallValue(fn, args)
			}
		}
	}
	return CallValue(Nil, args)
}

func CallFunc(table, key Value, args []Value) Value {
	return CallValue(TableGet(table, key), args)
}

type IteratorVal struct {
	Table    *TableVal
	ArrayIdx int
	MapKeys  []string
	MapIdx   int
	HashIdx  int
	Kind     string
}

func (it *IteratorVal) value() {}

func Pairs(t Value) Value {
	if tbl, ok := t.(*TableVal); ok {
		keys := make([]string, 0, len(tbl.Map))
		for k := range tbl.Map {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return &IteratorVal{
			Table:    tbl,
			ArrayIdx: 0,
			MapKeys:  keys,
			MapIdx:   0,
			Kind:     "pairs",
		}
	}
	return &IteratorVal{Kind: "pairs"}
}

func Ipairs(t Value) Value {
	if tbl, ok := t.(*TableVal); ok {
		return &IteratorVal{
			Table:    tbl,
			ArrayIdx: 0,
			Kind:     "ipairs",
		}
	}
	return &IteratorVal{Kind: "ipairs"}
}

func StartIterator(v Value) Value {
	if it, ok := v.(*IteratorVal); ok {
		return &IteratorVal{
			Table:    it.Table,
			ArrayIdx: it.ArrayIdx,
			MapKeys:  it.MapKeys,
			MapIdx:   it.MapIdx,
			HashIdx:  it.HashIdx,
			Kind:     it.Kind,
		}
	}
	if _, ok := v.(*FuncVal); ok {
		return v
	}
	return nil
}

func Next(state Value) Value {
	if it, ok := state.(*IteratorVal); ok {
		if it.Kind == "ipairs" {
			if it.Table != nil && it.ArrayIdx < len(it.Table.Arr) {
				key := Integer(int64(it.ArrayIdx + 1))
				val := it.Table.Arr[it.ArrayIdx]
				it.ArrayIdx++
				if IsNil(val) {
					return nil
				}
				return &MultiVal{Vals: []Value{key, val}}
			}
			return nil
		}
		if it.Kind == "pairs" {
			for it.Table != nil && it.ArrayIdx < len(it.Table.Arr) {
				key := Integer(int64(it.ArrayIdx + 1))
				val := it.Table.Arr[it.ArrayIdx]
				it.ArrayIdx++
				if IsNil(val) {
					continue
				}
				return &MultiVal{Vals: []Value{key, val}}
			}
			for it.MapIdx < len(it.MapKeys) {
				key := String(it.MapKeys[it.MapIdx])
				val := it.Table.Map[it.MapKeys[it.MapIdx]]
				it.MapIdx++
				if IsNil(val) {
					continue
				}
				return &MultiVal{Vals: []Value{key, val}}
			}
			for it.HashIdx < len(it.Table.HashKeys) {
				entry := it.Table.HashKeys[it.HashIdx]
				it.HashIdx++
				if IsNil(entry.Value) {
					continue
				}
				return &MultiVal{Vals: []Value{entry.Key, entry.Value}}
			}
			return nil
		}
	}
	if f, ok := state.(*FuncVal); ok {
		result := f.Fn([]Value{})
		if result == nil || result == Nil {
			return nil
		}
		return result
	}
	return nil
}

func GetIteratorValue(v Value, i int) Value {
	return Unpack(v, i)
}

func BuiltinType(v Value) Value {
	switch v.(type) {
	case *NumberVal, *IntegerVal:
		return String("number")
	case *StringVal:
		return String("string")
	case *BoolVal:
		return String("boolean")
	case *NilVal:
		return String("nil")
	case *TableVal:
		return String("table")
	case *FuncVal:
		return String("function")
	case *MultiVal:
		return String("multi")
	default:
		return String("unknown")
	}
}

func BuiltinTostring(v Value) Value {
	return String(ToString(v))
}

func BuiltinTonumber(v Value) Value {
	switch val := v.(type) {
	case *NumberVal:
		return v
	case *IntegerVal:
		return v
	case *StringVal:
		s := strings.TrimSpace(val.V)
		if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
			n, err := strconv.ParseInt(s, 0, 64)
			if err == nil {
				return Integer(n)
			}
			f, err := strconv.ParseFloat(s, 64)
			if err == nil {
				return Number(f)
			}
			return Nil
		}
		i, err := strconv.ParseInt(s, 10, 64)
		if err == nil {
			return Integer(i)
		}
		f, err := strconv.ParseFloat(s, 64)
		if err == nil {
			return Number(f)
		}
	}
	return Nil
}

func BuiltinRawget(table, key Value) Value {
	return RawGet(table, key)
}

func BuiltinRawset(table, key, val Value) Value {
	RawSet(table, key, val)
	return table
}

func BuiltinSelect(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	idx := args[0]
	if s, ok := idx.(*StringVal); ok && s.V == "#" {
		return Integer(int64(len(args) - 1))
	}
	n, ok := idx.(*NumberVal)
	if !ok {
		if iv, okI := idx.(*IntegerVal); okI {
			n = Number(float64(iv.V))
			ok = true
		}
	}
	if !ok {
		return Nil
	}
	i := int(n.V)
	if i < 0 {
		i = len(args) - 1 + i
	}
	if i < 1 {
		return Nil
	}
	if i >= len(args) {
		return Nil
	}
	if i+1 < len(args) {
		return Pack(args[i:]...)
	}
	return args[i]
}

var globalsMu sync.RWMutex
var Globals = make(map[string]Value)

var startTime = time.Now()
var SourceFile string
var SourceLine int
var SourceColumn int

type StackFrame struct {
	File     string
	Function string
	Line     int
	Column   int
}

var stackMu sync.Mutex
var callStack []StackFrame

func resetCallStack() {
	stackMu.Lock()
	callStack = nil
	stackMu.Unlock()
}

func PushStackFrame(file, function string) {
	stackMu.Lock()
	callStack = append(callStack, StackFrame{
		File:     file,
		Function: function,
		Line:     SourceLine,
		Column:   SourceColumn,
	})
	stackMu.Unlock()
}

func PopStackFrame() {
	stackMu.Lock()
	if len(callStack) > 0 {
		callStack = callStack[:len(callStack)-1]
	}
	stackMu.Unlock()
}

func SetLocation(file string, line, column int) {
	if file != "" {
		SourceFile = file
	}
	SourceLine = line
	SourceColumn = column

	stackMu.Lock()
	if n := len(callStack); n > 0 {
		callStack[n-1].File = SourceFile
		callStack[n-1].Line = line
		callStack[n-1].Column = column
	}
	stackMu.Unlock()
}

func snapshotStack() []StackFrame {
	stackMu.Lock()
	defer stackMu.Unlock()
	stack := make([]StackFrame, len(callStack))
	copy(stack, callStack)
	return stack
}

func formatTraceback(stack []StackFrame) string {
	if len(stack) == 0 {
		return "stack traceback:\n\t[C]: ?"
	}
	var b strings.Builder
	b.WriteString("stack traceback:")
	for i := len(stack) - 1; i >= 0; i-- {
		frame := stack[i]
		b.WriteString("\n\t")
		if frame.File != "" {
			b.WriteString(frame.File)
		} else {
			b.WriteString("=[C]")
		}
		if frame.Line > 0 {
			b.WriteString(fmt.Sprintf(":%d", frame.Line))
			if frame.Column > 0 {
				b.WriteString(fmt.Sprintf(":%d", frame.Column))
			}
		}
		if frame.Function != "" {
			b.WriteString(fmt.Sprintf(" in function '%s'", frame.Function))
		} else {
			b.WriteString(" in function '?'")
		}
	}
	return b.String()
}

func CurrentTraceback() string {
	return formatTraceback(snapshotStack())
}

func HandlePanic() {
	if r := recover(); r != nil {
		switch err := r.(type) {
		case *LuaError:
			fmt.Fprintln(os.Stderr, err.Error())
		default:
			fmt.Fprintf(os.Stderr, "panic: %v\n", r)
		}
		os.Exit(1)
	}
}

func init() {
	ResetState()
}

// ResetState clears all global state and re-initializes standard libraries.
// Call this between runs to ensure a clean environment.
func ResetState() {
	globalsMu.Lock()
	Globals = make(map[string]Value)
	startTime = time.Now()
	SourceFile = ""
	SourceLine = 0
	SourceColumn = 0
	resetCallStack()
	resetLogState()
	registerStdLibs()
	registerFsLib()
	registerPathLib()
	registerProcessLib()
	registerEnvLib()
	registerTimeLib()
	registerJSONLib()
	registerLogLib()
	registerIOLib()
	registerOSLib()
	registerCoroutineLib()
	registerBit32Lib()
	registerDebugLib()
	globalsMu.Unlock()
	resetModuleState()
	resetRNG()
}

func BuiltinPrint(args []Value) Value {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		parts = append(parts, ToString(a))
	}
	fmt.Fprintln(os.Stdout, strings.Join(parts, "\t"))
	return Nil
}

type LuaError struct {
	Value  Value
	File   string
	Line   int
	Column int
	Stack  []StackFrame
}

func (e *LuaError) Error() string {
	loc := ""
	if e.File != "" {
		loc = e.File + ":"
	}
	if e.Line > 0 {
		loc += fmt.Sprintf("%d:", e.Line)
		if e.Column > 0 {
			loc += fmt.Sprintf("%d:", e.Column)
		}
	}
	if loc != "" {
		loc += " "
	}
	msg := loc + "error: " + ToString(e.Value)
	if len(e.Stack) > 0 {
		msg += "\n" + formatTraceback(e.Stack)
	}
	return msg
}

func BuiltinError(val Value, level int) Value {
	panic(&LuaError{
		Value:  val,
		File:   SourceFile,
		Line:   SourceLine,
		Column: SourceColumn,
		Stack:  snapshotStack(),
	})
}

func BuiltinErrorAt(val Value, file string, line int) Value {
	panic(&LuaError{
		Value:  val,
		File:   file,
		Line:   line,
		Column: SourceColumn,
		Stack:  snapshotStack(),
	})
}

func BuiltinAssert(v Value, msg Value) Value {
	if !IsTruthy(v) {
		if msg == nil {
			msg = String("assertion failed!")
		}
		panic(&LuaError{
			Value:  msg,
			File:   SourceFile,
			Line:   SourceLine,
			Column: SourceColumn,
			Stack:  snapshotStack(),
		})
	}
	return v
}

func BuiltinPcallWithError(fn Value, args []Value) Value {
	return xpcallImpl(fn, args, nil)
}

func BuiltinXpcallWithError(fn Value, args []Value, handler Value) Value {
	return xpcallImpl(fn, args, handler)
}

func xpcallImpl(fn Value, args []Value, handler Value) Value {
	var pcallErr Value
	var pcallOk bool
	var pcallResult Value
	func() {
		defer func() {
			if r := recover(); r != nil {
				if luaErr, ok := r.(*LuaError); ok {
					pcallErr = luaErr.Value
				} else {
					pcallErr = String(fmt.Sprintf("%v", r))
				}
				pcallOk = false
			}
		}()
		pcallResult = CallValue(fn, args)
		pcallOk = true
	}()
	if !pcallOk && handler != nil {
		pcallErr = CallValue(handler, []Value{pcallErr})
	}
	if pcallOk {
		if mv, ok := pcallResult.(*MultiVal); ok {
			vals := make([]Value, 0, len(mv.Vals)+1)
			vals = append(vals, Bool(true))
			vals = append(vals, mv.Vals...)
			return &MultiVal{Vals: vals}
		}
		return &MultiVal{Vals: []Value{Bool(true), pcallResult}}
	}
	return &MultiVal{Vals: []Value{Bool(false), pcallErr}}
}

func GetGlobal(name string) Value {
	globalsMu.RLock()
	defer globalsMu.RUnlock()
	if v, ok := Globals[name]; ok {
		return v
	}
	return Nil
}

func SetGlobal(name string, v Value) {
	globalsMu.Lock()
	defer globalsMu.Unlock()
	Globals[name] = v
}

// setGlobalDirect writes to Globals without acquiring the lock.
// Caller must hold globalsMu.
func setGlobalDirect(name string, v Value) {
	Globals[name] = v
}

func IsNil(v Value) bool {
	_, ok := v.(*NilVal)
	return ok
}
