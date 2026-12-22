package ast

import (
	"fmt"
	"io"

	"github.com/RyanW02/advent-of-code-2026/day-011/language/lexer"
)

func ParseAst(l lexer.Lexer, input io.Reader) (Node, error) {
	// We must first collect the sequence to a buffered array, so that we can move forwards and backwards when parsing
	var tokens []lexer.Token
	for token := range l(input) {
		tokens = append(tokens, token)
	}

	reader := NewTokenReader(tokens)

	node, _, err := ParseProgram(reader)
	if err != nil {
		return nil, err
	}

	if reader.Remaining() > 0 {
		return nil, fmt.Errorf("%d tokens remaining at end of program", reader.Remaining())
	}

	return node, nil
}
