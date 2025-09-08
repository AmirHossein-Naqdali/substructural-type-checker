package parser

import (
	"TypeSystem/internal/ast"
	"TypeSystem/internal/frontend/lexer"
	"TypeSystem/internal/types"
	"fmt"
	"strconv"
)

// Precedence levels for the Pratt parser
const (
	_ int = iota
	LOWEST
	SUM    // +
	PREFIX // !x
	CALL   // myFunction(X)
	ACCESS // object.field
)

var precedences = map[lexer.TokenType]int{
	lexer.PLUS:   SUM,
	lexer.LPAREN: CALL,
	lexer.DOT:    ACCESS,
}

// Parser function types
type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

type Parser struct {
	l      *lexer.Lexer
	errors []string

	curToken  lexer.Token
	peekToken lexer.Token

	prefixParseFns map[lexer.TokenType]prefixParseFn
	infixParseFns  map[lexer.TokenType]infixParseFn
}

func NewParser(l *lexer.Lexer) *Parser {
	p := &Parser{l: l, errors: []string{}}

	p.prefixParseFns = make(map[lexer.TokenType]prefixParseFn)
	p.registerPrefix(lexer.IDENT, p.parseIdentifier)
	p.registerPrefix(lexer.INT, p.parseIntegerLiteral)
	p.registerPrefix(lexer.STRING, p.parseStringLiteral)
	p.registerPrefix(lexer.TRUE, p.parseBoolean)
	p.registerPrefix(lexer.FALSE, p.parseBoolean)
	p.registerPrefix(lexer.BANG, p.parsePrefixExpression)
	p.registerPrefix(lexer.LPAREN, p.parseGroupedExpression)
	p.registerPrefix(lexer.IF, p.parseIfExpression)
	p.registerPrefix(lexer.LBRACKET, p.parseListExpression)

	p.infixParseFns = make(map[lexer.TokenType]infixParseFn)
	p.registerInfix(lexer.PLUS, p.parseInfixExpression)
	p.registerInfix(lexer.LPAREN, p.parseCallExpression)
	p.registerInfix(lexer.DOT, p.parseFieldAccessExpression)

	// Read two tokens, so curToken and peekToken are both set
	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}
	program.Statements = []ast.Statement{}

	for p.curToken.Type != lexer.EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}

	return program
}

// --- Statement Parsing ---

func (p *Parser) parseStatement() ast.Statement {
	switch p.curToken.Type {
	case lexer.AFFINE, lexer.RELEVANT:
		return p.parseVarDeclStatement()
	case lexer.FUNCTION:
		return p.parseFunDefStatement()
	case lexer.RECORD:
		return p.parseRecordDefStatement()
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseVarDeclStatement() *ast.VarDeclStmt {
	stmt := &ast.VarDeclStmt{
		UsageType: ast.UsageType(p.curToken.Literal),
	}

	if !p.expectPeek(lexer.IDENT) {
		return nil
	}
	stmt.Name = p.curToken.Literal

	if !p.expectPeek(lexer.ASSIGN) {
		return nil
	}
	p.nextToken() // Move to the expression

	stmt.Value = p.parseExpression(LOWEST)

	return stmt
}

func (p *Parser) parseFunDefStatement() *ast.FunDefStmt {
	stmt := &ast.FunDefStmt{Name: ""}

	if !p.expectPeek(lexer.IDENT) {
		return nil
	}
	stmt.Name = p.curToken.Literal

	if !p.expectPeek(lexer.LPAREN) {
		return nil
	}
	stmt.Params = p.parseFunctionParameters()

	if !p.expectPeek(lexer.ASSIGN) {
		return nil
	}
	p.nextToken() // Move to the body expression

	stmt.Body = p.parseExpression(LOWEST)

	return stmt
}

func (p *Parser) parseFunctionParameters() []ast.Param {
	var params []ast.Param

	if p.peekTokenIs(lexer.RPAREN) {
		p.nextToken()
		return params
	}

	p.nextToken() // Move past '('

	for {
		param := ast.Param{}
		if !(p.curTokenIs(lexer.AFFINE) || p.curTokenIs(lexer.RELEVANT)) {
			p.peekError(lexer.AFFINE) // or RELEVANT
			return nil
		}
		param.UsageType = ast.UsageType(p.curToken.Literal)

		if !p.expectPeek(lexer.IDENT) {
			return nil
		}
		param.Name = p.curToken.Literal

		if !p.expectPeek(lexer.COLON) {
			return nil
		}
		p.nextToken() // Move to the type

		param.Type = p.parseType()
		params = append(params, param)

		if p.peekTokenIs(lexer.RPAREN) {
			p.nextToken()
			break
		}
		if !p.expectPeek(lexer.COMMA) {
			return nil
		}
		p.nextToken()
	}
	return params
}

func (p *Parser) parseRecordDefStatement() *ast.RecordDefStmt {
	stmt := &ast.RecordDefStmt{}

	if !p.expectPeek(lexer.IDENT) {
		return nil
	}
	stmt.Name = p.curToken.Literal

	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}

	stmt.Fields = p.parseRecordFields()
	return stmt
}

func (p *Parser) parseRecordFields() []ast.FieldDef {
	var fields []ast.FieldDef

	if p.peekTokenIs(lexer.RBRACE) {
		p.nextToken()
		return fields
	}
	p.nextToken()

	for {
		field := ast.FieldDef{}
		if !p.curTokenIs(lexer.IDENT) {
			return nil
		}
		field.Name = p.curToken.Literal
		if !p.expectPeek(lexer.COLON) {
			return nil
		}
		p.nextToken() // Move to type
		field.Type = p.parseType()
		fields = append(fields, field)

		if p.peekTokenIs(lexer.RBRACE) {
			p.nextToken()
			break
		}
		if !p.expectPeek(lexer.COMMA) {
			return nil
		}
		p.nextToken()
	}

	return fields
}

func (p *Parser) parseType() types.Type {
	lit := p.curToken.Literal
	if p.peekTokenIs(lexer.LANGLE) { // list<...>
		p.nextToken()
		p.nextToken()
		elemType := p.parseType()
		if !p.expectPeek(lexer.RANGLE) {
			return nil
		}
		return &types.ListType{ElementType: elemType}
	}

	switch lit {
	case "int":
		return &types.IntType{}
	case "string":
		return &types.StringType{}
	case "boolean":
		return &types.BoolType{}
	default: // Record type
		return &types.RecordType{Name: lit}
	}
}

func (p *Parser) parseExpressionStatement() *ast.ExprStmt {
	stmt := &ast.ExprStmt{Expression: p.parseExpression(LOWEST)}
	return stmt
}

// --- Expression Parsing (Pratt) ---

func (p *Parser) parseExpression(precedence int) ast.Expression {
	// Special case for record initialization (e.g., "Point { ... }")
	if p.curTokenIs(lexer.IDENT) && p.peekTokenIs(lexer.LBRACE) {
		return p.parseRecordInitExpression()
	}

	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.noPrefixParseFnError(p.curToken.Type)
		return nil
	}
	leftExp := prefix()

	for precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return leftExp
		}
		p.nextToken()
		leftExp = infix(leftExp)
	}

	return leftExp
}

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.VarExpr{Name: p.curToken.Literal}
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	lit := &ast.IntLiteral{}
	value, err := strconv.ParseInt(p.curToken.Literal, 0, 64)
	if err != nil {
		msg := fmt.Sprintf("could not parse %q as integer", p.curToken.Literal)
		p.errors = append(p.errors, msg)
		return nil
	}
	lit.Value = value
	return lit
}

func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Value: p.curToken.Literal}
}

func (p *Parser) parseBoolean() ast.Expression {
	return &ast.BoolLiteral{Value: p.curTokenIs(lexer.TRUE)}
}

func (p *Parser) parsePrefixExpression() ast.Expression {
	expression := &ast.UnaryExpr{Op: p.curToken.Literal}
	p.nextToken()
	expression.RHS = p.parseExpression(PREFIX)
	return expression
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	expression := &ast.BinaryExpr{
		Op:  p.curToken.Literal,
		LHS: left,
	}
	precedence := p.curPrecedence()
	p.nextToken()
	expression.RHS = p.parseExpression(precedence)
	return expression
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken()
	exp := p.parseExpression(LOWEST)
	if !p.expectPeek(lexer.RPAREN) {
		return nil
	}
	return exp
}

func (p *Parser) parseIfExpression() ast.Expression {
	expression := &ast.IfExpr{}
	p.nextToken() // consume 'if'
	expression.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(lexer.THEN) {
		return nil
	}
	p.nextToken() // consume 'then'

	expression.Then = p.parseExpression(LOWEST)

	if !p.expectPeek(lexer.ELSE) {
		return nil
	}
	p.nextToken() // consume 'else'
	expression.Else = p.parseExpression(LOWEST)

	return expression
}

func (p *Parser) parseListExpression() ast.Expression {
	list := &ast.ListExpr{Elements: []ast.Expression{}}

	if p.peekTokenIs(lexer.RBRACKET) {
		p.nextToken()
		return list
	}

	p.nextToken()
	list.Elements = append(list.Elements, p.parseExpression(LOWEST))

	for p.peekTokenIs(lexer.COMMA) {
		p.nextToken()
		p.nextToken()
		list.Elements = append(list.Elements, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(lexer.RBRACKET) {
		return nil
	}

	return list
}

func (p *Parser) parseRecordInitExpression() ast.Expression {
	rec := &ast.RecordInitExpr{RecordName: p.curToken.Literal}
	rec.Fields = []ast.FieldInit{}

	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}

	if p.peekTokenIs(lexer.RBRACE) {
		p.nextToken()
		return rec
	}

	p.nextToken()

	for {
		field := ast.FieldInit{}
		if !p.curTokenIs(lexer.IDENT) {
			return nil
		}
		field.Name = p.curToken.Literal
		if !p.expectPeek(lexer.ASSIGN) {
			return nil
		}
		p.nextToken() // consume '='
		field.Value = p.parseExpression(LOWEST)
		rec.Fields = append(rec.Fields, field)

		if p.peekTokenIs(lexer.RBRACE) {
			p.nextToken()
			break
		}
		if !p.expectPeek(lexer.COMMA) {
			return nil
		}
		p.nextToken()
	}

	return rec
}

func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	expr := &ast.CallExpr{Callee: function}
	expr.Arguments = p.parseExpressionList(lexer.RPAREN)
	return expr
}

func (p *Parser) parseExpressionList(end lexer.TokenType) []ast.Expression {
	var list []ast.Expression
	if p.peekTokenIs(end) {
		p.nextToken()
		return list
	}
	p.nextToken()
	list = append(list, p.parseExpression(LOWEST))
	for p.peekTokenIs(lexer.COMMA) {
		p.nextToken()
		p.nextToken()
		list = append(list, p.parseExpression(LOWEST))
	}
	if !p.expectPeek(end) {
		return nil
	}
	return list
}

func (p *Parser) parseFieldAccessExpression(left ast.Expression) ast.Expression {
	expr := &ast.FieldAccessExpr{Record: left}
	if !p.expectPeek(lexer.IDENT) {
		return nil
	}
	expr.Field = p.curToken.Literal
	return expr
}

// --- Helper Methods ---

func (p *Parser) registerPrefix(tokenType lexer.TokenType, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

func (p *Parser) registerInfix(tokenType lexer.TokenType, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

func (p *Parser) curTokenIs(t lexer.TokenType) bool {
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t lexer.TokenType) bool {
	return p.peekToken.Type == t
}

func (p *Parser) expectPeek(t lexer.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	} else {
		p.peekError(t)
		return false
	}
}

func (p *Parser) peekError(t lexer.TokenType) {
	msg := fmt.Sprintf("line %d: expected next token to be %s, got %s instead", p.peekToken.Line, t, p.peekToken.Type)
	p.errors = append(p.errors, msg)
}

func (p *Parser) noPrefixParseFnError(t lexer.TokenType) {
	msg := fmt.Sprintf("line %d: no prefix parse function for %s found", p.curToken.Line, t)
	p.errors = append(p.errors, msg)
}

func (p *Parser) peekPrecedence() int {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}
	return LOWEST
}
