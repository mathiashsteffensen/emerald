package vm

import (
	"emerald/bytecode"
	"emerald/object"
)

// executeOpEnterBegin records the state that the rescue and ensure clauses of the begin block at ip restore
func (vm *VM) executeOpEnterBegin(ip int) {
	frame := vm.currentFiber().currentFrame()

	if frame.begins == nil {
		frame.begins = map[int]beginState{}
	}

	frame.begins[ip] = beginState{sp: vm.currentFiber().sp, ctx: vm.ctx}
}

// enterEnsure starts the innermost ensure clause that protects the current instruction,
// to run before the frame returns returnValue. It is false when no clause protects it.
func (vm *VM) enterEnsure(returnValue object.EmeraldValue) bool {
	entry := vm.currentFiber().currentFrame().ensureEntry(leavesFrame)
	if entry == nil {
		return false
	}

	vm.startEnsure(entry, &interruptedExit{returnValue: returnValue})

	return true
}

// ensureBeforeLeaving starts the innermost ensure clause that protects the current instruction, to finish exit when
// it ends. The current frame may be below the running one. It is false when no clause protects the instruction.
func (vm *VM) ensureBeforeLeaving(exit *interruptedExit) bool {
	entry := vm.currentFiber().currentFrame().ensureEntry(leavesFrame)
	if entry == nil {
		return false
	}

	vm.startEnsure(entry, exit)
	vm.resumeAtHandler(entry)

	return true
}

// startEnsure moves the current frame to the ensure clause of entry, which finishes exit when it ends
func (vm *VM) startEnsure(entry *bytecode.ExceptionTableEntry, exit *interruptedExit) {
	fiber := vm.currentFiber()
	frame := fiber.currentFrame()

	if frame.ensuring == nil {
		frame.ensuring = map[int]*interruptedExit{}
	}

	frame.ensuring[entry.HandlerIP] = exit
	frame.ip = entry.HandlerIP - 1
	fiber.sp = frame.handlerStackPointer(entry)
}

// executeOpJumpAfterEnsure jumps to target once the ensure clauses that the jump leaves have run
func (vm *VM) executeOpJumpAfterEnsure(target int) {
	fiber := vm.currentFiber()
	frame := fiber.currentFrame()
	jump := &interruptedJump{target: target}

	if innermost := frame.ensureEntry(target); innermost != nil {
		operands := vm.stack()[frame.handlerStackPointer(innermost):fiber.sp]
		jump.operands = append(jump.operands, operands...)
	}

	vm.jumpAfterEnsure(jump)
}

// jumpAfterEnsure starts the next ensure clause that jump leaves, or finishes the jump when none is left
func (vm *VM) jumpAfterEnsure(jump *interruptedJump) {
	frame := vm.currentFiber().currentFrame()

	if entry := frame.ensureEntry(jump.target); entry != nil {
		vm.startEnsure(entry, &interruptedExit{jump: jump})
		return
	}

	for _, operand := range jump.operands {
		vm.push(operand)
	}

	frame.ip = jump.target - 1
}

// executeOpEnsureEnd finishes the return, raise or jump that the ensure clause at handlerIP interrupted.
// An enclosing ensure clause that the return or jump also leaves runs first.
func (vm *VM) executeOpEnsureEnd(handlerIP int) {
	frame := vm.currentFiber().currentFrame()
	exit := frame.ensuring[handlerIP]
	delete(frame.ensuring, handlerIP)

	switch {
	case exit.err != nil:
		vm.rt.Raise(exit.err)
	case exit.jump != nil:
		vm.jumpAfterEnsure(exit.jump)
	case exit.leaveFrames != nil:
		exit.leaveFrames()
	default:
		if vm.enterEnsure(exit.returnValue) {
			return
		}

		vm.currentFiber().popFrame()

		vm.push(exit.returnValue)
	}
}
