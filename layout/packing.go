package layout

import (
	"fmt"
	"math"
)

// EmptyBox constructs an ordinary childless Box with no painted content or
// baseline. Dimensions are finite, nonnegative CSS pixels; zero on either axis
// is valid. Invalid dimensions return an invalid Box and *BoxError.
func EmptyBox(width, height float32) (Box, error) {
	return Compose(CompositionSpec{Width: width, Height: height})
}

// HSpace constructs a width-by-zero ordinary Box for horizontal spacing.
func HSpace(width float32) (Box, error) { return EmptyBox(width, 0) }

// VSpace constructs a zero-by-height ordinary Box for vertical spacing.
func VSpace(height float32) (Box, error) { return EmptyBox(0, height) }

// HBox packs Boxes from left to right with their allocation tops aligned at
// y=0. Width advances by each child's allocation, rounded upward after each
// addition; height is the maximum child height. Overflow does not change these
// advances and remains visible in the aggregate bounds. Order, nested groups,
// zero-axis spacers and child baselines are retained; no baseline is inferred.
// No CSS edges, margin collapse, clipping or child layout is performed.
//
// Empty input returns a valid zero allocation. Invalid children or unpublishable
// geometry return an invalid Box and *BoxError, without partial assembly.
// The variadic input is not retained and must not be mutated concurrently.
func HBox(boxes ...Box) (Box, error) { return packBoxes(boxes, false) }

// VBox packs Boxes from top to bottom with their allocation left edges aligned
// at x=0. Height advances by each child's allocation, rounded upward after each
// addition; width is the maximum child width. It has the same ownership, bounds
// and error rules as HBox. It neither flattens nested groups nor discards spacers,
// and does not infer a baseline or enable fragmentation.
func VBox(boxes ...Box) (Box, error) { return packBoxes(boxes, true) }

func packBoxes(boxes []Box, vertical bool) (Box, error) {
	children := make([]Placement, len(boxes))
	var cursor, cross float32
	for i, b := range boxes {
		info, ok := b.Info()
		if !ok {
			return Box{}, &BoxError{Child: i, HasChild: true,
				Err: fmt.Errorf("%w: valid child required", ErrInvalidBox)}
		}
		mainSize, crossSize := info.Width, info.Height
		p := Placement{Box: b, X: cursor}
		if vertical {
			mainSize, crossSize = info.Height, info.Width
			p.X, p.Y = 0, cursor
		}
		children[i] = p
		cursor = packedAdvance(cursor, mainSize)
		if !finite(cursor) {
			return Box{}, invalidBox(fmt.Errorf("packed allocation overflow"))
		}
		cross = max(cross, crossSize)
	}
	spec := CompositionSpec{Width: cursor, Height: cross, Children: children}
	if vertical {
		spec.Width, spec.Height = cross, cursor
	}
	return Compose(spec)
}

// packedAdvance publishes the least float32 enclosing the sum of two finite
// nonnegative allocations. A very small operand can disappear even in float64;
// if both are positive the exact sum must exceed the larger operand. Preserve
// that advance with one outward step, including overflow beyond MaxFloat32.
func packedAdvance(cursor, size float32) float32 {
	next := widthUp(float64(cursor) + float64(size))
	if cursor > 0 && size > 0 && next == max(cursor, size) {
		next = math.Nextafter32(next, float32(math.Inf(1)))
	}
	return next
}
