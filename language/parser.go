package language

import (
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

var precedences = map[TokenType]int{
	PLUS:   SUM,
	LPAREN: CALL,
	DOT:    ACCESS,
}

// Parser function types
type (
	prefixParseFn func() Expression
	infixParseFn  func(Expression) Expression
)

type Parser struct {
	l      *Lexer
	errors []string

	curToken  Token
	peekToken Token

	prefixParseFns map[TokenType]prefixParseFn
	infixParseFns  map[TokenType]infixParseFn
}

func NewParser(l *Lexer) *Parser {
	p := &Parser{l: l, errors: []string{}}

	p.prefixParseFns = make(map[TokenType]prefixParseFn)
	p.registerPrefix(IDENT, p.parseIdentifier)
	p.registerPrefix(INT, p.parseIntegerLiteral)
	p.registerPrefix(STRING, p.parseStringLiteral)
	p.registerPrefix(TRUE, p.parseBoolean)
	p.registerPrefix(FALSE, p.parseBoolean)
	p.registerPrefix(BANG, p.parsePrefixExpression)
	p.registerPrefix(LPAREN, p.parseGroupedExpression)
	p.registerPrefix(IF, p.parseIfExpression)
	p.registerPrefix(LBRACKET, p.parseListExpression)

	p.infixParseFns = make(map[TokenType]infixParseFn)
	p.registerInfix(PLUS, p.parseInfixExpression)
	p.registerInfix(LPAREN, p.parseCallExpression)
	p.registerInfix(DOT, p.parseFieldAccessExpression)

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

func (p *Parser) ParseProgram() *Program {
	program := &Program{}
	program.Statements = []Statement{}

	for p.curToken.Type != EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}

	return program
}

// --- Statement Parsing ---

func (p *Parser) parseStatement() Statement {
	switch p.curToken.Type {
	case AFFINE, RELEVANT:
		return p.parseVarDeclStatement()
	case FUNCTION:
		return p.parseFunDefStatement()
	case RECORD:
		return p.parseRecordDefStatement()
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseVarDeclStatement() *VarDeclStmt {
	stmt := &VarDeclStmt{
		UsageType: UsageType(p.curToken.Literal),
	}

	if !p.expectPeek(IDENT) {
		return nil
	}
	stmt.Name = p.curToken.Literal

	if !p.expectPeek(ASSIGN) {
		return nil
	}
	p.nextToken() // Move to the expression

	stmt.Value = p.parseExpression(LOWEST)

	return stmt
}

func (p *Parser) parseFunDefStatement() *FunDefStmt {
	stmt := &FunDefStmt{Name: ""}

	if !p.expectPeek(IDENT) {
		return nil
	}
	stmt.Name = p.curToken.Literal

	if !p.expectPeek(LPAREN) {
		return nil
	}
	stmt.Params = p.parseFunctionParameters()

	if !p.expectPeek(ASSIGN) {
		return nil
	}
	p.nextToken() // Move to the body expression

	stmt.Body = p.parseExpression(LOWEST)

	return stmt
}

func (p *Parser) parseFunctionParameters() []Param {
	var params []Param

	if p.peekTokenIs(RPAREN) {
		p.nextToken()
		return params
	}

	p.nextToken() // Move past '('

	for {
		param := Param{}
		if !(p.curTokenIs(AFFINE) || p.curTokenIs(RELEVANT)) {
			p.peekError(AFFINE) // or RELEVANT
			return nil
		}
		param.UsageType = UsageType(p.curToken.Literal)

		if !p.expectPeek(IDENT) {
			return nil
		}
		param.Name = p.curToken.Literal

		if !p.expectPeek(COLON) {
			return nil
		}
		p.nextToken() // Move to the type

		param.Type = p.parseType()
		params = append(params, param)

		if p.peekTokenIs(RPAREN) {
			p.nextToken()
			break
		}
		if !p.expectPeek(COMMA) {
			return nil
		}
		p.nextToken()
	}
	return params
}

func (p *Parser) parseRecordDefStatement() *RecordDefStmt {
	stmt := &RecordDefStmt{}

	if !p.expectPeek(IDENT) {
		return nil
	}
	stmt.Name = p.curToken.Literal

	if !p.expectPeek(LBRACE) {
		return nil
	}

	stmt.Fields = p.parseRecordFields()
	return stmt
}

func (p *Parser) parseRecordFields() []FieldDef {
	var fields []FieldDef

	if p.peekTokenIs(RBRACE) {
		p.nextToken()
		return fields
	}
	p.nextToken()

	for {
		field := FieldDef{}
		if !p.curTokenIs(IDENT) {
			return nil
		}
		field.Name = p.curToken.Literal
		if !p.expectPeek(COLON) {
			return nil
		}
		p.nextToken() // Move to type
		field.Type = p.parseType()
		fields = append(fields, field)

		if p.peekTokenIs(RBRACE) {
			p.nextToken()
			break
		}
		if !p.expectPeek(COMMA) {
			return nil
		}
		p.nextToken()
	}

	return fields
}

func (p *Parser) parseType() Type {
	lit := p.curToken.Literal
	if p.peekTokenIs(LANGLE) { // list<...>
		p.nextToken()
		p.nextToken()
		elemType := p.parseType()
		if !p.expectPeek(RANGLE) {
			return nil
		}
		return &ListType{ElementType: elemType}
	}

	switch lit {
	case "int":
		return &IntType{}
	case "string":
		return &StringType{}
	case "boolean":
		return &BoolType{}
	default: // Record type
		return &RecordType{Name: lit}
	}
}

func (p *Parser) parseExpressionStatement() *ExprStmt {
	stmt := &ExprStmt{Expression: p.parseExpression(LOWEST)}
	return stmt
}

// --- Expression Parsing (Pratt) ---

func (p *Parser) parseExpression(precedence int) Expression {
	// Special case for record initialization (e.g., "Point { ... }")
	if p.curTokenIs(IDENT) && p.peekTokenIs(LBRACE) {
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

func (p *Parser) parseIdentifier() Expression {
	return &VarExpr{Name: p.curToken.Literal}
}

func (p *Parser) parseIntegerLiteral() Expression {
	lit := &IntLiteral{}
	value, err := strconv.ParseInt(p.curToken.Literal, 0, 64)
	if err != nil {
		msg := fmt.Sprintf("could not parse %q as integer", p.curToken.Literal)
		p.errors = append(p.errors, msg)
		return nil
	}
	lit.Value = value
	return lit
}

func (p *Parser) parseStringLiteral() Expression {
	return &StringLiteral{Value: p.curToken.Literal}
}

func (p *Parser) parseBoolean() Expression {
	return &BoolLiteral{Value: p.curTokenIs(TRUE)}
}

func (p *Parser) parsePrefixExpression() Expression {
	expression := &UnaryExpr{Op: p.curToken.Literal}
	p.nextToken()
	expression.RHS = p.parseExpression(PREFIX)
	return expression
}

func (p *Parser) parseInfixExpression(left Expression) Expression {
	expression := &BinaryExpr{
		Op:  p.curToken.Literal,
		LHS: left,
	}
	precedence := p.curPrecedence()
	p.nextToken()
	expression.RHS = p.parseExpression(precedence)
	return expression
}

func (p *Parser) parseGroupedExpression() Expression {
	p.nextToken()
	exp := p.parseExpression(LOWEST)
	if !p.expectPeek(RPAREN) {
		return nil
	}
	return exp
}

func (p *Parser) parseIfExpression() Expression {
	expression := &IfExpr{}
	p.nextToken() // consume 'if'
	expression.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(THEN) {
		return nil
	}
	p.nextToken() // consume 'then'

	expression.Then = p.parseExpression(LOWEST)

	if !p.expectPeek(ELSE) {
		return nil
	}
	p.nextToken() // consume 'else'
	expression.Else = p.parseExpression(LOWEST)

	return expression
}

func (p *Parser) parseListExpression() Expression {
	list := &ListExpr{Elements: []Expression{}}

	if p.peekTokenIs(RBRACKET) {
		p.nextToken()
		return list
	}

	p.nextToken()
	list.Elements = append(list.Elements, p.parseExpression(LOWEST))

	for p.peekTokenIs(COMMA) {
		p.nextToken()
		p.nextToken()
		list.Elements = append(list.Elements, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(RBRACKET) {
		return nil
	}

	return list
}

func (p *Parser) parseRecordInitExpression() Expression {
	rec := &RecordInitExpr{RecordName: p.curToken.Literal}
	rec.Fields = []FieldInit{}

	if !p.expectPeek(LBRACE) {
		return nil
	}

	if p.peekTokenIs(RBRACE) {
		p.nextToken()
		return rec
	}

	p.nextToken()

	for {
		field := FieldInit{}
		if !p.curTokenIs(IDENT) {
			return nil
		}
		field.Name = p.curToken.Literal
		if !p.expectPeek(ASSIGN) {
			return nil
		}
		p.nextToken() // consume '='
		field.Value = p.parseExpression(LOWEST)
		rec.Fields = append(rec.Fields, field)

		if p.peekTokenIs(RBRACE) {
			p.nextToken()
			break
		}
		if !p.expectPeek(COMMA) {
			return nil
		}
		p.nextToken()
	}

	return rec
}

func (p *Parser) parseCallExpression(function Expression) Expression {
	expr := &CallExpr{Callee: function}
	expr.Arguments = p.parseExpressionList(RPAREN)
	return expr
}

func (p *Parser) parseExpressionList(end TokenType) []Expression {
	var list []Expression
	if p.peekTokenIs(end) {
		p.nextToken()
		return list
	}
	p.nextToken()
	list = append(list, p.parseExpression(LOWEST))
	for p.peekTokenIs(COMMA) {
		p.nextToken()
		p.nextToken()
		list = append(list, p.parseExpression(LOWEST))
	}
	if !p.expectPeek(end) {
		return nil
	}
	return list
}

func (p *Parser) parseFieldAccessExpression(left Expression) Expression {
	expr := &FieldAccessExpr{Record: left}
	if !p.expectPeek(IDENT) {
		return nil
	}
	expr.Field = p.curToken.Literal
	return expr
}

// --- Helper Methods ---

func (p *Parser) registerPrefix(tokenType TokenType, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

func (p *Parser) registerInfix(tokenType TokenType, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

func (p *Parser) curTokenIs(t TokenType) bool {
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t TokenType) bool {
	return p.peekToken.Type == t
}

func (p *Parser) expectPeek(t TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	} else {
		p.peekError(t)
		return false
	}
}

func (p *Parser) peekError(t TokenType) {
	msg := fmt.Sprintf("line %d: expected next token to be %s, got %s instead", p.peekToken.Line, t, p.peekToken.Type)
	p.errors = append(p.errors, msg)
}

func (p *Parser) noPrefixParseFnError(t TokenType) {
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
