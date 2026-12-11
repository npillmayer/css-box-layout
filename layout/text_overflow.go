package layout

import "fmt"

func validateTextOverflowOwner(n *LayoutNode) error {
	if n.AllowTextOverflow && (!IsBlockContainer(n.Box) || n.Replaced != nil) {
		return fmt.Errorf("box %d: text overflow requires a non-replaced block container", n.BoxID)
	}
	return nil
}

// Resolve the optional report to a value. Text overflow never hides line height:
// a report outside the allocated vertical extent is a protocol error, not no-fit.
func paragraphTextBounds(extent InlineExtent, input *Rect) (Rect, error) {
	b := Rect{W: extent.W, H: extent.H}
	if input != nil {
		b = *input
	}
	if !validBoundsRect(b) || b.Y < 0 || float64(b.Y)+float64(b.H) > float64(extent.H) {
		return Rect{}, fmt.Errorf("invalid paragraph text bounds")
	}
	return b, nil
}
func validBoundsRect(b Rect) bool {
	return finite(b.X) && finite(b.Y) && finite(b.W) && finite(b.H) && b.W >= 0 && b.H >= 0 &&
		finiteCSS(float64(b.X)+float64(b.W)) && finiteCSS(float64(b.Y)+float64(b.H))
}
func textFitsWidth(b Rect, w float32) bool {
	return b.X >= 0 && float64(b.X)+float64(b.W) <= float64(w)
}

// Bounds are conservative CSS-pixel rectangles. Accumulate edges before
// narrowing; a signed origin or sub-DU excess must not disappear in translation.
// They describe layout material, not glyph ink, and never decide text permission.
type boundsUnion struct {
	left, top, right, bottom float64
	set                      bool
}

func (b *boundsUnion) add(r Rect, x, y float64) error {
	if err := b.include(r, x, y); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidFit, err)
	}
	return nil
}

// include and rectangle share the neutral arithmetic with finished Box
// construction. add/rect retain the structural fitter's error classification.
func (b *boundsUnion) include(r Rect, x, y float64) error {
	if !validBoundsRect(r) {
		return fmt.Errorf("invalid bounds rectangle")
	}
	l, t := x+float64(r.X), y+float64(r.Y)
	right, bottom := l+float64(r.W), t+float64(r.H)
	if !finiteCSS(l) || !finiteCSS(t) || !finiteCSS(right) || !finiteCSS(bottom) {
		return fmt.Errorf("translated bounds overflow")
	}
	if !b.set {
		b.left, b.top, b.right, b.bottom, b.set = l, t, right, bottom, true
	} else {
		b.left, b.top, b.right, b.bottom = min(b.left, l), min(b.top, t), max(b.right, right), max(b.bottom, bottom)
	}
	return nil
}
func (b boundsUnion) rect() (Rect, error) {
	r, err := b.rectangle()
	if err != nil {
		return Rect{}, fmt.Errorf("%w: %w", ErrInvalidFit, err)
	}
	return r, nil
}

func (b boundsUnion) rectangle() (Rect, error) {
	if !b.set {
		return Rect{}, nil
	}
	x, y := widthDown(b.left), widthDown(b.top)
	r := Rect{x, y, widthUp(b.right - float64(x)), widthUp(b.bottom - float64(y))}
	if !validBoundsRect(r) {
		return Rect{}, fmt.Errorf("published bounds overflow")
	}
	return r, nil
}

// AllocationBounds returns the selected physical allocation/structural bounds,
// including signed positions and surrounding margin advance. ContentBounds adds
// actual text bounds, including owner-permitted horizontal overflow. Both are
// relative to the receiver and conservatively rounded outwards in CSS pixels.
// Neither accessor retains services or exposes mutable storage. Empty output is zero.
func (a FitAlternative) AllocationBounds() Rect {
	if a.result == nil {
		return Rect{}
	}
	return a.result.allocationBounds
}

// ContentBounds returns the selected allocation plus actual text bounds, including
// owner-permitted horizontal overflow. It is a detached, receiver-relative value
// in CSS pixels, rounded outwards; empty output is zero. It describes layout
// material, including preserved spaces, not glyph ink.
func (a FitAlternative) ContentBounds() Rect {
	if a.result == nil {
		return Rect{}
	}
	return a.result.contentBounds
}
