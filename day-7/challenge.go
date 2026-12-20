package challenge

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"

	"github.com/RyanW02/advent-of-code-2026/common/pkg/input"
)

const ShovelEntity = "SHOVEL"

var (
	absolutePattern = regexp.MustCompile(`^(\w+) is at (\d+),(\d+)$`)
	relativePattern = regexp.MustCompile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)
	betweenPattern  = regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)

	errNoMatch = errors.New("pattern does not match")
)

func ParseInput() []Instruction {
	return input.ParseCommand(input.Map(input.Map(input.SplitLines, input.TrimWhitespaces), parseInstructions))
}

func parseInstructions(lines []string) ([]Instruction, error) {
	instructions := make([]Instruction, 0, len(lines))

	parseFuncs := []func(string) (Instruction, error){
		parseAbsoluteInstruction,
		parseRelativeInstruction,
		parseBetweenInstruction,
	}

outer:
	for _, line := range lines {
		// Attempt to decode each pattern
		for _, parseFunc := range parseFuncs {
			if instruction, err := parseFunc(line); err == nil {
				instructions = append(instructions, instruction)
				continue outer
			} else if !errors.Is(err, errNoMatch) {
				return nil, err
			}
		}

		return nil, fmt.Errorf("could not parse instruction \"%s\"", line)
	}

	return instructions, nil
}

func parseAbsoluteInstruction(line string) (Instruction, error) {
	groups := absolutePattern.FindStringSubmatch(line)
	if len(groups) == 0 {
		return nil, errNoMatch
	}

	if len(groups) != 4 {
		return nil, fmt.Errorf("expected %d groups, got %d", 4, len(groups))
	}

	entity := groups[1]
	x, err := strconv.Atoi(groups[2])
	if err != nil {
		return nil, err
	}

	y, err := strconv.Atoi(groups[3])
	if err != nil {
		return nil, err
	}

	return NewAbsoluteInstruction(entity, x, y), nil
}

func parseRelativeInstruction(line string) (Instruction, error) {
	groups := relativePattern.FindStringSubmatch(line)
	if len(groups) == 0 {
		return nil, errNoMatch
	}

	if len(groups) != 5 {
		return nil, fmt.Errorf("expected %d groups, got %d", 5, len(groups))
	}

	entity := groups[1]
	x, err := strconv.Atoi(groups[2])
	if err != nil {
		return nil, err
	}

	y, err := strconv.Atoi(groups[3])
	if err != nil {
		return nil, err
	}

	relativeEntity := groups[4]

	return NewRelativeInstruction(entity, relativeEntity, x, y), nil
}

func parseBetweenInstruction(line string) (Instruction, error) {
	groups := betweenPattern.FindStringSubmatch(line)
	if len(groups) == 0 {
		return nil, errNoMatch
	}

	if len(groups) != 4 {
		return nil, fmt.Errorf("expected %d groups, got %d", 4, len(groups))
	}

	return NewBetweenInstruction(groups[1], groups[2], groups[3]), nil
}
