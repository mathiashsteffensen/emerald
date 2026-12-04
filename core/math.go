package core

import (
	"emerald/object"
	"fmt"
	"math"
)

type MathDomainErrorInstance struct {
	*object.Instance
	message string
}

func (err *MathDomainErrorInstance) Inspect() string {
	return fmt.Sprintf("#<Math::DomainError: %s>", err.message)
}

func (err *MathDomainErrorInstance) Message() string {
	return err.message
}

func (err *MathDomainErrorInstance) ClassName() string {
	return "Math::DomainError"
}

func (rt *Runtime) InitMath() {
	rt.Math = rt.DefineModule("Math")

	domainErrorClass := object.NewClass("Math::DomainError", rt.StandardError.Heap.(*object.Class), rt.Class, object.BuiltInMethodSet{}, object.BuiltInMethodSet{})
	rt.MathDomainError = object.NewHeapObject(domainErrorClass)
	rt.Math.NamespaceDefinitionSet("DomainError", rt.MathDomainError)
	domainErrorClass.SetParentNamespace(rt.Math)
	rt.defineNativeConstructor(rt.MathDomainError, rt.exceptionNew(rt.NewMathDomainError))

	rt.defineMathFunction("sqrt", rt.mathSqrt())
	rt.defineMathFunction("log", rt.mathLog())
}

func (rt *Runtime) NewMathDomainError(msg string) object.EmeraldError {
	return &MathDomainErrorInstance{rt.MathDomainError.Heap.(*object.Class).New(), msg}
}

func (rt *Runtime) defineMathFunction(name string, method object.BuiltInMethod) {
	rt.DefineMethod(rt.Math, name, method, object.PRIVATE)
	rt.DefineSingletonMethod(rt.Math, name, method)
}

func (rt *Runtime) mathSqrt() object.BuiltInMethod {
	return func(ctx *object.Context, kwargs map[string]object.EmeraldValue, args ...object.EmeraldValue) object.EmeraldValue {
		if _, err := rt.EnforceArity(args, kwargs, 1, 1); err != nil {
			return object.NewHeapObject(err)
		}

		val, err := rt.mathFloatArg(args[0])
		if err != nil {
			return object.NewHeapObject(err)
		}

		if val < 0 {
			return object.NewHeapObject(rt.mathDomainError("sqrt"))
		}

		if val == 0 {
			return rt.NewFloat(0.0)
		}

		return rt.NewFloat(math.Sqrt(val))
	}
}

func (rt *Runtime) mathLog() object.BuiltInMethod {
	return func(ctx *object.Context, kwargs map[string]object.EmeraldValue, args ...object.EmeraldValue) object.EmeraldValue {
		if _, err := rt.EnforceArity(args, kwargs, 1, 2); err != nil {
			return object.NewHeapObject(err)
		}

		val, err := rt.mathFloatArg(args[0])
		if err != nil {
			return object.NewHeapObject(err)
		}

		if val < 0 {
			return object.NewHeapObject(rt.mathDomainError("log"))
		}

		if len(args) == 1 {
			return rt.NewFloat(math.Log(val))
		}

		base, err := rt.mathFloatArg(args[1])
		if err != nil {
			return object.NewHeapObject(err)
		}

		if base < 0 {
			return object.NewHeapObject(rt.mathDomainError("log"))
		}

		return rt.NewFloat(math.Log(val) / math.Log(base))
	}
}

func (rt *Runtime) mathFloatArg(arg object.EmeraldValue) (float64, object.EmeraldError) {
	if !arg.Is(object.INTEGER_VALUE) && !arg.Is(object.FLOAT_VALUE) {
		err := rt.NewTypeError(fmt.Sprintf("can't convert %s into Float", valueTypeDescription(arg)))
		rt.Raise(err)
		return 0, err
	}

	return numberToFloat64(arg), nil
}

func (rt *Runtime) mathDomainError(methodName string) object.EmeraldError {
	return rt.Raise(rt.NewMathDomainError(fmt.Sprintf("Numerical argument is out of domain - %q", methodName)))
}
