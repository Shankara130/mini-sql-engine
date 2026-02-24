package lexer

type Token struct {
	Type  TokenType
	Value string
}

type TokenType string

const (
	SELECT TokenType = "SELECT"
	FROM   TokenType = "FROM"
	WHERE  TokenType = "WHERE"
	AND    TokenType = "AND"
	OR     TokenType = "OR"
	NOT    TokenType = "NOT"
	LIKE   TokenType = "LIKE"
	IN     TokenType = "IN"
	IS     TokenType = "IS"
	NULL   TokenType = "NULL"

	IDENTIFIER TokenType = "IDENTIFIER"
	STRING     TokenType = "STRING"
	NUMBER     TokenType = "NUMBER"

	EQ  TokenType = "="
	NEQ TokenType = "!="
	GT  TokenType = ">"
	LT  TokenType = "<"
	GTE TokenType = ">="
	LTE TokenType = "<="

	COMMA     TokenType = ","
	STAR      TokenType = "*"
	SEMICOLON TokenType = ";"
	LPAREN    TokenType = "("
	RPAREN    TokenType = ")"
	EOF       TokenType = "EOF"
)
