package challenge

import (
	"fmt"
	"strconv"
)

type AppendDigit struct {
	digit int
}

var _ Operation = (*AppendDigit)(nil)

func NewAppendDigit(digit int) AppendDigit {
	return AppendDigit{
		digit: digit,
	}
}

func NewAppendDigitFromRegexpMatch(groups []string) (Operation, error) {
	if len(groups) != 2 {
		return nil, fmt.Errorf("expected 2 groups")
	}

	digit, err := strconv.Atoi(groups[1])
	if err != nil {
		return nil, err
	}

	return NewAppendDigit(digit), nil
}

// Apply implements [Operation].
func (a AppendDigit) Apply(acc int) int {
	return acc*10 + a.digit
}

func (a AppendDigit) String() string {
	return fmt.Sprintf("AppendDigit(%d)", a.digit)
}
