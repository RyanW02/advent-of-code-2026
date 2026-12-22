package main

import (
	"fmt"

	challenge "github.com/RyanW02/advent-of-code-2026/day-07"
)

type Coordinate struct {
	X int
	Y int
}

func NewCoordinate(x, y int) Coordinate {
	return Coordinate{
		X: x,
		Y: y,
	}
}

func (c Coordinate) String() string {
	return fmt.Sprintf("%d,%d", c.X, c.Y)
}

func main() {
	instructions := challenge.ParseInput()

	// Entity -> its Instruction
	index := make(map[string]challenge.Instruction)
	for _, instruction := range instructions {
		index[instruction.Entity()] = instruction
	}

	shovelInstruction, ok := index[challenge.ShovelEntity]
	if !ok {
		panic("missing SHOVEL instruction")
	}

	coordinate := resolveInstruction(index, make(map[string]Coordinate), shovelInstruction)
	fmt.Println(coordinate)
}

func resolveInstruction(
	index map[string]challenge.Instruction,
	resolved map[string]Coordinate,
	instruction challenge.Instruction,
) Coordinate {
	if coordinate, ok := resolved[instruction.Entity()]; ok {
		return coordinate
	}

	var coordinate Coordinate
	switch v := instruction.(type) {
	case challenge.AbsoluteInstruction:
		coordinate = NewCoordinate(v.X, v.Y)
	case challenge.RelativeInstruction:
		relativeInstruction, ok := index[v.RelativeEntity]
		if !ok {
			panic("bad state: unknown instruction for relative entity")
		}

		relativeCoordinate := resolveInstruction(index, resolved, relativeInstruction)
		coordinate = NewCoordinate(relativeCoordinate.X+v.OffsetX, relativeCoordinate.Y+v.OffsetY)
	case challenge.BetweenInstruction:
		firstInstruction, ok := index[v.FirstEntity]
		if !ok {
			panic("bad state: unknown instruction for between entity")
		}

		secondInstruction, ok := index[v.SecondEntity]
		if !ok {
			panic("bad state: unknown instruction for between entity")
		}

		firstCoordinate := resolveInstruction(index, resolved, firstInstruction)
		secondCoordinate := resolveInstruction(index, resolved, secondInstruction)
		coordinate = NewCoordinate((firstCoordinate.X+secondCoordinate.X)/2, (firstCoordinate.Y+secondCoordinate.Y)/2)
	default:
		panic("bad state: unknown instruction type")
	}

	resolved[instruction.Entity()] = coordinate
	return coordinate
}
