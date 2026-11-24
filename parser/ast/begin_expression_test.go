package ast_test

import (
	"emerald/parser/ast"
	"emerald/parser/lexer"
	"testing"
)

func TestBeginExpression(t *testing.T) {
	statement := func(name string) *ast.BlockStatement {
		return &ast.BlockStatement{Statements: []ast.Statement{
			&ast.ExpressionStatement{Expression: ast.IdentifierExpression{Value: name}},
		}}
	}

	expression := &ast.BeginExpression{
		Token: lexer.Token{Type: lexer.BEGIN, Literal: "begin"},
		Body:  statement("work"),
		RescueBlocks: []*ast.RescueBlock{
			{Token: lexer.Token{Type: lexer.RESCUE, Literal: "rescue"}, Body: statement("recover")},
		},
		EnsureBlock: &ast.EnsureBlock{Body: statement("clean")},
	}

	if expression.TokenLiteral() != "begin" {
		t.Errorf("wrong token literal, got=%q", expression.TokenLiteral())
	}

	expected := "begin\n\twork\nrescue\n\trecover\nensure\n\tclean\nend"
	if expression.String(0) != expected {
		t.Errorf("wrong string, want=%q got=%q", expected, expression.String(0))
	}
}
