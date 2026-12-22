package ast

import (
	"io"

	"github.com/RyanW02/advent-of-code-2026/day-011/language/lexer"
)

type TokenReader struct {
	tokens   []lexer.Token
	position int
}

func NewTokenReader(tokens []lexer.Token) *TokenReader {
	return &TokenReader{
		tokens:   tokens,
		position: 0,
	}
}

func (r *TokenReader) Read() (lexer.Token, int, error) {
	if r.position >= len(r.tokens) {
		return nil, 0, io.EOF
	}

	token := r.tokens[r.position]
	r.position++

	return token, 1, nil
}

func (r *TokenReader) Peek() (lexer.Token, error) {
	return r.PeekOffset(0)
}

func (r *TokenReader) PeekOffset(offset int) (lexer.Token, error) {
	if r.position+offset >= len(r.tokens) {
		return nil, io.EOF
	}

	return r.tokens[r.position+offset], nil
}

func (r *TokenReader) Skip(n int) error {
	if r.position+n > len(r.tokens) || r.position+n < 0 {
		return io.EOF
	}

	r.position += n
	return nil
}

func (r *TokenReader) Size() int {
	return len(r.tokens)
}

func (r *TokenReader) Position() int {
	return r.position
}

func (r *TokenReader) Remaining() int {
	return len(r.tokens) - r.position
}
