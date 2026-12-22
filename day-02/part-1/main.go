package main

import (
	"fmt"

	challenge "github.com/RyanW02/advent-of-code-2026/day-02"
)

func main() {
	colours := challenge.ParseInput()

	var distance int
	position := challenge.Red

	for _, c := range colours {
		distance += position.Distance(c)
		position = c
	}

	fmt.Println(distance)
}
