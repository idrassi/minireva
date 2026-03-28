/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"strings"

	gos "os"
)

// env.get(name) -> value, err
func LibEnvGet(args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("env.get: missing name argument"))
	}
	val, ok := gos.LookupEnv(strVal(args[0]))
	if !ok {
		return Pack(Nil, Nil)
	}
	return Pack(String(val), Nil)
}

// env.set(name, value) -> ok, err
func LibEnvSet(args []Value) Value {
	if len(args) < 2 {
		return Pack(Bool(false), String("env.set: missing arguments"))
	}
	if err := gos.Setenv(strVal(args[0]), strVal(args[1])); err != nil {
		return Pack(Bool(false), String(err.Error()))
	}
	return Pack(Bool(true), Nil)
}

// env.list() -> table, err
func LibEnvList(args []Value) Value {
	tbl := Table()
	for _, entry := range gos.Environ() {
		name, value, found := strings.Cut(entry, "=")
		if !found {
			continue
		}
		TableSet(tbl, String(name), String(value))
	}
	return Pack(tbl, Nil)
}

// env.unset(name) -> ok, err
func LibEnvUnset(args []Value) Value {
	if len(args) < 1 {
		return Pack(Bool(false), String("env.unset: missing name argument"))
	}
	if err := gos.Unsetenv(strVal(args[0])); err != nil {
		return Pack(Bool(false), String(err.Error()))
	}
	return Pack(Bool(true), Nil)
}

func registerEnvLib() {
	lib := Table()
	TableSet(lib, String("get"), &FuncVal{Fn: LibEnvGet})
	TableSet(lib, String("set"), &FuncVal{Fn: LibEnvSet})
	TableSet(lib, String("list"), &FuncVal{Fn: LibEnvList})
	TableSet(lib, String("unset"), &FuncVal{Fn: LibEnvUnset})
	setGlobalDirect("env", lib)
}
