package ast

type Node interface{}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type SelectStatement struct {
	Columns []string
	Table   string
	Where   Expression
}

func (ls *SelectStatement) statementNode() {}

type Literal struct {
	Value interface{}
}

func (l *Literal) expressionNode() {}

type BinaryExpression struct {
	Left     Expression
	Operator string
	Right    Expression
}

func (b *BinaryExpression) expressionNode() {}

type UnaryExpression struct {
	Operator string
	Expr     Expression
}

func (u *UnaryExpression) expressionNode() {}

type ComparisonExpression struct {
	Column   string
	Operator string
	Value    Expression
}

func (c *ComparisonExpression) expressionNode() {}
