package challenge

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/RyanW02/advent-of-code-2026/common/pkg/input"
)

type Operation interface {
	Apply(accumulator int) int
}

var operationMappings = map[*regexp.Regexp]func([]string) (Operation, error){
	regexp.MustCompile(`^\[(\d)\]$`):       NewAppendDigitFromRegexpMatch,
	regexp.MustCompile(`^\[\*(\d)\]$`):     NewMultiplyFromRegexpMatch,
	regexp.MustCompile(`^\[/(\d)\]$`):      NewDivideFromRegexpMatch,
	regexp.MustCompile(`^\[(\d)->(\d)\]$`): NewSwapDigitsFromRegexpMatch,
	regexp.MustCompile(`^\[oct\]$`):        NewOctalFromRegexpMatch,
	regexp.MustCompile(`^\[bksp\]$`):       NewBackspaceFromRegexpMatch,
}

func ParseInput() []Operation {
	return input.ParseCommand(input.Map(input.TrimWhitespace, parseOperations))
}

func parseOperations(line string) ([]Operation, error) {
	split := strings.Split(line, " ")
	operations := make([]Operation, 0, len(split))

outer:
	for _, raw := range split {
		for pattern, constructor := range operationMappings {
			groups := pattern.FindStringSubmatch(raw)
			if len(groups) == 0 {
				continue
			}

			operation, err := constructor(groups)
			if err != nil {
				return nil, err
			}

			operations = append(operations, operation)
			continue outer
		}

		return nil, fmt.Errorf("failed to map operation \"%s\"", raw)
	}

	return operations, nil
}
