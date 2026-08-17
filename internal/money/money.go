package money

import "math"

func Sum(xs []float64) float64 {
	var s float64
	for _, x := range xs {
		s += x
	}
	return s
}

func Equal(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}
