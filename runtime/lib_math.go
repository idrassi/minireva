/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"math"
	"math/rand"
	"sync"
	"time"
)

func LibMathFloor(args []Value) Value {
	if len(args) < 1 {
		return Integer(0)
	}
	if iv, ok := args[0].(*IntegerVal); ok {
		return iv
	}
	f := math.Floor(numArg(args[0]))
	if math.IsNaN(f) || math.IsInf(f, 0) || f > float64(math.MaxInt64) || f < float64(math.MinInt64) {
		return Number(f)
	}
	return Integer(int64(f))
}

func LibMathCeil(args []Value) Value {
	if len(args) < 1 {
		return Integer(0)
	}
	if iv, ok := args[0].(*IntegerVal); ok {
		return iv
	}
	f := math.Ceil(numArg(args[0]))
	if math.IsNaN(f) || math.IsInf(f, 0) || f > float64(math.MaxInt64) || f < float64(math.MinInt64) {
		return Number(f)
	}
	return Integer(int64(f))
}

func LibMathMax(args []Value) Value {
	if len(args) == 0 {
		return Number(math.Inf(-1))
	}
	max := numArg(args[0])
	for i := 1; i < len(args); i++ {
		v := numArg(args[i])
		if v > max {
			max = v
		}
	}
	return Number(max)
}

func LibMathMin(args []Value) Value {
	if len(args) == 0 {
		return Number(math.Inf(1))
	}
	min := numArg(args[0])
	for i := 1; i < len(args); i++ {
		v := numArg(args[i])
		if v < min {
			min = v
		}
	}
	return Number(min)
}

func LibMathSqrt(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	v := numArg(args[0])
	return Number(math.Sqrt(v))
}

func LibMathAbs(args []Value) Value {
	if len(args) < 1 {
		return Integer(0)
	}
	if iv, ok := args[0].(*IntegerVal); ok {
		if iv.V < 0 {
			return Integer(-iv.V)
		}
		return iv
	}
	return Number(math.Abs(numArg(args[0])))
}

var (
	rng   *rand.Rand
	rngMu sync.Mutex
)

func resetRNG() {
	rngMu.Lock()
	rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	rngMu.Unlock()
}

func LibMathRandom(args []Value) Value {
	rngMu.Lock()
	defer rngMu.Unlock()
	switch len(args) {
	case 0:
		return Number(rng.Float64())
	case 1:
		m := int(numArg(args[0]))
		if m < 1 {
			m = 1
		}
		return Integer(int64(rng.Intn(m) + 1))
	default:
		m := int(numArg(args[0]))
		n := int(numArg(args[1]))
		if m > n {
			m, n = n, m
		}
		return Integer(int64(rng.Intn(n-m+1) + m))
	}
}

func LibMathRandomSeed(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	rngMu.Lock()
	rng = rand.New(rand.NewSource(int64(numArg(args[0]))))
	rngMu.Unlock()
	return Nil
}

func LibMathTointeger(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	if iv, ok := args[0].(*IntegerVal); ok {
		return iv
	}
	v := numArg(args[0])
	if v != math.Floor(v) || math.IsInf(v, 0) || math.IsNaN(v) {
		return Nil
	}
	return Integer(int64(v))
}

func LibMathType(args []Value) Value {
	if len(args) < 1 {
		return String("nil")
	}
	switch args[0].(type) {
	case *IntegerVal:
		return String("integer")
	case *NumberVal:
		return String("float")
	default:
		return String("nil")
	}
}

func LibMathUlt(args []Value) Value {
	if len(args) < 2 {
		return Bool(false)
	}
	a := float64(uint32(int32(numArg(args[0]))))
	b := float64(uint32(int32(numArg(args[1]))))
	return Bool(a < b)
}

func LibMathLog(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	v := numArg(args[0])
	if len(args) >= 2 {
		base := numArg(args[1])
		return Number(math.Log(v) / math.Log(base))
	}
	return Number(math.Log(v))
}

func LibMathExp(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	return Number(math.Exp(numArg(args[0])))
}

func LibMathFmod(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	return Number(math.Mod(numArg(args[0]), numArg(args[1])))
}

func LibMathPow(args []Value) Value {
	if len(args) < 2 {
		return Nil
	}
	return Number(math.Pow(numArg(args[0]), numArg(args[1])))
}

func LibMathSin(args []Value) Value {
	if len(args) < 1 {
		return Number(0)
	}
	return Number(math.Sin(numArg(args[0])))
}

func LibMathCos(args []Value) Value {
	if len(args) < 1 {
		return Number(0)
	}
	return Number(math.Cos(numArg(args[0])))
}

func LibMathTan(args []Value) Value {
	if len(args) < 1 {
		return Number(0)
	}
	return Number(math.Tan(numArg(args[0])))
}

func LibMathAsin(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	v := numArg(args[0])
	return Number(math.Asin(v))
}

func LibMathAcos(args []Value) Value {
	if len(args) < 1 {
		return Nil
	}
	v := numArg(args[0])
	return Number(math.Acos(v))
}

func LibMathAtan(args []Value) Value {
	if len(args) < 1 {
		return Number(0)
	}
	if len(args) >= 2 {
		return Number(math.Atan2(numArg(args[0]), numArg(args[1])))
	}
	return Number(math.Atan(numArg(args[0])))
}

func LibMathHuge(args []Value) Value {
	return Number(math.Inf(1))
}

func LibMathMaxinteger(args []Value) Value {
	return Integer(int64(1<<63 - 1))
}

func LibMathMininteger(args []Value) Value {
	return Integer(int64(-(1 << 63)))
}

func LibMathPi(args []Value) Value {
	return Number(math.Pi)
}

func LibMathModf(args []Value) Value {
	if len(args) < 1 {
		return Pack(Integer(0), Integer(0))
	}
	if iv, ok := args[0].(*IntegerVal); ok {
		return Pack(iv, Integer(0))
	}
	intPart, fracPart := math.Modf(numArg(args[0]))
	return Pack(Integer(int64(intPart)), Number(fracPart))
}
