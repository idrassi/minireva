/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

func LibTableInsert(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	tbl, ok := args[0].(*TableVal)
	if !ok {
		return Nil
	}
	if len(args) == 2 {
		tbl.Arr = append(tbl.Arr, args[1])
		return Nil
	}
	pos := int(numArg(args[1]))
	val := args[2]
	if pos < 1 {
		pos = 1
	}
	if pos > len(tbl.Arr)+1 {
		pos = len(tbl.Arr) + 1
	}
	tbl.Arr = append(tbl.Arr, Nil)
	copy(tbl.Arr[pos:], tbl.Arr[pos-1:])
	tbl.Arr[pos-1] = val
	return Nil
}

func LibTableRemove(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	tbl, ok := args[0].(*TableVal)
	if !ok {
		return Nil
	}
	pos := len(tbl.Arr)
	if len(args) >= 2 {
		pos = int(numArg(args[1]))
	}
	if pos < 1 || pos > len(tbl.Arr) {
		return Nil
	}
	removed := tbl.Arr[pos-1]
	tbl.Arr = append(tbl.Arr[:pos-1], tbl.Arr[pos:]...)
	return removed
}

func LibTableSort(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	tbl, ok := args[0].(*TableVal)
	if !ok {
		return Nil
	}
	var comp func(i, j int) bool
	if len(args) >= 2 {
		if fn, ok := args[1].(*FuncVal); ok {
			comp = func(i, j int) bool {
				var result Value
				func() {
					defer func() {
						if r := recover(); r != nil {
							result = Nil
						}
					}()
					result = fn.Fn([]Value{tbl.Arr[i], tbl.Arr[j]})
				}()
				return IsTruthy(result)
			}
		}
	}
	if comp == nil {
		comp = func(i, j int) bool {
			ni, okI := tbl.Arr[i].(*NumberVal)
			nj, okJ := tbl.Arr[j].(*NumberVal)
			if okI && okJ {
				return ni.V < nj.V
			}
			ii, okII := tbl.Arr[i].(*IntegerVal)
			ij, okIJ := tbl.Arr[j].(*IntegerVal)
			if okII && okIJ {
				return ii.V < ij.V
			}
			if okI && okIJ {
				return ni.V < float64(ij.V)
			}
			if okII && okJ {
				return float64(ii.V) < nj.V
			}
			si, okSI := tbl.Arr[i].(*StringVal)
			sj, okSJ := tbl.Arr[j].(*StringVal)
			if okSI && okSJ {
				return si.V < sj.V
			}
			ti := BuiltinType(tbl.Arr[i])
			tj := BuiltinType(tbl.Arr[j])
			if tiS, ok1 := ti.(*StringVal); ok1 {
				if tjS, ok2 := tj.(*StringVal); ok2 {
					return tiS.V < tjS.V
				}
			}
			return i < j
		}
	}
	sort.Slice(tbl.Arr, comp)
	return Nil
}

func LibTableConcat(args []Value) Value {
	if len(args) < 1 {
		return String("")
	}
	tbl, ok := args[0].(*TableVal)
	if !ok {
		return String("")
	}
	sep := ""
	if len(args) >= 2 {
		sep = strVal(args[1])
	}
	i := 1
	if len(args) >= 3 {
		i = int(numArg(args[2]))
	}
	j := len(tbl.Arr)
	if len(args) >= 4 {
		j = int(numArg(args[3]))
	}
	if i < 1 {
		i = 1
	}
	if j > len(tbl.Arr) {
		j = len(tbl.Arr)
	}
	parts := make([]string, 0, j-i+1)
	for idx := i - 1; idx < j && idx < len(tbl.Arr); idx++ {
		v := tbl.Arr[idx]
		switch v.(type) {
		case *StringVal, *NumberVal, *IntegerVal:
			parts = append(parts, ToString(v))
		default:
			panic("invalid value (table) at index " + ToString(Integer(int64(idx+1))) + " in table for 'concat'")
		}
	}
	return String(joinStrings(parts, sep))
}

func joinStrings(parts []string, sep string) string {
	return strings.Join(parts, sep)
}

func LibTableGetn(args []Value) Value {
	if len(args) < 1 {
		return Integer(0)
	}
	tbl, ok := args[0].(*TableVal)
	if !ok {
		return Integer(0)
	}
	return Integer(int64(len(tbl.Arr)))
}

func LibTableMaxn(args []Value) Value {
	if len(args) < 1 {
		return Number(0)
	}
	tbl, ok := args[0].(*TableVal)
	if !ok {
		return Number(0)
	}
	maxN := 0.0
	for i := 1; i <= len(tbl.Arr); i++ {
		maxN = math.Max(maxN, float64(i))
	}
	for k := range tbl.Map {
		if n, err := parseFloat(k); err == nil && n > maxN {
			maxN = n
		}
	}
	return Number(maxN)
}

func parseFloat(s string) (float64, error) {
	var f float64
	n, err := fmt.Sscanf(s, "%f", &f)
	if n == 1 && err == nil {
		return f, nil
	}
	return 0, fmt.Errorf("not a number")
}

func LibTableUnpack(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	tbl, ok := args[0].(*TableVal)
	if !ok {
		return Nil
	}
	i := 1
	j := len(tbl.Arr)
	if len(args) >= 2 {
		i = int(numArg(args[1]))
	}
	if len(args) >= 3 {
		j = int(numArg(args[2]))
	}
	if i < 1 {
		i = 1
	}
	if j > len(tbl.Arr) {
		j = len(tbl.Arr)
	}
	vals := make([]Value, 0, j-i+1)
	for idx := i - 1; idx < j && idx < len(tbl.Arr); idx++ {
		vals = append(vals, tbl.Arr[idx])
	}
	return Pack(vals...)
}

func LibTableMove(args []Value) Value {
	if len(args) < 4 {
		return Nil
	}
	t1, ok1 := args[0].(*TableVal)
	if !ok1 {
		return Nil
	}
	f := int(numArg(args[1]))
	e := int(numArg(args[2]))
	t := int(numArg(args[3]))
	t2 := t1
	if len(args) >= 5 {
		if v, ok := args[4].(*TableVal); ok {
			t2 = v
		}
	}
	if f < 1 {
		f = 1
	}
	if e > len(t1.Arr) {
		e = len(t1.Arr)
	}
	if t < 1 {
		t = 1
	}
	if f > e {
		return t2
	}
	if t2 == t1 && f < t {
		for i := e; i >= f; i-- {
			dest := t + (i - f)
			if dest >= 1 && dest <= len(t2.Arr) {
				t2.Arr[dest-1] = t1.Arr[i-1]
			} else {
				for dest > len(t2.Arr) {
					t2.Arr = append(t2.Arr, Nil)
				}
				t2.Arr[dest-1] = t1.Arr[i-1]
			}
		}
	} else {
		for i := f; i <= e; i++ {
			dest := t + (i - f)
			if dest >= 1 && dest <= len(t2.Arr) {
				t2.Arr[dest-1] = t1.Arr[i-1]
			} else {
				for dest > len(t2.Arr) {
					t2.Arr = append(t2.Arr, Nil)
				}
				t2.Arr[dest-1] = t1.Arr[i-1]
			}
		}
	}
	return t2
}

func LibTablePack(args []Value) Value {
	tbl := Table()
	for _, a := range args {
		tbl.Arr = append(tbl.Arr, a)
	}
	tbl.Map["n"] = Number(float64(len(args)))
	return tbl
}

func LibTableForeach(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	tbl, ok := args[0].(*TableVal)
	if !ok {
		return Nil
	}
	fn, ok := args[1].(*FuncVal)
	if !ok {
		return Nil
	}
	for i, v := range tbl.Arr {
		fn.Fn([]Value{Integer(int64(i + 1)), v})
	}
	for k, v := range tbl.Map {
		fn.Fn([]Value{String(k), v})
	}
	return Nil
}

func LibTableForeachi(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	tbl, ok := args[0].(*TableVal)
	if !ok {
		return Nil
	}
	fn, ok := args[1].(*FuncVal)
	if !ok {
		return Nil
	}
	for i, v := range tbl.Arr {
		fn.Fn([]Value{Integer(int64(i + 1)), v})
	}
	return Nil
}

func sortedMapKeys(m map[string]Value) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// firstMapKey returns the first map key in sorted order, or "" and false if empty.
func firstMapKey(tbl *TableVal) (string, bool) {
	keys := sortedMapKeys(tbl.Map)
	if len(keys) > 0 {
		return keys[0], true
	}
	return "", false
}

// nextMapKey returns the map key after lastKey in sorted order, or "" and false if none.
func nextMapKey(tbl *TableVal, lastKey string) (string, bool) {
	keys := sortedMapKeys(tbl.Map)
	for i, k := range keys {
		if k == lastKey && i+1 < len(keys) {
			return keys[i+1], true
		}
	}
	return "", false
}

func LibNext(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	tbl, ok := args[0].(*TableVal)
	if !ok {
		return Nil
	}
	lastKey := Value(Nil)
	if len(args) >= 2 {
		lastKey = args[1]
	}

	// Traversal order: array part (1..N) -> sorted map keys -> hashKeys
	if lastKey == Nil {
		if idx := nextPresentArrayIndex(tbl, 0); idx >= 0 {
			return Pack(Integer(int64(idx+1)), tbl.Arr[idx])
		}
		if k, ok := firstMapKey(tbl); ok {
			return Pack(String(k), tbl.Map[k])
		}
		for _, entry := range tbl.HashKeys {
			if IsNil(entry.Value) {
				continue
			}
			return Pack(entry.Key, entry.Value)
		}
		return Nil
	}

	// Check if lastKey is a numeric index into the array part
	if numIdx, ok := arrayIndexForKey(lastKey); ok && numIdx >= 1 && numIdx <= len(tbl.Arr) {
		if nextIdx := nextPresentArrayIndex(tbl, numIdx); nextIdx >= 0 {
			return Pack(Integer(int64(nextIdx+1)), tbl.Arr[nextIdx])
		}
		// Transition to map part
		if k, ok := firstMapKey(tbl); ok {
			return Pack(String(k), tbl.Map[k])
		}
		for _, entry := range tbl.HashKeys {
			if IsNil(entry.Value) {
				continue
			}
			return Pack(entry.Key, entry.Value)
		}
		return Nil
	}

	if s, ok := lastKey.(*StringVal); ok {
		if nk, ok := nextMapKey(tbl, s.V); ok {
			return Pack(String(nk), tbl.Map[nk])
		}
		// Transition to hashKeys part
		for _, entry := range tbl.HashKeys {
			if IsNil(entry.Value) {
				continue
			}
			return Pack(entry.Key, entry.Value)
		}
		return Nil
	}

	// lastKey is in hashKeys part — find the next entry
	for i, entry := range tbl.HashKeys {
		if valueEquals(entry.Key, lastKey) {
			for j := i + 1; j < len(tbl.HashKeys); j++ {
				next := tbl.HashKeys[j]
				if IsNil(next.Value) {
					continue
				}
				return Pack(next.Key, next.Value)
			}
		}
	}
	return Nil
}

func LibRawequal(args []Value) Value {
	if len(args) < 2 {
		return Bool(false)
	}
	a, b := args[0], args[1]
	if a == b {
		return Bool(true)
	}
	return Bool(valueEquals(a, b))
}

func LibRawlen(args []Value) Value {
	if len(args) < 1 {
		return Integer(0)
	}
	if tbl, ok := args[0].(*TableVal); ok {
		return Integer(int64(len(tbl.Arr)))
	}
	if s, ok := args[0].(*StringVal); ok {
		return Integer(int64(len(s.V)))
	}
	return Integer(0)
}
