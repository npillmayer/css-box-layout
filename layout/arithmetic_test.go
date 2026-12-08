package layout

import (
	"math"
	"testing"
)

func TestCSSDirectedRoundingNeighbors(t *testing.T) {
	check := func(v float64) {
		t.Helper()
		down, up := widthDown(v), widthUp(v)
		// Independently assert both the bound and its tightness. All these
		// samples have finite neighbors; no integer-pixel grid is involved.
		if !finite(down) || float64(down) > v || float64(math.Nextafter32(down, float32(math.Inf(1)))) <= v {
			t.Fatalf("down(%.17g) = %.9g is not the tight lower neighbor", v, down)
		}
		if !finite(up) || float64(up) < v || float64(math.Nextafter32(up, float32(math.Inf(-1)))) >= v {
			t.Fatalf("up(%.17g) = %.9g is not the tight upper neighbor", v, up)
		}
	}
	// Subnormals, the normal transition, fractional pixels, exponent changes,
	// large integer spacing and the largest finite pair.
	for _, bits := range []uint32{0, 1, 0x007ffffe, 0x007fffff, 0x3dcccccc, 0x3f7fffff, 0x3f800000, 0x4b800000, 0x7f7ffffe} {
		lo, hi := float64(math.Float32frombits(bits)), float64(math.Float32frombits(bits+1))
		mid := (lo + hi) / 2
		for _, v := range []float64{lo, math.Nextafter(lo, hi), lo + (hi-lo)/4, math.Nextafter(mid, lo), mid, math.Nextafter(mid, hi), hi - (hi-lo)/4, math.Nextafter(hi, lo), hi} {
			check(v)
			check(-v)
		}
	}
	check(math.SmallestNonzeroFloat64)
	check(-math.SmallestNonzeroFloat64)
	// Preserve the sign of exact zero as ordinary float32 publication does.
	for _, v := range []float64{0, math.Copysign(0, -1)} {
		for _, got := range []float32{widthDown(v), widthUp(v)} {
			if got != 0 || math.Signbit(float64(got)) != math.Signbit(v) {
				t.Fatalf("zero sign changed: %g -> %g", v, got)
			}
		}
	}
}

func TestCSSDirectedRoundingOverflow(t *testing.T) {
	for _, v := range []float64{math.MaxFloat64, -math.MaxFloat64, 2 * math.MaxFloat32, -2 * math.MaxFloat32, math.Inf(1), math.Inf(-1), math.NaN()} {
		for _, got := range []float32{widthDown(v), widthUp(v)} {
			if math.IsNaN(v) {
				if !math.IsNaN(float64(got)) {
					t.Fatalf("NaN became %g", got)
				}
			} else if !math.IsInf(float64(got), 0) || math.Signbit(float64(got)) != math.Signbit(v) {
				t.Fatalf("overflow saturated or changed sign: %g -> %g", v, got)
			}
		}
	}
	// Nearest publication can remain finite while the requested directed
	// neighbor does not. Do not silently clamp that bound to MaxFloat32.
	v := math.Nextafter(float64(math.MaxFloat32), math.Inf(1))
	if widthDown(v) != math.MaxFloat32 || !math.IsInf(float64(widthUp(v)), 1) ||
		widthUp(-v) != -math.MaxFloat32 || !math.IsInf(float64(widthDown(-v)), -1) {
		t.Fatal("lost directed overflow at the last finite neighbor")
	}
}
