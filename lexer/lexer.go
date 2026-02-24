package lexer

import "strings"

type Lexer struct {
	input       string
	position    int
	currentChar byte
}

func New(input string) *Lexer {
	l := &Lexer{input: input}
	if len(input) > 0 {
		l.currentChar = input[0]
	}
	return l
}

func (l *Lexer) advance() {
	l.position++
	if l.position < len(l.input) {
		l.currentChar = l.input[l.position]
	} else {
		l.currentChar = 0 // EOF
	}
}

func (l *Lexer) skipWhitespace() {
	for l.currentChar == ' ' || l.currentChar == '\n' || l.currentChar == '\t' {
		l.advance()
	}
}

func (l *Lexer) readIdentifier() string {
	start := l.position
	for isLetter(l.currentChar) || isDigit(l.currentChar) {
		l.advance()
	}
	return l.input[start:l.position]
}

func (l *Lexer) readNumber() string {
	start := l.position
	for isDigit(l.currentChar) {
		l.advance()
	}
	return l.input[start:l.position]
}

func (l *Lexer) readString() string {
	l.advance() // skip the opening quote
	start := l.position
	for l.currentChar != '\'' && l.currentChar != 0 {
		l.advance()
	}
	str := l.input[start:l.position]
	if l.currentChar == '\'' {
		l.advance() // skip closing quote
	}
	return str
}

func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		ch == '_'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	switch l.currentChar {

	case 0:
		return Token{Type: EOF, Value: ""}

	case ',':
		l.advance()
		return Token{Type: COMMA, Value: ","}

	case '*':
		l.advance()
		return Token{Type: STAR, Value: "*"}

	case ';':
		l.advance()
		return Token{Type: SEMICOLON, Value: ";"}

	case '(':
		l.advance()
		return Token{Type: LPAREN, Value: "("}

	case ')':
		l.advance()
		return Token{Type: RPAREN, Value: ")"}

	case '=':
		l.advance()
		return Token{Type: EQ, Value: "="}

	case '>':
		l.advance()
		if l.currentChar == '=' {
			l.advance()
			return Token{Type: GTE, Value: ">="}
		}
		return Token{Type: GT, Value: ">"}

	case '<':
		l.advance()
		if l.currentChar == '=' {
			l.advance()
			return Token{Type: LTE, Value: "<="}
		}
		if l.currentChar == '>' { // support <>
			l.advance()
			return Token{Type: NEQ, Value: "!="}
		}
		return Token{Type: LT, Value: "<"}
		
	case '\'':
		return Token{Type: STRING, Value: l.readString()}

	}

	// Identifier / Keyword
	if isLetter(l.currentChar) {
		ident := l.readIdentifier()
		upperIdent := strings.ToUpper(ident)

		switch upperIdent {
		case "SELECT":
			return Token{Type: SELECT, Value: upperIdent}
		case "FROM":
			return Token{Type: FROM, Value: upperIdent}
		case "WHERE":
			return Token{Type: WHERE, Value: upperIdent}
		case "AND":
			return Token{Type: AND, Value: upperIdent}
		case "OR":
			return Token{Type: OR, Value: upperIdent}
		case "NOT":
			return Token{Type: NOT, Value: upperIdent}
		}

		return Token{Type: IDENTIFIER, Value: ident}
	}

	// Number
	if isDigit(l.currentChar) {
		num := l.readNumber()
		return Token{Type: NUMBER, Value: num}
	}

	panic("Unknown character: " + string(l.currentChar))
}

func (l *Lexer) Tokenize() []Token {
	var tokens []Token

	for {
		tok := l.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == EOF {
			break
		}
	}

	return tokens
}
