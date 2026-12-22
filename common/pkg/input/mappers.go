package input

import (
	"strconv"
	"strings"
)

func Map[T any, U any, V any](f1 func(T) (U, error), f2 func(U) (V, error)) func(T) (V, error) {
	return func(input T) (V, error) {
		u, err := f1(input)
		if err != nil {
			var zero V
			return zero, err
		}

		return f2(u)
	}
}

func Identity(s string) (string, error) {
	return s, nil
}

func SplitLines(s string) ([]string, error) {
	return strings.Split(s, "\n"), nil
}

func TrimWhitespace(s string) (string, error) {
	return strings.TrimSpace(s), nil
}

func TrimWhitespaces(input []string) ([]string, error) {
	trimmedSlice := make([]string, 0, len(input))
	for _, s := range input {
		trimmed := strings.TrimSpace(s)
		if trimmed != "" {
			trimmedSlice = append(trimmedSlice, trimmed)
		}
	}

	return trimmedSlice, nil
}

func ParseInts(input []string) ([]int, error) {
	result := make([]int, len(input))
	for i, s := range input {
		v, err := strconv.Atoi(s)
		if err != nil {
			return nil, err
		}

		result[i] = v
	}

	return result, nil
}
