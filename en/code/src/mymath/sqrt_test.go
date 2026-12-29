package mymath

import (
	"math"
	"testing"
)

func TestSqrt(t *testing.T) {
	for _, x := range []float64{0, 0.01, 2, 4, 1e12, math.SmallestNonzeroFloat64, math.MaxFloat64} {
		got, want := Sqrt(x), math.Sqrt(x)
		if math.IsNaN(got) || math.Abs(got-want) > 1e-15*want {
			t.Errorf("Sqrt(%g) = %g, want %g", x, got, want)
		}
	}
	if !math.IsNaN(Sqrt(-1)) {
		t.Error("Sqrt(-1) should return NaN")
	}
	if !math.IsInf(Sqrt(math.Inf(1)), 1) {
		t.Error("Sqrt(+Inf) should return +Inf")
	}
}
