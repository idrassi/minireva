/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"path/filepath"
)

func pathPartsFromArgs(args []Value) []string {
	if len(args) == 1 {
		if tbl, ok := args[0].(*TableVal); ok {
			parts := make([]string, 0, len(tbl.Arr))
			for _, part := range tbl.Arr {
				parts = append(parts, strVal(part))
			}
			return parts
		}
	}
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		parts = append(parts, strVal(arg))
	}
	return parts
}

// path.join(...) -> string
func LibPathJoin(args []Value) Value {
	parts := pathPartsFromArgs(args)
	return String(filepath.Join(parts...))
}

// path.split(path) -> dir, base
func LibPathSplit(args []Value) Value {
	if len(args) < 1 {
		return Pack(String(""), String(""))
	}
	dir, base := filepath.Split(strVal(args[0]))
	return Pack(String(dir), String(base))
}

// path.ext(path) -> string
func LibPathExt(args []Value) Value {
	if len(args) < 1 {
		return String("")
	}
	return String(filepath.Ext(strVal(args[0])))
}

// path.normalize(path) -> string
func LibPathNormalize(args []Value) Value {
	if len(args) < 1 {
		return String(".")
	}
	return String(filepath.Clean(strVal(args[0])))
}

// path.relative(base, target) -> string, err
func LibPathRelative(args []Value) Value {
	if len(args) < 2 {
		return Pack(Nil, String("path.relative: missing base or target argument"))
	}
	rel, err := filepath.Rel(strVal(args[0]), strVal(args[1]))
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return Pack(String(rel), Nil)
}

// path.is_absolute(path) -> bool
func LibPathIsAbsolute(args []Value) Value {
	if len(args) < 1 {
		return Bool(false)
	}
	return Bool(filepath.IsAbs(strVal(args[0])))
}

func registerPathLib() {
	lib := Table()
	TableSet(lib, String("join"), &FuncVal{Fn: LibPathJoin})
	TableSet(lib, String("split"), &FuncVal{Fn: LibPathSplit})
	TableSet(lib, String("ext"), &FuncVal{Fn: LibPathExt})
	TableSet(lib, String("normalize"), &FuncVal{Fn: LibPathNormalize})
	TableSet(lib, String("relative"), &FuncVal{Fn: LibPathRelative})
	TableSet(lib, String("is_absolute"), &FuncVal{Fn: LibPathIsAbsolute})
	TableSet(lib, String("separator"), String(string(filepath.Separator)))
	TableSet(lib, String("list_separator"), String(string(filepath.ListSeparator)))
	setGlobalDirect("path", lib)
}
