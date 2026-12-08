package layout

import (
	"math"
	"testing"
)

func TestCSSFinitePublication(t *testing.T) {
	// The overflow midpoint is one half-ulp above the largest float32.
	threshold := float64(math.MaxFloat32) + math.Ldexp(1, 103)
	for _, tc := range []struct {
		value  float64
		finite bool
	}{
		{0, true}, {math.SmallestNonzeroFloat64, true}, {1.0 / 3, true},
		{math.MaxFloat32, true}, {math.Nextafter(float64(math.MaxFloat32), math.Inf(1)), true},
		{math.Nextafter(threshold, 0), true}, {threshold, false},
		{math.MaxFloat64, false}, {math.Inf(1), false}, {math.NaN(), false},
	} {
		for _, v := range []float64{tc.value, -tc.value} {
			if got := finiteCSS(v); got != tc.finite {
				t.Errorf("finiteCSS(%g) = %t, want %t", v, got, tc.finite)
			}
		}
	}
}
