package layout

import (
	"errors"
	"fmt"
)

// MarkerOccurrence identifies generated material in the build's BoxID domain.
// Source is the source item, including zero; it is not a new text occurrence.
type MarkerOccurrence struct {
	ID, Item BoxID
	Source   NodeID
	Type     ListMarkerType
	Position ListMarkerPosition
}

// MarkerMeasureRequest pairs a generated occurrence with its source font size.
type MarkerMeasureRequest struct {
	Marker     MarkerOccurrence
	FontSizePx float32 // effective source font; finite and positive
}

// MarkerMetrics are CSS-pixel layout dimensions, not ink bounds. Baseline is
// measured from the top; Gap follows an inside marker's advance or separates
// an outside marker from the item border.
type MarkerMetrics struct{ Width, Height, Baseline, Gap float32 }

// MarkerMeasurer is pure and width independent. Requests and results are values;
// no service or render payload is retained by layout results.
// Nil or typed-nil services report ErrMarkerServiceRequired when measurement is
// needed. Shared services must support concurrent calls by independent layouts.
type MarkerMeasurer interface {
	MeasureMarker(MarkerMeasureRequest) (MarkerMetrics, error)
}

// FirstLineMinimum requires a first line even for an empty paragraph and even
// when both minima are zero. Active lines cannot certify margin collapse.
type FirstLineMinimum struct {
	Active       bool
	Above, Below float32
}

// FirstLineAnchor is relative to the paragraph owner's content origin. Inactive
// requests require a zero anchor. Active requests require 0 <= Top <= Baseline
// <= Bottom <= Extent.H and at least the requested ascent/descent.
type FirstLineAnchor struct {
	Present               bool
	Top, Baseline, Bottom float32
}

// MarkerGeometry has a single authority, separate from ordinary box geometry.
// RelativeTo names a content origin: the item for outside markers, the normalized
// paragraph owner (possibly anonymous) for inside markers.
type MarkerGeometry struct {
	Item, RelativeTo BoxID
	Rect             Rect
}

// MarkerGeometryTable indexes placed markers by [MarkerOccurrence.ID].
type MarkerGeometryTable map[BoxID]MarkerGeometry

var (
	ErrMarkerServiceRequired = errors.New("marker measurer required")
	ErrMarkerProtocol        = errors.New("invalid marker service result")
)

// Validate the shared box/marker namespace before callbacks. Existing non-list
// identity validation remains with each pass; a visible list requires unique,
// nonzero identities throughout its input forest.
func validateMarkerTrees(roots ...*LayoutNode) error {
	return validateMarkerTreesWithDetached(nil, roots...)
}

// Only private paragraph projection may supply a detached leading inside leaf;
// public whole-tree entry points still require its principal in the input.
func validateMarkerTreesWithDetached(detached *MarkerOccurrence, roots ...*LayoutNode) error {
	seen := map[BoxID]*LayoutNode{}
	nodes := map[*LayoutNode]bool{}
	principals := map[BoxID]*LayoutNode{}
	var leaves []*LayoutNode
	invalidID := false
	var walk func(*LayoutNode) error
	walk = func(n *LayoutNode) error {
		if n == nil {
			return nil
		}
		if nodes[n] {
			return fmt.Errorf("%w: repeated tree node %d", ErrInvalidList, n.BoxID)
		}
		nodes[n] = true
		if err := validateListNode(n); err != nil {
			return fmt.Errorf("box %d: %w", n.BoxID, err)
		}
		invalidID = invalidID || n.BoxID == 0 || seen[n.BoxID] != nil
		seen[n.BoxID] = n
		if n.Box == BoxMarker {
			leaves = append(leaves, n)
		} else if m := n.Marker; m != nil {
			if principals[m.ID] != nil {
				return fmt.Errorf("%w: repeated marker %d", ErrInvalidList, m.ID)
			}
			principals[m.ID] = n
		}
		for _, c := range n.Children {
			if err := walk(c); err != nil {
				return err
			}
		}
		return nil
	}
	for _, r := range roots {
		if err := walk(r); err != nil {
			return err
		}
	}
	if (len(principals) != 0 || detached != nil) && invalidID {
		return fmt.Errorf("%w: zero or duplicate box/marker identity", ErrInvalidList)
	}
	for id, item := range principals {
		leaf := seen[id]
		if item.Marker.Position == ListPositionOutside {
			if leaf != nil {
				return fmt.Errorf("%w: outside marker %d collides with a box", ErrInvalidList, id)
			}
		} else if leaf == nil || leaf.Box != BoxMarker || leaf.Marker != item.Marker || firstInsideLeaf(item) != leaf {
			return fmt.Errorf("%w: item %d marker %d must be the first generated inline leaf", ErrInvalidList, item.BoxID, id)
		}
	}
	for _, leaf := range leaves {
		item := principals[leaf.BoxID]
		if item == nil && leaf.Marker == detached {
			if detached.Item == 0 || seen[detached.Item] != nil || principals[detached.Item] != nil {
				return fmt.Errorf("%w: detached marker source must be outside the paragraph scope", ErrInvalidList)
			}
			continue
		}
		if item == nil || item.Marker != leaf.Marker {
			return fmt.Errorf("%w: orphan marker leaf %d", ErrInvalidList, leaf.BoxID)
		}
	}
	return nil
}

// Inside generation precedes normalization: either the principal owns the group,
// or its first anonymous block does. No source inline can precede the leaf.
func firstInsideLeaf(item *LayoutNode) *LayoutNode {
	owner := item
	if !isInlineOnlyBlockContainer(owner) {
		if len(owner.Children) == 0 || owner.Children[0] == nil || owner.Children[0].Box != BoxAnonymousBlock {
			return nil
		}
		owner = owner.Children[0]
	}
	if !isInlineOnlyBlockContainer(owner) || len(owner.Children[0].Children) == 0 {
		return nil
	}
	return owner.Children[0].Children[0]
}

type layoutMarker struct {
	occurrence MarkerOccurrence
	target     BoxID // paragraph owner; zero means item-content-start fallback
	metrics    MarkerMetrics
}

// One scratch object spans the complete layout invocation, including fixed
// forests and atomic interiors. Selection precedes all external callbacks.
type markerPass struct {
	items     []layoutMarker
	targets   map[BoxID]FirstLineMinimum
	fallbacks map[BoxID]float32
	anchors   map[BoxID]FirstLineAnchor
	metrics   *markerMetrics
	inside    MarkerGeometryTable
}

func newMarkerPass(roots ...*LayoutNode) *markerPass {
	p := &markerPass{targets: map[BoxID]FirstLineMinimum{}, fallbacks: map[BoxID]float32{}, anchors: map[BoxID]FirstLineAnchor{}, inside: MarkerGeometryTable{}}
	var walk func(*LayoutNode)
	walk = func(n *LayoutNode) {
		if n == nil {
			return
		}
		if n.Marker != nil && n.Box != BoxMarker {
			target := BoxID(0)
			if n.Marker.Position == ListPositionOutside {
				target = outsideTarget(n)
			}
			p.items = append(p.items, layoutMarker{occurrence: *n.Marker, target: target})
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	for _, root := range roots {
		walk(root)
	}
	return p
}

func outsideTarget(item *LayoutNode) BoxID {
	for n := item; n != nil; {
		if isInlineOnlyBlockContainer(n) {
			return n.BoxID
		}
		if len(n.Children) == 0 {
			return 0
		}
		c := n.Children[0]
		if c == nil || !IsBlockLevel(c.Box) || c.EstablishesBFC || c.Replaced != nil || styleOrDefault(c.Style).List != nil {
			return 0
		}
		n = c
	}
	return 0
}

func (p *markerPass) measure(used UsedValuesTable, service MarkerMeasurer) error {
	if p.metrics == nil {
		p.metrics = newMarkerMetrics(service)
	}
	p.metrics.usedFonts(used)
	// Check all source contexts before invoking any final-layout services.
	for _, item := range p.items {
		if err := p.metrics.validateFont(item.occurrence); err != nil {
			return err
		}
	}
	for i := range p.items {
		item := &p.items[i]
		m := item.occurrence
		metrics, err := p.metrics.get(m)
		if err != nil {
			return err
		}
		item.metrics = metrics
		if m.Position == ListPositionInside {
			continue
		}
		if item.target == 0 {
			p.fallbacks[m.Item] = metrics.Height
		} else {
			p.targets[item.target] = FirstLineMinimum{true, metrics.Baseline, metrics.Height - metrics.Baseline}
		}
	}
	return nil
}

func validMarkerMetrics(m MarkerMetrics) bool {
	return finite(m.Width) && finite(m.Height) && finite(m.Baseline) && finite(m.Gap) &&
		m.Width >= 0 && m.Height >= 0 && m.Gap >= 0 && m.Baseline >= 0 && m.Baseline <= m.Height && finite(m.Width+m.Gap)
}

func (p *markerPass) minimum(owner BoxID) FirstLineMinimum {
	if p == nil {
		return FirstLineMinimum{}
	}
	return p.targets[owner]
}

func (p *markerPass) acceptAnchor(owner BoxID, result InlineResult) error {
	min, a := p.minimum(owner), result.FirstLine
	if !min.Active {
		if a != (FirstLineAnchor{}) {
			return fmt.Errorf("%w: unexpected first-line anchor", ErrMarkerProtocol)
		}
		return nil
	}
	if !a.Present || !finite(a.Top) || !finite(a.Baseline) || !finite(a.Bottom) || a.Top < 0 || a.Baseline < a.Top || a.Bottom < a.Baseline || a.Bottom > result.Extent.H || a.Baseline-a.Top < min.Above || a.Bottom-a.Baseline < min.Below || result.AllowsMarginCollapse {
		err := fmt.Errorf("%w: first-line anchor/minimum or collapse certificate", ErrMarkerProtocol)
		for _, item := range p.items {
			if item.target == owner {
				return fmt.Errorf("item %d marker %d: %w", item.occurrence.Item, item.occurrence.ID, err)
			}
		}
		return err
	}
	p.anchors[owner] = a
	return nil
}

func (p *markerPass) fallback(item BoxID, interior blockContentResult) blockContentResult {
	if p != nil {
		if h := p.fallbacks[item]; h > 0 {
			interior.Height = max(interior.Height, h)
			interior.Through = false
		}
	}
	return interior
}

// Resolve final collapsed child origins, after all block/atomic placement.
func contentOffset(from, to BoxID, geom LayoutGeometryTable) (float32, float32, error) {
	var x, y float64
	seen := map[BoxID]bool{}
	for from != to {
		g, ok := geom[from]
		if from == 0 || !ok || seen[from] {
			return 0, 0, fmt.Errorf("%w: invalid coordinate ancestry", ErrInvalidList)
		}
		seen[from] = true
		x += float64(g.Content.X)
		y += float64(g.Content.Y)
		if !finiteCSS(x) || !finiteCSS(y) {
			return 0, 0, fmt.Errorf("%w: translated content origin overflow", ErrMarkerProtocol)
		}
		from = g.RelativeTo
	}
	return float32(x), float32(y), nil
}

func (p *markerPass) geometry(used UsedValuesTable, geom LayoutGeometryTable) (MarkerGeometryTable, error) {
	out := make(MarkerGeometryTable, len(p.items))
	for _, item := range p.items {
		m, metrics := item.occurrence, item.metrics
		if m.Position == ListPositionInside {
			g, ok := p.inside[m.ID]
			if !ok {
				return nil, fmt.Errorf("item %d marker %d: %w: missing inside placement", m.Item, m.ID, ErrMarkerProtocol)
			}
			if err := validateMarkerGeometry(g, geom); err != nil {
				return nil, fmt.Errorf("item %d marker %d: %w", m.Item, m.ID, err)
			}
			out[m.ID] = g
			continue
		}
		u := used[m.Item]
		x := -(float64(u.Border.Left) + float64(u.Padding.Left) + float64(metrics.Gap) + float64(metrics.Width))
		var y float64
		if item.target != 0 {
			_, dy, err := contentOffset(item.target, m.Item, geom)
			if err != nil {
				return nil, fmt.Errorf("item %d marker %d: %w", m.Item, m.ID, err)
			}
			a, ok := p.anchors[item.target]
			if !ok {
				return nil, fmt.Errorf("item %d marker %d: %w: missing target anchor", m.Item, m.ID, ErrMarkerProtocol)
			}
			y = float64(dy) + float64(a.Baseline) - float64(metrics.Baseline)
		}
		ox, oy, err := contentOffset(m.Item, 0, geom)
		if err != nil {
			return nil, fmt.Errorf("item %d marker %d: %w", m.Item, m.ID, err)
		}
		for _, v := range []float64{x, y, x + float64(metrics.Width), y + float64(metrics.Height), float64(ox) + x, float64(oy) + y, float64(ox) + x + float64(metrics.Width), float64(oy) + y + float64(metrics.Height)} {
			if !finiteCSS(v) {
				return nil, fmt.Errorf("item %d marker %d: %w: coordinate overflow", m.Item, m.ID, ErrMarkerProtocol)
			}
		}
		out[m.ID] = MarkerGeometry{Item: m.Item, RelativeTo: m.Item, Rect: Rect{float32(x), float32(y), metrics.Width, metrics.Height}}
	}
	return out, nil
}
