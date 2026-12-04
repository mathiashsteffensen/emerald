package core

import (
	"emerald/object"
	"fmt"
	"math"
)

func (rt *Runtime) InitNumeric() {
	rt.Numeric = rt.DefineClass("Numeric", rt.Object)
}

func (rt *Runtime) numericAdd() object.BuiltInMethod {
	return rt.numericArithmetic(
		func(left int64, right int64) object.EmeraldValue { return rt.NewInteger(left + right) },
		func(left float64, right float64) float64 { return left + right },
	)
}

func (rt *Runtime) numericSubtract() object.BuiltInMethod {
	return rt.numericArithmetic(
		func(left int64, right int64) object.EmeraldValue { return rt.NewInteger(left - right) },
		func(left float64, right float64) float64 { return left - right },
	)
}

func (rt *Runtime) numericMultiply() object.BuiltInMethod {
	return rt.numericArithmetic(
		func(left int64, right int64) object.EmeraldValue { return rt.NewInteger(left * right) },
		func(left float64, right float64) float64 { return left * right },
	)
}

func (rt *Runtime) numericDivide() object.BuiltInMethod {
	return rt.numericArithmetic(
		func(left int64, right int64) object.EmeraldValue {
			if left%right == 0 {
				return rt.NewInteger(left / right)
			} else {
				return rt.NewFloat(float64(left) / float64(right))
			}
		},
		func(left float64, right float64) float64 { return left / right },
	)
}

func (rt *Runtime) numericModulo() object.BuiltInMethod {
	return rt.numericBinaryOperator(
		func(left int64, right int64) object.EmeraldValue {
			if right == 0 {
				return object.NewHeapObject(rt.Raise(rt.NewZeroDivisionError("divided by 0")))
			}

			rem := left % right
			if rem != 0 && (rem < 0) != (right < 0) {
				rem += right
			}

			return rt.NewInteger(rem)
		},
		func(left float64, right float64) object.EmeraldValue {
			if right == 0 {
				return object.NewHeapObject(rt.Raise(rt.NewZeroDivisionError("divided by 0")))
			}

			rem := math.Mod(left, right)
			if rem != 0 && (rem < 0) != (right < 0) {
				rem += right
			}

			return rt.NewFloat(rem)
		},
	)
}

func (rt *Runtime) numericPower() object.BuiltInMethod {
	return rt.numericArithmetic(
		func(left int64, right int64) object.EmeraldValue {
			if right < 0 {
				if left == 0 {
					return object.NewHeapObject(rt.Raise(rt.NewZeroDivisionError("divided by 0")))
				}

				return rt.NewFloat(math.Pow(float64(left), float64(right)))
			}

			return rt.NewInteger(intPow(left, right))
		},
		func(left float64, right float64) float64 { return math.Pow(left, right) },
	)
}

func intPow(base int64, exp int64) int64 {
	result := int64(1)

	for exp > 0 {
		if exp&1 == 1 {
			result *= base
		}
		exp >>= 1
		if exp > 0 {
			base *= base
		}
	}

	return result
}

// numericArithmetic builds an operator that Integer and Float share. As in Ruby,
// two Integers use integer arithmetic and a Float on either side gives a Float.
func (rt *Runtime) numericArithmetic(
	integerOperation func(left int64, right int64) object.EmeraldValue,
	floatOperation func(left float64, right float64) float64,
) object.BuiltInMethod {
	return rt.numericBinaryOperator(
		integerOperation,
		func(left float64, right float64) object.EmeraldValue {
			return rt.NewFloat(floatOperation(left, right))
		},
	)
}

func (rt *Runtime) numericBinaryOperator(
	integerOperation func(left int64, right int64) object.EmeraldValue,
	floatOperation func(left float64, right float64) object.EmeraldValue,
) object.BuiltInMethod {
	return func(ctx *object.Context, kwargs map[string]object.EmeraldValue, args ...object.EmeraldValue) object.EmeraldValue {
		if _, err := rt.EnforceArity(args, kwargs, 1, 1); err != nil {
			return object.NewHeapObject(err)
		}

		left, right := ctx.Self, args[0]

		if left.Is(object.INTEGER_VALUE) && right.Is(object.INTEGER_VALUE) {
			return integerOperation(int64(left.Num), int64(right.Num))
		}

		if !right.Is(object.INTEGER_VALUE) && !right.Is(object.FLOAT_VALUE) {
			return object.NewHeapObject(rt.Raise(rt.coercionFailedError(left, right)))
		}

		return floatOperation(numberToFloat64(left), numberToFloat64(right))
	}
}

func numberToFloat64(number object.EmeraldValue) float64 {
	if number.Is(object.INTEGER_VALUE) {
		return float64(int64(number.Num))
	}

	return math.Float64frombits(number.Num)
}

func valueTypeDescription(val object.EmeraldValue) string {
	if val.IsImmediate() {
		return val.Inspect()
	}

	return val.Class().Inspect()
}

func (rt *Runtime) coercionFailedError(self object.EmeraldValue, other object.EmeraldValue) object.EmeraldError {
	return rt.NewTypeError(fmt.Sprintf("%s can't be coerced into %s", valueTypeDescription(other), self.Class().Inspect()))
}

func (rt *Runtime) numericEquals(left object.EmeraldValue, right object.EmeraldValue) bool {
	comparison := rt.numericSpaceship(left, right)

	return comparison.Is(object.INTEGER_VALUE) && comparison.Num == 0
}

func (rt *Runtime) numericSpaceship(left object.EmeraldValue, right object.EmeraldValue) object.EmeraldValue {
	switch {
	case left.Is(object.INTEGER_VALUE) && right.Is(object.INTEGER_VALUE):
		return rt.NewInteger(compareInt64(int64(left.Num), int64(right.Num)))
	case left.Is(object.INTEGER_VALUE) && right.Is(object.FLOAT_VALUE):
		result, ok := compareFloat64(float64(int64(left.Num)), math.Float64frombits(right.Num))
		if !ok {
			return rt.NULL
		}
		return rt.NewInteger(result)
	case left.Is(object.FLOAT_VALUE) && right.Is(object.INTEGER_VALUE):
		result, ok := compareFloat64(math.Float64frombits(left.Num), float64(int64(right.Num)))
		if !ok {
			return rt.NULL
		}
		return rt.NewInteger(result)
	case left.Is(object.FLOAT_VALUE) && right.Is(object.FLOAT_VALUE):
		result, ok := compareFloat64(math.Float64frombits(left.Num), math.Float64frombits(right.Num))
		if !ok {
			return rt.NULL
		}
		return rt.NewInteger(result)
	default:
		return rt.NULL
	}
}

func compareInt64(left int64, right int64) int64 {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	default:
		return 0
	}
}

func compareFloat64(left float64, right float64) (int64, bool) {
	if math.IsNaN(left) || math.IsNaN(right) {
		return 0, false
	}

	switch {
	case left < right:
		return -1, true
	case left > right:
		return 1, true
	default:
		return 0, true
	}
}
