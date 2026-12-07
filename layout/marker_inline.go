package layout

import "fmt"

// InlineMarker is a generated, indivisible inline item. Its advance is Width +
// Gap, with a soft break afterward, no preceding empty line, and no trimming of
// Gap at a line end. Align Baseline to the line and include Height in line sizing.
// Source typography is identified by Marker.Source, even in an anonymous group.
type InlineMarker struct {
	Marker  MarkerOccurrence
	Metrics MarkerMetrics
}

// MarkerPlacement is a marker's top-left corner in the requesting paragraph
// owner's content coordinates, excluding the following gap.
type MarkerPlacement struct {
	Marker BoxID
	X, Y   float32
}

// Intrinsic and final layout share this invocation-local cache. Font context
// belongs to the source item, not the normalized paragraph or marker leaf.
type markerMetrics struct {
	service MarkerMeasurer
	values  map[BoxID]MarkerMetrics
	fonts   map[BoxID]float32
}

func newMarkerMetrics(service MarkerMeasurer) *markerMetrics {
	if nilInterfaceValue(service) {
		service = nil
	}
	return &markerMetrics{service: service, values: map[BoxID]MarkerMetrics{}, fonts: map[BoxID]float32{}}
}

func (c *markerMetrics) resolveFonts(root *LayoutNode, fallback float32) {
	if root == nil {
		return
	}
	font := fallback
	if s := styleOrDefault(root.Style); s.FontSizePx > 0 {
		font = s.FontSizePx
	}
	if root.Marker != nil && root.Box != BoxMarker {
		c.fonts[root.BoxID] = font
	}
	for _, child := range root.Children {
		c.resolveFonts(child, font)
	}
}

func (c *markerMetrics) usedFonts(used UsedValuesTable) {
	for id, u := range used {
		c.fonts[id] = u.fontSizePx
	}
}

func (c *markerMetrics) validateFont(m MarkerOccurrence) error {
	if c == nil {
		return fmt.Errorf("item %d marker %d: %w", m.Item, m.ID, ErrMarkerServiceRequired)
	}
	font := c.fonts[m.Item]
	if !finite(font) || font <= 0 {
		return fmt.Errorf("item %d marker %d: %w: positive source font required", m.Item, m.ID, ErrInvalidList)
	}
	return nil
}

func (c *markerMetrics) get(m MarkerOccurrence) (MarkerMetrics, error) {
	if err := c.validateFont(m); err != nil {
		return MarkerMetrics{}, err
	}
	if v, ok := c.values[m.ID]; ok {
		return v, nil
	}
	if c.service == nil {
		return MarkerMetrics{}, fmt.Errorf("item %d marker %d: %w", m.Item, m.ID, ErrMarkerServiceRequired)
	}
	v, err := c.service.MeasureMarker(MarkerMeasureRequest{m, c.fonts[m.Item]})
	if err != nil {
		return MarkerMetrics{}, fmt.Errorf("item %d marker %d: %w", m.Item, m.ID, err)
	}
	if !validMarkerMetrics(v) {
		return MarkerMetrics{}, fmt.Errorf("item %d marker %d: %w: metrics %+v", m.Item, m.ID, ErrMarkerProtocol, v)
	}
	c.values[m.ID] = v
	return v, nil
}

func (c *markerMetrics) inline(group *LayoutNode) ([]InlineMarker, error) {
	var occurrences []MarkerOccurrence
	collectGroupMarkers(group, &occurrences)
	var items []InlineMarker
	for _, m := range occurrences {
		v, err := c.get(m)
		if err != nil {
			return nil, err
		}
		items = append(items, InlineMarker{m, v})
	}
	return items, nil
}

func (p *markerPass) inline(group *LayoutNode) ([]InlineMarker, error) {
	var metrics *markerMetrics
	if p != nil {
		metrics = p.metrics
	}
	return metrics.inline(group)
}

func (p *markerPass) acceptInside(owner BoxID, requested []InlineMarker, result InlineResult) error {
	if len(result.Markers) != len(requested) {
		return fmt.Errorf("%w: expected %d inside placements, got %d", ErrMarkerProtocol, len(requested), len(result.Markers))
	}
	if len(requested) != 0 && result.AllowsMarginCollapse {
		return fmt.Errorf("%w: inside marker line cannot collapse", ErrMarkerProtocol)
	}
	pending := make(map[BoxID]InlineMarker, len(requested))
	for _, item := range requested {
		pending[item.Marker.ID] = item
	}
	for _, placement := range result.Markers {
		item, ok := pending[placement.Marker]
		if !ok {
			return fmt.Errorf("%w: duplicate or foreign inside marker %d", ErrMarkerProtocol, placement.Marker)
		}
		delete(pending, placement.Marker)
		m := item.Metrics
		// Compare in the public float32 coordinate domain, including the rounded
		// advance, so ordinary fractional metrics do not fail on roundoff.
		endX, endY := placement.X+(m.Width+m.Gap), placement.Y+m.Height
		if !finite(placement.X) || !finite(placement.Y) || !finite(endX) || !finite(endY) || placement.X < 0 || placement.Y < 0 || endX > result.Extent.W || endY > result.Extent.H {
			return fmt.Errorf("item %d marker %d: %w: placement exceeds declared paragraph extent", item.Marker.Item, item.Marker.ID, ErrMarkerProtocol)
		}
		p.inside[item.Marker.ID] = MarkerGeometry{Item: item.Marker.Item, RelativeTo: owner, Rect: Rect{placement.X, placement.Y, m.Width, m.Height}}
	}
	return nil
}

func validateMarkerGeometry(g MarkerGeometry, geom LayoutGeometryTable) error {
	ox, oy, err := contentOffset(g.RelativeTo, 0, geom)
	if err != nil {
		return err
	}
	x, y := float64(g.Rect.X), float64(g.Rect.Y)
	w, h := float64(g.Rect.W), float64(g.Rect.H)
	for _, v := range []float64{x, y, x + w, y + h, float64(ox) + x, float64(oy) + y, float64(ox) + x + w, float64(oy) + y + h} {
		if !finite(float32(v)) {
			return fmt.Errorf("%w: translated marker bounds overflow", ErrMarkerProtocol)
		}
	}
	return nil
}
