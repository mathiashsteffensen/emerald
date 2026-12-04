package parser

import (
	"context"
	ast "emerald/parser/ast"
	"emerald/parser/lexer"
	"fmt"
	"strconv"
	"unicode/utf8"
)

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

type Parser struct {
	ctx    context.Context
	l      *lexer.Lexer
	err    error
	errors []string

	// reportedInvalidBytes holds the positions of invalid UTF-8 bytes that
	// already have an error, so that each byte is reported once.
	reportedInvalidBytes map[int]bool

	curToken       lexer.Token
	peekToken      lexer.Token
	prefixParseFns map[lexer.TokenType]prefixParseFn
	infixParseFns  map[lexer.TokenType]infixParseFn

	// doStartsLoopBody is set while parsing the collection of a for loop,
	// where `do` starts the loop body instead of passing a block.
	doStartsLoopBody bool

	// locals is the innermost scope of local variable names.
	locals *localScope
}

func (p *Parser) registerPrefix(tokenType lexer.TokenType, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}
func (p *Parser) registerInfix(tokenType lexer.TokenType, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

func New(l *lexer.Lexer) *Parser {
	return NewContext(context.Background(), l)
}

func NewContext(ctx context.Context, l *lexer.Lexer) *Parser {
	if ctx == nil {
		ctx = context.Background()
	}

	p := &Parser{
		ctx:    ctx,
		l:      l,
		errors: []string{},

		reportedInvalidBytes: map[int]bool{},

		locals: &localScope{names: map[string]bool{}},
	}

	p.l.RunContext(ctx)

	p.prefixParseFns = make(map[lexer.TokenType]prefixParseFn)
	p.registerPrefix(lexer.IDENT, p.parseIdentifierExpression)
	p.registerPrefix(lexer.INT, p.parseIntegerLiteral)
	p.registerPrefix(lexer.FLOAT, p.parseFloatLiteral)
	p.registerPrefix(lexer.BANG, p.parsePrefixExpression)
	p.registerPrefix(lexer.MINUS, p.parsePrefixExpression)
	p.registerPrefix(lexer.TRUE, p.parseBooleanExpression)
	p.registerPrefix(lexer.FALSE, p.parseBooleanExpression)
	p.registerPrefix(lexer.LPAREN, p.parseGroupedExpression)
	p.registerPrefix(lexer.IF, p.parseIfExpression)
	p.registerPrefix(lexer.UNLESS, p.parseUnlessExpression)
	p.registerPrefix(lexer.WHILE, p.parseWhileExpression)
	p.registerPrefix(lexer.UNTIL, p.parseWhileExpression)
	p.registerPrefix(lexer.FOR, p.parseForExpression)
	p.registerPrefix(lexer.STRING, p.parseStringLiteral)
	p.registerPrefix(lexer.LBRACE, p.parseHashLiteral)
	p.registerPrefix(lexer.LBRACKET, p.parseArrayLiteral)
	p.registerPrefix(lexer.NULL, p.parseNullExpression)
	p.registerPrefix(lexer.DEF, p.parseMethodLiteral)
	p.registerPrefix(lexer.CLASS, p.parseClassLiteral)
	p.registerPrefix(lexer.SYMBOL, p.parseSymbolLiteral)
	p.registerPrefix(lexer.INSTANCE_VAR, p.parseInstanceVariable)
	p.registerPrefix(lexer.GLOBAL_IDENT, p.parseGlobalVariable)
	p.registerPrefix(lexer.MODULE, p.parseModuleLiteral)
	p.registerPrefix(lexer.SELF, p.parseSelf)
	p.registerPrefix(lexer.REGEXP, p.parseRegexpLiteral)
	p.registerPrefix(lexer.YIELD, p.parseYield)
	p.registerPrefix(lexer.CASE, p.parseCaseExpression)
	p.registerPrefix(lexer.BEGIN, p.parseBeginExpression)

	p.infixParseFns = make(map[lexer.TokenType]infixParseFn)
	p.registerInfix(lexer.PLUS, p.parseInfixExpression)
	p.registerInfix(lexer.MINUS, p.parseInfixExpression)
	p.registerInfix(lexer.SLASH, p.parseInfixExpression)
	p.registerInfix(lexer.ASTERISK, p.parseInfixExpression)
	p.registerInfix(lexer.PERCENT, p.parseInfixExpression)
	p.registerInfix(lexer.POWER, p.parseRightAssociativeInfixExpression)
	p.registerInfix(lexer.ASSIGN, p.parseAssignmentExpression)
	p.registerInfix(lexer.PLUS_ASSIGN, p.parseInfixOperatorAssignment("+"))
	p.registerInfix(lexer.MINUS_ASSIGN, p.parseInfixOperatorAssignment("-"))
	p.registerInfix(lexer.SLASH_ASSIGN, p.parseInfixOperatorAssignment("/"))
	p.registerInfix(lexer.ASTERISK_ASSIGN, p.parseInfixOperatorAssignment("*"))
	p.registerInfix(lexer.PERCENT_ASSIGN, p.parseInfixOperatorAssignment("%"))
	p.registerInfix(lexer.POWER_ASSIGN, p.parseInfixOperatorAssignment("**"))
	p.registerInfix(lexer.BOOL_AND_ASSIGN, p.parseBoolAndAssign)
	p.registerInfix(lexer.BOOL_OR_ASSIGN, p.parseBoolOrAssign)
	p.registerInfix(lexer.MATCH, p.parseInfixExpression)
	p.registerInfix(lexer.SPACESHIP, p.parseInfixExpression)
	p.registerInfix(lexer.EQ, p.parseInfixExpression)
	p.registerInfix(lexer.CASE_EQ, p.parseInfixExpression)
	p.registerInfix(lexer.NOT_EQ, p.parseInfixExpression)
	p.registerInfix(lexer.LT, p.parseInfixExpression)
	p.registerInfix(lexer.GT, p.parseInfixExpression)
	p.registerInfix(lexer.LT_OR_EQ, p.parseInfixExpression)
	p.registerInfix(lexer.GT_OR_EQ, p.parseInfixExpression)
	p.registerInfix(lexer.BOOL_AND, p.parseInfixExpression)
	p.registerInfix(lexer.BOOL_OR, p.parseInfixExpression)
	p.registerInfix(lexer.LPAREN, p.parseCallExpression)
	p.registerInfix(lexer.DOT, p.parseMethodCall)
	p.registerInfix(lexer.LBRACKET, p.parseIndexAccessor)
	p.registerInfix(lexer.SCOPE, p.parseScopeAccessor)
	p.registerInfix(lexer.IF, p.parseIfModifier)
	p.registerInfix(lexer.UNLESS, p.parseUnlessModifier)
	p.registerInfix(lexer.WHILE, p.parseWhileModifier)
	p.registerInfix(lexer.UNTIL, p.parseWhileModifier)
	p.registerInfix(lexer.QUESTION, p.parseTernary)
	p.registerInfix(lexer.APPEND, p.parseInfixExpression)

	// Read two tokens, so curToken and peekToken are both set
	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) Err() error {
	if p.err == nil {
		return p.ctx.Err()
	}
	return p.err
}

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) addError(msg string) {
	p.errors = append(p.errors, msg)
}

func (p *Parser) unexpectedEofError() {
	p.addError("syntax error, unexpected end-of-input")
}

func (p *Parser) peekError(t lexer.TokenType) {
	// An invalid byte is the cause of the failed expectation, so report it
	// rather than its token type.
	if isInvalidUTF8Byte(p.peekToken) {
		p.invalidUTF8Error(p.peekToken)
		return
	}

	msg := fmt.Sprintf(
		"expected next token to be %s, got %s instead at line %d column %d\n%s",
		t, p.peekToken.Type, p.peekToken.Line,
		p.peekToken.Column, p.l.Snapshot(p.peekToken),
	)
	p.addError(msg)
}

// isInvalidUTF8Byte is true for a byte that does not start valid UTF-8. ASCII
// ILLEGAL bytes such as ~ and ^ are not invalid: they are operator method
// names (def ~).
func isInvalidUTF8Byte(token lexer.Token) bool {
	return token.Type == lexer.ILLEGAL && token.Literal[0] >= utf8.RuneSelf
}

// invalidUTF8Error reports an invalid UTF-8 byte once, so that no parse step
// takes it as a name.
func (p *Parser) invalidUTF8Error(token lexer.Token) {
	if p.reportedInvalidBytes[token.Pos] {
		return
	}

	p.reportedInvalidBytes[token.Pos] = true

	msg := fmt.Sprintf(
		"invalid multibyte char (UTF-8) \\x%02X at line %d, column %d\n%s",
		token.Literal[0],
		token.Line,
		token.Column,
		p.l.Snapshot(token),
	)
	p.addError(msg)
}

func (p *Parser) noPrefixParseFnError() {
	msg := fmt.Sprintf(
		"no prefix parse function for %s:%q found at line %d, column %d\n%s",
		p.curToken.Type,
		p.curToken.Literal,
		p.curToken.Line,
		p.curToken.Column,
		p.l.Snapshot(p.curToken),
	)
	p.addError(msg)
}

func (p *Parser) nextToken() {
	if p.err != nil || p.curTokenIs(lexer.EOF) {
		return
	}

	p.curToken = p.peekToken

	token, err := p.l.NextTokenContext(p.ctx)
	if err != nil {
		p.err = err
		p.curToken = lexer.Token{Type: lexer.EOF}
		p.peekToken = lexer.Token{Type: lexer.EOF}
		return
	}

	p.peekToken = token

	// Report an invalid byte when the parser reaches it, not while it is
	// only the lookahead, so that errors come in source order.
	if isInvalidUTF8Byte(p.curToken) {
		p.invalidUTF8Error(p.curToken)
	}
}

func (p *Parser) ParseAST() *ast.AST {
	defer p.l.Wait()

	program := &ast.AST{}
	program.Statements = []ast.Statement{}
	for p.err == nil && p.curToken.Type != lexer.EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}

		if p.curToken.Type != lexer.EOF {
			p.nextToken()
		}
	}

	return program
}

func (p *Parser) parseBlockStatement(endTokens ...lexer.TokenType) *ast.BlockStatement {
	block := &ast.BlockStatement{Token: p.curToken}
	block.Statements = []ast.Statement{}

	p.nextToken()

	for !p.curTokenIs(endTokens...) && !p.curTokenIs(lexer.EOF) {
		stmt := p.parseStatement()

		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}

		p.nextToken()
	}

	p.expectCur(endTokens...)

	return block
}

func (p *Parser) parseStatement() ast.Statement {
	var result ast.Statement

	switch p.curToken.Type {
	case lexer.NEWLINE, lexer.SEMICOLON:
		result = nil
	case lexer.RETURN:
		result = p.parseReturnStatement()
	case lexer.BREAK:
		result = p.parseBreakStatement()
	case lexer.NEXT:
		result = p.parseNextStatement()
	default:
		result = p.parseExpressionStatement()
	}

	p.nextIfSemicolonOrNewline()

	return result
}

// statementModifiers are the keywords that can follow `return`, `break` or `next`, as in `break if done`
var statementModifiers = []lexer.TokenType{lexer.IF, lexer.UNLESS, lexer.WHILE, lexer.UNTIL}

// peekTokenEndsJumpValue reports whether the next token leaves `return`, `break` or `next` without a value
func (p *Parser) peekTokenEndsJumpValue() bool {
	if p.peekTokenIsMultiple(statementModifiers...) {
		return true
	}

	return p.peekTokenIsMultiple(lexer.NEWLINE, lexer.SEMICOLON, lexer.END, lexer.RBRACE, lexer.RESCUE, lexer.EOF)
}

// parseStatementModifiers wraps stmt in each modifier that follows it, left to right, as in `return x if a unless b`.
// Each wrapping statement keeps stmtToken, the token of the `return`, `break` or `next` it starts with.
func (p *Parser) parseStatementModifiers(stmtToken lexer.Token, stmt ast.Statement) ast.Statement {
	result := stmt

	for p.peekTokenIsMultiple(statementModifiers...) {
		p.nextToken()
		result = &ast.ExpressionStatement{Token: stmtToken, Expression: p.parseModifierFromStatement(result)}
	}

	return result
}

func (p *Parser) parseModifierFromStatement(stmt ast.Statement) ast.Expression {
	switch p.curToken.Type {
	case lexer.IF:
		return p.parseIfModifierFromStatement(stmt)
	case lexer.UNLESS:
		return p.parseUnlessModifierFromStatement(stmt)
	case lexer.WHILE, lexer.UNTIL:
		return p.parseWhileModifierFromStatement(stmt)
	default:
		return nil
	}
}

func (p *Parser) parseReturnStatement() ast.Statement {
	stmt := &ast.ReturnStatement{Token: p.curToken, ReturnValue: &ast.NullExpression{Token: p.curToken}}
	if !p.peekTokenEndsJumpValue() {
		p.nextToken()
		stmt.ReturnValue = p.parseExpression(MODIFIER)
	}

	return p.parseStatementModifiers(stmt.Token, stmt)
}

func (p *Parser) parseExpressionStatement() *ast.ExpressionStatement {
	stmt := &ast.ExpressionStatement{Token: p.curToken}
	stmt.Expression = p.parseExpression(LOWEST)

ParseIfMethodCall:
	p.nextIfNewline()
	if p.peekTokenIs(lexer.DOT) {
		stmt.Expression = p.parseAsInfix(stmt.Expression, LOWEST)
		goto ParseIfMethodCall
	}

	return stmt
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	if p.curToken.Type == lexer.EOF {
		return nil
	}

	leftExp := p.parseAsPrefix()

	return p.parseAsInfix(leftExp, precedence)
}

func (p *Parser) parseAsInfix(left ast.Expression, precedence int) ast.Expression {
	for !p.peekTokenIs(lexer.SEMICOLON) && precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return left
		}
		p.nextToken()

		left = infix(left)
	}

	return left
}

func (p *Parser) parseAsPrefix() ast.Expression {
	prefix := p.prefixParseFns[p.curToken.Type]

	if prefix == nil {
		p.noPrefixParseFnError()
		return nil
	}

	return prefix()
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	lit := &ast.IntegerLiteral{Token: p.curToken}

	value, err := strconv.ParseInt(p.curToken.Literal, 0, 64)
	if err != nil {
		p.addError(fmt.Sprintf("could not parse %q as integer", p.curToken.Literal))
		return nil
	}

	lit.Value = value

	return lit
}

func (p *Parser) parseFloatLiteral() ast.Expression {
	lit := &ast.FloatLiteral{Token: p.curToken}

	value, err := strconv.ParseFloat(p.curToken.Literal, 64)
	if err != nil {
		p.addError(fmt.Sprintf("could not parse %q as float", p.curToken.Literal))
		return nil
	}

	lit.Value = value

	return lit
}

func (p *Parser) parsePrefixExpression() ast.Expression {
	expression := &ast.PrefixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
	}

	precedence := PREFIX
	if p.curTokenIs(lexer.MINUS) {
		precedence = UNARY_MINUS
	}

	p.nextToken()

	expression.Right = p.parseExpression(precedence)

	return expression
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	return p.parseInfixWithPrecedence(left, p.curPrecedence())
}

func (p *Parser) parseRightAssociativeInfixExpression(left ast.Expression) ast.Expression {
	return p.parseInfixWithPrecedence(left, p.curPrecedence()-1)
}

func (p *Parser) parseInfixWithPrecedence(left ast.Expression, precedence int) ast.Expression {
	expression := &ast.InfixExpression{
		Token:    p.curToken,
		Operator: p.curToken.Literal,
		Left:     left,
	}

	p.nextIfNewline()

	p.nextToken()

	expression.Right = p.parseExpression(precedence)

	return expression
}

func (p *Parser) parseBooleanExpression() ast.Expression {
	return &ast.BooleanLiteral{Token: p.curToken, Value: p.curTokenIs(lexer.TRUE)}
}

func (p *Parser) parseNullExpression() ast.Expression {
	return &ast.NullExpression{Token: p.curToken}
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	defer p.allowDoBlocks()()

	p.nextToken()

	exp := p.parseExpression(LOWEST)
	if !p.expectPeek(lexer.RPAREN) {
		return nil
	}

	return exp
}

func (p *Parser) parseExpressionList(delim lexer.TokenType) []ast.Expression {
	defer p.allowDoBlocks()()

	args := []ast.Expression{}

	if p.peekTokenIs(delim) {
		p.nextToken()
		return args
	}

	p.nextIfNewline()
	p.nextToken()

	args = append(args, p.parseExpression(LOWEST))

	for p.peekTokenIs(lexer.COMMA) {
		p.nextToken()
		p.nextIfNewline()

		if p.peekTokenIs(delim) {
			break
		}

		p.nextToken()

		args = append(args, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(delim) {
		return nil
	}

	return args
}

func (p *Parser) parseArrayLiteral() ast.Expression {
	arr := &ast.ArrayLiteral{
		Token: p.curToken,
	}

	value := p.parseExpressionList(lexer.RBRACKET)

	arr.Value = value

	return arr
}

func (p *Parser) parseStaticClassLiteral() ast.Expression {
	class := &ast.StaticClassLiteral{Token: p.curToken}

	p.nextToken()

	p.nextToken()
	class.Receiver = p.parseExpression(LOWEST)

	p.nextIfSemicolonOrNewline()

	defer p.enterIsolatedLocalScope()()

	class.Body = p.parseBlockStatement(lexer.END)

	return class
}

func (p *Parser) curTokenIs(ts ...lexer.TokenType) bool {
	for _, t := range ts {
		if p.curToken.Type == t {
			return true
		}
	}
	return false
}

func (p *Parser) peekTokenIs(t lexer.TokenType) bool {
	return p.peekToken.Type == t
}

func (p *Parser) peekTokenIsMultiple(types ...lexer.TokenType) bool {
	for _, t := range types {
		if p.peekTokenIs(t) {
			return true
		}
	}

	return false
}

func (p *Parser) expectCur(ts ...lexer.TokenType) bool {
	if p.curTokenIs(ts...) {
		return true
	} else {
		if p.peekTokenIs(lexer.EOF) {
			p.unexpectedEofError()
		} else {
			p.peekError(ts[0])
		}
		return false
	}
}

func (p *Parser) expectPeek(t lexer.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	} else {
		if p.peekTokenIs(lexer.EOF) {
			p.unexpectedEofError()
		} else {
			p.peekError(t)
		}

		return false
	}
}

func (p *Parser) nextIfSemicolonOrNewline() {
	for p.peekTokenIs(lexer.SEMICOLON) || p.peekTokenIs(lexer.NEWLINE) {
		p.nextToken()
	}
}

func (p *Parser) nextIfThen() {
	if p.peekTokenIs(lexer.THEN) {
		p.nextToken()
	}
}

func (p *Parser) nextIfCurSemicolonOrNewline() {
	for p.curTokenIs(lexer.SEMICOLON) || p.curTokenIs(lexer.NEWLINE) {
		p.nextToken()
	}
}

func (p *Parser) nextIfNewline() {
	for p.peekTokenIs(lexer.NEWLINE) {
		p.nextToken()
	}
}

func (p *Parser) nextIfCurNewline() {
	for p.curTokenIs(lexer.NEWLINE) {
		p.nextToken()
	}
}

// allowDoBlocks lets `do` pass a block again inside brackets in a for loop header. Call the returned func to restore the enclosing setting.
func (p *Parser) allowDoBlocks() (restore func()) {
	enclosing := p.doStartsLoopBody
	p.doStartsLoopBody = false

	return func() { p.doStartsLoopBody = enclosing }
}
