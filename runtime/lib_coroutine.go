/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var activeCoroutine atomic.Value

type CoroutineVal struct {
	status  string
	fn      *FuncVal
	send    chan []Value
	recv    chan resumeResult
	done    chan struct{}
	mu      sync.Mutex
	started bool
}

func (c *CoroutineVal) value() {}

func (c *CoroutineVal) close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-c.done:
		return
	default:
		c.status = "dead"
		close(c.done)
	}
}

type resumeResult struct {
	values Value
	ok     bool
}

func getActiveCoroutine() *CoroutineVal {
	v := activeCoroutine.Load()
	if v == nil {
		return nil
	}
	return v.(*CoroutineVal)
}

func setActiveCoroutine(co *CoroutineVal) {
	activeCoroutine.Store(co)
}

func clearActiveCoroutine() {
	activeCoroutine.Store((*CoroutineVal)(nil))
}

func isInsideAnyCoroutine() bool {
	return getActiveCoroutine() != nil
}

func LibCoroutineCreate(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	fn, ok := args[0].(*FuncVal)
	if !ok {
		return Nil
	}
	co := &CoroutineVal{
		status: "suspended",
		fn:     fn,
		send:   make(chan []Value),
		recv:   make(chan resumeResult, 1),
		done:   make(chan struct{}),
	}
	return co
}

func (co *CoroutineVal) ensureStarted() {
	co.mu.Lock()
	defer co.mu.Unlock()
	if !co.started {
		co.started = true
		go runCoroutine(co)
	}
}

func runCoroutine(co *CoroutineVal) {
	defer co.close()
	defer func() {
		if r := recover(); r != nil {
			clearActiveCoroutine()
			co.status = "dead"
			errMsg := fmt.Sprintf("%v", r)
			if luaErr, ok := r.(*LuaError); ok {
				errMsg = ToString(luaErr.Value)
			}
			select {
			case co.recv <- resumeResult{values: String(errMsg), ok: false}:
			case <-co.done:
			}
		}
	}()

	select {
	case resumeArgs := <-co.send:
		co.status = "running"
		setActiveCoroutine(co)
		result := co.fn.Fn(resumeArgs)
		clearActiveCoroutine()
		co.status = "dead"
		select {
		case co.recv <- resumeResult{values: result, ok: true}:
		case <-co.done:
		}
	case <-co.done:
		co.status = "dead"
	}
}

func LibCoroutineResume(args []Value) Value {
	if len(args) < 1 {
		return Pack(Bool(false), String("cannot resume nil coroutine"))
	}
	co, ok := args[0].(*CoroutineVal)
	if !ok {
		return Pack(Bool(false), String("value is not a coroutine"))
	}
	if co.status == "dead" {
		return Pack(Bool(false), String("cannot resume dead coroutine"))
	}
	if co.status == "running" || co.status == "normal" {
		return Pack(Bool(false), String("cannot resume running coroutine"))
	}
	co.ensureStarted()
	resumeArgs := args[1:]
	co.status = "running"
	select {
	case co.send <- resumeArgs:
	case <-co.done:
		return Pack(Bool(false), String("cannot resume dead coroutine"))
	}
	var result resumeResult
	select {
	case r := <-co.recv:
		result = r
	case <-co.done:
		select {
		case r := <-co.recv:
			result = r
		default:
			return Pack(Bool(false), String("cannot resume dead coroutine"))
		}
	}
	if result.ok {
		if co.status != "dead" {
			co.status = "suspended"
		}
		if mv, ok := result.values.(*MultiVal); ok {
			all := make([]Value, 0, len(mv.Vals)+1)
			all = append(all, Bool(true))
			all = append(all, mv.Vals...)
			return Pack(all...)
		}
		return Pack(Bool(true), result.values)
	}
	return Pack(Bool(false), result.values)
}

func LibCoroutineYield(args []Value) Value {
	co := getActiveCoroutine()
	if co == nil {
		BuiltinError(String("cannot yield from main thread"), 1)
		return Nil
	}
	var yieldVals Value
	if len(args) == 0 {
		yieldVals = Nil
	} else if len(args) == 1 {
		yieldVals = args[0]
	} else {
		yieldVals = Pack(args...)
	}
	co.status = "suspended"
	clearActiveCoroutine()
	select {
	case co.recv <- resumeResult{values: yieldVals, ok: true}:
	case <-co.done:
		BuiltinError(String("cannot resume dead coroutine"), 1)
		return Nil
	}
	select {
	case nextArgs := <-co.send:
		if !co.closed() {
			co.status = "running"
			setActiveCoroutine(co)
		}
		if len(nextArgs) == 0 {
			return Nil
		}
		if len(nextArgs) == 1 {
			return nextArgs[0]
		}
		return Pack(nextArgs...)
	case <-co.done:
		BuiltinError(String("cannot resume dead coroutine"), 1)
		return Nil
	}
}

func (c *CoroutineVal) closed() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

func LibCoroutineClose(args []Value) Value {
	if len(args) < 1 {
		return Bool(false)
	}
	co, ok := args[0].(*CoroutineVal)
	if !ok {
		return Bool(false)
	}
	if co.status == "running" {
		return Bool(false)
	}
	if co.status == "dead" {
		return Bool(true)
	}
	co.close()
	return Bool(true)
}

func LibCoroutineWrap(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	coVal := LibCoroutineCreate(args)
	co, ok := coVal.(*CoroutineVal)
	if !ok {
		return Nil
	}
	return &FuncVal{Fn: func(args []Value) Value {
		resumeArgs := make([]Value, 0, len(args)+1)
		resumeArgs = append(resumeArgs, co)
		resumeArgs = append(resumeArgs, args...)
		result := LibCoroutineResume(resumeArgs)
		if mv, ok := result.(*MultiVal); ok && len(mv.Vals) >= 2 {
			if !IsTruthy(mv.Vals[0]) {
				BuiltinError(mv.Vals[1], 1)
				return Nil
			}
			if len(mv.Vals) == 2 {
				return mv.Vals[1]
			}
			return Pack(mv.Vals[1:]...)
		}
		return Nil
	}}
}

func LibCoroutineStatus(args []Value) Value {
	if len(args) < 1 {
		return String("dead")
	}
	co, ok := args[0].(*CoroutineVal)
	if !ok {
		return String("dead")
	}
	return String(co.status)
}

func LibCoroutineIsYieldable(args []Value) Value {
	return Bool(isInsideAnyCoroutine())
}

func registerCoroutineLib() {
	coroutineLib := Table()
	TableSet(coroutineLib, String("create"), &FuncVal{Fn: LibCoroutineCreate})
	TableSet(coroutineLib, String("resume"), &FuncVal{Fn: LibCoroutineResume})
	TableSet(coroutineLib, String("yield"), &FuncVal{Fn: LibCoroutineYield})
	TableSet(coroutineLib, String("wrap"), &FuncVal{Fn: LibCoroutineWrap})
	TableSet(coroutineLib, String("status"), &FuncVal{Fn: LibCoroutineStatus})
	TableSet(coroutineLib, String("isyieldable"), &FuncVal{Fn: LibCoroutineIsYieldable})
	TableSet(coroutineLib, String("close"), &FuncVal{Fn: LibCoroutineClose})
	setGlobalDirect("coroutine", coroutineLib)
}
