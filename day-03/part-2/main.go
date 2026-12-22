package main

import (
	"fmt"

	challenge "github.com/RyanW02/advent-of-code-2026/day-03"
)

func main() {
	cols := challenge.ParseInput()
	squares := challenge.FindSquares(cols, len(cols))
	fmt.Println(len(squares))
}
