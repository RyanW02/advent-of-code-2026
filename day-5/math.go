package challenge

import "math"

func pow(base, exp int) int {
	return int(math.Pow(float64(base), float64(exp)))
}
