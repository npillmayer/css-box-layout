package layout

import "fmt"

// FixedLayoutOptions supplies the fallback font size where computed font size
// is absent. It must be finite and nonnegative; em lengths require a positive
// effective font size. FixedLayout does not invent a default font size.
type FixedLayoutOptions struct {
	FontSizePx float32
	Markers    MarkerMeasurer
}

// FixedLayoutResult owns a fresh root slice and box/marker tables, sharing the
// immutable structural nodes. Treat the result as read-only. Each root has
// RelativeTo == 0 and viewport-local Frame/Content coordinates; add Viewport.X/Y
// once when composing with an external coordinate space. Ordinary descendants
// remain relative to their parent's content box. Roots retain input order,
// which is not a paint-order decision.
type FixedLayoutResult struct {
	Roots    []*LayoutNode
	Viewport Rect
	Geometry LayoutGeometryTable
	Markers  MarkerGeometryTable
}

// FixedLayout lays out the diverted fixed roots from BuildLayoutTrees against
// one caller-supplied viewport. It does not invoke FlowLayout. Every root must
// be a normalized non-replaced fixed block with at least one non-auto inset on
// each axis. BoxIDs must be nonzero and unique across the entire forest.
// Viewport dimensions must be finite and nonnegative (zero is definite), and
// its origin must be finite. Empty input returns an empty result.
//
// Inputs and earlier results are never mutated. All widths and descendant used
// values are prepared before final inline callbacks; every inline group is laid
// out once. Callbacks must honor the read-only contract and retain their results
// per invocation. On any error, no partial result is returned; the client must
// discard any adapter results from that invocation as well.
//
// This branch defines no page-layout, clipping, painting, or repetition policy.
func FixedLayout(
	roots []*LayoutNode,
	viewport Rect,
	inline InlineLayouter,
	intrinsic IntrinsicMeasurer,
	opts FixedLayoutOptions,
) (*FixedLayoutResult, error) {
	if err := validateFixedContext(viewport, opts.FontSizePx); err != nil {
		return nil, err
	}
	for _, root := range roots {
		if err := rejectTableExecution(root); err != nil {
			return nil, err
		}
	}
	if err := validateMarkerTrees(roots...); err != nil {
		return nil, err
	}
	markers := newMarkerPass(roots...)
	markers.metrics = newMarkerMetrics(opts.Markers)
	seen := map[BoxID]bool{}
	for _, root := range roots {
		if err := validateFixedTree(root, opts.FontSizePx, seen); err != nil {
			return nil, err
		}
		markers.metrics.resolveFonts(root, opts.FontSizePx)
	}
	// Size every root before final callbacks. The cache belongs to this call;
	// forest validation ensures that identities cannot alias its entries.
	pass := intrinsicPass{measure: intrinsic, markers: markers.metrics, bounds: map[BoxID]IntrinsicWidths{}}
	type preparedRoot struct {
		sizing *fixedSizing
		used   UsedValuesTable
	}
	prepared := make([]preparedRoot, len(roots))
	for i, root := range roots {
		sizing, err := pass.resolveFixedSizing(root, viewport, opts.FontSizePx)
		if err != nil {
			return nil, err
		}
		// The fixed equations own root sizing/margins. Only descendants use
		// ordinary flow resolution, based on the root's selected content width.
		used := UsedValuesTable{root.BoxID: sizing.Used}
		ctx := childResolveContext(root, ResolveContext{
			ContainingBlock: viewport, FontSizePx: sizing.Used.fontSizePx,
		}, sizing.Used)
		for _, child := range root.Children {
			if err := resolveUsedValues(child, ctx, used); err != nil {
				return nil, err
			}
		}
		used, err = pass.finalizeAutoWidths(root, used)
		if err != nil {
			return nil, err
		}
		prepared[i] = preparedRoot{sizing, used}
	}
	markerUsed := make(UsedValuesTable)
	for _, p := range prepared {
		for id, u := range p.used {
			markerUsed[id] = u
		}
	}
	if err := markers.measure(markerUsed, opts.Markers); err != nil {
		return nil, err
	}
	geom := make(LayoutGeometryTable)
	for i, root := range roots {
		p := prepared[i]
		interior, err := layoutBlockContent(root, p.used, geom, inline, intrinsic, true, markers)
		if err != nil {
			return nil, err
		}
		sizing, err := p.sizing.withContentHeight(interior.Height)
		if err != nil {
			return nil, err
		}
		g, err := fixedRootGeometry(*sizing)
		if err != nil {
			return nil, fmt.Errorf("box %d: %w", root.BoxID, err)
		}
		// Set the root's final size and origin once. Descendants already use
		// parent-content coordinates, including any overflow of a fixed height.
		geom[root.BoxID] = g
	}
	markerGeometry, err := markers.geometry(markerUsed, geom)
	if err != nil {
		return nil, err
	}
	return &FixedLayoutResult{
		Roots: append([]*LayoutNode(nil), roots...), Viewport: viewport, Geometry: geom, Markers: markerGeometry,
	}, nil
}
