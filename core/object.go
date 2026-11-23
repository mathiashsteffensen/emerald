package core

import (
	"emerald/object"
)

func (rt *Runtime) InitObject() {
	staticParent := rt.BasicObject.Class()
	if !rt.Class.IsNil() {
		staticParent = rt.Class
	}

	rt.Object = object.NewHeapObject(object.NewClass("Object", rt.BasicObject.Heap.(*object.Class), staticParent, object.BuiltInMethodSet{}, object.BuiltInMethodSet{}))

	rt.Object.Include(rt.Kernel)
	rt.Object.NamespaceDefinitionSet("BasicObject", rt.BasicObject)

	rt.DefineMethod(rt.Object, "to_s", rt.objectToS())
	rt.DefineMethod(rt.Object, "!@", rt.objectBooleanNegate())
	rt.DefineMethod(rt.Object, "==", rt.objectEquals())
	rt.DefineMethod(rt.Object, "!=", rt.objectNotEquals())
	rt.DefineMethod(rt.Object, "===", rt.objectCaseEquals())
	rt.DefineMethod(rt.Object, "methods", rt.objectMethods())

	rt.Object.NamespaceDefinitionSet("Object", rt.Object)
	rt.Object.NamespaceDefinitionSet("Class", rt.Class)
	rt.Class.SetParentNamespace(rt.Object)
	rt.Object.NamespaceDefinitionSet("Kernel", rt.Kernel)
	rt.Kernel.SetParentNamespace(rt.Object)

	rt.MainObject = object.NewHeapObject(rt.Object.Heap.(*object.Class).New())

	rt.DefineSingletonMethod(rt.MainObject, "to_s", rt.mainObjectToS())
	rt.DefineSingletonMethod(rt.MainObject, "inspect", rt.mainObjectToS())
}

func (rt *Runtime) objectToS() object.BuiltInMethod {
	return func(ctx *object.Context, kwargs map[string]object.EmeraldValue, args ...object.EmeraldValue) object.EmeraldValue {
		return rt.NewString(ctx.Self.Inspect())
	}
}

func (rt *Runtime) mainObjectToS() object.BuiltInMethod {
	return func(ctx *object.Context, kwargs map[string]object.EmeraldValue, args ...object.EmeraldValue) object.EmeraldValue {
		return rt.NewString("main")
	}
}

func (rt *Runtime) objectBooleanNegate() object.BuiltInMethod {
	return func(ctx *object.Context, kwargs map[string]object.EmeraldValue, args ...object.EmeraldValue) object.EmeraldValue {
		return rt.FALSE
	}
}

func (rt *Runtime) objectEquals() object.BuiltInMethod {
	return func(ctx *object.Context, kwargs map[string]object.EmeraldValue, args ...object.EmeraldValue) object.EmeraldValue {
		return rt.NativeBoolToBooleanObject(ctx.Self == args[0])
	}
}

func (rt *Runtime) objectNotEquals() object.BuiltInMethod {
	return func(ctx *object.Context, kwargs map[string]object.EmeraldValue, args ...object.EmeraldValue) object.EmeraldValue {
		equal := rt.Send(ctx.Self, "==", rt.NULL, kwargs, args...)

		return rt.NativeBoolToBooleanObject(!rt.IsTruthy(equal))
	}
}

// As in Ruby, === means == unless a class defines its own.
func (rt *Runtime) objectCaseEquals() object.BuiltInMethod {
	return func(ctx *object.Context, kwargs map[string]object.EmeraldValue, args ...object.EmeraldValue) object.EmeraldValue {
		if _, err := rt.EnforceArity(args, kwargs, 1, 1); err != nil {
			return object.NewHeapObject(err)
		}

		equal := rt.Send(ctx.Self, "==", rt.NULL, kwargs, args...)

		return rt.NativeBoolToBooleanObject(rt.IsTruthy(equal))
	}
}

func (rt *Runtime) objectMethods() object.BuiltInMethod {
	return func(ctx *object.Context, kwargs map[string]object.EmeraldValue, args ...object.EmeraldValue) object.EmeraldValue {
		methods := []object.EmeraldValue{}

		ancestors := ctx.Self.Ancestors()

		for _, ancestor := range ancestors {
			for _, method := range ancestor.Methods() {
				methods = append(methods, rt.NewSymbol(method))
			}
		}

		return rt.NewArray(methods)
	}
}
