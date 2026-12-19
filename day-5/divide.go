package challenge

import (
	"fmt"
	"strconv"
)

type Divide struct {
	divisor int
}

var _ Operation = (*Divide)(nil)

func NewDivide(divisor int) Divide {
	return Divide{
		divisor: divisor,
	}
}

func NewDivideFromRegexpMatch(groups []string) (Operation, error) {
	if len(groups) != 2 {
		return nil, fmt.Errorf("expected 2 groups")
	}

	digit, err := strconv.Atoi(groups[1])
	if err != nil {
		return nil, err
	}

	return NewDivide(digit), nil
}

// Apply implements [Operation].
func (d Divide) Apply(acc int) int {
	return acc / d.divisor
}

func (d Divide) String() string {
	return fmt.Sprintf("Divide(%d)", d.divisor)
}
