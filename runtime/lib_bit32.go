/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

func b32Arg(v Value) uint32 {
	n := numArg(v)
	return uint32(int32(n))
}

func LibBit32Band(args []Value) Value {
	result := uint32(0xffffffff)
	for _, a := range args {
		result &= b32Arg(a)
	}
	return Number(float64(int32(result)))
}

func LibBit32Bor(args []Value) Value {
	var result uint32
	for _, a := range args {
		result |= b32Arg(a)
	}
	return Number(float64(int32(result)))
}

func LibBit32Bxor(args []Value) Value {
	var result uint32
	for _, a := range args {
		result ^= b32Arg(a)
	}
	return Number(float64(int32(result)))
}

func LibBit32Bnot(args []Value) Value {
	if len(args) < 1 {
		return Number(-1)
	}
	return Number(float64(int32(^b32Arg(args[0]))))
}

func LibBit32Lshift(args []Value) Value {
	if len(args) < 2 {
		return Number(0)
	}
	v := b32Arg(args[0])
	shift := int(numArg(args[1]))
	if shift >= 32 || shift < 0 {
		return Number(0)
	}
	return Number(float64(int32(v << uint(shift))))
}

func LibBit32Rshift(args []Value) Value {
	if len(args) < 2 {
		return Number(0)
	}
	v := b32Arg(args[0])
	shift := int(numArg(args[1]))
	if shift >= 32 || shift < 0 {
		return Number(0)
	}
	return Number(float64(int32(v >> uint(shift))))
}

func LibBit32Arshift(args []Value) Value {
	if len(args) < 2 {
		return Number(0)
	}
	v := int32(b32Arg(args[0]))
	shift := int(numArg(args[1]))
	if shift >= 32 || shift < 0 {
		if v >= 0 {
			return Number(0)
		}
		return Number(-1)
	}
	return Number(float64(v >> uint(shift)))
}

func LibBit32Lrotate(args []Value) Value {
	if len(args) < 2 {
		return Number(0)
	}
	v := b32Arg(args[0])
	shift := int(numArg(args[1]))
	shift = ((shift % 32) + 32) % 32
	return Number(float64(int32(v<<uint(shift) | v>>(uint(32)-uint(shift)))))
}

func LibBit32Rrotate(args []Value) Value {
	if len(args) < 2 {
		return Number(0)
	}
	v := b32Arg(args[0])
	shift := int(numArg(args[1]))
	shift = ((shift % 32) + 32) % 32
	return Number(float64(int32(v>>uint(shift) | v<<(uint(32)-uint(shift)))))
}

func LibBit32Btest(args []Value) Value {
	if len(args) < 2 {
		return Bool(false)
	}
	result := b32Arg(args[0])
	for _, a := range args[1:] {
		result &= b32Arg(a)
	}
	return Bool(result != 0)
}

func LibBit32Extract(args []Value) Value {
	if len(args) < 2 {
		return Number(0)
	}
	v := b32Arg(args[0])
	field := int(numArg(args[1]))
	width := 1
	if len(args) >= 3 {
		width = int(numArg(args[2]))
	}
	if field < 0 || field >= 32 || width <= 0 || field+width > 32 {
		return Nil
	}
	mask := uint32(0xffffffff) >> uint(32-width)
	return Number(float64(int32((v >> uint(field)) & mask)))
}

func LibBit32Replace(args []Value) Value {
	if len(args) < 3 {
		return Number(0)
	}
	v := b32Arg(args[0])
	r := b32Arg(args[1])
	field := int(numArg(args[2]))
	width := 1
	if len(args) >= 4 {
		width = int(numArg(args[3]))
	}
	if field < 0 || field >= 32 || width <= 0 || field+width > 32 {
		return Nil
	}
	mask := uint32(0xffffffff) >> uint(32-width)
	v &^= mask << uint(field)
	v |= (r & mask) << uint(field)
	return Number(float64(int32(v)))
}

func LibBit32Countlz(args []Value) Value {
	if len(args) < 1 {
		return Number(32)
	}
	v := b32Arg(args[0])
	count := 0
	for i := 31; i >= 0; i-- {
		if v&(1<<uint(i)) != 0 {
			break
		}
		count++
	}
	return Number(float64(count))
}

func LibBit32Countrz(args []Value) Value {
	if len(args) < 1 {
		return Number(32)
	}
	v := b32Arg(args[0])
	count := 0
	for i := 0; i < 32; i++ {
		if v&(1<<uint(i)) != 0 {
			break
		}
		count++
	}
	return Number(float64(count))
}

func registerBit32Lib() {
	bit32Lib := Table()
	TableSet(bit32Lib, String("band"), &FuncVal{Fn: LibBit32Band})
	TableSet(bit32Lib, String("bor"), &FuncVal{Fn: LibBit32Bor})
	TableSet(bit32Lib, String("bxor"), &FuncVal{Fn: LibBit32Bxor})
	TableSet(bit32Lib, String("bnot"), &FuncVal{Fn: LibBit32Bnot})
	TableSet(bit32Lib, String("lshift"), &FuncVal{Fn: LibBit32Lshift})
	TableSet(bit32Lib, String("rshift"), &FuncVal{Fn: LibBit32Rshift})
	TableSet(bit32Lib, String("arshift"), &FuncVal{Fn: LibBit32Arshift})
	TableSet(bit32Lib, String("lrotate"), &FuncVal{Fn: LibBit32Lrotate})
	TableSet(bit32Lib, String("rrotate"), &FuncVal{Fn: LibBit32Rrotate})
	TableSet(bit32Lib, String("btest"), &FuncVal{Fn: LibBit32Btest})
	TableSet(bit32Lib, String("extract"), &FuncVal{Fn: LibBit32Extract})
	TableSet(bit32Lib, String("replace"), &FuncVal{Fn: LibBit32Replace})
	TableSet(bit32Lib, String("countlz"), &FuncVal{Fn: LibBit32Countlz})
	TableSet(bit32Lib, String("countrz"), &FuncVal{Fn: LibBit32Countrz})
	setGlobalDirect("bit32", bit32Lib)
}
