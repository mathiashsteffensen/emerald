package parser

import (
	"emerald/parser/ast"
)

func (p *Parser) parseBeginExpression() ast.Expression {
	begin := &ast.BeginExpression{Token: p.curToken}

	begin.Body, begin.RescueBlocks, begin.EnsureBlock = p.parseBlockBody()

	return begin
}
