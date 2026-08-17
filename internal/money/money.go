package money

func Sum(xs []float64) float64 {
	var s float64
	for _, x := range xs {
		s += x
	}
	return s
}

func Equal(a, b float64) bool {
	// BUG: exact equality
	return a == b
}
