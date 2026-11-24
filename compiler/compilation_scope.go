package compiler

import bytecode2 "emerald/bytecode"

type CompilationScope struct {
	bytecode            bytecode2.Bytecode
	lastInstruction     EmittedInstruction
	previousInstruction EmittedInstruction
	block               bool   // a non-method block, where `next` returns from the block
	name                string // backtrace label of the method or block being compiled
	loops               []loop // enclosing while and until loops, innermost last
	// nonLocalReturn is set when this scope, or a block literal in it, has a `return` that leaves the home method
	nonLocalReturn bool
	// openEnsures counts the enclosing begin blocks with an ensure clause that code being compiled can still leave
	openEnsures int
}

// loop is a while or until loop being compiled
type loop struct {
	conditionPosition int   // where `next` jumps to
	breakJumps        []int // `break` jumps to patch to the end of the loop
	openEnsures       int   // the scope's openEnsures where the loop starts
}
