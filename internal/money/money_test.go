package money

import "testing"

func TestSumEquals(t *testing.T) {
	s := Sum([]float64{0.1, 0.2})
	if !Equal(s, 0.3) {
		t.Fatalf("%v != 0.3", s)
	}
}
