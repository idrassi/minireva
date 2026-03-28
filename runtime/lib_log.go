/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	gotime "time"

	gos "os"
)

var (
	logStateMu      sync.RWMutex
	logMinLevelName = "info"
)

var logLevels = map[string]int{
	"debug": 10,
	"info":  20,
	"warn":  30,
	"error": 40,
}

func resetLogState() {
	logStateMu.Lock()
	logMinLevelName = "info"
	logStateMu.Unlock()
}

func normalizeLogLevel(level string) (string, bool) {
	name := strings.ToLower(strings.TrimSpace(level))
	_, ok := logLevels[name]
	return name, ok
}

func shouldEmitLog(level string) bool {
	logStateMu.RLock()
	minName := logMinLevelName
	logStateMu.RUnlock()
	return logLevels[level] >= logLevels[minName]
}

func appendLogFields(record map[string]interface{}, fields Value) error {
	if fields == nil || fields == Nil {
		return nil
	}
	tbl, ok := fields.(*TableVal)
	if !ok {
		encoded, err := encodeJSONValue(fields)
		if err != nil {
			return err
		}
		record["fields"] = encoded
		return nil
	}
	if len(tbl.Arr) > 0 {
		values := make([]interface{}, 0, len(tbl.Arr))
		for _, item := range tbl.Arr {
			encoded, err := encodeJSONValue(item)
			if err != nil {
				return err
			}
			values = append(values, encoded)
		}
		record["values"] = values
	}
	for key, item := range tbl.Map {
		encoded, err := encodeJSONValue(item)
		if err != nil {
			return err
		}
		record[key] = encoded
	}
	for _, entry := range tbl.HashKeys {
		key, ok := entry.Key.(*StringVal)
		if !ok {
			return fmt.Errorf("log fields require string keys")
		}
		encoded, err := encodeJSONValue(entry.Value)
		if err != nil {
			return err
		}
		record[key.V] = encoded
	}
	return nil
}

func emitLog(level string, args []Value) Value {
	if len(args) < 1 {
		return Pack(Nil, String("log."+level+": missing message argument"))
	}
	if !shouldEmitLog(level) {
		return Pack(Bool(false), Nil)
	}
	record := map[string]interface{}{
		"time":  gotime.Now().Format(gotime.RFC3339Nano),
		"level": level,
		"msg":   ToString(args[0]),
	}
	if len(args) >= 2 {
		if err := appendLogFields(record, args[1]); err != nil {
			return Pack(Nil, String(err.Error()))
		}
	}
	data, err := json.Marshal(record)
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}
	if _, err := gos.Stderr.Write(append(data, '\n')); err != nil {
		return Pack(Nil, String(err.Error()))
	}
	return Pack(Bool(true), Nil)
}

// log.set_level(level) -> ok, err
func LibLogSetLevel(args []Value) Value {
	if len(args) < 1 {
		return Pack(Bool(false), String("log.set_level: missing level argument"))
	}
	level, ok := normalizeLogLevel(strVal(args[0]))
	if !ok {
		return Pack(Bool(false), String("log.set_level: invalid level"))
	}
	logStateMu.Lock()
	logMinLevelName = level
	logStateMu.Unlock()
	return Pack(Bool(true), Nil)
}

// log.level() -> level, err
func LibLogLevel(args []Value) Value {
	logStateMu.RLock()
	level := logMinLevelName
	logStateMu.RUnlock()
	return Pack(String(level), Nil)
}

// log.log(level, msg, [fields]) -> ok, err
func LibLogLog(args []Value) Value {
	if len(args) < 2 {
		return Pack(Bool(false), String("log.log: missing arguments"))
	}
	level, ok := normalizeLogLevel(strVal(args[0]))
	if !ok {
		return Pack(Bool(false), String("log.log: invalid level"))
	}
	return emitLog(level, args[1:])
}

func LibLogDebug(args []Value) Value {
	return emitLog("debug", args)
}

func LibLogInfo(args []Value) Value {
	return emitLog("info", args)
}

func LibLogWarn(args []Value) Value {
	return emitLog("warn", args)
}

func LibLogError(args []Value) Value {
	return emitLog("error", args)
}

func registerLogLib() {
	lib := Table()
	TableSet(lib, String("set_level"), &FuncVal{Fn: LibLogSetLevel})
	TableSet(lib, String("level"), &FuncVal{Fn: LibLogLevel})
	TableSet(lib, String("log"), &FuncVal{Fn: LibLogLog})
	TableSet(lib, String("debug"), &FuncVal{Fn: LibLogDebug})
	TableSet(lib, String("info"), &FuncVal{Fn: LibLogInfo})
	TableSet(lib, String("warn"), &FuncVal{Fn: LibLogWarn})
	TableSet(lib, String("error"), &FuncVal{Fn: LibLogError})
	TableSet(lib, String("DEBUG"), String("debug"))
	TableSet(lib, String("INFO"), String("info"))
	TableSet(lib, String("WARN"), String("warn"))
	TableSet(lib, String("ERROR"), String("error"))
	setGlobalDirect("log", lib)
}
