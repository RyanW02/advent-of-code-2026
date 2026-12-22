package challenge

import (
	"fmt"

	"github.com/RyanW02/advent-of-code-2026/common/pkg/input"
)

type Colour int

const (
	Red Colour = iota + 1
	Orange
	Yellow
	Green
	Blue
	Violet

	MaxColour = Violet
)

func (c Colour) Distance(other Colour) int {
	if other > c {
		return int(other - c)
	}

	return int(MaxColour - c + other)
}

func ParseInput() []Colour {
	return input.ParseCommand(input.Map(input.TrimWhitespace, parseColours))
}

func parseColours(s string) ([]Colour, error) {
	colours := make([]Colour, 0, len(s))
	for _, c := range s {
		switch c {
		case 'r':
			colours = append(colours, Red)
		case 'o':
			colours = append(colours, Orange)
		case 'y':
			colours = append(colours, Yellow)
		case 'g':
			colours = append(colours, Green)
		case 'b':
			colours = append(colours, Blue)
		case 'v':
			colours = append(colours, Violet)
		default:
			return nil, fmt.Errorf("invalid colour: %c", c)
		}
	}

	return colours, nil
}
