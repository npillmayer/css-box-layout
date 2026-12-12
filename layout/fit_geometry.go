package layout

import (
	"fmt"
	"maps"
	"slices"
)

// Geometry returns copied, fragment-specific rectangles. RelativeTo names the
// parent content origin; zero denotes the receiving rectangle. Only selected
// containers and consumed atomics have rectangles; paragraph positions are in
// Paragraphs. Original source geometry is never modified.
func (a FitAlternative) Geometry() LayoutGeometryTable {
	if a.result == nil {
		return nil
	}
	return maps.Clone(a.result.geometry)
}

// UsedValues returns resolved values for selected material, with crossed top or
// bottom edges omitted. Use these facts with source paint, not source edge widths.
func (a FitAlternative) UsedValues() UsedValuesTable {
	if a.result == nil {
		return nil
	}
	return maps.Clone(a.result.used)
}

func cloneFitParagraphs(input []ParagraphFragment) []ParagraphFragment {
	out := slices.Clone(input)
	for i := range out {
		out[i].Output = out[i].Output.Clone()
		out[i].atomics = slices.Clone(out[i].atomics)
		out[i].markers = slices.Clone(out[i].markers)
		out[i].placements = slices.Clone(out[i].placements)
		out[i].outside = slices.Clone(out[i].outside)
	}
	return out
}

// Replay only frozen paragraphs and table geometry. Pruning atomic descendants
// prevents FlowLayout from re-realizing them; accepted interiors are merged below.
type fitReplay struct {
	customs    map[BoxID]Box
	paragraphs map[BoxID]ParagraphFragment
	tables     map[BoxID]*fitTableFragment
}

func (p fitReplay) LayoutInline(req InlineRequest) (InlineResult, error) {
	a, ok := p.paragraphs[req.Group.BoxID]
	if !ok {
		return InlineResult{}, fmt.Errorf("%w: missing selected paragraph", ErrFitProtocol)
	}
	return InlineResult{Extent: a.Extent, TextBounds: &a.TextBounds, FirstLine: a.firstLine, AllowsMarginCollapse: a.allowsMarginCollapse}, nil
}

func (r *fitRun) fragmentGeometry(s fitState) (*fitResult, bool, error) {
	result := &fitResult{customs: maps.Clone(s.customs), customSelections: maps.Clone(s.customSelections), fragments: slices.Clone(s.paragraphs), containers: slices.Clone(s.containers), used: UsedValuesTable{}, geometry: LayoutGeometryTable{}, markers: MarkerGeometryTable{}}
	if !s.progress {
		return result, true, nil
	}
	containers := make(map[BoxID]ContainerFragment, len(s.containers))
	for _, c := range s.containers {
		containers[c.Box] = c
	}
	paragraphs := fitReplay{customs: s.customs, paragraphs: map[BoxID]ParagraphFragment{}, tables: map[BoxID]*fitTableFragment{}}
	for _, p := range s.paragraphs {
		paragraphs.paragraphs[p.Group] = p
	}
	for _, table := range s.tables {
		paragraphs.tables[table.box] = table
	}
	var prune func(*LayoutNode) *LayoutNode
	prune = func(n *LayoutNode) *LayoutNode {
		if table := paragraphs.tables[n.BoxID]; table != nil {
			maps.Copy(result.used, table.used)
			return n // Immutable full structure; replay consumes frozen geometry.
		}
		c, block := containers[n.BoxID]
		_, group := paragraphs.paragraphs[n.BoxID]
		if !block && !group {
			return nil
		}
		copy := *n
		copy.Children = nil
		style := styleOrDefault(n.Style)
		style.List = nil
		copy.Style, copy.Marker = &style, nil
		u := r.used[n.BoxID]
		if block {
			if !c.First {
				u.Margin.Top, u.Padding.Top, u.Border.Top = 0, 0, 0
			}
			if !c.Last {
				u.Margin.Bottom, u.Padding.Bottom, u.Border.Bottom = 0, 0, 0
			}
			for _, child := range n.Children {
				if kept := prune(child); kept != nil {
					copy.Children = append(copy.Children, kept)
				}
			}
		}
		result.used[n.BoxID] = u
		return &copy
	}
	root := prune(r.fitter.program.tree)
	markers := replayMarkerPass(s.paragraphs)
	if _, err := layoutBlockContainer(root, result.used, result.geometry, paragraphs, nil, true, markers); err != nil {
		return nil, false, fmt.Errorf("%w: fragment layout: %w", ErrInvalidFit, err)
	}
	g := result.geometry[root.BoxID]
	u := result.used[root.BoxID]
	g.Frame.X += u.Margin.Left
	g.Frame.Y += u.Margin.Top
	g.Content.X += u.Margin.Left
	g.Content.Y += u.Margin.Top
	result.geometry[root.BoxID] = g
	if root.Box == BoxTable {
		if err := placeTableContent(root.BoxID, u, result.geometry); err != nil {
			return nil, false, fmt.Errorf("%w: %w", ErrInvalidFit, err)
		}
		g = result.geometry[root.BoxID]
	}
	var err error
	result.markers, err = markers.geometry(result.used, result.geometry)
	if err != nil {
		return nil, false, err
	}
	for _, paragraph := range result.fragments {
		maps.Copy(result.markers, frozenInsideGeometry(paragraph))
	}
	for i := range result.containers {
		c := &result.containers[i]
		u := result.used[c.Box]
		c.Geometry, c.Edges = result.geometry[c.Box], BoxEdges{u.Margin, u.Padding, u.Border}
	}
	for _, p := range result.fragments {
		for _, a := range p.atomics {
			maps.Copy(result.used, a.interior.used)
			maps.Copy(result.geometry, a.interior.geometry)
			maps.Copy(result.markers, a.interior.markers)
			if err := placeAtomics([]AtomicPlacement{a.placement}, map[BoxID]RealizedAtomic{a.Item().BoxID: a.Item()}, a.owner, result.geometry); err != nil {
				return nil, false, fmt.Errorf("%w: %w", ErrFitProtocol, err)
			}
		}
	}
	// Root margins advance within the receiver, without collapsing against a
	// previous/next frame. Physical descendants also count, even if signed margins
	// make the containing block shorter than their occupied bounds.
	w, h := max(float32(0), g.Frame.X+g.Frame.W+u.Margin.Right), max(float32(0), g.Frame.Y+g.Frame.H+u.Margin.Bottom)
	fits := true
	var allocation, content boundsUnion
	seed := Rect{W: w, H: h}
	if err := allocation.add(seed, 0, 0); err != nil {
		return nil, false, err
	}
	if err := content.add(seed, 0, 0); err != nil {
		return nil, false, err
	}
	include := func(rect Rect) error {
		if err := allocation.add(rect, 0, 0); err != nil {
			return err
		}
		if err := content.add(rect, 0, 0); err != nil {
			return err
		}
		if !finite(rect.X) || !finite(rect.Y) || !finite(rect.W) || !finite(rect.H) || !finite(rect.X+rect.W) || !finite(rect.Y+rect.H) || rect.W < 0 || rect.H < 0 {
			return fmt.Errorf("%w: invalid fragment bounds", ErrInvalidFit)
		}
		if rect.X < 0 || !r.req.DeferVerticalBounds && rect.Y < 0 {
			fits = false
		}
		w, h = max(w, rect.X+rect.W), max(h, rect.Y+rect.H)
		return nil
	}
	for _, g := range result.geometry {
		x, y := fitContentOrigin(g.RelativeTo, result.geometry)
		frame := g.Frame
		frame.X += x
		frame.Y += y
		if err := include(frame); err != nil {
			return nil, false, err
		}
	}
	includeText := func(p ParagraphFragment) error {
		x, y := fitContentOrigin(p.Owner, result.geometry)
		b := p.TextBounds
		if err := content.add(b, float64(x), float64(y)); err != nil {
			return err
		}
		// An atomic interior was completed without finite checks. Restore its
		// own policy here; an enclosing owner's permission cannot escape inward.
		width := result.used[p.Owner].ContentWidth
		if p.Extent.W > width || !p.AllowTextOverflow && !textFitsWidth(b, width) {
			fits = false
		}
		left, top := float64(x)+float64(b.X), float64(y)+float64(b.Y)
		right, bottom := left+float64(b.W), top+float64(b.H)
		if !p.AllowTextOverflow && (left < 0 || right > float64(r.req.Width)) {
			fits = false
		}
		if !r.req.DeferVerticalBounds && (top < 0 || bottom > float64(r.req.Height)) {
			fits = false
		}
		return nil
	}
	for i := range result.fragments {
		p := &result.fragments[i]
		p.X, p.Y = fitContentOrigin(p.Owner, result.geometry)
		if err := include(Rect{p.X, p.Y, p.Extent.W, p.Extent.H}); err != nil {
			return nil, false, err
		}
		if err := includeText(*p); err != nil {
			return nil, false, err
		}
		for _, a := range p.atomics {
			// Check every interior paragraph's actual bounds as well as boxes.
			for _, inner := range a.interior.paragraphs {
				x, y := fitContentOrigin(inner.Owner, result.geometry)
				if err := include(Rect{x, y, inner.Extent.W, inner.Extent.H}); err != nil {
					return nil, false, err
				}
				if err := includeText(inner); err != nil {
					return nil, false, err
				}
			}
		}
	}
	for _, marker := range result.markers {
		if err := validateMarkerGeometry(marker, result.geometry); err != nil {
			return nil, false, err
		}
		x, y := fitContentOrigin(marker.RelativeTo, result.geometry)
		rect := marker.Rect
		rect.X += x
		rect.Y += y
		if err := include(rect); err != nil {
			return nil, false, err
		}
	}
	for id, box := range s.customs {
		x, y := fitContentOrigin(id, result.geometry)
		if err := box.includeBounds(&allocation, &content, float64(x), float64(y)); err != nil {
			return nil, false, fmt.Errorf("%w: custom bounds: %w", ErrInvalidFit, err)
		}
		if !boxFitsAt(box, r.req.Width, r.req.Height, float64(x), float64(y), r.req.DeferVerticalBounds) {
			fits = false
		}
	}
	if !finite(w) || !finite(h) {
		return nil, false, fmt.Errorf("%w: fragment extent overflow", ErrInvalidFit)
	}
	result.extent = InlineExtent{w, h}
	result.allocationBounds, err = allocation.rect()
	if err != nil {
		return nil, false, err
	}
	result.contentBounds, err = content.rect()
	if err != nil {
		return nil, false, err
	}
	if owner := r.fitter.program.paragraphOwner; owner != 0 {
		// The envelope exists only for ordinary used-value/flow replay. Source
		// paragraph ownership is retained, but its coordinate origin is now the
		// receiver. Atomic roots must not refer to an unpublished geometry entry.
		ox, oy := fitContentOrigin(owner, result.geometry)
		for id, marker := range result.markers {
			if marker.RelativeTo == owner {
				marker.RelativeTo = 0
				marker.Rect.X += ox
				marker.Rect.Y += oy
				result.markers[id] = marker
			}
		}
		delete(result.geometry, owner)
		delete(result.used, owner)
		result.containers = nil
		for id, geometry := range result.geometry {
			if geometry.RelativeTo == owner {
				geometry.RelativeTo = 0
				result.geometry[id] = geometry
			}
		}
	}
	return result, fits && w <= r.req.Width && (r.req.DeferVerticalBounds || h <= r.req.Height), nil
}

func fitContentOrigin(id BoxID, geometry LayoutGeometryTable) (x, y float32) {
	for id != 0 {
		g := geometry[id]
		x += g.Content.X
		y += g.Content.Y
		id = g.RelativeTo
	}
	return
}
