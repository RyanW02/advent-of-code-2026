package main

import (
	"fmt"
	"os"

	challenge "github.com/RyanW02/advent-of-code-2026/day-02"
)

func main() {
	fmt.Fprintln(os.Stderr, "Not implemented")
	os.Exit(1)
}

func calculateRearrangedDistance(colours []challenge.Colour) int {
	freq := make(map[challenge.Colour]int)
	for _, c := range colours {
		freq[c]++
	}

	// newOrder := make([]Colour, 0, len(colours))
	return 0
}
