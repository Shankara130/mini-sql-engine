package parser

import (
	"mini-sql-engine/ast"
	"mini-sql-engine/lexer"
)

type Parser struct {
	tokens []lexer.Token
	pos    int
	cur    lexer.Token
}

func New(tokens []lexer.Token) *Parser {
	p := &Parser{tokens: tokens}
	p.cur = tokens[0]
	return p
}

func (p *Parser) advance() {
	p.pos++
	if p.pos < len(p.tokens) {
		p.cur = p.tokens[p.pos]
	}
}

func (p *Parser) eat(t lexer.TokenType) {
	if p.cur.Type == t {
		p.advance()
	} else {
		panic("Unexpected token: " + p.cur.Value)
	}
}

func (p *Parser) ParseStatement() ast.Statement {
	// SELECT
	p.eat(lexer.SELECT)
	columns := p.parseColumnList()

	// FROM
	p.eat(lexer.FROM)
	table := p.cur.Value
	p.eat(lexer.IDENTIFIER)

	// WHERE
	var where ast.Expression
	if p.cur.Type == lexer.WHERE {
		p.advance()
		where = p.ParseExpression()
	}

	return &ast.SelectStatement{
		Columns: columns,
		Table:   table,
		Where:   where,
	}
}

func (p *Parser) parseColumnList() []string {
	var columns []string

	if p.cur.Type == lexer.STAR {
		columns = append(columns, "*")
		p.advance()
		return columns
	}

	columns = append(columns, p.cur.Value)
	p.eat(lexer.IDENTIFIER)

	for p.cur.Type == lexer.COMMA {
		p.advance()
		columns = append(columns, p.cur.Value)
		p.eat(lexer.IDENTIFIER)
	}

	return columns
}

func (p *Parser) ParseExpression() ast.Expression {
	return p.parseOr()
}

func (p *Parser) parseOr() ast.Expression {
	left := p.parseAnd()

	for p.cur.Type == lexer.OR {
		op := p.cur.Value
		p.advance()
		right := p.parseAnd()

		left = &ast.BinaryExpression{
			Left:     left,
			Operator: op,
			Right:    right,
		}
	}

	return left
}

func (p *Parser) parseAnd() ast.Expression {
	left := p.parseNot()

	for p.cur.Type == lexer.AND {
		op := p.cur.Value
		p.advance()
		right := p.parseNot()

		left = &ast.BinaryExpression{
			Left:     left,
			Operator: op,
			Right:    right,
		}
	}

	return left
}

func (p *Parser) parseNot() ast.Expression {
	if p.cur.Type == lexer.NOT {
		op := p.cur.Value
		p.advance()

		expr := p.parseNot()

		return &ast.UnaryExpression{
			Operator: op,
			Expr:     expr,
		}
	}

	return p.parsePredicate()
}

func (p *Parser) parsePredicate() ast.Expression {
	if p.cur.Type == lexer.LPAREN {
		p.advance()
		expr := p.parseOr()

		if p.cur.Type != lexer.RPAREN {
			panic("Expected )")
		}
		p.advance()

		return expr
	}

	return p.parseComparison()
}

func (p *Parser) parseComparison() ast.Expression {
	column := p.cur.Value
	p.eat(lexer.IDENTIFIER)

	operator := p.cur.Value
	p.advance()

	valueToken := p.cur
	p.advance()

	var value ast.Expression

	switch valueToken.Type {
	case lexer.NUMBER:
		value = &ast.Literal{Value: valueToken.Value}
	case lexer.STRING:
		value = &ast.Literal{Value: valueToken.Value}
	case lexer.IDENTIFIER:
		value = &ast.Literal{Value: valueToken.Value}
	default:
		panic("Invalid comparison value")
	}

	return &ast.ComparisonExpression{
		Column:   column,
		Operator: operator,
		Value:    value,
	}
}
