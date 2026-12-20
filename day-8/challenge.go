package challenge

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/RyanW02/advent-of-code-2026/common/pkg/input"
)

type Parameters struct {
	Seed       string
	StartIndex int
	Length     int
}

var (
	seedPattern           = regexp.MustCompile(`^Seed: (\w+)$`)
	passwordStartPattern  = regexp.MustCompile(`^Password start: (\d+)$`)
	passwordLengthPattern = regexp.MustCompile(`^Password length: (\d+)$`)
)

func ParseInput() Parameters {
	return input.ParseCommand(input.Map(input.Map(input.SplitLines, input.TrimWhitespaces), parseParameters))
}

func parseParameters(lines []string) (Parameters, error) {
	if len(lines) != 3 {
		return Parameters{}, fmt.Errorf("expected 3 lines, got %d", len(lines))
	}

	seed, err := parseSeed(lines[0])
	if err != nil {
		return Parameters{}, err
	}

	startIndex, err := parsePasswordStartIndex(lines[1])
	if err != nil {
		return Parameters{}, err
	}

	length, err := parsePasswordLength(lines[2])
	if err != nil {
		return Parameters{}, err
	}

	return Parameters{
		Seed:       seed,
		StartIndex: startIndex,
		Length:     length,
	}, nil
}

func parseSeed(line string) (string, error) {
	groups := seedPattern.FindStringSubmatch(line)
	if len(groups) != 2 {
		return "", fmt.Errorf("failed to parse seed: expected 2 groups, got %d", len(groups))
	}

	return groups[1], nil
}

func parsePasswordStartIndex(line string) (int, error) {
	groups := passwordStartPattern.FindStringSubmatch(line)
	if len(groups) != 2 {
		return 0, fmt.Errorf("failed to parse password start: expected 2 groups, got %d", len(groups))
	}

	return strconv.Atoi(groups[1])
}

func parsePasswordLength(line string) (int, error) {
	groups := passwordLengthPattern.FindStringSubmatch(line)
	if len(groups) != 2 {
		return 0, fmt.Errorf("failed to parse password length: expected 2 groups, got %d", len(groups))
	}

	return strconv.Atoi(groups[1])
}
