package main

import (
	"fmt"
	"strings"

	challenge "github.com/RyanW02/advent-of-code-2026/day-011"
	"github.com/RyanW02/advent-of-code-2026/day-011/language"
	"github.com/RyanW02/advent-of-code-2026/day-011/language/ast"
	"github.com/RyanW02/advent-of-code-2026/day-011/language/lexer"
)

func main() {
	heap := make(language.Heap)
	heap["acc"] = 2026

	input := challenge.ParseInput()
	node, err := ast.ParseAst(lexer.Lex, strings.NewReader(input))
	if err != nil {
		panic(err)
	}

	language.Eval(node, heap)
	fmt.Println(heap["acc"])
}
