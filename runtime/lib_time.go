/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"math"
	gotime "time"
)

func timeFromValue(v Value) gotime.Time {
	switch val := v.(type) {
	case *IntegerVal:
		return gotime.Unix(val.V, 0)
	case *NumberVal:
		sec, frac := math.Modf(val.V)
		return gotime.Unix(int64(sec), int64(frac*float64(gotime.Second)))
	default:
		return gotime.Now()
	}
}

// time.now() -> unix_seconds, err
func LibTimeNow(args []Value) Value {
	return Pack(Integer(gotime.Now().Unix()), Nil)
}

// time.monotonic() -> seconds_since_start, err
func LibTimeMonotonic(args []Value) Value {
	return Pack(Number(gotime.Since(startTime).Seconds()), Nil)
}

// time.sleep(seconds) -> ok, err
func LibTimeSleep(args []Value) Value {
	if len(args) < 1 {
		return Pack(Bool(false), String("time.sleep: missing duration argument"))
	}
	d := gotime.Duration(numArg(args[0]) * float64(gotime.Second))
	if d < 0 {
		d = 0
	}
	gotime.Sleep(d)
	return Pack(Bool(true), Nil)
}

// time.format(layout, [when]) -> string, err
func LibTimeFormat(args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("time.format: missing layout argument"))
	}
	layout := strVal(args[0])
	when := gotime.Now()
	if len(args) >= 2 {
		when = timeFromValue(args[1])
	}
	return Pack(String(when.Format(layout)), Nil)
}

// time.parse(layout, value) -> unix_seconds, err
func LibTimeParse(args []Value) Value {
	if len(args) < 2 {
		return Pack(Nil, String("time.parse: missing arguments"))
	}
	parsed, err := gotime.Parse(strVal(args[0]), strVal(args[1]))
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return Pack(Integer(parsed.Unix()), Nil)
}

func registerTimeLib() {
	lib := Table()
	TableSet(lib, String("now"), &FuncVal{Fn: LibTimeNow})
	TableSet(lib, String("monotonic"), &FuncVal{Fn: LibTimeMonotonic})
	TableSet(lib, String("sleep"), &FuncVal{Fn: LibTimeSleep})
	TableSet(lib, String("format"), &FuncVal{Fn: LibTimeFormat})
	TableSet(lib, String("parse"), &FuncVal{Fn: LibTimeParse})
	TableSet(lib, String("RFC3339"), String(gotime.RFC3339))
	TableSet(lib, String("RFC3339Nano"), String(gotime.RFC3339Nano))
	TableSet(lib, String("DateOnly"), String("2006-01-02"))
	TableSet(lib, String("TimeOnly"), String("15:04:05"))
	TableSet(lib, String("DateTime"), String("2006-01-02 15:04:05"))
	setGlobalDirect("time", lib)
}
