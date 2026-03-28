/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"testing"
)

func valEquals(a, b Value) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return Equals(a, b)
}

func TestPackUnpack(t *testing.T) {
	packed := Pack(Number(1), String("hello"), Bool(true))
	m, ok := packed.(*MultiVal)
	if !ok {
		t.Fatal("expected MultiVal")
	}
	if len(m.Vals) != 3 {
		t.Errorf("expected 3 values, got %d", len(m.Vals))
	}
	if !valEquals(Unpack(packed, 0), Number(1)) {
		t.Error("Unpack(0) should be 1")
	}
	if !valEquals(Unpack(packed, 1), String("hello")) {
		t.Error("Unpack(1) should be 'hello'")
	}
	if !valEquals(Unpack(packed, 2), Bool(true)) {
		t.Error("Unpack(2) should be true")
	}
	if !valEquals(Unpack(packed, 3), Nil) {
		t.Error("Unpack out of bounds should be Nil")
	}
	if !valEquals(Unpack(Nil, 0), Nil) {
		t.Error("Unpack of non-MultiVal should be Nil")
	}
}

func TestCallValue(t *testing.T) {
	fn := &FuncVal{Fn: func(args []Value) Value {
		if len(args) > 0 {
			return args[0]
		}
		return Nil
	}}
	result := CallValue(fn, []Value{Number(42)})
	if !valEquals(result, Number(42)) {
		t.Errorf("expected 42, got %v", result)
	}
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for non-callable value")
		}
	}()
	_ = CallValue(Nil, []Value{Number(42)})
}

func TestCallMethod(t *testing.T) {
	tbl := Table()
	tbl.Map["greet"] = &FuncVal{Fn: func(args []Value) Value {
		return String("hello, " + ToString(args[0]))
	}}
	result := CallMethod(tbl, String("greet"), []Value{String("world")})
	if !valEquals(result, String("hello, world")) {
		t.Errorf("expected 'hello, world', got %v", result)
	}
}

func TestCallFunc(t *testing.T) {
	tbl := Table()
	tbl.Map["double"] = &FuncVal{Fn: func(args []Value) Value {
		if n, ok := args[0].(*NumberVal); ok {
			return Number(n.V * 2)
		}
		return Nil
	}}
	result := CallFunc(tbl, String("double"), []Value{Number(5)})
	n, ok := result.(*NumberVal)
	if !ok || n.V != 10 {
		t.Errorf("expected 10, got %v", result)
	}
}

func TestIpairsIterator(t *testing.T) {
	tbl := Table()
	tbl.Arr = []Value{Number(10), Number(20), Number(30)}

	iter := Ipairs(tbl)
	state := StartIterator(iter)

	result := Next(state)
	if result == nil {
		t.Fatal("expected first iteration")
	}
	if !valEquals(Unpack(result, 0), Number(1)) {
		t.Error("expected key 1")
	}
	if !valEquals(Unpack(result, 1), Number(10)) {
		t.Error("expected value 10")
	}

	result = Next(state)
	if result == nil {
		t.Fatal("expected second iteration")
	}
	if !valEquals(Unpack(result, 0), Number(2)) {
		t.Error("expected key 2")
	}
	if !valEquals(Unpack(result, 1), Number(20)) {
		t.Error("expected value 20")
	}

	result = Next(state)
	if result == nil {
		t.Fatal("expected third iteration")
	}

	result = Next(state)
	if result != nil {
		t.Error("expected nil after exhausting iterator")
	}
}

func TestPairsIterator(t *testing.T) {
	tbl := Table()
	tbl.Arr = []Value{Number(1)}
	tbl.Map["name"] = String("test")
	tbl.Map["count"] = Number(3)

	iter := Pairs(tbl)
	state := StartIterator(iter)

	keys := make(map[string]bool)
	for i := 0; i < 10; i++ {
		result := Next(state)
		if result == nil {
			break
		}
		k := Unpack(result, 0)
		keys[ToString(k)] = true
	}

	if !keys["1"] {
		t.Error("expected array key 1")
	}
	if !keys["name"] {
		t.Error("expected map key 'name'")
	}
	if !keys["count"] {
		t.Error("expected map key 'count'")
	}
}

func TestEmptyIterators(t *testing.T) {
	tbl := Table()

	ipIter := Ipairs(tbl)
	ipState := StartIterator(ipIter)
	if Next(ipState) != nil {
		t.Error("ipairs of empty table should return nil immediately")
	}

	pIter := Pairs(tbl)
	pState := StartIterator(pIter)
	if Next(pState) != nil {
		t.Error("pairs of empty table should return nil immediately")
	}
}

func TestStartIteratorNil(t *testing.T) {
	result := StartIterator(Nil)
	if result != nil {
		t.Error("StartIterator(nil) should return nil")
	}
}

func TestToStringFuncVal(t *testing.T) {
	fn := &FuncVal{Fn: func(args []Value) Value { return Nil }}
	s := ToString(fn)
	if s == "" {
		t.Error("ToString of FuncVal should not be empty")
	}
}

func TestToStringMultiVal(t *testing.T) {
	mv := &MultiVal{Vals: []Value{Number(1), String("a")}}
	s := ToString(mv)
	if s != "1, a" {
		t.Errorf("expected '1, a', got %q", s)
	}
}

func TestIntegerArithmetic(t *testing.T) {
	a := Integer(10)
	b := Integer(20)
	result := Add(a, b)
	if iv, ok := result.(*IntegerVal); !ok || iv.V != 30 {
		t.Errorf("expected IntegerVal(30), got %v", result)
	}
}

func TestIntegerLargePrecision(t *testing.T) {
	big := Integer(9007199254740992)
	s := ToString(big)
	if s != "9007199254740992" {
		t.Errorf("expected '9007199254740992', got %s", s)
	}
}

func TestIntegerFloatMixed(t *testing.T) {
	a := Integer(10)
	b := Number(3.5)
	result := Add(a, b)
	if nv, ok := result.(*NumberVal); !ok || nv.V != 13.5 {
		t.Errorf("expected NumberVal(13.5), got %v", result)
	}
}

func TestIntegerDivAlwaysFloat(t *testing.T) {
	a := Integer(10)
	b := Integer(2)
	result := Div(a, b)
	if _, ok := result.(*NumberVal); !ok {
		t.Errorf("expected NumberVal from integer division, got %v", result)
	}
}

func TestTableHashKeys(t *testing.T) {
	tbl := Table()
	key := Bool(true)
	TableSet(tbl, key, String("yes"))
	val := RawGet(tbl, key)
	if !valEquals(val, String("yes")) {
		t.Error("expected hash key lookup to work")
	}
}

func TestTableIntegerKey(t *testing.T) {
	tbl := Table()
	TableSet(tbl, Integer(5), String("five"))
	val := RawGet(tbl, Integer(5))
	if !valEquals(val, String("five")) {
		t.Error("expected integer key lookup to work")
	}
}

func TestNewindexDelegationToTable(t *testing.T) {
	original := Table()
	proxy := Table()
	proxy.Metatable = Table()
	proxyMetatable := proxy.Metatable
	TableSet(proxyMetatable, String("__newindex"), original)
	TableSet(proxy, String("key"), String("value"))
	if RawGet(original, String("key")) == Nil {
		t.Error("expected __newindex to delegate to proxy table")
	}
	if RawGet(proxy, String("key")) != Nil {
		t.Error("expected original table to be unchanged")
	}
}

func TestPcallMultiReturn(t *testing.T) {
	fn := &FuncVal{Fn: func(args []Value) Value {
		return Pack(Number(1), String("a"), Number(2))
	}}
	result := BuiltinPcallWithError(fn, nil)
	mv, ok := result.(*MultiVal)
	if !ok {
		t.Fatal("expected MultiVal from pcall")
	}
	if len(mv.Vals) != 4 {
		t.Fatalf("expected 4 values (true + 3 returns), got %d", len(mv.Vals))
	}
	if !valEquals(mv.Vals[0], Bool(true)) {
		t.Error("expected first value to be true")
	}
	if !valEquals(mv.Vals[1], Number(1)) {
		t.Error("expected second value to be 1")
	}
	if !valEquals(mv.Vals[2], String("a")) {
		t.Error("expected third value to be 'a'")
	}
	if !valEquals(mv.Vals[3], Number(2)) {
		t.Error("expected fourth value to be 2")
	}
}

func TestPairsSortedKeys(t *testing.T) {
	tbl := Table()
	tbl.Map["c"] = Number(3)
	tbl.Map["a"] = Number(1)
	tbl.Map["b"] = Number(2)
	iter := Pairs(tbl)
	state := StartIterator(iter)
	var keys []string
	for i := 0; i < 10; i++ {
		result := Next(state)
		if result == nil {
			break
		}
		k := Unpack(result, 0)
		keys = append(keys, ToString(k))
	}
	if len(keys) != 3 {
		t.Fatalf("expected 3 keys, got %d", len(keys))
	}
	if keys[0] != "a" || keys[1] != "b" || keys[2] != "c" {
		t.Errorf("expected sorted keys [a b c], got %v", keys)
	}
}

func TestSparseIntegerKeyLookupUsesHashStorage(t *testing.T) {
	tbl := Table()
	TableSet(tbl, Integer(100), String("x"))

	if len(tbl.Arr) != 0 {
		t.Fatalf("expected sparse key to avoid array allocation, got len=%d", len(tbl.Arr))
	}
	if !valEquals(RawGet(tbl, Integer(100)), String("x")) {
		t.Fatal("expected raw lookup of sparse key to succeed")
	}
	if !valEquals(TableGet(tbl, Integer(100)), String("x")) {
		t.Fatal("expected table lookup of sparse key to succeed")
	}

	state := StartIterator(Pairs(tbl))
	result := Next(state)
	if result == nil {
		t.Fatal("expected pairs iterator to yield sparse key")
	}
	if !valEquals(Unpack(result, 0), Integer(100)) {
		t.Fatalf("expected sparse iterator key 100, got %s", ToString(Unpack(result, 0)))
	}
	if !valEquals(Unpack(result, 1), String("x")) {
		t.Fatalf("expected sparse iterator value x, got %s", ToString(Unpack(result, 1)))
	}
	if Next(state) != nil {
		t.Fatal("expected only one sparse entry")
	}
}

func TestTableSetNilDeletesMapAndHashEntries(t *testing.T) {
	tbl := Table()
	TableSet(tbl, String("a"), String("value"))
	TableSet(tbl, Integer(100), String("sparse"))

	TableSet(tbl, String("a"), Nil)
	TableSet(tbl, Integer(100), Nil)

	if RawGet(tbl, String("a")) != Nil {
		t.Fatal("expected string key deletion to remove map entry")
	}
	if RawGet(tbl, Integer(100)) != Nil {
		t.Fatal("expected sparse numeric key deletion to remove hash entry")
	}
	if len(tbl.Map) != 0 || len(tbl.HashKeys) != 0 {
		t.Fatalf("expected table to be empty after deletion, map=%d hash=%d", len(tbl.Map), len(tbl.HashKeys))
	}
	if Next(StartIterator(Pairs(tbl))) != nil {
		t.Fatal("expected no entries after deleting table keys")
	}
}
