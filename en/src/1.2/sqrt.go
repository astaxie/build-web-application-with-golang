// 章节 1.2
// $GOPATH/src/mymath/sqrt.go
package mymath

import "math"

func Sqrt(x float64) float64 {
	if x < 0 || math.IsNaN(x) {
		return math.NaN()
	}
	if x == 0 || math.IsInf(x, 1) {
		return x
	}

	z := 1.0
	for i := 0; i < 1000; i++ {
		next := (z + x/z) / 2
		if next == z {
			break
		}
		z = next
	}
	return z
}
