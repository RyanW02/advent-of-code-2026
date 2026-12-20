package challenge

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/RyanW02/advent-of-code-2026/common/pkg/input"
)

type Node struct {
	Value int
	Edges []int
}

func ParseInput() []Node {
	return input.ParseCommand(input.Map(input.Map(input.SplitLines, input.TrimWhitespaces), parseNodes))
}

func parseNodes(lines []string) ([]Node, error) {
	// Final length will be greater than initial capacity, corner nodes don't have their own line
	nodes := make([]Node, 0, len(lines))
	for _, line := range lines {
		node, err := parseNode(line)
		if err != nil {
			return nil, err
		}

		nodes = append(nodes, node)
	}

	return nodes, nil
}

// Go's regexp implementation (RE2) doesn't support repeated capture groups, so we wouldn't
// be able to capture the edges. So we need to resort to some manual parsing.
func parseNode(line string) (Node, error) {
	reader := strings.NewReader(line)

	value, err := readInt(reader, '-', false)
	if err != nil {
		return Node{}, err
	}

	var edges []int
	for {
		edge, err := readInt(reader, ',', true)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return Node{}, err
		}

		edges = append(edges, edge)
	}

	return Node{
		Value: value,
		Edges: edges,
	}, nil
}

func readInt(reader *strings.Reader, delimiter rune, eofIsDelimiter bool) (int, error) {
	var valueBuffer strings.Builder
	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			if eofIsDelimiter && errors.Is(err, io.EOF) {
				if valueBuffer.Len() == 0 {
					return 0, err
				}

				break
			}

			return 0, err
		}

		if r == delimiter {
			if valueBuffer.Len() == 0 {
				return 0, errors.New("unexpected delimiter before integer")
			}

			break
		} else if r >= '0' && r <= '9' {
			valueBuffer.WriteRune(r)
		} else {
			return 0, fmt.Errorf("unexpected character: %c", r)
		}
	}

	return strconv.Atoi(valueBuffer.String())
}
