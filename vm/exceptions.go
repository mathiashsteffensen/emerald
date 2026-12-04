package vm

import (
	"emerald/bytecode"
	"emerald/object"
	"strings"
)

// runLevel is one runWhile loop, executing frames from frameIndex and up
type runLevel struct {
	frameIndex int
}

// rescueSignal is panicked by resumeAtHandler to unwind the Go stack, through any native methods, to the runWhile
// loop executing the frame with the rescue or ensure handler that runs next
type rescueSignal struct {
	level *runLevel
	// ctx is the context a begin block started with, which its handler continues in.
	// It is nil for the handler of a method or block literal, which keeps the context of its frame.
	ctx *object.Context
}

func (vm *VM) handleRaise(err object.EmeraldError) {
	fiber := vm.currentFiber()

	// Capture before unwinding. A re-raised error keeps the backtrace from where it was first raised.
	if err.Backtrace() == nil {
		err.SetBacktrace(vm.Backtrace())
	}

	for fiber.framesIndex > 0 {
		frame := fiber.currentFrame()
		block := frame.block

		for _, entry := range block.ExceptionTable {
			if protects(entry, frame.ip) {
				matches := false

				switch {
				case entry.Ensure:
					matches = true
				case len(entry.CaughtErrorClasses) == 0:
					class := vm.rt.StandardError
					if vm.rt.IsTruthy(vm.rt.Send(object.NewHeapObject(err), "is_a?", vm.rt.NULL, map[string]object.EmeraldValue{}, class)) {
						matches = true
					}
				default:
					for _, className := range entry.CaughtErrorClasses {
						class := vm.resolveExceptionClass(className)
						if !class.IsNil() && vm.rt.IsTruthy(vm.rt.Send(object.NewHeapObject(err), "is_a?", vm.rt.NULL, map[string]object.EmeraldValue{}, class)) {
							matches = true
							break
						}
					}
				}

				if matches {
					if entry.Ensure {
						vm.startEnsure(&entry, &interruptedExit{err: err})
					} else {
						frame.ip = entry.HandlerIP - 1
						fiber.sp = frame.handlerStackPointer(&entry)
						frame.rescuedError = object.NewHeapObject(err)
					}
					vm.rt.Heap.SetGlobalVariableString("$!", object.EmeraldValue{})

					// Natives between here and the handler stop on $!, which is now cleared, so skip past them
					vm.resumeAtHandler(&entry)
					return
				}
			}
		}

		fiber.popFrame()
	}
}

// resumeAtHandler continues execution at the handler of entry, which the current frame has moved to.
// When a native method or a frame above it is still running, the Go stack unwinds to the loop executing the frame.
func (vm *VM) resumeAtHandler(entry *bytecode.ExceptionTableEntry) {
	var beginCtx *object.Context
	if entry.Begin {
		beginCtx = vm.currentFiber().currentFrame().begins[entry.StartIP].ctx
		vm.ctx = beginCtx
	}

	if level := vm.runLevelFor(vm.currentFiber().framesIndex); level != nil {
		panic(rescueSignal{level: level, ctx: beginCtx})
	}
}

// runLevelFor finds the innermost runWhile loop executing the frame at frameIndex
func (vm *VM) runLevelFor(frameIndex int) *runLevel {
	for i := len(vm.runLevels) - 1; i >= 0; i-- {
		if vm.runLevels[i].frameIndex <= frameIndex {
			return vm.runLevels[i]
		}
	}

	return nil
}

func (vm *VM) resolveExceptionClass(className string) object.EmeraldValue {
	current := vm.rt.Object
	for _, part := range strings.Split(className, "::") {
		current = current.NamespaceDefinitionGet(part)
		if current.Type() != object.CLASS_VALUE && current.Type() != object.MODULE_VALUE {
			return object.EmeraldValue{}
		}
	}

	return current
}

func (vm *VM) ExceptionIsRaised() bool {
	return vm.rt.ExceptionIsRaised()
}
