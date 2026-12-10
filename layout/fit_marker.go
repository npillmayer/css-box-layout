package layout

import (
	"fmt"
	"maps"
	"slices"
)

type fitMarker struct {
	occurrence    MarkerOccurrence
	group, target BoxID // target is an outside anchor owner; zero means fallback
}

type fitOutsideMarker struct {
	occurrence MarkerOccurrence
	target     BoxID
	metrics    MarkerMetrics
}

func firstFitContent(n *LayoutNode) BoxID {
	if n.Box == BoxTable {
		return n.BoxID
	}
	if isInlineOnlyBlockContainer(n) {
		return n.Children[0].BoxID
	}
	if len(n.Children) > 0 {
		return firstFitContent(n.Children[0])
	}
	return 0
}

func (p *fitProgram) initMarkers() {
	p.markers = map[BoxID]fitMarker{}
	p.markerOrder = nil
	var walk func(*LayoutNode)
	walk = func(n *LayoutNode) {
		if n.Marker != nil && n.Box != BoxMarker && n.Marker.Position == ListPositionOutside {
			target := outsideTarget(n)
			group := firstFitContent(n)
			if target != 0 {
				group = p.nodes[target].Children[0].BoxID
			}
			m := *n.Marker
			p.markers[m.ID] = fitMarker{m, group, target}
			p.markerOrder = append(p.markerOrder, m.ID)
		}
		if n.Box == BoxAnonymousInline {
			var inside []MarkerOccurrence
			collectGroupMarkers(n, &inside)
			for _, m := range inside {
				p.markers[m.ID] = fitMarker{occurrence: m, group: n.BoxID}
				p.markerOrder = append(p.markerOrder, m.ID)
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(p.tree)
}

func (p *fitProgram) retainedMarkers(consumed map[BoxID]bool) map[BoxID]bool {
	out := map[BoxID]bool{}
	for id := range p.markers {
		if consumed[id] {
			out[id] = true
		}
	}
	return out
}

func (f *StructuralFitter) markerMetrics() *markerMetrics {
	m := newMarkerMetrics(f.options.Markers)
	for item, font := range f.program.markerFonts {
		if font == 0 {
			font = f.options.FontSizePx
		}
		m.fonts[item] = font
	}
	return m
}

func (r *fitRun) paragraphMarkers(req *ParagraphFitRequest, consumed map[BoxID]bool) ([]fitOutsideMarker, error) {
	p := r.fitter.program
	var outside []fitOutsideMarker
	for _, id := range p.markerOrder {
		m := p.markers[id]
		if m.group != req.Group {
			continue
		}
		if consumed[id] {
			if m.occurrence.Position == ListPositionInside {
				req.ConsumedMarkers = append(req.ConsumedMarkers, id)
			}
			continue
		}
		metrics, err := r.metrics.get(m.occurrence)
		if err != nil {
			return nil, err
		}
		if m.occurrence.Position == ListPositionInside {
			req.Markers = append(req.Markers, InlineMarker{m.occurrence, metrics})
		} else {
			outside = append(outside, fitOutsideMarker{m.occurrence, m.target, metrics})
			if m.target != 0 {
				req.FirstLine = FirstLineMinimum{true, metrics.Baseline, metrics.Height - metrics.Baseline}
			}
		}
	}
	return outside, nil
}

func freezeFitMarkers(req ParagraphFitRequest, choice *fitChoice) error {
	choice.Markers = slices.Clone(choice.Markers)
	n := len(choice.Markers)
	if n > len(req.Markers) || choice.Complete && n != len(req.Markers) {
		return fmt.Errorf("%w: %w: incomplete or repeated marker consumption", ErrFitProtocol, ErrMarkerProtocol)
	}
	// Validate the newly consumed source-order prefix; physical order may differ.
	selected := slices.Clone(req.Markers[:n])
	p := &markerPass{targets: map[BoxID]FirstLineMinimum{req.Owner: req.FirstLine}, anchors: map[BoxID]FirstLineAnchor{}, inside: MarkerGeometryTable{}}
	result := InlineResult{Extent: choice.Extent, Markers: choice.Markers, FirstLine: choice.FirstLine, AllowsMarginCollapse: choice.AllowsMarginCollapse}
	if err := p.acceptAnchor(req.Owner, result); err != nil {
		return fmt.Errorf("%w: %w", ErrFitProtocol, err)
	}
	if err := p.acceptInside(req.Owner, selected, result); err != nil {
		return fmt.Errorf("%w: %w", ErrFitProtocol, err)
	}
	choice.inside = selected
	return nil
}

// Markers returns copied rectangles for occurrences consumed in this fragment,
// including markers in accepted atomic interiors. RelativeTo names a content
// origin in Geometry; zero denotes the receiver, as in paragraph-only scopes.
func (a FitAlternative) Markers() MarkerGeometryTable {
	if a.result == nil {
		return nil
	}
	return maps.Clone(a.result.markers)
}

// Markers returns copied marker rectangles in the frozen interior's coordinate
// system, resolved against this atomic fragment's Geometry.
func (a AtomicFragment) Markers() MarkerGeometryTable {
	if a.interior == nil {
		return nil
	}
	return maps.Clone(a.interior.markers)
}

// Replay imposes only the constraints consumed in this fragment; services are
// absent. Inside placements are already frozen relative to their group owner.
func replayMarkerPass(paragraphs []ParagraphFragment) *markerPass {
	p := &markerPass{targets: map[BoxID]FirstLineMinimum{}, fallbacks: map[BoxID]float32{}, anchors: map[BoxID]FirstLineAnchor{}, inside: MarkerGeometryTable{}}
	for _, group := range paragraphs {
		for _, m := range group.outside {
			p.items = append(p.items, layoutMarker{m.occurrence, m.target, m.metrics})
			if m.target == 0 {
				p.fallbacks[m.occurrence.Item] = m.metrics.Height
			} else {
				p.targets[m.target] = FirstLineMinimum{true, m.metrics.Baseline, m.metrics.Height - m.metrics.Baseline}
			}
		}
	}
	return p
}

func frozenInsideGeometry(p ParagraphFragment) MarkerGeometryTable {
	out := MarkerGeometryTable{}
	for _, m := range p.markers {
		for _, placement := range p.placements {
			if placement.Marker == m.Marker.ID {
				out[placement.Marker] = MarkerGeometry{Item: m.Marker.Item, RelativeTo: p.Owner, Rect: Rect{placement.X, placement.Y, m.Metrics.Width, m.Metrics.Height}}
			}
		}
	}
	return out
}
