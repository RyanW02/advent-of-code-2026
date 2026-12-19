package challenge

import (
	"fmt"
	"strconv"
)

type Multiply struct {
	multiplier int
}

var _ Operation = (*Multiply)(nil)

func NewMultiply(multiplier int) Multiply {
	return Multiply{
		multiplier: multiplier,
	}
}

func NewMultiplyFromRegexpMatch(groups []string) (Operation, error) {
	if len(groups) != 2 {
		return nil, fmt.Errorf("expected 2 groups")
	}

	digit, err := strconv.Atoi(groups[1])
	if err != nil {
		return nil, err
	}

	return NewMultiply(digit), nil
}

// Apply implements [Operation].
func (m Multiply) Apply(acc int) int {
	return acc * m.multiplier
}

func (m Multiply) String() string {
	return fmt.Sprintf("Multiply(%d)", m.multiplier)
}
