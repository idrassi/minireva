/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	gos "os"
	"os/exec"
	goruntime "runtime"
	"time"
)

func LibOsClock(args []Value) Value {
	return Number(float64(time.Since(startTime).Seconds()))
}

func LibOsTime(args []Value) Value {
	return Number(float64(time.Now().Unix()))
}

func LibOsDate(args []Value) Value {
	format := "*t"
	when := time.Now()
	if len(args) >= 1 {
		format = strVal(args[0])
	}
	if len(args) >= 2 {
		when = timeFromValue(args[1])
	}
	if format == "*t" {
		tbl := Table()
		TableSet(tbl, String("year"), Number(float64(when.Year())))
		TableSet(tbl, String("month"), Number(float64(when.Month())))
		TableSet(tbl, String("day"), Number(float64(when.Day())))
		TableSet(tbl, String("hour"), Number(float64(when.Hour())))
		TableSet(tbl, String("min"), Number(float64(when.Minute())))
		TableSet(tbl, String("sec"), Number(float64(when.Second())))
		TableSet(tbl, String("wday"), Number(float64(when.Weekday()+1)))
		TableSet(tbl, String("yday"), Number(float64(when.YearDay())))
		TableSet(tbl, String("isdst"), Bool(false))
		return tbl
	}
	luaFormat := format
	luaFormat = replaceStr(luaFormat, "%Y", when.Format("2006"))
	luaFormat = replaceStr(luaFormat, "%m", when.Format("01"))
	luaFormat = replaceStr(luaFormat, "%d", when.Format("02"))
	luaFormat = replaceStr(luaFormat, "%H", when.Format("15"))
	luaFormat = replaceStr(luaFormat, "%M", when.Format("04"))
	luaFormat = replaceStr(luaFormat, "%S", when.Format("05"))
	luaFormat = replaceStr(luaFormat, "%A", when.Format("Monday"))
	luaFormat = replaceStr(luaFormat, "%a", when.Format("Mon"))
	luaFormat = replaceStr(luaFormat, "%B", when.Format("January"))
	luaFormat = replaceStr(luaFormat, "%b", when.Format("Jan"))
	if luaFormat == format {
		return String(when.Format("2006-01-02 15:04:05"))
	}
	return String(luaFormat)
}

func replaceStr(s, old, new string) string {
	result := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if i+1 < len(s) && s[i] == '%' && i+len(old)-1 < len(s) && s[i:i+len(old)] == old {
			result = append(result, new...)
			i += len(old) - 1
		} else {
			result = append(result, s[i])
		}
	}
	return string(result)
}

func LibOsExecute(args []Value) Value {
	cmd := ""
	if len(args) >= 1 {
		cmd = strVal(args[0])
	}
	if cmd == "" {
		return Bool(true)
	}
	var c *exec.Cmd
	if goruntime.GOOS == "windows" {
		c = exec.Command("cmd", "/c", cmd)
	} else {
		c = exec.Command("sh", "-c", cmd)
	}
	c.Stdout = gos.Stdout
	c.Stderr = gos.Stderr
	err := c.Run()
	if err == nil {
		return Number(0)
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return Number(float64(exitErr.ExitCode()))
	}
	return Bool(false)
}

func LibOsExit(args []Value) Value {
	code := 0
	if len(args) >= 1 {
		code = int(numArg(args[0]))
	}
	gos.Exit(code)
	return Nil
}

func LibOsDifftime(args []Value) Value {
	if len(args) < 2 {
		return Number(0)
	}
	t2 := numArg(args[0])
	t1 := numArg(args[1])
	return Number(t2 - t1)
}

func LibOsRename(args []Value) Value {
	if len(args) < 2 {
		return Bool(false)
	}
	err := gos.Rename(strVal(args[0]), strVal(args[1]))
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return Bool(true)
}

func LibOsRemove(args []Value) Value {
	if len(args) < 1 {
		return Bool(false)
	}
	err := gos.Remove(strVal(args[0]))
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return Bool(true)
}

func LibOsGetenv(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	val := gos.Getenv(strVal(args[0]))
	if val == "" {
		return Nil
	}
	return String(val)
}

func LibOsSetenv(args []Value) Value {
	if len(args) < 2 {
		return Bool(false)
	}
	err := gos.Setenv(strVal(args[0]), strVal(args[1]))
	return Bool(err == nil)
}

func registerOSLib() {
	osLib := Table()
	TableSet(osLib, String("clock"), &FuncVal{Fn: LibOsClock})
	TableSet(osLib, String("time"), &FuncVal{Fn: LibOsTime})
	TableSet(osLib, String("date"), &FuncVal{Fn: LibOsDate})
	TableSet(osLib, String("exit"), &FuncVal{Fn: LibOsExit})
	TableSet(osLib, String("execute"), &FuncVal{Fn: LibOsExecute})
	TableSet(osLib, String("difftime"), &FuncVal{Fn: LibOsDifftime})
	TableSet(osLib, String("rename"), &FuncVal{Fn: LibOsRename})
	TableSet(osLib, String("remove"), &FuncVal{Fn: LibOsRemove})
	TableSet(osLib, String("getenv"), &FuncVal{Fn: LibOsGetenv})
	TableSet(osLib, String("setenv"), &FuncVal{Fn: LibOsSetenv})
	setGlobalDirect("os", osLib)
}
