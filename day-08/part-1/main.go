package main

import (
	"fmt"
	"slices"
	"strings"

	challenge "github.com/RyanW02/advent-of-code-2026/day-08"
)

func main() {
	parameters := challenge.ParseInput()

	var password strings.Builder
	password.Grow(parameters.StartIndex + parameters.Length) // Lower bound
	password.WriteString(parameters.Seed)

	step := 1
	for password.Len() < parameters.StartIndex+parameters.Length {
		extension := []byte(password.String())[step-1 : 2*step-1]
		slices.Reverse(extension)
		password.Write(extension)
		step++
	}

	fmt.Println(password.String()[parameters.StartIndex-1 : parameters.StartIndex-1+parameters.Length])
}
