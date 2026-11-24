package ast

import (
	"emerald/parser/lexer"
	"strings"
)

// BeginExpression is a `begin ... end` block with its rescue and ensure clauses
type BeginExpression struct {
	Token        lexer.Token // The 'begin' token
	Body         *BlockStatement
	RescueBlocks []*RescueBlock
	EnsureBlock  *EnsureBlock
}

func (be *BeginExpression) expressionNode()      {}
func (be *BeginExpression) TokenLiteral() string { return be.Token.Literal }
func (be *BeginExpression) String(indents ...int) string {
	var out strings.Builder

	indent := indents[0]

	indented(&out, indent, "begin\n")
	out.WriteString(be.Body.String(indent + 1))

	for _, block := range be.RescueBlocks {
		out.WriteString(block.String(indent))
	}

	if be.EnsureBlock != nil {
		out.WriteString(be.EnsureBlock.String(indent))
	}

	indented(&out, indent, "end")

	return out.String()
}
