package main

import (
	"fmt"

	challenge "github.com/RyanW02/advent-of-code-2026/day-05"
)

func main() {
	operations := challenge.ParseInput()

	outputs := make(map[int]struct{})

	var allPermutations [][]challenge.Operation
	allPermutations = append(allPermutations, make([]challenge.Operation, 0))

	// Apply 1 operation
	for _, operation := range operations {
		allPermutations = append(allPermutations, []challenge.Operation{operation})
	}

	// Apply 2 operations
	for _, op1 := range operations {
		for _, op2 := range operations {
			allPermutations = append(allPermutations, []challenge.Operation{op1, op2})
		}
	}

	// Apply 3 operations
	for _, op1 := range operations {
		for _, op2 := range operations {
			for _, op3 := range operations {
				allPermutations = append(allPermutations, []challenge.Operation{op1, op2, op3})
			}
		}
	}

	for _, permutation := range allPermutations {
		accumulator := 0
		for _, operation := range permutation {
			accumulator = operation.Apply(accumulator)
		}

		outputs[accumulator] = struct{}{}
	}

	var sum int
	for output := range outputs {
		sum += output
	}

	fmt.Println(sum)
}
