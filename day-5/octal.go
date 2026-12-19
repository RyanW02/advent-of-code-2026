package challenge

import (
	"fmt"
)

type Octal struct {
}

var _ Operation = (*Octal)(nil)

func NewOctal() Octal {
	return Octal{}
}

func NewOctalFromRegexpMatch(groups []string) (Operation, error) {
	if len(groups) != 1 {
		return nil, fmt.Errorf("expected 1 group")
	}

	return NewOctal(), nil
}

// Apply implements [Operation].
func (o Octal) Apply(acc int) int {
	var octal int
	quotient := acc
	for exponent := 0; quotient > 0; exponent++ {
		remainder := quotient % 8
		quotient = quotient / 8
		octal += remainder * pow(10, exponent)
	}

	return octal
}

func (o Octal) String() string {
	return "Octal"
}
