/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func arrayIndexForKey(key Value) (int, bool) {
	switch n := key.(type) {
	case *IntegerVal:
		if n.V < 1 {
			return 0, false
		}
		return int(n.V), true
	case *NumberVal:
		idx := int(n.V)
		if idx < 1 || n.V != float64(idx) {
			return 0, false
		}
		return idx, true
	default:
		return 0, false
	}
}

func nextPresentArrayIndex(tbl *TableVal, start int) int {
	for idx := start; idx < len(tbl.Arr); idx++ {
		if !IsNil(tbl.Arr[idx]) {
			return idx
		}
	}
	return -1
}

func trimTrailingNilArray(tbl *TableVal) {
	for len(tbl.Arr) > 0 && IsNil(tbl.Arr[len(tbl.Arr)-1]) {
		tbl.Arr = tbl.Arr[:len(tbl.Arr)-1]
	}
}

func GetMetatable(t Value) Value {
	if tbl, ok := t.(*TableVal); ok {
		if tbl.Metatable != nil {
			return tbl.Metatable
		}
	}
	return Nil
}

func SetMetatable(t Value, mt Value) Value {
	if tbl, ok := t.(*TableVal); ok {
		if mtTbl, ok := mt.(*TableVal); ok {
			tbl.Metatable = mtTbl
			if mode := RawGet(mtTbl, String("__mode")); mode != Nil {
				if s, ok := mode.(*StringVal); ok {
					tbl.WeakMode = s.V
				}
			} else {
				tbl.WeakMode = ""
			}
		} else if mt == Nil {
			tbl.Metatable = nil
			tbl.WeakMode = ""
		}
		return t
	}
	return Nil
}

func RawGet(t Value, key Value) Value {
	if tbl, ok := t.(*TableVal); ok {
		if idx, ok := arrayIndexForKey(key); ok && idx <= len(tbl.Arr) {
			if val := tbl.Arr[idx-1]; !IsNil(val) {
				return val
			}
		}
		if s, ok := key.(*StringVal); ok {
			if v, exists := tbl.Map[s.V]; exists && !IsNil(v) {
				return v
			}
		}
		for _, entry := range tbl.HashKeys {
			if valueEquals(entry.Key, key) {
				if !IsNil(entry.Value) {
					return entry.Value
				}
				return Nil
			}
		}
	}
	return Nil
}

func RawSet(t Value, key Value, val Value) {
	if tbl, ok := t.(*TableVal); ok {
		rawTableSet(tbl, key, val)
	}
}

func valueEquals(a, b Value) bool {
	if a == b {
		return true
	}
	switch va := a.(type) {
	case *IntegerVal:
		if vb, ok := b.(*IntegerVal); ok {
			return va.V == vb.V
		}
		if vb, ok := b.(*NumberVal); ok {
			return float64(va.V) == vb.V
		}
	case *NumberVal:
		if vb, ok := b.(*NumberVal); ok {
			return va.V == vb.V
		}
		if vb, ok := b.(*IntegerVal); ok {
			return va.V == float64(vb.V)
		}
	case *StringVal:
		if vb, ok := b.(*StringVal); ok {
			return va.V == vb.V
		}
	case *BoolVal:
		if vb, ok := b.(*BoolVal); ok {
			return va.V == vb.V
		}
	case *NilVal:
		_, ok := b.(*NilVal)
		return ok
	}
	return false
}

func tableHasKey(tbl *TableVal, key Value) bool {
	if idx, ok := arrayIndexForKey(key); ok && idx <= len(tbl.Arr) {
		if !IsNil(tbl.Arr[idx-1]) {
			return true
		}
	}
	if s, ok := key.(*StringVal); ok {
		v, exists := tbl.Map[s.V]
		if exists && IsNil(v) {
			return false
		}
		return exists
	}
	for _, entry := range tbl.HashKeys {
		if valueEquals(entry.Key, key) && !IsNil(entry.Value) {
			return true
		}
	}
	return false
}

func getMetamethod(obj Value, name string) Value {
	tbl, ok := obj.(*TableVal)
	if !ok || tbl.Metatable == nil {
		return Nil
	}
	return RawGet(tbl.Metatable, String(name))
}

func callMetamethod1(mm Value, a Value) Value {
	if fn, ok := mm.(*FuncVal); ok {
		return fn.Fn([]Value{a})
	}
	return Nil
}

func callMetamethod2(mm Value, a, b Value) Value {
	if fn, ok := mm.(*FuncVal); ok {
		return fn.Fn([]Value{a, b})
	}
	return Nil
}

func callMetamethod3(mm Value, a, b, c Value) Value {
	if fn, ok := mm.(*FuncVal); ok {
		return fn.Fn([]Value{a, b, c})
	}
	return Nil
}

func TableGet(t Value, key Value) Value {
	// Strings have an implicit __index = string library
	if _, ok := t.(*StringVal); ok {
		strLib := GetGlobal("string")
		if strTbl, ok := strLib.(*TableVal); ok {
			return RawGet(strTbl, key)
		}
		return Nil
	}
	tbl, ok := t.(*TableVal)
	if !ok {
		return Nil
	}
	if tableHasKey(tbl, key) {
		return RawGet(tbl, key)
	}
	index := getMetamethod(tbl, "__index")
	if index == Nil {
		return Nil
	}
	if indexTbl, ok := index.(*TableVal); ok {
		return tableGetIndex(indexTbl, key, 0)
	}
	if fn, ok := index.(*FuncVal); ok {
		return fn.Fn([]Value{t, key})
	}
	return Nil
}

func tableGetIndex(tbl *TableVal, key Value, depth int) Value {
	if depth > 100 {
		return Nil
	}
	if tableHasKey(tbl, key) {
		return RawGet(tbl, key)
	}
	index := getMetamethod(tbl, "__index")
	if index == Nil {
		return Nil
	}
	if indexTbl, ok := index.(*TableVal); ok {
		return tableGetIndex(indexTbl, key, depth+1)
	}
	if fn, ok := index.(*FuncVal); ok {
		return fn.Fn([]Value{tbl, key})
	}
	return Nil
}

func TableSet(t Value, key Value, val Value) {
	tbl, ok := t.(*TableVal)
	if !ok {
		return
	}
	if tableHasKey(tbl, key) {
		rawTableSet(tbl, key, val)
		return
	}
	newindex := getMetamethod(tbl, "__newindex")
	if newindex == Nil {
		rawTableSet(tbl, key, val)
		return
	}
	if newindexTbl, ok := newindex.(*TableVal); ok {
		TableSet(newindexTbl, key, val)
		return
	}
	if fn, ok := newindex.(*FuncVal); ok {
		fn.Fn([]Value{t, key, val})
		return
	}
	rawTableSet(tbl, key, val)
}

func rawTableSet(tbl *TableVal, key Value, val Value) {
	if idx, ok := arrayIndexForKey(key); ok {
		if idx <= len(tbl.Arr) {
			tbl.Arr[idx-1] = val
			if IsNil(val) {
				trimTrailingNilArray(tbl)
			}
			return
		}
		if idx == len(tbl.Arr)+1 && !IsNil(val) {
			tbl.Arr = append(tbl.Arr, val)
			return
		}
	}
	if s, ok := key.(*StringVal); ok {
		if IsNil(val) {
			delete(tbl.Map, s.V)
			return
		}
		tbl.Map[s.V] = val
		return
	}
	for i, entry := range tbl.HashKeys {
		if valueEquals(entry.Key, key) {
			if IsNil(val) {
				tbl.HashKeys = append(tbl.HashKeys[:i], tbl.HashKeys[i+1:]...)
				return
			}
			tbl.HashKeys[i].Value = val
			return
		}
	}
	if !IsNil(val) {
		tbl.HashKeys = append(tbl.HashKeys, HashEntry{Key: key, Value: val})
	}
}

func arithCoerce(v Value) Value {
	if s, ok := v.(*StringVal); ok {
		coerced := BuiltinTonumber(s)
		if coerced != Nil {
			return coerced
		}
	}
	return v
}

func isNumeric(v Value) bool {
	switch v.(type) {
	case *IntegerVal, *NumberVal:
		return true
	}
	return false
}

func arithError(op string, v Value) Value {
	typeName := "nil"
	switch v.(type) {
	case *StringVal:
		typeName = "string"
	case *TableVal:
		typeName = "table"
	case *BoolVal:
		typeName = "boolean"
	case *FuncVal:
		typeName = "function"
	}
	BuiltinError(String(fmt.Sprintf("attempt to perform arithmetic on a %s value", typeName)), 1)
	return Nil
}

func Len(v Value) Value {
	switch val := v.(type) {
	case *TableVal:
		mm := getMetamethod(val, "__len")
		if mm != Nil {
			return callMetamethod1(mm, v)
		}
		return Integer(int64(len(val.Arr)))
	case *StringVal:
		return Integer(int64(len(val.V)))
	default:
		return Integer(0)
	}
}

func Add(a, b Value) Value {
	a = arithCoerce(a)
	b = arithCoerce(b)
	aInt, okA := a.(*IntegerVal)
	bInt, okB := b.(*IntegerVal)
	if okA && okB {
		return Integer(aInt.V + bInt.V)
	}
	aNum, okAN := a.(*NumberVal)
	bNum, okBN := b.(*NumberVal)
	if okA && okBN {
		return Number(float64(aInt.V) + bNum.V)
	}
	if okAN && okB {
		return Number(aNum.V + float64(bInt.V))
	}
	if okAN && okBN {
		return Number(aNum.V + bNum.V)
	}
	mm := getMetamethod(a, "__add")
	if mm == Nil {
		mm = getMetamethod(b, "__add")
	}
	if mm != Nil {
		return callMetamethod2(mm, a, b)
	}
	if !isNumeric(a) {
		return arithError("add", a)
	}
	return arithError("add", b)
}

func Sub(a, b Value) Value {
	a = arithCoerce(a)
	b = arithCoerce(b)
	aInt, okA := a.(*IntegerVal)
	bInt, okB := b.(*IntegerVal)
	if okA && okB {
		return Integer(aInt.V - bInt.V)
	}
	aNum, okAN := a.(*NumberVal)
	bNum, okBN := b.(*NumberVal)
	if okA && okBN {
		return Number(float64(aInt.V) - bNum.V)
	}
	if okAN && okB {
		return Number(aNum.V - float64(bInt.V))
	}
	if okAN && okBN {
		return Number(aNum.V - bNum.V)
	}
	mm := getMetamethod(a, "__sub")
	if mm == Nil {
		mm = getMetamethod(b, "__sub")
	}
	if mm != Nil {
		return callMetamethod2(mm, a, b)
	}
	if !isNumeric(a) {
		return arithError("subtract", a)
	}
	return arithError("subtract", b)
}

func Mul(a, b Value) Value {
	a = arithCoerce(a)
	b = arithCoerce(b)
	aInt, okA := a.(*IntegerVal)
	bInt, okB := b.(*IntegerVal)
	if okA && okB {
		return Integer(aInt.V * bInt.V)
	}
	aNum, okAN := a.(*NumberVal)
	bNum, okBN := b.(*NumberVal)
	if okA && okBN {
		return Number(float64(aInt.V) * bNum.V)
	}
	if okAN && okB {
		return Number(aNum.V * float64(bInt.V))
	}
	if okAN && okBN {
		return Number(aNum.V * bNum.V)
	}
	mm := getMetamethod(a, "__mul")
	if mm == Nil {
		mm = getMetamethod(b, "__mul")
	}
	if mm != Nil {
		return callMetamethod2(mm, a, b)
	}
	if !isNumeric(a) {
		return arithError("multiply", a)
	}
	return arithError("multiply", b)
}

func Div(a, b Value) Value {
	a = arithCoerce(a)
	b = arithCoerce(b)
	aInt, okA := a.(*IntegerVal)
	bInt, okB := b.(*IntegerVal)
	if okA && okB {
		// Lua: float division always produces float; IEEE 754 handles div-by-zero -> Inf
		return Number(float64(aInt.V) / float64(bInt.V))
	}
	aNum, okAN := a.(*NumberVal)
	bNum, okBN := b.(*NumberVal)
	if okA && okBN {
		return Number(float64(aInt.V) / bNum.V)
	}
	if okAN && okB {
		return Number(aNum.V / float64(bInt.V))
	}
	if okAN && okBN {
		return Number(aNum.V / bNum.V)
	}
	mm := getMetamethod(a, "__div")
	if mm == Nil {
		mm = getMetamethod(b, "__div")
	}
	if mm != Nil {
		return callMetamethod2(mm, a, b)
	}
	if !isNumeric(a) {
		return arithError("divide", a)
	}
	return arithError("divide", b)
}

func Mod(a, b Value) Value {
	a = arithCoerce(a)
	b = arithCoerce(b)
	aInt, okA := a.(*IntegerVal)
	bInt, okB := b.(*IntegerVal)
	if okA && okB {
		if bInt.V == 0 {
			return Number(math.NaN())
		}
		r := aInt.V % bInt.V
		if r != 0 && (r^bInt.V) < 0 {
			r += bInt.V
		}
		return Integer(r)
	}
	aNum, okAN := a.(*NumberVal)
	bNum, okBN := b.(*NumberVal)
	if okA && okBN {
		if bNum.V == 0 {
			return Number(math.NaN())
		}
		return Number(float64(aInt.V) - math.Floor(float64(aInt.V)/bNum.V)*bNum.V)
	}
	if okAN && okB {
		if bInt.V == 0 {
			return Number(math.NaN())
		}
		return Number(aNum.V - math.Floor(aNum.V/float64(bInt.V))*float64(bInt.V))
	}
	if okAN && okBN {
		if bNum.V == 0 {
			return Number(math.NaN())
		}
		return Number(aNum.V - math.Floor(aNum.V/bNum.V)*bNum.V)
	}
	mm := getMetamethod(a, "__mod")
	if mm == Nil {
		mm = getMetamethod(b, "__mod")
	}
	if mm != Nil {
		return callMetamethod2(mm, a, b)
	}
	if !isNumeric(a) {
		return arithError("modulo", a)
	}
	return arithError("modulo", b)
}

func Pow(a, b Value) Value {
	a = arithCoerce(a)
	b = arithCoerce(b)
	aInt, okA := a.(*IntegerVal)
	bInt, okB := b.(*IntegerVal)
	if okA && okB {
		return Number(math.Pow(float64(aInt.V), float64(bInt.V)))
	}
	aNum, okAN := a.(*NumberVal)
	bNum, okBN := b.(*NumberVal)
	if okA && okBN {
		return Number(math.Pow(float64(aInt.V), bNum.V))
	}
	if okAN && okB {
		return Number(math.Pow(aNum.V, float64(bInt.V)))
	}
	if okAN && okBN {
		return Number(math.Pow(aNum.V, bNum.V))
	}
	mm := getMetamethod(a, "__pow")
	if mm == Nil {
		mm = getMetamethod(b, "__pow")
	}
	if mm != Nil {
		return callMetamethod2(mm, a, b)
	}
	if !isNumeric(a) {
		return arithError("exponentiate", a)
	}
	return arithError("exponentiate", b)
}

func IDiv(a, b Value) Value {
	a = arithCoerce(a)
	b = arithCoerce(b)
	aInt, okA := a.(*IntegerVal)
	bInt, okB := b.(*IntegerVal)
	if okA && okB {
		if bInt.V == 0 {
			BuiltinError(String("attempt to perform 'n//0'"), 1)
			return Nil
		}
		q := aInt.V / bInt.V
		r := aInt.V % bInt.V
		if r != 0 && (r^bInt.V) < 0 {
			q--
		}
		return Integer(q)
	}
	aNum, okAN := a.(*NumberVal)
	bNum, okBN := b.(*NumberVal)
	if okA && okBN {
		if bNum.V == 0 {
			return Number(math.NaN())
		}
		return Number(math.Floor(float64(aInt.V) / bNum.V))
	}
	if okAN && okB {
		if bInt.V == 0 {
			return Number(math.NaN())
		}
		return Number(math.Floor(aNum.V / float64(bInt.V)))
	}
	if okAN && okBN {
		if bNum.V == 0 {
			return Number(math.NaN())
		}
		return Number(math.Floor(aNum.V / bNum.V))
	}
	mm := getMetamethod(a, "__idiv")
	if mm == Nil {
		mm = getMetamethod(b, "__idiv")
	}
	if mm != Nil {
		return callMetamethod2(mm, a, b)
	}
	if !isNumeric(a) {
		return arithError("floor divide", a)
	}
	return arithError("floor divide", b)
}

func Neg(a Value) Value {
	if n, ok := a.(*IntegerVal); ok {
		return Integer(-n.V)
	}
	na, ok := a.(*NumberVal)
	if ok {
		return Number(-na.V)
	}
	mm := getMetamethod(a, "__unm")
	if mm != Nil {
		return callMetamethod1(mm, a)
	}
	return arithError("negate", a)
}

func Concat(a, b Value) Value {
	sa, okA := a.(*StringVal)
	sb, okB := b.(*StringVal)
	if okA && okB {
		return String(sa.V + sb.V)
	}
	mm := getMetamethod(a, "__concat")
	if mm == Nil {
		mm = getMetamethod(b, "__concat")
	}
	if mm != Nil {
		return callMetamethod2(mm, a, b)
	}
	return String(ToString(a) + ToString(b))
}

func Equals(a, b Value) bool {
	switch va := a.(type) {
	case *IntegerVal:
		switch vb := b.(type) {
		case *IntegerVal:
			return va.V == vb.V
		case *NumberVal:
			return float64(va.V) == vb.V
		}
	case *NumberVal:
		switch vb := b.(type) {
		case *NumberVal:
			return va.V == vb.V
		case *IntegerVal:
			return va.V == float64(vb.V)
		}
	case *StringVal:
		if vb, ok := b.(*StringVal); ok {
			return va.V == vb.V
		}
	case *BoolVal:
		if vb, ok := b.(*BoolVal); ok {
			return va.V == vb.V
		}
	case *NilVal:
		_, ok := b.(*NilVal)
		return ok
	case *TableVal:
		switch vb := b.(type) {
		case *TableVal:
			if va == vb {
				return true
			}
			eqMM := getMetamethod(va, "__eq")
			if eqMM == Nil {
				eqMM = getMetamethod(vb, "__eq")
			}
			if eqMM != Nil {
				result := callMetamethod2(eqMM, a, b)
				return IsTruthy(result)
			}
			return false
		}
	}
	return false
}

func Less(a, b Value) bool {
	aInt, okA := a.(*IntegerVal)
	bInt, okB := b.(*IntegerVal)
	if okA && okB {
		return aInt.V < bInt.V
	}
	aNum, okAN := a.(*NumberVal)
	bNum, okBN := b.(*NumberVal)
	if okA && okBN {
		return float64(aInt.V) < bNum.V
	}
	if okAN && okB {
		return aNum.V < float64(bInt.V)
	}
	if okAN && okBN {
		return aNum.V < bNum.V
	}
	sa, okSA := a.(*StringVal)
	sb, okSB := b.(*StringVal)
	if okSA && okSB {
		return sa.V < sb.V
	}
	mm := getMetamethod(a, "__lt")
	if mm == Nil {
		mm = getMetamethod(b, "__lt")
	}
	if mm != Nil {
		result := callMetamethod2(mm, a, b)
		return IsTruthy(result)
	}
	return false
}

func LessEq(a, b Value) bool {
	aInt, okA := a.(*IntegerVal)
	bInt, okB := b.(*IntegerVal)
	if okA && okB {
		return aInt.V <= bInt.V
	}
	aNum, okAN := a.(*NumberVal)
	bNum, okBN := b.(*NumberVal)
	if okA && okBN {
		return float64(aInt.V) <= bNum.V
	}
	if okAN && okB {
		return aNum.V <= float64(bInt.V)
	}
	if okAN && okBN {
		return aNum.V <= bNum.V
	}
	sa, okSA := a.(*StringVal)
	sb, okSB := b.(*StringVal)
	if okSA && okSB {
		return sa.V <= sb.V
	}
	mm := getMetamethod(a, "__le")
	if mm == Nil {
		mm = getMetamethod(b, "__le")
	}
	if mm != Nil {
		result := callMetamethod2(mm, a, b)
		return IsTruthy(result)
	}
	// Lua fallback: a <= b is defined as not (b < a)
	mm = getMetamethod(b, "__lt")
	if mm == Nil {
		mm = getMetamethod(a, "__lt")
	}
	if mm != Nil {
		return !IsTruthy(callMetamethod2(mm, b, a))
	}
	return false
}

func Greater(a, b Value) bool {
	return Less(b, a)
}

func GreaterEq(a, b Value) bool {
	return LessEq(b, a)
}

func ToString(v Value) string {
	if tbl, ok := v.(*TableVal); ok {
		mm := getMetamethod(tbl, "__tostring")
		if mm != Nil {
			result := callMetamethod1(mm, v)
			return strVal(result)
		}
		return fmt.Sprintf("table: %p", tbl)
	}
	return toStringBuiltin(v)
}

func toStringBuiltin(v Value) string {
	switch val := v.(type) {
	case *IntegerVal:
		return strconv.FormatInt(val.V, 10)
	case *NumberVal:
		if val.V == math.Trunc(val.V) && !math.IsInf(val.V, 0) {
			return fmt.Sprintf("%.0f", val.V)
		}
		return fmt.Sprintf("%g", val.V)
	case *StringVal:
		return val.V
	case *BoolVal:
		if val.V {
			return "true"
		}
		return "false"
	case *NilVal:
		return "nil"
	case *TableVal:
		return fmt.Sprintf("table: %p", val)
	case *FuncVal:
		return fmt.Sprintf("function: %p", val)
	case *MultiVal:
		parts := make([]string, len(val.Vals))
		for i, v := range val.Vals {
			parts[i] = ToString(v)
		}
		return strings.Join(parts, ", ")
	default:
		return "unknown"
	}
}
