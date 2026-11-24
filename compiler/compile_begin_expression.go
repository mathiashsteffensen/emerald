package compiler

import (
	"emerald/bytecode"
	"emerald/parser/ast"
	"emerald/parser/lexer"
)

// compileBeginExpression compiles a begin block in place. It leaves the value of the body, or of the rescue
// clause that handled an error, on the stack:
//
//	OpEnterBegin
//	body
//	OpJump afterRescues
//	rescue clauses, each ending in OpJump afterRescues
//	ensure clause, for a normal end                      <- afterRescues
//	OpJump end
//	ensure clause, for a return, raise, break or next
//	OpEnsureEnd
//	                                                     <- end
func (c *Compiler) compileBeginExpression(node *ast.BeginExpression) {
	if len(node.RescueBlocks) == 0 && node.EnsureBlock == nil {
		c.compileBlockValue(node.Body.Statements, node.Token)
		return
	}

	startIP := c.emit(bytecode.OpEnterBegin, node.Token)

	if node.EnsureBlock != nil {
		c.scopes[c.scopeIndex].openEnsures++
	}

	c.compileBlockValue(node.Body.Statements, node.Token)
	bodyEndIP := len(c.currentInstructions()) - 1

	jumpsAfterRescues := []int{}

	for _, rescueBlock := range node.RescueBlocks {
		jumpsAfterRescues = append(jumpsAfterRescues, c.emit(bytecode.OpJump, rescueBlock.Token, 9999))

		c.addExceptionTableEntry(bytecode.ExceptionTableEntry{
			StartIP:            startIP,
			EndIP:              bodyEndIP,
			HandlerIP:          len(c.currentInstructions()),
			CaughtErrorClasses: caughtErrorClasses(rescueBlock),
			Begin:              true,
		})

		c.compileRescuedErrorVariable(rescueBlock)
		c.compileBlockValue(rescueBlock.Body.Statements, rescueBlock.Token)
	}

	afterRescues := len(c.currentInstructions())
	for _, pos := range jumpsAfterRescues {
		c.changeOperand(pos, afterRescues)
	}

	if node.EnsureBlock == nil {
		return
	}

	c.scopes[c.scopeIndex].openEnsures--

	// A normal end runs the clause in place. Its statements pop their values, so the block's value stays on the stack.
	c.Compile(node.EnsureBlock.Body)
	jumpToEnd := c.emit(bytecode.OpJump, node.EnsureBlock.Token, 9999)

	// Every other way out runs this copy, which the VM enters and OpEnsureEnd leaves
	entry := c.compileEnsureBlock(node.EnsureBlock, startIP)
	entry.EndIP = afterRescues - 1
	entry.Begin = true
	c.addExceptionTableEntry(entry)

	c.changeOperand(jumpToEnd, len(c.currentInstructions()))
}

// compileBlockValue compiles statements so that the value of the last one stays on the stack
func (c *Compiler) compileBlockValue(statements []ast.Statement, debugToken lexer.Token) {
	c.compileStatementsWithReturnValue(statements, debugToken)

	if c.lastInstructionIs(bytecode.OpPop) {
		c.removeLastPop()
	}
}

// compileRescuedErrorVariable assigns the rescued error to the variable of `rescue => variable`
func (c *Compiler) compileRescuedErrorVariable(rescueBlock *ast.RescueBlock) {
	if rescueBlock.ErrorVarName == nil {
		return
	}

	c.emit(bytecode.OpRescuedError, rescueBlock.Token)
	c.compileAssignmentTarget(&ast.AssignmentExpression{Token: rescueBlock.Token, Name: rescueBlock.ErrorVarName})
	c.emit(bytecode.OpPop, rescueBlock.Token)
}

func caughtErrorClasses(rescueBlock *ast.RescueBlock) []string {
	var errorClasses []string

	for _, errorClass := range rescueBlock.CaughtErrorClasses {
		errorClasses = append(errorClasses, errorClass.String(0))
	}

	return errorClasses
}

// loopJump is the jump of a `break` or `next` in l. When it leaves a begin block that has an ensure clause,
// the clause must run before the jump.
func (c *Compiler) loopJump(l loop) bytecode.Opcode {
	if c.currentScope().openEnsures > l.openEnsures {
		return bytecode.OpJumpAfterEnsure
	}

	return bytecode.OpJump
}
