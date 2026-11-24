package vm

import "emerald/object"

// breakTarget is a method call given a block literal. A `break` in that block returns from the call.
type breakTarget struct {
	block *object.ClosedBlock
	// framesIndex is the fiber's framesIndex at the call: the frames above it are those the break leaves
	framesIndex int
}

// breakSignal is panicked by breakOut to unwind the Go stack, through any native methods, to its target call
type breakSignal struct {
	target *breakTarget
	value  object.EmeraldValue
}

func (vm *VM) executeOpBreak() {
	value := vm.pop()
	block := vm.currentFiber().currentFrame().block

	// The outermost match is the call the block literal was given to, inner ones received it passed along
	for _, target := range vm.breakTargets {
		if target.block == block {
			vm.breakOut(breakSignal{target: target, value: value})
			return
		}
	}

	vm.rt.Raise(vm.rt.NewLocalJumpError("break from proc-closure"))
}

// breakOut runs the ensure clauses that a `break` in a block literal leaves, innermost first, then returns from the
// call the block was given to. Each clause calls it again when it ends.
func (vm *VM) breakOut(signal breakSignal) {
	fiber := vm.currentFiber()

	for fiber.framesIndex > signal.target.framesIndex {
		if vm.ensureBeforeLeaving(&interruptedExit{leaveFrames: func() { vm.breakOut(signal) }}) {
			return
		}

		fiber.popFrame()
	}

	panic(signal)
}

// callWithBreakTarget runs call so a `break` in block returns from it.
// The break value replaces everything on the stack from receiverPos, where the call's receiver is.
func (vm *VM) callWithBreakTarget(block *object.ClosedBlock, receiverPos int, call func()) {
	fiber := vm.currentFiber()
	target := &breakTarget{block: block, framesIndex: fiber.framesIndex}
	vm.breakTargets = append(vm.breakTargets, target)

	ctx := vm.ctx

	defer func() {
		vm.breakTargets = vm.breakTargets[:len(vm.breakTargets)-1]

		if r := recover(); r != nil {
			signal, ok := r.(breakSignal)
			if !ok || signal.target != target {
				panic(r)
			}

			vm.ctx = ctx
			fiber.framesIndex = target.framesIndex
			fiber.sp = receiverPos
			fiber.push(signal.value)
		}
	}()

	call()
}
