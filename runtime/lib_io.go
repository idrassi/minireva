/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"bufio"
	"io"
	gos "os"
	"strings"
)

func skipSelf(args []Value) []Value {
	if len(args) > 0 {
		if _, ok := args[0].(*TableVal); ok {
			return args[1:]
		}
	}
	return args
}

func LibIoOpen(args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("bad argument #1 to 'open' (string expected)"))
	}
	name := strVal(args[0])
	mode := "r"
	if len(args) >= 2 {
		mode = strVal(args[1])
	}
	var f *gos.File
	var err error
	switch mode {
	case "r":
		f, err = gos.Open(name)
	case "w":
		f, err = gos.Create(name)
	case "a":
		f, err = gos.OpenFile(name, gos.O_APPEND|gos.O_CREATE|gos.O_WRONLY, 0644)
	default:
		f, err = gos.OpenFile(name, gos.O_RDWR|gos.O_CREATE, 0644)
	}
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}

	handle := Table()
	filePtr := f
	fileReader := bufio.NewReader(f)
	closed := false

	resetReader := func() {
		fileReader.Reset(filePtr)
	}

	readFn := func(args []Value) Value {
		if closed {
			return Nil
		}
		args = skipSelf(args)
		if len(args) < 1 {
			buf := make([]byte, 4096)
			n, err := filePtr.Read(buf)
			if n > 0 {
				return String(string(buf[:n]))
			}
			if err != nil && err != io.EOF {
				return Nil
			}
			return Nil
		}
		format := strVal(args[0])
		switch format {
		case "*l", "*line":
			line, err := fileReader.ReadString('\n')
			if err != nil && err != io.EOF {
				return Nil
			}
			if len(line) > 0 {
				line = strings.TrimRight(line, "\r\n")
				return String(line)
			}
			return Nil
		case "*a", "*all":
			data, _ := io.ReadAll(fileReader)
			return String(string(data))
		case "*n", "*number":
			var sb strings.Builder
			for {
				ch, err := fileReader.ReadByte()
				if err != nil {
					break
				}
				if (ch >= '0' && ch <= '9') || ch == '.' || ch == '-' || ch == '+' || ch == 'e' || ch == 'E' {
					sb.WriteByte(ch)
				} else {
					fileReader.UnreadByte()
					break
				}
			}
			s := sb.String()
			if s == "" || s == "-" || s == "+" || s == "." {
				return Nil
			}
			n, _ := parseFloat(s)
			if n == 0 && s != "0" && s != "0.0" && !strings.HasPrefix(s, "-0") {
				return Nil
			}
			return Number(n)
		default:
			return Nil
		}
	}

	writeFn := func(args []Value) Value {
		if closed {
			return Nil
		}
		args = skipSelf(args)
		var sb strings.Builder
		for _, a := range args {
			sb.WriteString(ToString(a))
		}
		_, err := filePtr.WriteString(sb.String())
		if err != nil {
			return Bool(false)
		}
		return handle
	}

	closeFn := func(args []Value) Value {
		if !closed {
			filePtr.Close()
			closed = true
		}
		return Bool(true)
	}

	linesFn := func(args []Value) Value {
		scanner := bufio.NewScanner(filePtr)
		return &FuncVal{Fn: func(args []Value) Value {
			if scanner.Scan() {
				return String(scanner.Text())
			}
			return Nil
		}}
	}

	seekFn := func(args []Value) Value {
		if closed {
			return Nil
		}
		args = skipSelf(args)
		whence := "set"
		offset := int64(0)
		if len(args) >= 1 {
			whence = strVal(args[0])
		}
		if len(args) >= 2 {
			offset = int64(numArg(args[1]))
		}
		var goWhence int
		switch whence {
		case "set":
			goWhence = gos.SEEK_SET
		case "cur", "current":
			goWhence = gos.SEEK_CUR
		case "end":
			goWhence = gos.SEEK_END
		default:
			goWhence = gos.SEEK_SET
		}
		pos, err := filePtr.Seek(offset, goWhence)
		if err != nil {
			return Nil
		}
		resetReader()
		return Number(float64(pos))
	}

	setvbufFn := func(args []Value) Value {
		return Bool(true)
	}

	flushFn := func(args []Value) Value {
		if !closed {
			filePtr.Sync()
		}
		return Bool(true)
	}

	TableSet(handle, String("read"), &FuncVal{Fn: readFn})
	TableSet(handle, String("write"), &FuncVal{Fn: writeFn})
	TableSet(handle, String("close"), &FuncVal{Fn: closeFn})
	TableSet(handle, String("lines"), &FuncVal{Fn: linesFn})
	TableSet(handle, String("seek"), &FuncVal{Fn: seekFn})
	TableSet(handle, String("setvbuf"), &FuncVal{Fn: setvbufFn})
	TableSet(handle, String("flush"), &FuncVal{Fn: flushFn})
	return handle
}

func LibIoRead(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	if f, ok := args[0].(*TableVal); ok {
		fn := TableGet(f, String("read"))
		if fnFunc, ok := fn.(*FuncVal); ok {
			return fnFunc.Fn(args[1:])
		}
	}
	return Nil
}

func LibIoWrite(args []Value) Value {
	for _, a := range args {
		gos.Stdout.WriteString(ToString(a))
	}
	return Bool(true)
}

func LibIoClose(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	if f, ok := args[0].(*TableVal); ok {
		fn := TableGet(f, String("close"))
		if fnFunc, ok := fn.(*FuncVal); ok {
			return fnFunc.Fn([]Value{f})
		}
	}
	return Nil
}

func LibIoLines(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	name := strVal(args[0])
	f, err := gos.Open(name)
	if err != nil {
		return &FuncVal{Fn: func([]Value) Value { return Nil }}
	}
	scanner := bufio.NewScanner(f)
	closed := false
	return &FuncVal{Fn: func(args []Value) Value {
		if closed {
			return Nil
		}
		if scanner.Scan() {
			return String(scanner.Text())
		}
		f.Close()
		closed = true
		return Nil
	}}
}

func LibIoType(args []Value) Value {
	if len(args) < 1 {
		return String("closed file")
	}
	if _, ok := args[0].(*TableVal); ok {
		fn := TableGet(args[0].(*TableVal), String("close"))
		if _, ok := fn.(*FuncVal); ok {
			return String("file")
		}
	}
	return String("closed file")
}

func registerIOLib() {
	ioLib := Table()
	TableSet(ioLib, String("open"), &FuncVal{Fn: LibIoOpen})
	TableSet(ioLib, String("read"), &FuncVal{Fn: LibIoRead})
	TableSet(ioLib, String("write"), &FuncVal{Fn: LibIoWrite})
	TableSet(ioLib, String("close"), &FuncVal{Fn: LibIoClose})
	TableSet(ioLib, String("lines"), &FuncVal{Fn: LibIoLines})
	TableSet(ioLib, String("type"), &FuncVal{Fn: LibIoType})
	setGlobalDirect("io", ioLib)
}
