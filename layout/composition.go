package layout

import (
	"errors"
	"fmt"
	"slices"
)

// Box is an immutable finished allocation with ordered child placements and
// retained geometry/content associations. It is not a LayoutNode, a source
// handle, or a finite-fit certificate. Its zero value is invalid. Copies share
// immutable storage; composing a Box never changes it or consumes source content.
type Box struct{ data *boxData }

type boxData struct {
	info          BoxInfo
	children      []Placement
	retained      boxRetained
	fragmentation *verticalFragmentation
	sequence      *fragmentSequence
}

// OptionalBaseline is a metric measured from the top of a Box's allocation.
// When Present, Y must be finite and in [0, Height]. Otherwise Y is ignored and
// canonicalized to zero. Composition does not infer a baseline from children.
type OptionalBaseline struct {
	Present bool
	Y       float32
}

// BoxInfo is copied inspection data in CSS pixels. Width and Height describe
// allocation at (0,0), independently of signed descendant overflow.
// AllocationBounds encloses structural/atomic/paragraph allocations, including
// this Box's allocation. ContentBounds additionally encloses retained text
// layout bounds. Neither rectangle is an ink bound or permission to overflow.
type BoxInfo struct {
	Width, Height                   float32
	Baseline                        OptionalBaseline
	AllocationBounds, ContentBounds Rect
}

// Placement locates a child's allocation origin in its parent's local CSS
// pixels. Signed offsets and overlap are allowed. Declaration order determines
// traversal; coordinates do not reorder the children or change their contents.
type Placement struct {
	Box  Box
	X, Y float32
}

// CompositionSpec describes a complete manual assembly. Dimensions must be
// finite and nonnegative; all children must be valid with finite placements.
// No CSS edges, sibling margin collapse, clipping or child resizing is implied.
// Children is copied on construction; callers must not mutate it concurrently.
type CompositionSpec struct {
	Width, Height float32
	Baseline      OptionalBaseline
	Children      []Placement
}

// ErrInvalidBox classifies invalid construction input, retention failures and
// geometry that cannot be published as finite CSS pixels.
var ErrInvalidBox = errors.New("invalid box construction")

// BoxError identifies a construction failure without retaining input Boxes or
// source trees. HasChild locates an invalid immediate child or placement; parent
// metrics and aggregate numeric failures have no child location. Err preserves
// the cause for errors.Is/errors.As. Diagnostic text is not a stable interface.
type BoxError struct {
	Child    int
	HasChild bool
	Err      error
}

// Error includes the child index when the failure concerns a placement.
func (e *BoxError) Error() string {
	if e.HasChild {
		return fmt.Sprintf("box child %d: %v", e.Child, e.Err)
	}
	return fmt.Sprintf("box: %v", e.Err)
}

// Unwrap exposes the construction error and its underlying cause.
func (e *BoxError) Unwrap() error { return e.Err }

func invalidBox(err error) error {
	return &BoxError{Err: fmt.Errorf("%w: %w", ErrInvalidBox, err)}
}

// Valid distinguishes a constructed Box, including a childless zero allocation,
// from an invalid value. It makes no claim about physical fit or logical progress.
func (b Box) Valid() bool { return b.data != nil }

// Info returns copied metrics and bounds, or zero/false for an invalid Box.
func (b Box) Info() (BoxInfo, bool) {
	if !b.Valid() {
		return BoxInfo{}, false
	}
	return b.data.info, true
}

// Children returns a caller-owned slice of ordered placements. Child handles
// share only immutable storage. Invalid and childless Boxes both return nil;
// use Valid to distinguish them. Nested groups are never flattened.
func (b Box) Children() []Placement {
	if !b.Valid() {
		return nil
	}
	return slices.Clone(b.data.children)
}

// Compose checks and snapshots a complete assembly, retaining its declared
// allocation even when children overflow. Bounds are rebuilt from descendant
// facts, not translated cached bounds. Zero dimensions and zero-axis children
// remain meaningful. No layout/preparation service is invoked. Failure returns
// an invalid Box and *BoxError; input and earlier results remain unchanged.
func Compose(spec CompositionSpec) (Box, error) {
	return composeBox(spec, boxRetained{})
}

// Compose and NewRetainedBox validate the same placement and bounds rules.
// Reused children already own their snapshots. Only the new parent’s
// attachment needs copying.
func composeBox(spec CompositionSpec, retained boxRetained) (Box, error) {
	if !validDimension(spec.Width) || !validDimension(spec.Height) {
		return Box{}, invalidBox(fmt.Errorf("dimensions must be finite and nonnegative"))
	}
	baseline := spec.Baseline
	if baseline.Present {
		if !finite(baseline.Y) || baseline.Y < 0 || baseline.Y > spec.Height {
			return Box{}, invalidBox(fmt.Errorf("baseline must lie within allocation"))
		}
	} else {
		baseline = OptionalBaseline{}
	}
	children := slices.Clone(spec.Children)
	for i, p := range children {
		if !p.Box.Valid() || !finite(p.X) || !finite(p.Y) {
			return Box{}, &BoxError{Child: i, HasChild: true,
				Err: fmt.Errorf("%w: valid child and finite placement required", ErrInvalidBox)}
		}
	}
	if len(children) == 0 {
		children = nil
	}
	retained.allocations = slices.Clone(retained.allocations)
	retained.paragraphs = slices.Clone(retained.paragraphs)
	if err := retained.validate(); err != nil {
		return Box{}, invalidBox(err)
	}
	b := Box{&boxData{
		info:     BoxInfo{Width: spec.Width, Height: spec.Height, Baseline: baseline},
		children: children,
		retained: retained,
	}}
	allocation, content, err := b.bounds()
	if err != nil {
		return Box{}, invalidBox(err)
	}
	// Geometry validation precedes invoking even an effect-free payload clone.
	output, err := cloneFitPayload(retained.output)
	if err != nil {
		return Box{}, invalidBox(err)
	}
	b.data.retained.output = output
	b.data.info.AllocationBounds, b.data.info.ContentBounds = allocation, content
	return b, nil
}

// BoxFits checks every retained structural allocation and exact owner's text
// policy. It never lays out, clips, splits or consumes anything. Zero sizes fit
// normally; the adapter owns their logical acceptance.
func BoxFits(box Box, width, height float32) (bool, error) {
	if !box.Valid() || !validDimension(width) || !validDimension(height) {
		return false, ErrInvalidBox
	}
	return boxFitsAt(box, width, height, 0, 0, false), nil
}

func boxFitsAt(box Box, width, height float32, ox, oy float64, deferY bool) bool {
	fits := true
	check := func(rect Rect, x, y float64, textOverflow bool) {
		left, top := x+float64(rect.X), y+float64(rect.Y)
		right, bottom := left+float64(rect.W), top+float64(rect.H)
		if !finiteCSS(left) || !finiteCSS(top) || !finiteCSS(right) || !finiteCSS(bottom) ||
			!textOverflow && (left < 0 || right > float64(width)) ||
			!deferY && (top < 0 || bottom > float64(height)) {
			fits = false
		}
	}
	_ = walkBox(box, func(b Box, x, y float64, _ []int) error {
		x, y = x+ox, y+oy
		check(Rect{W: b.data.info.Width, H: b.data.info.Height}, x, y, false)
		for _, a := range b.data.retained.allocations {
			check(a.bounds, x+a.x, y+a.y, false)
		}
		for _, p := range b.data.retained.paragraphs {
			px, py := x+float64(p.x), y+float64(p.y)
			check(Rect{W: p.extent.W, H: p.extent.H}, px, py, false)
			if p.extent.W > p.ownerWidth || !p.allowTextOverflow && !textFitsWidth(p.textBounds, p.ownerWidth) {
				fits = false
			}
			check(p.textBounds, px, py, p.allowTextOverflow)
		}
		return nil
	})
	return fits
}

func (b Box) bounds() (Rect, Rect, error) {
	var allocation, content boundsUnion
	err := b.includeBounds(&allocation, &content, 0, 0)
	if err != nil {
		return Rect{}, Rect{}, err
	}
	a, err := allocation.rectangle()
	if err != nil {
		return Rect{}, Rect{}, err
	}
	c, err := content.rectangle()
	if err != nil {
		return Rect{}, Rect{}, err
	}
	return a, c, nil
}

// includeBounds rebuilds translated bounds from original placements/facts;
// translating an already rounded aggregate can introduce spurious overflow.
func (b Box) includeBounds(allocation, content *boundsUnion, ox, oy float64) error {
	return walkBox(b, func(part Box, x, y float64, _ []int) error {
		x, y = x+ox, y+oy
		include := func(r Rect, x, y float64) error {
			if err := allocation.include(r, x, y); err != nil {
				return err
			}
			return content.include(r, x, y)
		}
		if err := include(Rect{W: part.data.info.Width, H: part.data.info.Height}, x, y); err != nil {
			return err
		}
		for _, fact := range part.data.retained.allocations {
			if err := include(fact.bounds, x+fact.x, y+fact.y); err != nil {
				return err
			}
		}
		for _, p := range part.data.retained.paragraphs {
			px, py := x+float64(p.x), y+float64(p.y)
			if err := include(Rect{W: p.extent.W, H: p.extent.H}, px, py); err != nil {
				return err
			}
			if err := content.include(p.textBounds, px, py); err != nil {
				return err
			}
		}
		return nil
	})
}

// walkBox traverses actual occurrences in declared preorder without recursion
// or flattening retained groups. Coordinates accumulate in float64 from the
// published local placements. path is borrowed for one visit; retain a copy
// when forming an occurrence key. The callback never receives mutable storage.
func walkBox(root Box, visit func(Box, float64, float64, []int) error) error {
	type frame struct {
		box  Box
		x, y float64
		next int
	}
	stack := []frame{{box: root, next: -1}}
	var path []int
	for len(stack) != 0 {
		f := &stack[len(stack)-1]
		if f.next == -1 {
			if err := visit(f.box, f.x, f.y, path); err != nil {
				return err
			}
			f.next = 0
		}
		if f.next == len(f.box.data.children) {
			stack = stack[:len(stack)-1]
			if len(path) != 0 {
				path = path[:len(path)-1]
			}
			continue
		}
		i := f.next
		p := f.box.data.children[i]
		f.next++
		path = append(path, i)
		stack = append(stack, frame{box: p.Box, x: f.x + float64(p.X), y: f.y + float64(p.Y), next: -1})
	}
	return nil
}
