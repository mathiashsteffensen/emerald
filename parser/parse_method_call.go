package parser

import (
	"emerald/parser/ast"
	"emerald/parser/lexer"
)

func (p *Parser) parseMethodCall(left ast.Expression) ast.Expression {
	node := &ast.MethodCall{
		Token: p.curToken,
		Left:  left,
		CallExpression: ast.CallExpression{
			Method: ast.IdentifierExpression{Value: p.peekToken.Literal, Token: p.peekToken},
		},
	}

	p.nextToken()

	if p.peekTokenIs(lexer.ASSIGN) {
		return node
	}

	node.Arguments, node.KeywordArguments = p.parseCallArguments()
	node.Block = p.parseBlockLiteral()

	return node
}

func (p *Parser) parseCallArguments() ([]ast.Expression, []*ast.HashLiteralElement) {
	var (
		args   []ast.Expression
		kwargs []*ast.HashLiteralElement
	)

	if p.peekTokenIs(lexer.LPAREN) {
		p.nextToken()
		args, kwargs = p.parseMethodArgsWithParentheses()
	} else {
		args, kwargs = p.parseMethodArgsWithoutParentheses()
	}

	return args, kwargs
}

// Tokens that signify the end of a method call without parentheses
var endOfMethodArgsWithoutParenthesesTokens = []lexer.TokenType{
	lexer.EOF,
	lexer.NEWLINE,
	lexer.SEMICOLON,
	lexer.DO,              // When passed a block
	lexer.LBRACE,          // When passed a block
	lexer.RBRACE,          // When last expression in a single line block
	lexer.RBRACKET,        // When last item in array
	lexer.RPAREN,          // When part of a grouped expression
	lexer.COMMA,           // When part of a list i.e. [condition, 2] does not have arguments
	lexer.ASSIGN,          // When an assignment
	lexer.BOOL_OR_ASSIGN,  // When an assignment
	lexer.BOOL_AND_ASSIGN, // When an assignment
	lexer.ARROW,           // When a hash key
	lexer.BIT_OR,          // When last block argument
	lexer.COLON,           // When in a ternary
	lexer.END,             // When last expression in a single line do block
	lexer.THEN,            // When the condition of an if, unless or when
	lexer.ELSE,            // When last expression before an else on the same line
	lexer.ELSIF,           // When last expression before an elsif on the same line
	lexer.WHEN,            // When last expression before a when on the same line
}

func (p *Parser) peekTokenDoesntSignifyCallArguments() bool {
	if p.peekTokenIsSpacedLeftBracket() {
		return false
	}

	return p.peekPrecedence() != LOWEST || p.peekTokenIsMultiple(endOfMethodArgsWithoutParenthesesTokens...)
}

// peekTokenIsSpacedLeftBracket is true for the `[` in `puts [1]`, not in `puts[1]`.
func (p *Parser) peekTokenIsSpacedLeftBracket() bool {
	return p.peekTokenIs(lexer.LBRACKET) && p.peekToken.SpaceBefore
}

func (p *Parser) parseMethodArgsWithParentheses() ([]ast.Expression, []*ast.HashLiteralElement) {
	if p.peekTokenIs(lexer.RPAREN) {
		p.nextToken()
		return []ast.Expression{}, []*ast.HashLiteralElement{}
	}

	defer p.allowDoBlocks()()

	p.nextToken()

	args, kwargs := p.parseArgumentList()

	if !p.expectPeek(lexer.RPAREN) {
		return nil, nil
	}

	return args, kwargs
}

func (p *Parser) parseMethodArgsWithoutParentheses() ([]ast.Expression, []*ast.HashLiteralElement) {
	if p.peekTokenDoesntSignifyCallArguments() {
		return []ast.Expression{}, []*ast.HashLiteralElement{}
	}

	p.nextToken()

	return p.parseArgumentList()
}

// parseArgumentList parses call arguments. An argument ends before a statement
// modifier, so the `if` in `raise "x" if cond` applies to the whole call.
func (p *Parser) parseArgumentList() ([]ast.Expression, []*ast.HashLiteralElement) {
	startedKeywordArgs := false
	args := []ast.Expression{}
	keywordArgs := []*ast.HashLiteralElement{}

	for {
		p.nextIfCurNewline()

		if startedKeywordArgs || p.peekTokenIsMultiple(lexer.COLON, lexer.ARROW) {
			if element := p.parseHashLiteralElement(); element != nil {
				keywordArgs = append(keywordArgs, element)
			}
			startedKeywordArgs = true
		} else {
			args = append(args, p.parseExpression(MODIFIER))
		}

		if !p.peekTokenIs(lexer.COMMA) {
			return args, keywordArgs
		}

		p.nextToken()
		p.nextToken()
	}
}
