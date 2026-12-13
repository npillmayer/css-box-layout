package layout

import "math"

// CSS geometry is published as float32 pixels. Arithmetic that needs wider
// intermediates stays in float64 until its owning equation's publication point.
// These helpers neither convert units nor impose nonnegative/fit constraints.
// Callers retain validation, error context and the order of arithmetic operations.

// finite checks a published CSS value, including signed values and zero.
func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

// validDimension accepts zero-sized allocations and rejects nonfinite sizes.
func validDimension(v float32) bool { return finite(v) && v >= 0 }

// finiteCSS checks whether nearest float32 publication remains finite. Underflow
// to zero is allowed; this is not an exact-representability or bound check.
// In particular, a float64 just beyond MaxFloat32 can still round to MaxFloat32.
func finiteCSS(v float64) bool { return finite(float32(v)) }

// widthDown returns the largest float32 no greater than v when nearest
// conversion is finite. Direction is toward negative infinity, even for signed
// inputs; this helper does not clamp to zero. A nonfinite nearest conversion
// stays nonfinite, never saturating to a usable receiver width.
func widthDown(v float64) float32 {
	w := float32(v)
	if finite(w) && float64(w) > v {
		w = math.Nextafter32(w, float32(math.Inf(-1)))
	}
	return w
}

// widthUp returns the smallest float32 no less than v when nearest conversion
// is finite. Direction is toward positive infinity, even for signed inputs.
// As with widthDown, conversion overflow remains nonfinite for caller rejection;
// stepping beyond the last finite neighbor also returns infinity.
func widthUp(v float64) float32 {
	w := float32(v)
	if finite(w) && float64(w) < v {
		w = math.Nextafter32(w, float32(math.Inf(1)))
	}
	return w
}
