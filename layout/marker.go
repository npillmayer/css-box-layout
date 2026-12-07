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

type MarkerMeasureRequest struct {
	Marker     MarkerOccurrence
	FontSizePx float32 // effective source font; finite and positive
}

// MarkerMetrics are CSS-pixel layout dimensions, not ink bounds. Baseline is
// measured from the top; Gap separates an outside marker from the item border.
type MarkerMetrics struct{ Width, Height, Baseline, Gap float32 }

// MarkerMeasurer is pure and width independent. Requests and results are values;
// no service or render payload is retained by layout results.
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
// RelativeTo names a content origin; outside markers use their owning item.
type MarkerGeometry struct {
	Item, RelativeTo BoxID
	Rect             Rect
}
type MarkerGeometryTable map[BoxID]MarkerGeometry

var (
	ErrMarkerServiceRequired = errors.New("marker measurer required")
	ErrMarkerProtocol        = errors.New("invalid marker service result")
)

// Validate the shared box/marker namespace before callbacks. Existing non-list
// identity validation remains with each pass; a visible list requires unique,
// nonzero identities throughout its input forest.
func validateMarkerTrees(roots ...*LayoutNode) error {
	seen := map[BoxID]bool{}
	nodes := map[*LayoutNode]bool{}
	visible, invalidID := false, false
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
		invalidID = invalidID || n.BoxID == 0 || seen[n.BoxID]
		seen[n.BoxID] = true
		if m := n.Marker; m != nil {
			visible = true
			invalidID = invalidID || seen[m.ID]
			seen[m.ID] = true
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
	if visible && invalidID {
		return fmt.Errorf("%w: zero or duplicate box/marker identity", ErrInvalidList)
	}
	return nil
}

type outsideMarker struct {
	occurrence MarkerOccurrence
	target     BoxID // paragraph owner; zero means item-content-start fallback
	metrics    MarkerMetrics
}

// One scratch object spans the complete layout invocation, including fixed
// forests and atomic interiors. Selection precedes all external callbacks.
type markerPass struct {
	items     []outsideMarker
	targets   map[BoxID]FirstLineMinimum
	fallbacks map[BoxID]float32
	anchors   map[BoxID]FirstLineAnchor
}

func newMarkerPass(roots ...*LayoutNode) *markerPass {
	p := &markerPass{targets: map[BoxID]FirstLineMinimum{}, fallbacks: map[BoxID]float32{}, anchors: map[BoxID]FirstLineAnchor{}}
	var walk func(*LayoutNode)
	walk = func(n *LayoutNode) {
		if n == nil {
			return
		}
		if n.Marker != nil {
			p.items = append(p.items, outsideMarker{occurrence: *n.Marker, target: outsideTarget(n)})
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
	// Check all source contexts before invoking any service.
	for _, item := range p.items {
		font := used[item.occurrence.Item].fontSizePx
		if !finite(font) || font <= 0 {
			return fmt.Errorf("item %d marker %d: %w: positive source font required", item.occurrence.Item, item.occurrence.ID, ErrInvalidList)
		}
	}
	for i := range p.items {
		item := &p.items[i]
		m := item.occurrence
		if service == nil {
			return fmt.Errorf("item %d marker %d: %w", m.Item, m.ID, ErrMarkerServiceRequired)
		}
		metrics, err := service.MeasureMarker(MarkerMeasureRequest{m, used[m.Item].fontSizePx})
		if err != nil {
			return fmt.Errorf("item %d marker %d: %w", m.Item, m.ID, err)
		}
		if !validMarkerMetrics(metrics) {
			return fmt.Errorf("item %d marker %d: %w: metrics %+v", m.Item, m.ID, ErrMarkerProtocol, metrics)
		}
		item.metrics = metrics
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
		if !finite(float32(x)) || !finite(float32(y)) {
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
			if !finite(float32(v)) {
				return nil, fmt.Errorf("item %d marker %d: %w: coordinate overflow", m.Item, m.ID, ErrMarkerProtocol)
			}
		}
		out[m.ID] = MarkerGeometry{Item: m.Item, RelativeTo: m.Item, Rect: Rect{float32(x), float32(y), metrics.Width, metrics.Height}}
	}
	return out, nil
}
