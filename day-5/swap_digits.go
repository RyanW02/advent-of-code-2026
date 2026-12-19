package challenge

import (
	"fmt"
	"strconv"
)

type SwapDigits struct {
	from int
	to   int
}

var _ Operation = (*SwapDigits)(nil)

func NewSwapDigits(from, to int) SwapDigits {
	return SwapDigits{
		from: from,
		to:   to,
	}
}

func NewSwapDigitsFromRegexpMatch(groups []string) (Operation, error) {
	if len(groups) != 3 {
		return nil, fmt.Errorf("expected 3 groups")
	}

	from, err := strconv.Atoi(groups[1])
	if err != nil {
		return nil, err
	}

	to, err := strconv.Atoi(groups[2])
	if err != nil {
		return nil, err
	}

	return NewSwapDigits(from, to), nil
}

// Apply implements [Operation].
func (s SwapDigits) Apply(acc int) int {
	for i := 0; i == 0 || acc/(pow(10, i))%10 > 0; i++ {
		digit := acc / (pow(10, i)) % 10
		if digit == s.from {
			acc -= (digit - s.to) * pow(10, i)
		}
	}

	return acc
}

func (s SwapDigits) String() string {
	return fmt.Sprintf("SwapDigits(%d, %d)", s.from, s.to)
}
