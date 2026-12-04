package core

import (
	"emerald/object"
	"fmt"
)

func (rt *Runtime) InitZeroDivisionError() {
	rt.ZeroDivisionError = rt.DefineClass("ZeroDivisionError", rt.StandardError)

	rt.defineNativeConstructor(rt.ZeroDivisionError, rt.exceptionNew(rt.NewZeroDivisionError))
}

type ZeroDivisionErrorInstance struct {
	*object.Instance
	message string
}

func (err *ZeroDivisionErrorInstance) Inspect() string {
	return fmt.Sprintf("#<ZeroDivisionError: %s>", err.message)
}

func (err *ZeroDivisionErrorInstance) Message() string {
	return err.message
}

func (err *ZeroDivisionErrorInstance) ClassName() string {
	return "ZeroDivisionError"
}

func (rt *Runtime) NewZeroDivisionError(msg string) object.EmeraldError {
	return &ZeroDivisionErrorInstance{rt.ZeroDivisionError.Heap.(*object.Class).New(), msg}
}
