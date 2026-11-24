package vm

import (
	"context"
	"emerald/bytecode"
	"emerald/core"
	"emerald/debug"
	"emerald/object"
	"emerald/parser/lexer"
	"fmt"
)

// Options contains host-provided inputs for a VM.
type Options struct {
	Args     []string
	LoadPath []string
}

// VM is our virtual machine responsible for the fetch, decode, execute cycle
type VM struct {
	rt               *core.Runtime
	ctx              *object.Context
	executionContext context.Context
	executionError   error
	fibers           []*Fiber
	fiberIndex       int
	breakTargets     []*breakTarget
	runLevels        []*runLevel
}

func New(file string, bytecode *bytecode.Bytecode, rt *core.Runtime) *VM {
	return NewWithOptions(file, bytecode, rt, Options{})
}

// NewWithOptions creates a VM with explicit arguments and load paths.
func NewWithOptions(file string, bytecode *bytecode.Bytecode, rt *core.Runtime, options Options) *VM {
	mainBlock := &object.ClosedBlock{Block: &object.Block{Bytecode: *bytecode, Name: "<main>"}}
	mainFrame := NewFrame(mainBlock, 0)

	rootFiber := NewFiber(mainFrame)

	vm := &VM{
		rt:               rt,
		executionContext: context.Background(),
		fibers:           []*Fiber{rootFiber},
		fiberIndex:       0,
	}

	vm.ctx = vm.newContext(file, rt.MainObject, rt.NULL)

	rt.OnRaise = func(err object.EmeraldError) {
		vm.handleRaise(err)
	}

	loadPath := make([]object.EmeraldValue, len(options.LoadPath))
	for i, path := range options.LoadPath {
		loadPath[i] = rt.NewString(path)
	}
	rt.Heap.SetGlobalVariableString("$LOAD_PATH", rt.NewArray(loadPath))

	argv := make([]object.EmeraldValue, len(options.Args))
	for i, arg := range options.Args {
		argv[i] = rt.NewString(arg)
	}
	rt.Heap.SetGlobalVariableString("$*", rt.NewArray(argv))
	setConst(rt.MainObject, "ARGV", rt.NewArray(argv))

	rt.EvalBlock = func(block object.EmeraldValue, kwargs map[string]object.EmeraldValue, args ...object.EmeraldValue) object.EmeraldValue {
		return vm.withExecutionContextForBlock(block, func() object.EmeraldValue {
			return vm.rawEvalBlock(block, rt.NULL, false, kwargs, args...)
		})
	}
	rt.Send = vm.Send

	return vm
}

// RunIncremental appends new instructions to the current frame and continues execution.
// exceptionTable covers all instructions so far, the new ones included.
// It is intended for use in a REPL.
func (vm *VM) RunIncremental(
	instructions bytecode.Instructions,
	debugTokens map[int]lexer.Token,
	exceptionTable []bytecode.ExceptionTableEntry,
	numLocals int,
) {
	fiber := vm.currentFiber()

	if fiber.framesIndex == 0 {
		// No frames, create a main frame.
		// This can happen if the previous execution ended in an exception.
		bc := bytecode.Bytecode{
			Instructions:   instructions,
			DebugTokens:    debugTokens,
			ExceptionTable: exceptionTable,
		}
		mainBlock := &object.ClosedBlock{Block: &object.Block{Bytecode: bc, NumLocals: numLocals, Name: "<main>"}}
		fiber.pushFrame(NewFrame(mainBlock, 0))
	} else {
		// We always want to append to the main frame in the REPL
		frame := fiber.frames[0]
		startIp := len(frame.block.Instructions)
		frame.block.Instructions = append(frame.block.Instructions, instructions...)
		frame.block.ExceptionTable = exceptionTable

		for pos, token := range debugTokens {
			frame.block.DebugTokens[startIp+pos] = token
		}

		if numLocals > frame.block.NumLocals {
			frame.block.NumLocals = numLocals
		}

		frame.ip = startIp - 1
	}

	vm.Run()
}

func (vm *VM) Run() {
	_ = vm.RunContext(context.Background())
}

// RunContext executes bytecode until completion or context cancellation.
func (vm *VM) RunContext(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	vm.executionContext = ctx
	vm.executionError = nil
	vm.ctx.ExecutionContext = ctx

	vm.runMain()

	return vm.executionError
}

// runMain runs the main frame. A `return` in a block literal at the top level ends the script, like Ruby.
func (vm *VM) runMain() {
	fiber := vm.currentFiber()
	if fiber.framesIndex == 0 {
		return
	}

	main := fiber.frames[0]
	main.home = &object.Invocation{Running: true}
	ctx := vm.ctx

	defer func() {
		main.home.Running = false

		if r := recover(); r != nil {
			signal, ok := r.(returnSignal)
			if !ok || signal.home != main.home {
				panic(r)
			}

			vm.ctx = ctx

			// Leave the main frame at its last instruction, so a REPL can append more
			fiber.framesIndex = 1
			fiber.sp = main.block.NumLocals
			main.ip = len(main.Instructions()) - 1

			// The returned value is the result of the evaluation
			fiber.push(signal.value)
			fiber.pop()
		}
	}()

	vm.runWhile(func() bool {
		return true
	})
}

func (vm *VM) checkContext() bool {
	if vm.executionError != nil {
		return false
	}

	if err := vm.ctx.ExecutionError(); err != nil {
		vm.executionError = err
		return false
	}

	return true
}

func (vm *VM) runWhile(condition func() bool) {
	level := &runLevel{frameIndex: vm.currentFiber().framesIndex}
	vm.runLevels = append(vm.runLevels, level)
	defer func() {
		vm.runLevels = vm.runLevels[:len(vm.runLevels)-1]
	}()

	for !vm.runInstructions(level, condition) {
	}
}

// runInstructions returns false when a rescue in one of level's frames interrupted it, and execution resumes at the handler
func (vm *VM) runInstructions(level *runLevel, condition func() bool) (done bool) {
	var (
		ip  int
		ins bytecode.Instructions
		op  bytecode.Opcode
		ctx *object.Context
	)

	defer func() {
		if r := recover(); r != nil {
			signal, ok := r.(rescueSignal)
			if !ok || signal.level != level {
				panic(r)
			}

			// The panicker already moved frames and sp to the handler, the unwound Go stack did not restore ctx
			vm.ctx = ctx
			if signal.ctx != nil {
				vm.ctx = signal.ctx
			}
			done = false
		}
	}()

	for vm.checkContext() && condition() && vm.currentFiber().framesIndex > 0 {
		frame := vm.currentFiber().currentFrame()
		if frame.ip >= len(frame.Instructions())-1 {
			break
		}

		vm.currentFiber().currentFrame().ip++

		ip, ins, op = vm.fetch()

		ctx = vm.ctx
		vm.execute(ip, ins, op)
	}

	return true
}

func (vm *VM) fetch() (int, bytecode.Instructions, bytecode.Opcode) {
	ip := vm.currentFiber().currentFrame().ip
	ins := vm.currentFiber().currentFrame().Instructions()
	return ip, ins, bytecode.Opcode(ins[ip])
}

func (vm *VM) execute(ip int, ins bytecode.Instructions, op bytecode.Opcode) {
	switch op {
	case bytecode.OpPop:
		vm.pop()
	case bytecode.OpDupN:
		count := int(vm.readUint16(ins, ip))
		start := vm.currentFiber().sp - count
		for i := 0; i < count; i++ {
			vm.push(vm.stack()[start+i])
		}
	case bytecode.OpDropN:
		count := int(vm.readUint16(ins, ip))
		value := vm.pop()
		vm.currentFiber().sp -= count
		vm.push(value)
	case bytecode.OpSwap:
		stack := vm.stack()
		top := vm.currentFiber().sp - 1
		stack[top], stack[top-1] = stack[top-1], stack[top]
	case bytecode.OpSelf:
		vm.push(vm.ctx.Self)
	case bytecode.OpBlock:
		vm.executeOpBlock()
	case bytecode.OpTrue:
		vm.push(vm.rt.TRUE)
	case bytecode.OpFalse:
		vm.push(vm.rt.FALSE)
	case bytecode.OpNull:
		vm.push(vm.rt.NULL)
	case bytecode.OpStringJoin:
		vm.executeOpStringJoin(ins, ip)
	case bytecode.OpYield:
		vm.executeOpYield(ins, ip)
	case bytecode.OpPushConstant:
		constIndex := vm.readUint16(ins, ip)

		vm.push(vm.rt.Heap.GetConstant(constIndex))
	case bytecode.OpAdd:
		vm.evalInfixOperator("+")
	case bytecode.OpSub:
		vm.evalInfixOperator("-")
	case bytecode.OpDiv:
		vm.evalInfixOperator("/")
	case bytecode.OpMul:
		vm.evalInfixOperator("*")
	case bytecode.OpMatch:
		vm.evalInfixOperator("=~")
	case bytecode.OpSpaceship:
		vm.evalInfixOperator("<=>")
	case bytecode.OpLessThan:
		vm.evalInfixOperator("<")
	case bytecode.OpLessThanOrEq:
		vm.evalInfixOperator("<=")
	case bytecode.OpGreaterThan:
		vm.evalInfixOperator(">")
	case bytecode.OpGreaterThanOrEq:
		vm.evalInfixOperator(">=")
	case bytecode.OpEqual:
		vm.evalInfixOperator("==")
	case bytecode.OpCaseEqual:
		vm.evalInfixOperator("===")
	case bytecode.OpNotEqual:
		vm.evalInfixOperator("!=")
	case bytecode.OpBinShiftLeft:
		vm.evalInfixOperator("<<")
	case bytecode.OpJump:
		pos := int(bytecode.ReadUint16(ins[ip+1:]))
		vm.currentFiber().currentFrame().ip = pos - 1
	case bytecode.OpJumpNotTruthy:
		vm.conditionalJump(!vm.rt.IsTruthy(vm.StackTop()), ins, ip)
	case bytecode.OpJumpTruthy:
		vm.conditionalJump(vm.rt.IsTruthy(vm.StackTop()), ins, ip)
	case bytecode.OpCheckCaseEqual:
		vm.executeOpCheckCaseEqual(ins, ip)
	case bytecode.OpGetGlobal:
		globalIndex := vm.readUint16(ins, ip)
		value := vm.rt.Heap.GetGlobalVariable(globalIndex)
		if value.IsNil() {
			value = vm.rt.NULL
		}
		vm.push(value)
	case bytecode.OpSetGlobal:
		globalIndex := vm.readUint16(ins, ip)
		vm.rt.Heap.SetGlobalVariable(globalIndex, vm.StackTop())
	case bytecode.OpGetLocal:
		localIndex := vm.readUint8(ins, ip)
		frame := vm.currentFiber().currentFrame()
		if cell := frame.locals[int(localIndex)]; cell != nil {
			vm.push(*cell)
		} else {
			vm.push(vm.stack()[frame.basePointer+int(localIndex)])
		}
	case bytecode.OpSetLocal:
		localIndex := bytecode.ReadUint8(ins[ip+1:])
		vm.currentFiber().currentFrame().ip += 1
		frame := vm.currentFiber().currentFrame()
		if cell := frame.locals[int(localIndex)]; cell != nil {
			*cell = vm.StackTop()
		} else {
			vm.stack()[frame.basePointer+int(localIndex)] = vm.StackTop()
		}
	case bytecode.OpArgGiven:
		localIndex := vm.readUint8(ins, ip)
		frame := vm.currentFiber().currentFrame()
		if int(localIndex) < len(frame.argGiven) && frame.argGiven[localIndex] {
			vm.push(vm.rt.TRUE)
		} else {
			vm.push(vm.rt.FALSE)
		}
	case bytecode.OpGetFree:
		freeIndex := bytecode.ReadUint8(ins[ip+1:])
		vm.currentFiber().currentFrame().ip += 1

		vm.push(*vm.currentFiber().currentFrame().block.FreeVariable(int(freeIndex)))
	case bytecode.OpSetFree:
		freeIndex := vm.readUint8(ins, ip)
		*vm.currentFiber().currentFrame().block.FreeVariable(int(freeIndex)) = vm.StackTop()
	case bytecode.OpInstanceVarGet:
		constIndex := vm.readUint16(ins, ip)

		name := vm.rt.Heap.GetConstant(constIndex)
		target := vm.ctx.Self

		val := target.InstanceVariableGet(name.Heap.(*core.SymbolInstance).Value, target, target)

		if val.IsNil() {
			val = vm.rt.NULL
		}

		vm.push(val)
	case bytecode.OpConstantGet:
		vm.executeOpConstantGet(ins, ip)
	case bytecode.OpConstantSet:
		vm.executeOpConstantSet(ins, ip)
	case bytecode.OpScopedConstantGet:
		vm.executeOpScopedConstantGet(ins, ip)
	case bytecode.OpInstanceVarSet:
		constIndex := bytecode.ReadUint16(ins[ip+1:])
		vm.currentFiber().currentFrame().ip += 2

		name := vm.rt.Heap.GetConstant(constIndex)
		val := vm.StackTop()
		target := vm.ctx.Self

		target.InstanceVariableSet(name.Heap.(*core.SymbolInstance).Value, val)
	case bytecode.OpArray:
		numElements := int(bytecode.ReadUint16(ins[ip+1:]))
		vm.currentFiber().currentFrame().ip += 2

		array := vm.buildArray(vm.currentFiber().sp-numElements, vm.currentFiber().sp)
		vm.currentFiber().sp = vm.currentFiber().sp - numElements

		vm.push(array)
	case bytecode.OpHash:
		numElements := int(bytecode.ReadUint16(ins[ip+1:]))
		vm.currentFiber().currentFrame().ip += 2

		startIndex := vm.currentFiber().sp - numElements

		hash := vm.buildHash(startIndex, vm.currentFiber().sp)
		vm.currentFiber().sp = startIndex

		vm.push(hash)
	case bytecode.OpBang:
		vm.executeBangOperator()
	case bytecode.OpMinus:
		vm.executeOpMinus()
	case bytecode.OpReturn:
		vm.executeOpReturn()
	case bytecode.OpReturnValue:
		vm.executeOpReturnValue()
	case bytecode.OpBreak:
		vm.executeOpBreak()
	case bytecode.OpReturnFromBlock:
		vm.executeOpReturnFromBlock()
	case bytecode.OpRescuedError:
		frame := vm.currentFiber().currentFrame()
		vm.push(frame.rescuedError)
		frame.rescuedError = object.EmeraldValue{}
	case bytecode.OpEnsureEnd:
		vm.executeOpEnsureEnd(int(bytecode.ReadUint16(ins[ip+1:])))
	case bytecode.OpEnterBegin:
		vm.executeOpEnterBegin(ip)
	case bytecode.OpJumpAfterEnsure:
		vm.executeOpJumpAfterEnsure(int(bytecode.ReadUint16(ins[ip+1:])))
	case bytecode.OpDefineMethod:
		block := vm.pop().Heap.(*object.Block)
		name := vm.stack()[vm.currentFiber().sp-1].Heap.(*core.SymbolInstance)

		vm.ctx.Self.DefinedMethodSet()[name.Value] = object.NewClosedBlock(nil, block, nil, vm.ctx.File, vm.ctx.DefaultMethodVisibility)
	case bytecode.OpSend, bytecode.OpSendAssign:
		nameIndex := vm.readUint16(ins, ip)
		numArgs := vm.readUint8(ins, ip+2)
		hasKwargs := vm.readUint8(ins, ip+3)
		name := vm.rt.Heap.GetConstant(nameIndex).Heap.(*core.SymbolInstance).Value
		assigned := vm.StackTop()
		if op == bytecode.OpSendAssign && hasKwargs == 1 {
			assigned = vm.stack()[vm.currentFiber().sp-2]
		}
		completed := vm.callMethod(name, int(numArgs), hasKwargs == 1)
		if op == bytecode.OpSendAssign && completed {
			vm.stack()[vm.currentFiber().sp-1] = assigned
		}
	case bytecode.OpOpenClass:
		// Fetch the symbol name from the heap
		nameIndex := vm.readUint16(ins, ip)
		name := vm.rt.Heap.GetConstant(nameIndex).Heap.(*core.SymbolInstance).Value

		// Parent class is top off stack
		parent := vm.pop()

		// Check if the class is already defined
		class, err := getConst(vm.ctx.Self, name, vm.rt)
		if err != nil {
			// If not create a new class object
			class = vm.rt.DefineNestedClass(vm.ctx.Self, name, parent)
		}

		// Create and set a new Context with this class as Self
		vm.ctx = vm.newEnclosedContext(vm.ctx.File, class, vm.ctx.Block)
	case bytecode.OpOpenModule:
		outerCtx := vm.ctx
		nameIndex := vm.readUint16(ins, ip)
		name := vm.rt.Heap.GetConstant(nameIndex).Heap.(*core.SymbolInstance).Value

		module, err := getConst(vm.ctx.Self, name, vm.rt)
		if err != nil {
			module = vm.rt.DefineNestedModule(vm.ctx.Self, name)
		}

		vm.ctx = vm.newEnclosedContext(outerCtx.File, module, outerCtx.Block)
	case bytecode.OpUnwrapContext:
		to := vm.ctx.Outer

		vm.ctx = to
	case bytecode.OpCloseBlock:
		constIndex := bytecode.ReadUint16(ins[ip+1:])
		numFreeVars := bytecode.ReadUint8(ins[ip+3:])
		vm.currentFiber().currentFrame().ip += 3

		vm.closeBlock(int(constIndex), int(numFreeVars))
	case bytecode.OpStaticTrue:
		receiver := vm.pop()
		vm.ctx = vm.newEnclosedContext(vm.ctx.File, receiver.SingletonClass(), vm.ctx.Block)
	case bytecode.OpStaticFalse:
		vm.ctx = vm.ctx.Outer
	default:
		def, err := bytecode.Lookup(byte(op))
		if err != nil {
			panic(err)
		}

		panic(fmt.Errorf("opcode not implemented %s", def.Name))
	}
}

func (vm *VM) closeBlock(constIndex, numFreeVars int) {
	constant := vm.rt.Heap.GetConstant(uint16(constIndex))
	block := constant.Heap.(*object.Block)

	free := make([]*object.EmeraldValue, numFreeVars)
	frame := vm.currentFiber().currentFrame()
	for i, binding := range block.FreeBindings {
		if binding.Local {
			if frame.locals == nil {
				frame.locals = make(map[int]*object.EmeraldValue)
			}
			if frame.locals[binding.Index] == nil {
				value := vm.stack()[frame.basePointer+binding.Index]
				frame.locals[binding.Index] = &value
			}
			free[i] = frame.locals[binding.Index]
		} else {
			free[i] = frame.block.FreeVariable(binding.Index)
		}
	}

	closed := object.NewClosedBlockWithCells(vm.ctx, block, free, "", object.PUBLIC)
	if block.HasNonLocalReturn {
		closed.Home = frame.homeInvocation()
	}

	vm.push(object.NewHeapObject(closed))
}

func (vm *VM) callMethod(name string, numArgs int, hasKwargs bool) bool {
	caller := vm.currentFiber().currentFrame()
	resumeIP := caller.ip
	var (
		kwargsHash   *core.HashInstance
		kwargsMap    map[string]object.EmeraldValue
		basePointer  int
		argsEndIndex int
	)

	if hasKwargs {
		var ok bool
		kwargsHash, ok = vm.currentFiber().pop().Heap.(*core.HashInstance)
		if !ok {
			debug.FatalBugF("Keyword arguments instance was not a hash? got %s", vm.currentFiber().StackTop().Inspect())
		}
		basePointer = vm.currentFiber().sp - (numArgs - kwargsHash.Values.Len())
	} else {
		basePointer = vm.currentFiber().sp - numArgs
	}

	receiver := vm.stack()[basePointer-2]
	block := vm.stack()[basePointer-1]

	method, err := vm.extractMethod(receiver, name)
	if err != nil {
		return false
	}

	// Handy for debugging, but makes the VM quite slow when calling DebugF in a hot path
	// debug.DebugF("Calling method %s#%s %d %s", receiver.Inspect(), name.Value, numArgs)

	call := func() {
		switch m := method.Heap.(type) {
		case *object.ClosedBlock:
			kwargsMap = map[string]object.EmeraldValue{}
			if hasKwargs {
				kwargsHash.Each(func(key, value object.EmeraldValue) {
					kwargsMap[key.Inspect()] = value
				})
			}

			var argGiven []bool
			if m.EnforceArity {
				if _, err := vm.rt.EnforceArity(vm.stack()[basePointer:vm.currentFiber().sp], kwargsMap, m.MinArgs, m.NumArgs, m.Kwargs...); err != nil {
					return
				}

				argGiven = vm.bindPositionalArgs(m, basePointer, vm.currentFiber().sp-basePointer)
				vm.currentFiber().sp = basePointer + m.NumArgs
			}

			if hasKwargs {
				sortedKwargsHashVal := vm.rt.NewHash()
				sortedKwargsHash := sortedKwargsHashVal.Heap.(*core.HashInstance)

				// Sort kwargs first, so they match the definition order, this allows local variable references to resolve correctly
				for _, kwargStringKey := range m.Kwargs {
					symbolKey := vm.rt.NewSymbol(kwargStringKey)

					sortedKwargsHash.Set(symbolKey, kwargsHash.Get(symbolKey))
				}

				vm.pushKwargsToStack(sortedKwargsHash)
			}

			frame := NewFrame(m, basePointer)
			frame.argGiven = argGiven
			vm.currentFiber().pushFrame(frame)
			vm.initLocals(frame.basePointer, m.NumLocals)
			originalFrameIndex := vm.currentFiber().framesIndex

			if m.File != "" {
				vm.ctx.File = m.File
			}

			inMethod := func() bool {
				return vm.currentFiber().framesIndex >= originalFrameIndex
			}

			if m.HasNonLocalReturn {
				vm.runAsHome(frame, inMethod)
			} else {
				vm.runWhile(inMethod)
			}
		case *object.WrappedBuiltInMethod:
			if hasKwargs {
				kwargsMap, argsEndIndex = vm.pushKwargsToStack(kwargsHash)
			} else {
				argsEndIndex = vm.currentFiber().sp
			}

			result := vm.evalBuiltIn(m, block, vm.stack()[basePointer:argsEndIndex], kwargsMap)
			if vm.executionError == nil && !vm.ExceptionIsRaised() {
				vm.currentFiber().sp = basePointer - 2
				vm.push(result)
			}
		}
	}

	if closedBlock, ok := block.Heap.(*object.ClosedBlock); ok {
		vm.callWithBreakTarget(closedBlock, basePointer-2, func() { vm.withExecutionContext(receiver, block, call) })
	} else {
		vm.withExecutionContext(receiver, block, call)
	}

	// A rescue may clear $! while redirecting execution to another instruction/frame.
	return vm.executionError == nil && !vm.ExceptionIsRaised() &&
		vm.currentFiber().framesIndex > 0 && vm.currentFiber().currentFrame() == caller && caller.ip == resumeIP
}

// initLocals sets the local variable slots after the arguments to nil and moves sp past all locals
func (vm *VM) initLocals(basePointer, numLocals int) {
	fiber := vm.currentFiber()
	for fiber.sp < basePointer+numLocals {
		fiber.push(vm.rt.NULL)
	}

	fiber.sp = basePointer + numLocals
}

func (vm *VM) extractMethod(self object.EmeraldValue, name string) (object.EmeraldValue, object.EmeraldError) {
	method, visibility, isDefinedOnReceiver, err := self.Class().Heap.ExtractMethod(name, self.Class(), self)
	if err != nil {
		return object.EmeraldValue{}, raiseUndefinedNoMethodError(name, self, vm.rt)
	}

	if ok := vm.ctx.ValidateMethodVisibility(self, visibility, isDefinedOnReceiver); !ok {
		return object.EmeraldValue{}, raiseNotVisibleNoMethodError(name, self, vm.rt)
	}

	return method, nil
}

func raiseUndefinedNoMethodError(name string, receiver object.EmeraldValue, rt *core.Runtime) object.EmeraldError {
	return rt.Raise(rt.NewNoMethodError(
		fmt.Sprintf("undefined method '%s' for %s:%s", name, receiver.Inspect(), object.RealClass(receiver).Heap.(*object.Class).Name),
	))
}

func raiseNotVisibleNoMethodError(name string, receiver object.EmeraldValue, rt *core.Runtime) object.EmeraldError {
	var receiverPart string
	receiverClassName := object.RealClass(receiver).Heap.(*object.Class).Name
	if receiverClassName == rt.Class.Heap.(*object.Class).Name {
		receiverPart = fmt.Sprintf("%s:%s", receiver.Inspect(), receiverClassName)
	} else {
		receiverPart = receiverClassName
	}

	return rt.Raise(rt.NewNoMethodError(
		fmt.Sprintf("private method `%s' called for %s", name, receiverPart),
	))
}

func (vm *VM) pushKwargsToStack(kwargsHash *core.HashInstance) (map[string]object.EmeraldValue, int) {
	kwargsMap := map[string]object.EmeraldValue{}

	kwargsHash.Each(func(key object.EmeraldValue, value object.EmeraldValue) {
		vm.push(value)
		kwargsMap[key.Inspect()] = value
	})

	argsEndIndex := vm.currentFiber().sp - kwargsHash.Values.Len()

	return kwargsMap, argsEndIndex
}

func (vm *VM) evalInfixOperator(op string) {
	right := vm.pop()
	left := vm.StackTop()

	result := vm.Send(left, op, vm.rt.NULL, nil, right)

	if !vm.ExceptionIsRaised() {
		vm.stack()[vm.currentFiber().sp-1] = result
	}
}

func (vm *VM) Context() *object.Context {
	return vm.ctx
}

func (vm *VM) withExecutionContext(self object.EmeraldValue, block object.EmeraldValue, cb func()) {
	oldCtx := vm.ctx

	vm.ctx = vm.newEnclosedContext(oldCtx.File, self, block)

	cb()

	oldCtx.DefaultMethodVisibility = vm.ctx.DefaultMethodVisibility

	vm.ctx = oldCtx
}

// StackTop fetches the object at the top of the stack
func (vm *VM) StackTop() object.EmeraldValue {
	return vm.currentFiber().StackTop()
}

func (vm *VM) LastPoppedStackElem() object.EmeraldValue {
	return vm.stack()[vm.currentFiber().sp]
}

// push an obj on to the stack
func (vm *VM) push(obj object.EmeraldValue) {
	vm.currentFiber().push(obj)
}

// pop an obj from the top of the stack
func (vm *VM) pop() object.EmeraldValue {
	return vm.currentFiber().pop()
}

func (vm *VM) buildArray(startIndex, endIndex int) object.EmeraldValue {
	elements := make([]object.EmeraldValue, endIndex-startIndex)

	for i := startIndex; i < endIndex; i++ {
		elements[i-startIndex] = vm.stack()[i]
	}

	return vm.rt.NewArray(elements)
}

func (vm *VM) buildHash(startIndex, endIndex int) object.EmeraldValue {
	hashVal := vm.rt.NewHash()
	hash := hashVal.Heap.(*core.HashInstance)

	for i := startIndex; i < endIndex; i += 2 {
		hash.Set(vm.stack()[i], vm.stack()[i+1])
	}

	return hashVal
}

func (vm *VM) conditionalJump(condition bool, ins bytecode.Instructions, ip int) {
	vm.currentFiber().currentFrame().ip += 2

	if condition {
		newPosition := int(bytecode.ReadUint16(ins[ip+1:]))
		vm.currentFiber().currentFrame().ip = newPosition - 1
		vm.currentFiber().sp--
	}
}

func (vm *VM) readUint8(ins bytecode.Instructions, ip int) uint8 {
	val := bytecode.ReadUint8(ins[ip+1:])
	vm.currentFiber().currentFrame().ip += 1
	return val
}

func (vm *VM) readUint16(ins bytecode.Instructions, ip int) uint16 {
	val := bytecode.ReadUint16(ins[ip+1:])
	vm.currentFiber().currentFrame().ip += 2
	return val
}
