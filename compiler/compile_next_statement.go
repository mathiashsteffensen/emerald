package compiler

import (
	"emerald/bytecode"
	"emerald/parser/ast"
)

func (c *Compiler) compileNextStatement(node *ast.NextStatement) {
	scope := c.currentScope()

	// Inside a while or until loop, `next` skips to the condition. Its value is discarded.
	if len(scope.loops) > 0 {
		c.Compile(node.Value)
		c.emit(bytecode.OpPop, node.Token)
		innermost := scope.loops[len(scope.loops)-1]
		c.emit(c.loopJump(innermost), node.Token, innermost.conditionPosition)
		return
	}

	// Inside a block, `next` returns its value from the block
	if !scope.block {
		c.abort("Invalid next")
		return
	}

	c.Compile(node.Value)
	c.emit(bytecode.OpReturnValue, node.Token)
}
