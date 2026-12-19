package challenge

import (
	"fmt"

	"github.com/RyanW02/advent-of-code-2026/common/pkg/input"
)

type Cell bool

const (
	Tree  Cell = true
	Empty Cell = false
)

func ParseInput() [][]Cell {
	return input.ParseCommand(input.Map(input.Map(input.SplitLines, input.TrimWhitespaces), mapLines))
}

func mapLines(lines []string) ([][]Cell, error) {
	cols := make([][]Cell, len(lines))
	for i, line := range lines {
		row := make([]Cell, len(line))
		for j, char := range line {
			switch char {
			case '#':
				row[j] = Tree
			case '.':
				row[j] = Empty
			default:
				return nil, fmt.Errorf("unexpected character: %c", char)
			}
		}

		cols[i] = row
	}

	return cols, nil
}
