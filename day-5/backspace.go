package challenge

import (
	"fmt"
)

type Backspace struct {
}

var _ Operation = (*Backspace)(nil)

func NewBackspace() Backspace {
	return Backspace{}
}

func NewBackspaceFromRegexpMatch(groups []string) (Operation, error) {
	if len(groups) != 1 {
		return nil, fmt.Errorf("expected 1 group")
	}

	return NewBackspace(), nil
}

// Apply implements [Operation].
func (b Backspace) Apply(acc int) int {
	return acc / 10
}

func (b Backspace) String() string {
	return "Backspace"
}
