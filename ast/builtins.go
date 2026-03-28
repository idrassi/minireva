/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package ast

// BuiltinFunctions is the authoritative set of built-in function names
// that are always available without declaration.
var BuiltinFunctions = map[string]bool{
	"print":        true,
	"pairs":        true,
	"ipairs":       true,
	"tostring":     true,
	"tonumber":     true,
	"type":         true,
	"rawget":       true,
	"rawset":       true,
	"select":       true,
	"next":         true,
	"rawequal":     true,
	"rawlen":       true,
	"error":        true,
	"assert":       true,
	"pcall":        true,
	"xpcall":       true,
	"setmetatable": true,
	"getmetatable": true,
	"unpack":       true,
	"loadstring":   true,
	"load":         true,
	"dofile":       true,
	"require":      true,
}

// BuiltinLibraries is the authoritative set of global library table names
// that are always available without declaration.
var BuiltinLibraries = map[string]bool{
	"string":    true,
	"table":     true,
	"math":      true,
	"fs":        true,
	"path":      true,
	"process":   true,
	"env":       true,
	"time":      true,
	"json":      true,
	"log":       true,
	"io":        true,
	"os":        true,
	"coroutine": true,
	"bit32":     true,
	"debug":     true,
}

// CompatOnlyLibraries contains global library names that remain available for
// compatibility mode but are not part of the system-mode surface.
var CompatOnlyLibraries = map[string]bool{
	"io":        true,
	"os":        true,
	"coroutine": true,
	"bit32":     true,
	"debug":     true,
}
