/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import "os"

func LibBuiltinPrint(args []Value) Value {
	return BuiltinPrint(args)
}

func LibBuiltinPairs(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	return Pairs(args[0])
}

func LibBuiltinIpairs(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	return Ipairs(args[0])
}

func LibBuiltinTostring(args []Value) Value {
	if len(args) < 1 {
		return BuiltinTostring(Nil)
	}
	return BuiltinTostring(args[0])
}

func LibBuiltinTonumber(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	return BuiltinTonumber(args[0])
}

func LibBuiltinType(args []Value) Value {
	if len(args) < 1 {
		return BuiltinType(Nil)
	}
	return BuiltinType(args[0])
}

func LibBuiltinRawget(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	return BuiltinRawget(args[0], args[1])
}

func LibBuiltinRawset(args []Value) Value {
	if len(args) < 3 {
		return Nil
	}
	return BuiltinRawset(args[0], args[1], args[2])
}

func LibBuiltinSelectValue(args []Value) Value {
	return BuiltinSelect(args)
}

func LibBuiltinErrorValue(args []Value) Value {
	if len(args) < 1 {
		return BuiltinError(Nil, 1)
	}
	return BuiltinError(args[0], 1)
}

func LibBuiltinAssertValue(args []Value) Value {
	switch len(args) {
	case 0:
		return Nil
	case 1:
		return BuiltinAssert(args[0], nil)
	default:
		return BuiltinAssert(args[0], args[1])
	}
}

func LibBuiltinPcallValue(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	return BuiltinPcallWithError(args[0], args[1:])
}

func LibBuiltinXpcallValue(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	return BuiltinXpcallWithError(args[0], args[2:], args[1])
}

func LibBuiltinSetmetatable(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	return SetMetatable(args[0], args[1])
}

func LibBuiltinGetmetatable(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	return GetMetatable(args[0])
}

func LibBuiltinLoadstring(args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("loadstring: no argument provided"))
	}
	src, ok := args[0].(*StringVal)
	if !ok {
		return Pack(Nil, String("loadstring: argument must be a string"))
	}
	fn, err := compileChunk(src.V, callerSourceFile())
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return fn
}

func LibBuiltinDofile(args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("dofile: no argument provided"))
	}
	path, ok := args[0].(*StringVal)
	if !ok {
		return Pack(Nil, String("dofile: path must be a string"))
	}
	resolved, err := resolveRuntimeModulePath(callerSourceFile(), path.V)
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	fn, err := compileChunk(string(data), resolved)
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return CallValue(fn, []Value{})
}

func LibBuiltinRequire(args []Value) Value {
	if len(args) < 1 {
		return BuiltinError(String("require: no argument provided"), 1)
	}
	path, ok := args[0].(*StringVal)
	if !ok {
		return BuiltinError(String("require: path must be a string"), 1)
	}
	resolved, err := resolveRuntimeModulePath(callerSourceFile(), path.V)
	if err != nil {
		return BuiltinError(String(err.Error()), 1)
	}
	return RequireModule(resolved)
}

func registerBuiltinFunctions() {
	setGlobalDirect("print", &FuncVal{Fn: LibBuiltinPrint})
	setGlobalDirect("pairs", &FuncVal{Fn: LibBuiltinPairs})
	setGlobalDirect("ipairs", &FuncVal{Fn: LibBuiltinIpairs})
	setGlobalDirect("tostring", &FuncVal{Fn: LibBuiltinTostring})
	setGlobalDirect("tonumber", &FuncVal{Fn: LibBuiltinTonumber})
	setGlobalDirect("type", &FuncVal{Fn: LibBuiltinType})
	setGlobalDirect("rawget", &FuncVal{Fn: LibBuiltinRawget})
	setGlobalDirect("rawset", &FuncVal{Fn: LibBuiltinRawset})
	setGlobalDirect("select", &FuncVal{Fn: LibBuiltinSelectValue})
	setGlobalDirect("error", &FuncVal{Fn: LibBuiltinErrorValue})
	setGlobalDirect("assert", &FuncVal{Fn: LibBuiltinAssertValue})
	setGlobalDirect("pcall", &FuncVal{Fn: LibBuiltinPcallValue})
	setGlobalDirect("xpcall", &FuncVal{Fn: LibBuiltinXpcallValue})
	setGlobalDirect("setmetatable", &FuncVal{Fn: LibBuiltinSetmetatable})
	setGlobalDirect("getmetatable", &FuncVal{Fn: LibBuiltinGetmetatable})
	setGlobalDirect("require", &FuncVal{Fn: LibBuiltinRequire})
	setGlobalDirect("loadstring", &FuncVal{Fn: LibBuiltinLoadstring})
	setGlobalDirect("load", &FuncVal{Fn: LibLoad})
	setGlobalDirect("dofile", &FuncVal{Fn: LibBuiltinDofile})
}
