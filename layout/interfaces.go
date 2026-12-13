package layout

import "reflect"

// InlineExtent is the paragraph's allocated layout extent in CSS pixels, not ink
// bounds. H includes paragraph-owned trailing space but excludes owner box edges
// and margins. W may exceed ContentWidth; it does not resize the containing block.
// Both dimensions must be finite and nonnegative. Empty groups may reserve space.
// Report overflowing text separately in TextBounds; never clamp intrinsic widths
// or conceal atomic/marker geometry in those text-only bounds.
type InlineExtent struct{ W, H float32 }

// UsedValuesView exposes copies of resolved values without exposing the map.
type UsedValuesView interface {
	Lookup(BoxID) (UsedValues, bool)
}

type usedValuesView struct{ table UsedValuesTable }

func (v usedValuesView) Lookup(id BoxID) (UsedValues, bool) {
	u, ok := v.table[id]
	return u, ok
}

// InlineRequest identifies an existing group and its owning block. Group and its
// descendants are read-only. ContentWidth is definite, in CSS pixels (zero is
// valid). Used and Atomics are scoped to this layout invocation; input tables must
// not be mutated while it runs. The adapter supplies its own source/style lookup.
type InlineRequest struct {
	Group             *LayoutNode // BoxAnonymousInline; Group.BoxID is the retention key
	OwnerID           BoxID
	ContentWidth      float32
	AllowTextOverflow bool // exact owner policy, not inherited across nested containers
	Used              UsedValuesView
	Atomics           RealizedAtomicsView
	FirstLine         FirstLineMinimum
	Markers           []InlineMarker // generated inside items in source order; read-only
}

// InlineLayouter returns extent and placements of core-owned atomic boxes.
// The adapter retains typed paragraph results
// by group BoxID with OwnerID in invocation-local storage, published with document
// geometry only after successful layout. Full lines and glyphs stay there; the
// requested first-line anchor is the only baseline summary returned to core.
// Repeated/speculative requests need an acceptance policy before being supported.
type InlineLayouter interface {
	LayoutInline(InlineRequest) (InlineResult, error)
}

// RealizedAtomic describes an atomic border box after its interior has been laid
// out for this invocation. Dimensions are in CSS pixels, including padding and
// borders but excluding margins. This is trial-specific geometry, not reusable
// paragraph preparation; its position is supplied separately by AtomicPlacement.
type RealizedAtomic struct {
	BoxID                     BoxID
	BorderWidth, BorderHeight float32
}

// RealizedAtomicsView exposes this group's completed atomic border dimensions,
// not its interior trees or paragraph preparations. Lookup returns value copies.
// The view is read-only and scoped to the current layout invocation.
type RealizedAtomicsView interface {
	Lookup(BoxID) (RealizedAtomic, bool)
}

type realizedAtomicsView struct{ items map[BoxID]RealizedAtomic }

func (v realizedAtomicsView) Lookup(id BoxID) (RealizedAtomic, bool) {
	item, ok := v.items[id]
	return item, ok
}

// AtomicPlacement is a border origin relative to the requesting owner's content.
// Margin and alignment effects are already included. Negative positions are valid.
type AtomicPlacement struct {
	BoxID BoxID
	X, Y  float32
}

// InlineResult contains no paragraph payload. Every realized item must be placed
// exactly once, including zero-sized items. The adapter retains typography data.
type InlineResult struct {
	// TextBounds optionally reports actual text layout bounds relative to the
	// group origin, including preserved spaces (not glyph ink). Nil means the
	// allocation rectangle. It is copied during the callback; atomics/markers
	// retain their separate physical geometry. Vertical bounds must lie in Extent.H.
	TextBounds *Rect
	Extent     InlineExtent
	Atomics    []AtomicPlacement
	FirstLine  FirstLineAnchor
	Markers    []MarkerPlacement // exactly one per requested inside occurrence
	// AllowsMarginCollapse certifies that this group has no line boxes that
	// separate adjoining margins. Empty lines may be ignored only under the
	// CSS empty-line rules; zero height by itself does not establish this.
	// False is the conservative default, even for a zero extent. True requires
	// zero Extent.H and no atomic items; positive reserved space prevents collapse.
	// Core still checks the owner's edges and formatting-context boundary.
	AllowsMarginCollapse bool
}

// IntrinsicWidths are finite CSS-pixel bounds with 0 <= MinContent <= MaxContent.
// Inline measurement returns content bounds; MeasureIntrinsic and IntrinsicAtomic
// use border-box bounds, excluding the measured box's own margins. Bounds may be
// conservative: preserve them when converting units, rather than treating them
// as exact physical sizes. They do not by themselves certify finite-frame fit.
type IntrinsicWidths struct{ MinContent, MaxContent float32 }

// IntrinsicAtomic excludes margins, but includes its own padding and borders.
type IntrinsicAtomic struct {
	BoxID        BoxID
	BorderWidths IntrinsicWidths
}

// IntrinsicAtomicsView looks up the border widths of unconsumed atomics
// during a single measurement callback.
type IntrinsicAtomicsView interface {
	Lookup(BoxID) (IntrinsicAtomic, bool)
}

// BoxEdges groups a box’s resolved margin, padding and border widths.
type BoxEdges struct{ Margin, Padding, Border Edges }

// ResolvedEdgesView never exposes provisional content widths.
type ResolvedEdgesView interface{ Lookup(BoxID) (BoxEdges, bool) }

// InlineMeasureRequest describes one group to measure. Group and its views
// are borrowed for the callback. A checkpoint selects the unconsumed suffix.
type InlineMeasureRequest struct {
	Group   *LayoutNode
	OwnerID BoxID
	Edges   ResolvedEdgesView
	Atomics IntrinsicAtomicsView
	Markers []InlineMarker // same advance/break policy as final inline layout
	// From is inspection data; Checkpoint carries the exact paragraph suffix.
	// ConsumedAtomics identifies the accepted source-order atomic prefix. These
	// occurrences are absent from Atomics and must not be remeasured.
	From            ParagraphPosition
	Checkpoint      FitPayload
	ConsumedAtomics []BoxID
	ConsumedMarkers []BoxID // inside occurrences absent from Group and Markers
}

// IntrinsicMeasurer measures one group without publishing paragraph results or
// geometry. It returns content bounds excluding the owner's padding and borders.
// Core supplies nested atomic border bounds; preserve these through internal unit
// conversions and include each atomic's margins once. No layout callbacks are
// provided.
type IntrinsicMeasurer interface {
	MeasureInline(InlineMeasureRequest) (IntrinsicWidths, error)
}

// An interface containing a typed nil is an absent service or payload.
func nilInterfaceValue(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Interface, reflect.Func, reflect.Chan:
		return r.IsNil()
	}
	return false
}
