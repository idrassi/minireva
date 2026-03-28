/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

func registerDebugLib() {
	debugLib := Table()
	TableSet(debugLib, String("getinfo"), &FuncVal{Fn: LibDebugGetinfo})
	TableSet(debugLib, String("traceback"), &FuncVal{Fn: LibDebugTraceback})
	TableSet(debugLib, String("setmetatable"), &FuncVal{Fn: LibDebugSetmetatable})
	TableSet(debugLib, String("getmetatable"), &FuncVal{Fn: LibDebugGetmetatable})
	setGlobalDirect("debug", debugLib)
}

func LibDebugGetinfo(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	t := Table()
	TableSet(t, String("name"), String("minireva"))
	TableSet(t, String("source"), String("=[C]"))
	TableSet(t, String("linedefined"), Number(-1))
	TableSet(t, String("lastlinedefined"), Number(-1))
	TableSet(t, String("what"), String("C"))
	TableSet(t, String("currentline"), Number(-1))
	return t
}

func LibDebugTraceback(args []Value) Value {
	msg := CurrentTraceback()
	if len(args) >= 1 {
		if s, ok := args[0].(*StringVal); ok {
			msg = s.V + "\n" + msg
		}
	}
	return String(msg)
}

func LibDebugSetmetatable(args []Value) Value {
	if len(args) >= 2 {
		return SetMetatable(args[0], args[1])
	}
	return Nil
}

func LibDebugGetmetatable(args []Value) Value {
	if len(args) >= 1 {
		return GetMetatable(args[0])
	}
	return Nil
}
