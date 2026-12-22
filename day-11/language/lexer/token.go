package lexer

import "fmt"

type Token interface {
	Type() TokenType
}

type TokenType int

const (
	TokenTypeLiteral TokenType = iota
	TokenTypeIdentifier

	// Operators
	TokenTypeEquals
	TokenTypePlus
	TokenTypeMinus
	TokenTypeGreaterThan
	TokenTypeLessThan

	// Keywords
	TokenTypeIf
)

type LiteralToken[T any] struct {
	Value T
}

var _ Token = (*LiteralToken[any])(nil)

func NewLiteralToken[T any](value T) *LiteralToken[T] {
	return &LiteralToken[T]{
		Value: value,
	}
}

func (l *LiteralToken[T]) Type() TokenType {
	return TokenTypeLiteral
}

func (l LiteralToken[T]) String() string {
	return fmt.Sprintf("Literal(%v)", l.Value)
}

type IdentifierToken struct {
	Name string
}

var _ Token = (*IdentifierToken)(nil)

func NewIdentifierToken(name string) *IdentifierToken {
	return &IdentifierToken{
		Name: name,
	}
}

func (i *IdentifierToken) Type() TokenType {
	return TokenTypeIdentifier
}

func (i *IdentifierToken) String() string {
	return fmt.Sprintf("Identifier(%s)", i.Name)
}

type OperatorToken struct {
	tokenType TokenType
}

var _ Token = (*OperatorToken)(nil)

func NewOperatorToken(tokenType TokenType) *OperatorToken {
	return &OperatorToken{
		tokenType: tokenType,
	}
}

func (o *OperatorToken) Type() TokenType {
	return o.tokenType
}

func (o *OperatorToken) String() string {
	var opName string
	switch o.tokenType {
	case TokenTypeEquals:
		opName = "="
	case TokenTypePlus:
		opName = "+"
	case TokenTypeMinus:
		opName = "-"
	case TokenTypeGreaterThan:
		opName = ">"
	case TokenTypeLessThan:
		opName = "<"
	default:
		panic(fmt.Sprintf("unknown token type: %d", o.tokenType))
	}

	return fmt.Sprintf("Fixed(%s)", opName)
}

type KeywordToken struct {
	tokenType TokenType
}

var _ Token = (*KeywordToken)(nil)

func NewKeywordToken(tokenType TokenType) *KeywordToken {
	return &KeywordToken{
		tokenType: tokenType,
	}
}

func (k *KeywordToken) Type() TokenType {
	return k.tokenType
}

func (k *KeywordToken) String() string {
	var kwName string
	switch k.tokenType {
	case TokenTypeIf:
		kwName = "if"
	default:
		panic(fmt.Sprintf("unknown token type: %d", k.tokenType))
	}

	return fmt.Sprintf("Keyword(%s)", kwName)
}
