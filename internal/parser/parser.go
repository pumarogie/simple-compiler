package parser

import (
	"fmt"
	"strconv"

	"github.com/phillips/simple-compiler/internal/ast"
	"github.com/phillips/simple-compiler/internal/lexer"
	"github.com/phillips/simple-compiler/internal/token"
)

const (
	_ int = iota
	LOWEST
	OR          // ||
	AND         // &&
	EQUALS      // == or !=
	LESSGREATER // > or <
	SUM         // +
	PRODUCT     // *
	PREFIX      // -X or !X
	CALL        // myFunction(X)
	INDEX       // array[index]
)

var precedences = map[string]int{
	token.OR:       OR,
	token.AND:      AND,
	token.EQ:       EQUALS,
	token.NOT_EQ:   EQUALS,
	token.LT:       LESSGREATER,
	token.GT:       LESSGREATER,
	token.LTE:      LESSGREATER,
	token.GTE:      LESSGREATER,
	token.PLUS:     SUM,
	token.MINUS:    SUM,
	token.SLASH:    PRODUCT,
	token.ASTERISK: PRODUCT,
	token.LPAREN:   CALL,
	token.LBRACKET: INDEX,
}

type Parser struct {
	lexer  *lexer.Lexer
	tokens []token.Token
	pos    int
	errors []string
}

func New(l *lexer.Lexer) *Parser {
	return &Parser{lexer: l}
}

func (p *Parser) Parse() ast.Node {
	p.tokens = []token.Token{}
	for tok := p.lexer.NextToken(); tok.Type != token.EOF; tok = p.lexer.NextToken() {
		p.tokens = append(p.tokens, tok)
	}
	p.pos = 0

	return p.parseProgram()
}

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) parseProgram() ast.Node {
	program := &ast.Program{}
	program.Statements = []ast.Node{}

	for !p.isAtEnd() {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
	}

	return program
}

func (p *Parser) parseStatement() ast.Node {
	switch p.current().Type {
	case token.SEMICOLON:
		p.advance()
		return nil
	case token.IF:
		return p.parseIfStatement()
	case token.WHILE:
		return p.parseWhileStatement()
	case token.PRINT:
		return p.parsePrintStatement()
	case token.FUNCTION:
		return p.parseFunctionStatement()
	case token.RETURN:
		return p.parseReturnStatement()
	case token.LBRACE:
		return p.parseBlockStatement()
	case token.IDENT:
		// Could be assignment or expression statement
		if p.peekMatch(token.ASSIGN) {
			return p.parseAssignment()
		}
		return p.parseExpressionStatement()
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseAssignment() ast.Node {
	name := &ast.Identifier{Name: p.current().Literal}
	p.advance() // consume identifier
	p.advance() // consume =
	value := p.parseExpression(LOWEST)
	p.consumeStatementEnd()
	return &ast.Assignment{Name: name, Value: value}
}

func (p *Parser) parseExpressionStatement() ast.Node {
	expr := p.parseExpression(LOWEST)
	p.consumeStatementEnd()
	return &ast.ExpressionStatement{Expression: expr}
}

func (p *Parser) parseIfStatement() ast.Node {
	p.advance() // consume 'if'

	if !p.match(token.LPAREN) {
		p.error("expected '(' after 'if'")
		return nil
	}

	condition := p.parseExpression(LOWEST)

	if !p.match(token.RPAREN) {
		p.error("expected ')' after if condition")
		return nil
	}

	if !p.check(token.LBRACE) {
		p.error("expected '{' after if condition")
		return nil
	}

	consequence := p.parseBlockStatement()

	var alternative *ast.BlockStatement
	if p.check(token.ELSE) {
		p.advance() // consume 'else'
		if !p.check(token.LBRACE) {
			p.error("expected '{' after 'else'")
			return nil
		}
		alternative = p.parseBlockStatement()
	}

	return &ast.IfStatement{
		Condition:   condition,
		Consequence: consequence,
		Alternative: alternative,
	}
}

func (p *Parser) parseWhileStatement() ast.Node {
	p.advance() // consume 'while'

	if !p.match(token.LPAREN) {
		p.error("expected '(' after 'while'")
		return nil
	}

	condition := p.parseExpression(LOWEST)

	if !p.match(token.RPAREN) {
		p.error("expected ')' after while condition")
		return nil
	}

	if !p.check(token.LBRACE) {
		p.error("expected '{' after while condition")
		return nil
	}

	body := p.parseBlockStatement()

	return &ast.WhileStatement{
		Condition: condition,
		Body:      body,
	}
}

func (p *Parser) parsePrintStatement() ast.Node {
	p.advance() // consume 'print'

	if !p.match(token.LPAREN) {
		p.error("expected '(' after 'print'")
		return nil
	}

	expr := p.parseExpression(LOWEST)

	if !p.match(token.RPAREN) {
		p.error("expected ')' after print expression")
		return nil
	}

	p.consumeStatementEnd()

	return &ast.PrintStatement{Expression: expr}
}

func (p *Parser) parseBlockStatement() *ast.BlockStatement {
	block := &ast.BlockStatement{}
	block.Statements = []ast.Node{}

	p.advance() // consume '{'

	for !p.check(token.RBRACE) && !p.isAtEnd() {
		stmt := p.parseStatement()
		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
	}

	if !p.match(token.RBRACE) {
		p.error("expected '}' to close block")
	}

	return block
}

func (p *Parser) parseExpression(precedence int) ast.Node {
	// Parse prefix
	var left ast.Node

	switch p.current().Type {
	case token.INT:
		left = p.parseIntegerLiteral()
	case token.STRING:
		left = p.parseStringLiteral()
	case token.TRUE, token.FALSE:
		left = p.parseBooleanLiteral()
	case token.IDENT:
		left = p.parseIdentifier()
	case token.BANG, token.MINUS:
		left = p.parsePrefixExpression()
	case token.LPAREN:
		left = p.parseGroupedExpression()
	case token.LBRACKET:
		left = p.parseArrayLiteral()
	case token.LBRACE:
		// Could be hash literal or block statement
		if p.isHashLiteral() {
			left = p.parseHashLiteral()
		} else {
			return p.parseBlockStatement()
		}
	case token.FUNCTION:
		left = p.parseFunctionLiteral()
	default:
		p.error(fmt.Sprintf("unexpected token: %s", p.current().Type))
		p.advance()
		return nil
	}

	// Parse infix
	for !p.isAtEnd() && !p.check(token.SEMICOLON) && !p.check(token.COMMA) && !p.check(token.RBRACKET) && !p.check(token.RBRACE) && !p.check(token.RPAREN) && precedence < p.currentPrecedence() {
		switch p.current().Type {
		case token.PLUS, token.MINUS, token.ASTERISK, token.SLASH,
			token.EQ, token.NOT_EQ, token.LT, token.GT, token.LTE, token.GTE,
			token.AND, token.OR:
			left = p.parseInfixExpression(left)
		case token.LPAREN:
			left = p.parseCallExpression(left)
		case token.LBRACKET:
			left = p.parseIndexExpression(left)
		default:
			return left
		}
	}

	return left
}

func (p *Parser) parseIntegerLiteral() ast.Node {
	value, err := strconv.ParseInt(p.current().Literal, 10, 64)
	if err != nil {
		p.error(fmt.Sprintf("could not parse %q as integer", p.current().Literal))
		return nil
	}
	p.advance()
	return &ast.IntegerLiteral{Value: value}
}

func (p *Parser) parseBooleanLiteral() ast.Node {
	value := p.current().Type == token.TRUE
	p.advance()
	return &ast.BooleanLiteral{Value: value}
}

func (p *Parser) parseStringLiteral() ast.Node {
	value := p.current().Literal
	p.advance()
	return &ast.StringLiteral{Value: value}
}

func (p *Parser) parseIdentifier() ast.Node {
	name := p.current().Literal
	p.advance()
	return &ast.Identifier{Name: name}
}

func (p *Parser) parsePrefixExpression() ast.Node {
	operator := p.current().Literal
	p.advance()

	right := p.parseExpression(PREFIX)

	return &ast.PrefixExpression{
		Operator: operator,
		Right:    right,
	}
}

func (p *Parser) parseGroupedExpression() ast.Node {
	p.advance() // consume '('

	expr := p.parseExpression(LOWEST)

	if !p.match(token.RPAREN) {
		p.error("expected ')' after expression")
		return nil
	}

	return expr
}

func (p *Parser) parseInfixExpression(left ast.Node) ast.Node {
	operator := p.current().Literal
	precedence := p.currentPrecedence()
	p.advance()

	right := p.parseExpression(precedence)

	return &ast.InfixExpression{
		Left:     left,
		Operator: operator,
		Right:    right,
	}
}

func (p *Parser) parseFunctionStatement() ast.Node {
	p.advance() // consume 'function'

	// Get function name
	if !p.check(token.IDENT) {
		p.error("expected function name")
		return nil
	}

	name := &ast.Identifier{Name: p.current().Literal}
	p.advance()

	if !p.match(token.LPAREN) {
		p.error("expected '(' after function name")
		return nil
	}

	parameters := p.parseFunctionParameters()

	if !p.match(token.RPAREN) {
		p.error("expected ')' after parameters")
		return nil
	}

	if !p.check(token.LBRACE) {
		p.error("expected '{' before function body")
		return nil
	}

	body := p.parseBlockStatement()

	fn := &ast.FunctionLiteral{
		Parameters: parameters,
		Body:       body,
		Name:       name,
	}

	// Store as assignment
	return &ast.Assignment{
		Name:  name,
		Value: fn,
	}
}

func (p *Parser) parseReturnStatement() ast.Node {
	p.advance() // consume 'return'

	value := p.parseExpression(LOWEST)
	p.consumeStatementEnd()

	return &ast.ReturnStatement{Value: value}
}

func (p *Parser) parseFunctionLiteral() ast.Node {
	p.advance() // consume 'function'

	if !p.match(token.LPAREN) {
		p.error("expected '(' after function")
		return nil
	}

	parameters := p.parseFunctionParameters()

	if !p.match(token.RPAREN) {
		p.error("expected ')' after parameters")
		return nil
	}

	if !p.check(token.LBRACE) {
		p.error("expected '{' before function body")
		return nil
	}

	body := p.parseBlockStatement()

	return &ast.FunctionLiteral{
		Parameters: parameters,
		Body:       body,
	}
}

func (p *Parser) parseFunctionParameters() []*ast.Identifier {
	params := []*ast.Identifier{}

	if p.check(token.RPAREN) {
		return params
	}

	if !p.check(token.IDENT) {
		p.error("expected parameter name")
		return params
	}

	params = append(params, &ast.Identifier{Name: p.current().Literal})
	p.advance()

	for p.check(token.COMMA) {
		p.advance() // consume ','

		if !p.check(token.IDENT) {
			p.error("expected parameter name after ','")
			return params
		}

		params = append(params, &ast.Identifier{Name: p.current().Literal})
		p.advance()
	}

	return params
}

func (p *Parser) parseArrayLiteral() ast.Node {
	p.advance() // consume '['

	elements := []ast.Node{}

	if p.check(token.RBRACKET) {
		p.advance()
		return &ast.ArrayLiteral{Elements: elements}
	}

	elements = append(elements, p.parseExpression(LOWEST))

	for p.check(token.COMMA) {
		p.advance() // consume ','
		if p.check(token.RBRACKET) {
			break
		}
		elements = append(elements, p.parseExpression(LOWEST))
	}

	if !p.match(token.RBRACKET) {
		p.error("expected ']' after array elements")
		return nil
	}

	return &ast.ArrayLiteral{Elements: elements}
}

func (p *Parser) parseHashLiteral() ast.Node {
	p.advance() // consume '{'

	pairs := make(map[ast.Node]ast.Node)

	for !p.check(token.RBRACE) && !p.isAtEnd() {
		key := p.parseExpression(LOWEST)

		if !p.match(token.COLON) {
			p.error("expected ':' after hash key")
			return nil
		}

		value := p.parseExpression(LOWEST)
		pairs[key] = value

		if !p.check(token.RBRACE) && !p.match(token.COMMA) {
			p.error("expected ',' or '}' in hash literal")
			return nil
		}
	}

	if !p.match(token.RBRACE) {
		p.error("expected '}' after hash pairs")
		return nil
	}

	return &ast.HashLiteral{Pairs: pairs}
}

func (p *Parser) parseCallExpression(function ast.Node) ast.Node {
	p.advance() // consume '('

	arguments := []ast.Node{}

	if p.check(token.RPAREN) {
		p.advance()
		return &ast.CallExpression{
			Function:  function,
			Arguments: arguments,
		}
	}

	arguments = append(arguments, p.parseExpression(LOWEST))

	for p.check(token.COMMA) {
		p.advance() // consume ','
		if p.check(token.RPAREN) {
			break
		}
		arguments = append(arguments, p.parseExpression(LOWEST))
	}

	if !p.match(token.RPAREN) {
		p.error("expected ')' after arguments")
		return nil
	}

	return &ast.CallExpression{
		Function:  function,
		Arguments: arguments,
	}
}

func (p *Parser) parseIndexExpression(left ast.Node) ast.Node {
	p.advance() // consume '['

	index := p.parseExpression(LOWEST)

	if !p.match(token.RBRACKET) {
		p.error("expected ']' after index")
		return nil
	}

	return &ast.IndexExpression{
		Left:  left,
		Index: index,
	}
}

func (p *Parser) isHashLiteral() bool {
	// Look ahead to see if this is a hash literal
	// Hash literals have the form: {key: value, ...}
	// Blocks have statements inside

	savedPos := p.pos
	p.advance() // consume '{'

	isHash := false
	if !p.check(token.RBRACE) && !p.isAtEnd() {
		// Try to parse as expression
		p.parseExpression(LOWEST)
		if p.check(token.COLON) {
			isHash = true
		}
	}

	p.pos = savedPos
	return isHash
}

func (p *Parser) consumeStatementEnd() {
	if p.check(token.SEMICOLON) {
		p.advance()
	}
}

func (p *Parser) currentPrecedence() int {
	if p.isAtEnd() {
		return LOWEST
	}
	if prec, ok := precedences[p.current().Type]; ok {
		return prec
	}
	return LOWEST
}

func (p *Parser) match(types ...string) bool {
	for _, t := range types {
		if p.check(t) {
			p.advance()
			return true
		}
	}
	return false
}

func (p *Parser) check(tokenType string) bool {
	if p.isAtEnd() {
		return false
	}
	return p.current().Type == tokenType
}

func (p *Parser) peekMatch(tokenType string) bool {
	if p.pos+1 >= len(p.tokens) {
		return false
	}
	return p.tokens[p.pos+1].Type == tokenType
}

func (p *Parser) advance() {
	if !p.isAtEnd() {
		p.pos++
	}
}

func (p *Parser) current() token.Token {
	if p.isAtEnd() {
		return token.Token{Type: token.EOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) isAtEnd() bool {
	return p.pos >= len(p.tokens)
}

func (p *Parser) error(msg string) {
	tok := p.current()
	p.errors = append(p.errors, fmt.Sprintf("[Line %d, Column %d] %s", tok.Line, tok.Column, msg))
}
