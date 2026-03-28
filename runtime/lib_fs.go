/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"io/fs"
	gos "os"
	"path/filepath"
)

// fs.read(path) -> string, err
func LibFsRead(args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("fs.read: missing path argument"))
	}
	data, err := gos.ReadFile(strVal(args[0]))
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return Pack(String(string(data)), Nil)
}

// fs.write(path, data) -> ok, err
func LibFsWrite(args []Value) Value {
	if len(args) < 2 {
		return Pack(Bool(false), String("fs.write: missing arguments"))
	}
	err := gos.WriteFile(strVal(args[0]), []byte(strVal(args[1])), 0644)
	if err != nil {
		return Pack(Bool(false), String(err.Error()))
	}
	return Pack(Bool(true), Nil)
}

// fs.stat(path) -> table{name, size, is_dir, mode, mod_time}, err
func LibFsStat(args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("fs.stat: missing path argument"))
	}
	info, err := gos.Stat(strVal(args[0]))
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	tbl := Table()
	TableSet(tbl, String("name"), String(info.Name()))
	TableSet(tbl, String("size"), Integer(info.Size()))
	TableSet(tbl, String("is_dir"), Bool(info.IsDir()))
	TableSet(tbl, String("mode"), String(info.Mode().String()))
	TableSet(tbl, String("mod_time"), Integer(info.ModTime().Unix()))
	TableSet(tbl, String("path"), String(strVal(args[0])))
	return Pack(tbl, Nil)
}

// fs.exists(path) -> bool
func LibFsExists(args []Value) Value {
	if len(args) < 1 {
		return Bool(false)
	}
	_, err := gos.Stat(strVal(args[0]))
	return Bool(err == nil)
}

// fs.mkdir(path) -> ok, err
func LibFsMkdir(args []Value) Value {
	if len(args) < 1 {
		return Pack(Bool(false), String("fs.mkdir: missing path argument"))
	}
	err := gos.MkdirAll(strVal(args[0]), 0755)
	if err != nil {
		return Pack(Bool(false), String(err.Error()))
	}
	return Pack(Bool(true), Nil)
}

// fs.remove(path) -> ok, err
func LibFsRemove(args []Value) Value {
	if len(args) < 1 {
		return Pack(Bool(false), String("fs.remove: missing path argument"))
	}
	err := gos.RemoveAll(strVal(args[0]))
	if err != nil {
		return Pack(Bool(false), String(err.Error()))
	}
	return Pack(Bool(true), Nil)
}

// fs.rename(old, new) -> ok, err
func LibFsRename(args []Value) Value {
	if len(args) < 2 {
		return Pack(Bool(false), String("fs.rename: missing arguments"))
	}
	err := gos.Rename(strVal(args[0]), strVal(args[1]))
	if err != nil {
		return Pack(Bool(false), String(err.Error()))
	}
	return Pack(Bool(true), Nil)
}

// fs.glob(pattern) -> table, err
func LibFsGlob(args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("fs.glob: missing pattern argument"))
	}
	matches, err := filepath.Glob(strVal(args[0]))
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	tbl := Table()
	for _, m := range matches {
		tbl.Arr = append(tbl.Arr, String(m))
	}
	return Pack(tbl, Nil)
}

// fs.tmpdir() -> path, err
func LibFsTmpdir(args []Value) Value {
	prefix := "minireva-"
	dir := ""
	if len(args) >= 1 {
		prefix = strVal(args[0])
	}
	if len(args) >= 2 {
		dir = strVal(args[1])
	}
	result, err := gos.MkdirTemp(dir, prefix)
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return Pack(String(result), Nil)
}

// fs.tmpfile(prefix?) -> path, err
func LibFsTmpfile(args []Value) Value {
	prefix := "minireva-"
	dir := ""
	if len(args) >= 1 {
		prefix = strVal(args[0])
	}
	if len(args) >= 2 {
		dir = strVal(args[1])
	}
	f, err := gos.CreateTemp(dir, prefix)
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	name := f.Name()
	f.Close()
	return Pack(String(name), Nil)
}

// fs.list(path) -> table, err
func LibFsList(args []Value) Value {
	dir := "."
	if len(args) >= 1 {
		dir = strVal(args[0])
	}
	entries, err := gos.ReadDir(dir)
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	tbl := Table()
	for _, e := range entries {
		entry := Table()
		TableSet(entry, String("name"), String(e.Name()))
		TableSet(entry, String("is_dir"), Bool(e.IsDir()))
		if e.Type().IsRegular() {
			TableSet(entry, String("type"), String("file"))
		} else if e.IsDir() {
			TableSet(entry, String("type"), String("directory"))
		} else if e.Type()&fs.ModeSymlink != 0 {
			TableSet(entry, String("type"), String("symlink"))
		} else {
			TableSet(entry, String("type"), String("other"))
		}
		tbl.Arr = append(tbl.Arr, entry)
	}
	return Pack(tbl, Nil)
}

// fs.append(path, data) -> ok, err
func LibFsAppend(args []Value) Value {
	if len(args) < 2 {
		return Pack(Bool(false), String("fs.append: missing arguments"))
	}
	f, err := gos.OpenFile(strVal(args[0]), gos.O_APPEND|gos.O_CREATE|gos.O_WRONLY, 0644)
	if err != nil {
		return Pack(Bool(false), String(err.Error()))
	}
	defer f.Close()
	_, err = f.WriteString(strVal(args[1]))
	if err != nil {
		return Pack(Bool(false), String(err.Error()))
	}
	return Pack(Bool(true), Nil)
}

func registerFsLib() {
	lib := Table()
	TableSet(lib, String("read"), &FuncVal{Fn: LibFsRead})
	TableSet(lib, String("write"), &FuncVal{Fn: LibFsWrite})
	TableSet(lib, String("append"), &FuncVal{Fn: LibFsAppend})
	TableSet(lib, String("stat"), &FuncVal{Fn: LibFsStat})
	TableSet(lib, String("exists"), &FuncVal{Fn: LibFsExists})
	TableSet(lib, String("mkdir"), &FuncVal{Fn: LibFsMkdir})
	TableSet(lib, String("remove"), &FuncVal{Fn: LibFsRemove})
	TableSet(lib, String("rename"), &FuncVal{Fn: LibFsRename})
	TableSet(lib, String("glob"), &FuncVal{Fn: LibFsGlob})
	TableSet(lib, String("list"), &FuncVal{Fn: LibFsList})
	TableSet(lib, String("tmpdir"), &FuncVal{Fn: LibFsTmpdir})
	TableSet(lib, String("tmpfile"), &FuncVal{Fn: LibFsTmpfile})
	setGlobalDirect("fs", lib)
}
