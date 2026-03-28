/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func jsonNumberToValue(n json.Number) Value {
	text := n.String()
	if !strings.ContainsAny(text, ".eE") {
		if i, err := n.Int64(); err == nil {
			return Integer(i)
		}
	}
	if f, err := n.Float64(); err == nil {
		return Number(f)
	}
	return String(text)
}

func decodeJSONValue(v interface{}) Value {
	switch val := v.(type) {
	case nil:
		return Nil
	case bool:
		return Bool(val)
	case string:
		return String(val)
	case json.Number:
		return jsonNumberToValue(val)
	case float64:
		return Number(val)
	case []interface{}:
		tbl := Table()
		for _, item := range val {
			tbl.Arr = append(tbl.Arr, decodeJSONValue(item))
		}
		return tbl
	case map[string]interface{}:
		tbl := Table()
		for key, item := range val {
			TableSet(tbl, String(key), decodeJSONValue(item))
		}
		return tbl
	default:
		return String(fmt.Sprintf("%v", val))
	}
}

func tableLooksLikeJSONArray(tbl *TableVal) bool {
	if len(tbl.HashKeys) != 0 {
		return false
	}
	if len(tbl.Map) == 0 {
		return true
	}
	if len(tbl.Map) == 1 {
		if n, ok := tbl.Map["n"]; ok {
			if iv, ok := n.(*IntegerVal); ok && iv.V == int64(len(tbl.Arr)) {
				return true
			}
			if nv, ok := n.(*NumberVal); ok && nv.V == float64(len(tbl.Arr)) {
				return true
			}
		}
	}
	return false
}

func encodeJSONObject(tbl *TableVal) (map[string]interface{}, error) {
	obj := make(map[string]interface{}, len(tbl.Map)+len(tbl.HashKeys)+len(tbl.Arr))
	for i, item := range tbl.Arr {
		encoded, err := encodeJSONValue(item)
		if err != nil {
			return nil, err
		}
		obj[strconv.Itoa(i+1)] = encoded
	}
	for key, item := range tbl.Map {
		encoded, err := encodeJSONValue(item)
		if err != nil {
			return nil, err
		}
		obj[key] = encoded
	}
	for _, entry := range tbl.HashKeys {
		key, ok := entry.Key.(*StringVal)
		if !ok {
			return nil, fmt.Errorf("json.encode: table keys must be strings")
		}
		encoded, err := encodeJSONValue(entry.Value)
		if err != nil {
			return nil, err
		}
		obj[key.V] = encoded
	}
	return obj, nil
}

func encodeJSONValue(v Value) (interface{}, error) {
	switch val := v.(type) {
	case *NilVal:
		return nil, nil
	case *BoolVal:
		return val.V, nil
	case *StringVal:
		return val.V, nil
	case *IntegerVal:
		return val.V, nil
	case *NumberVal:
		if math.IsNaN(val.V) || math.IsInf(val.V, 0) {
			return nil, fmt.Errorf("json.encode: unsupported number value")
		}
		return val.V, nil
	case *TableVal:
		if tableLooksLikeJSONArray(val) {
			arr := make([]interface{}, 0, len(val.Arr))
			for _, item := range val.Arr {
				encoded, err := encodeJSONValue(item)
				if err != nil {
					return nil, err
				}
				arr = append(arr, encoded)
			}
			return arr, nil
		}
		return encodeJSONObject(val)
	default:
		return nil, fmt.Errorf("json.encode: unsupported value of type %s", ToString(BuiltinType(v)))
	}
}

// json.encode(value) -> string, err
func LibJSONEncode(args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("json.encode: missing value argument"))
	}
	encoded, err := encodeJSONValue(args[0])
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	data, err := json.Marshal(encoded)
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return Pack(String(string(data)), Nil)
}

// json.decode(string) -> value, err
func LibJSONDecode(args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("json.decode: missing input argument"))
	}
	dec := json.NewDecoder(strings.NewReader(strVal(args[0])))
	dec.UseNumber()
	var decoded interface{}
	if err := dec.Decode(&decoded); err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return Pack(decodeJSONValue(decoded), Nil)
}

func registerJSONLib() {
	lib := Table()
	TableSet(lib, String("encode"), &FuncVal{Fn: LibJSONEncode})
	TableSet(lib, String("decode"), &FuncVal{Fn: LibJSONDecode})
	setGlobalDirect("json", lib)
}
