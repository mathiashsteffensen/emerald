package vm

import (
	"emerald/bytecode"
	"emerald/object"
)

type Frame struct {
	block        *object.ClosedBlock
	ip           int
	basePointer  int
	locals       map[int]*object.EmeraldValue
	rescuedError object.EmeraldValue
	// argGiven marks which parameters received an argument for methods with
	// default parameters. It is nil when the method has no defaults.
	argGiven []bool
	// home is this method invocation, when block literals it creates can `return` from it
	home *object.Invocation
	// ensuring holds, by the HandlerIP of each running ensure clause, the exit that the clause interrupted
	ensuring map[int]*interruptedExit
	// begins holds, by the position of its OpEnterBegin, the state of each begin block the frame entered
	begins map[int]beginState
}

// interruptedExit is a raise of err when err is set, a jump when jump is set, a return or break out of a block literal
// when leaveFrames is set, or else a return with returnValue
type interruptedExit struct {
	returnValue object.EmeraldValue
	err         object.EmeraldError
	jump        *interruptedJump
	// leaveFrames continues the return or break out of a block literal, which leaves this frame and maybe others
	leaveFrames func()
}

// interruptedJump is a `break` or `next` to target that leaves begin blocks.
// operands are the values the jump had on the stack above the innermost of them, such as the value of a `break`.
type interruptedJump struct {
	target   int
	operands []object.EmeraldValue
}

// beginState is what the rescue and ensure clauses of a begin block restore: the stack and context it started with
type beginState struct {
	sp  int
	ctx *object.Context
}

// leavesFrame is the target of a return or raise, which no ensure clause protects
const leavesFrame = -1

func NewFrame(block *object.ClosedBlock, basePointer int) *Frame {
	return &Frame{block: block, ip: -1, basePointer: basePointer}
}

// homeInvocation is the method invocation a `return` in this frame's block leaves
func (f *Frame) homeInvocation() *object.Invocation {
	if f.home != nil {
		return f.home
	}

	return f.block.Home
}

// ensureEntry is the innermost ensure clause that protects the current instruction but not target, or nil
func (f *Frame) ensureEntry(target int) *bytecode.ExceptionTableEntry {
	for i, entry := range f.block.ExceptionTable {
		if entry.Ensure && protects(entry, f.ip) && !protects(entry, target) {
			return &f.block.ExceptionTable[i]
		}
	}

	return nil
}

func protects(entry bytecode.ExceptionTableEntry, ip int) bool {
	return ip >= entry.StartIP && ip <= entry.EndIP
}

// handlerStackPointer is where the stack was when the code that entry protects started
func (f *Frame) handlerStackPointer(entry *bytecode.ExceptionTableEntry) int {
	if entry.Begin {
		return f.begins[entry.StartIP].sp
	}

	return f.basePointer + f.block.NumLocals
}

func (f *Frame) Instructions() bytecode.Instructions {
	return f.block.Instructions
}

func (fiber *Fiber) currentFrame() *Frame {
	return fiber.frames[fiber.framesIndex-1]
}

// Adds a new call frame to the VM
func (fiber *Fiber) pushFrame(f *Frame) {
	fiber.frames[fiber.framesIndex] = f
	fiber.framesIndex++
}

func (fiber *Fiber) popFrame() *Frame {
	fiber.framesIndex--
	frame := fiber.frames[fiber.framesIndex]
	fiber.sp = frame.basePointer - 2
	if fiber.sp < 0 {
		fiber.sp = 0
	}
	return frame
}
