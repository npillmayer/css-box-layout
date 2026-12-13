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

// Replay uses only the chosen paragraphs and completed interiors. No adapter
// is asked to lay out the same content again while exploring a candidate.
type fitReplay struct {
	customs    map[BoxID]CustomSelection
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
	result := &fitResult{
		customSelections: maps.Clone(s.customSelections),
		fragments:        slices.Clone(s.paragraphs),
		containers:       slices.Clone(s.containers),
		used:             UsedValuesTable{}, geometry: LayoutGeometryTable{}, markers: MarkerGeometryTable{},
	}
	if !s.progress {
		return result, true, nil
	}
	replay := fitReplay{
		customs:    result.customSelections,
		paragraphs: make(map[BoxID]ParagraphFragment, len(s.paragraphs)),
		tables:     make(map[BoxID]*fitTableFragment, len(s.tables)),
	}
	for _, p := range s.paragraphs {
		replay.paragraphs[p.Group] = p
	}
	for _, table := range s.tables {
		replay.tables[table.box] = table
	}
	root := r.fragmentTree(result, replay)
	if err := result.layoutFragment(root, replay); err != nil {
		return nil, false, err
	}
	fits, err := result.checkBounds(root.BoxID, r.req)
	if err != nil {
		return nil, false, err
	}
	if owner := r.fitter.program.paragraphOwner; owner != 0 {
		result.removeParagraphOwner(owner)
	}
	return result, fits, nil
}

// Keep just the selected containers and groups, omitting edges already paid
// for or deferred to the next fragment. Paragraphs replay as leaves so the
// block pass cannot lay out their accepted atomics a second time.
func (r *fitRun) fragmentTree(result *fitResult, replay fitReplay) *LayoutNode {
	containers := make(map[BoxID]ContainerFragment, len(result.containers))
	for _, c := range result.containers {
		containers[c.Box] = c
	}
	var prune func(*LayoutNode) *LayoutNode
	prune = func(n *LayoutNode) *LayoutNode {
		if table := replay.tables[n.BoxID]; table != nil {
			maps.Copy(result.used, table.used)
			return n // Immutable full structure; replay consumes frozen geometry.
		}
		c, block := containers[n.BoxID]
		_, group := replay.paragraphs[n.BoxID]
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
	return prune(r.fitter.program.tree)
}

func (result *fitResult) layoutFragment(root *LayoutNode, replay fitReplay) error {
	markers := replayMarkerPass(result.fragments)
	if _, err := layoutBlockContainer(root, result.used, result.geometry, replay, nil, true, markers); err != nil {
		return fmt.Errorf("%w: fragment layout: %w", ErrInvalidFit, err)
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
			return fmt.Errorf("%w: %w", ErrInvalidFit, err)
		}
	}
	var err error
	result.markers, err = markers.geometry(result.used, result.geometry)
	if err != nil {
		return err
	}
	for _, paragraph := range result.fragments {
		maps.Copy(result.markers, frozenInsideGeometry(paragraph))
	}
	for i := range result.containers {
		c := &result.containers[i]
		u := result.used[c.Box]
		c.Geometry, c.Edges = result.geometry[c.Box], BoxEdges{u.Margin, u.Padding, u.Border}
	}
	return result.placeFrozenAtomics()
}

func (result *fitResult) placeFrozenAtomics() error {
	for _, p := range result.fragments {
		for _, a := range p.atomics {
			maps.Copy(result.used, a.interior.used)
			maps.Copy(result.geometry, a.interior.geometry)
			maps.Copy(result.markers, a.interior.markers)
			if err := placeAtomics([]AtomicPlacement{a.placement}, map[BoxID]RealizedAtomic{a.Item().BoxID: a.Item()}, a.owner, result.geometry); err != nil {
				return fmt.Errorf("%w: %w", ErrFitProtocol, err)
			}
		}
	}
	return nil
}

// The private envelope of a detached paragraph is needed through bounds
// checking. Rebase its dependents onto the receiver before exposing geometry.
func (result *fitResult) removeParagraphOwner(owner BoxID) {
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

func fitContentOrigin(id BoxID, geometry LayoutGeometryTable) (x, y float32) {
	for id != 0 {
		g := geometry[id]
		x += g.Content.X
		y += g.Content.Y
		id = g.RelativeTo
	}
	return
}
