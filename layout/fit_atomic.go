package layout

import (
	"fmt"
	"maps"
	"slices"
)

// ParagraphAtomic is an indivisible occurrence, in source order. Consumed
// occurrences belong to the checkpoint and retain their accepted dimensions;
// they must not be placed again. Margin is separate from the border dimensions.
type ParagraphAtomic struct {
	RealizedAtomic
	Margin   Edges
	Consumed bool
}

// AtomicFragment owns a frozen interior. Geometry is local to the atomic border
// origin; Placement is relative to the enclosing paragraph owner's content.
// For a detached paragraph, that content origin is the receiving rectangle.
// Inspection returns copies and never requires the fitting service to be live.
type AtomicFragment struct {
	interior  *fitAtomic
	owner     BoxID
	placement AtomicPlacement
}

type fitAtomic struct {
	item       RealizedAtomic
	geometry   LayoutGeometryTable
	used       UsedValuesTable
	paragraphs []ParagraphFragment
	markers    MarkerGeometryTable
}

// Item returns the accepted border dimensions and box identity.
func (a AtomicFragment) Item() RealizedAtomic {
	if a.interior == nil {
		return RealizedAtomic{}
	}
	return a.interior.item
}

// Owner returns the block whose paragraph placed the atomic box.
func (a AtomicFragment) Owner() BoxID { return a.owner }

// Placement returns the border origin relative to the owner’s content.
func (a AtomicFragment) Placement() AtomicPlacement { return a.placement }

// Geometry returns a copy of the interior geometry in atomic-local coordinates.
func (a AtomicFragment) Geometry() LayoutGeometryTable {
	if a.interior == nil {
		return nil
	}
	return maps.Clone(a.interior.geometry)
}

// UsedValues returns a copy of the values resolved for this interior.
func (a AtomicFragment) UsedValues() UsedValuesTable {
	if a.interior == nil {
		return nil
	}
	return maps.Clone(a.interior.used)
}

// Paragraphs returns the interior paragraphs with cloned output payloads.
func (a AtomicFragment) Paragraphs() []ParagraphFragment {
	if a.interior == nil {
		return nil
	}
	return cloneFitParagraphs(a.interior.paragraphs)
}

// Atomics returns the newly placed occurrences in placement order.
func (p ParagraphFragment) Atomics() []AtomicFragment { return slices.Clone(p.atomics) }

// Atomics collects the selected paragraphs’ newly placed occurrences in order.
func (a FitAlternative) Atomics() []AtomicFragment {
	if a.result == nil {
		return nil
	}
	var out []AtomicFragment
	for _, p := range a.result.fragments {
		out = append(out, p.atomics...)
	}
	return out
}

type fitChoice struct {
	ParagraphAlternative
	accepted []AtomicFragment
	locked   []*fitAtomic
	inside   []InlineMarker
	outside  []fitOutsideMarker
}

func atomicFitInputs(items, locked []*fitAtomic) []ParagraphAtomic {
	out := make([]ParagraphAtomic, len(items))
	for i, a := range items {
		out[i] = ParagraphAtomic{a.item, a.used[a.item.BoxID].Margin, i < len(locked)}
	}
	return out
}

func freezeFitChoice(a ParagraphAlternative, owner BoxID, items, locked []*fitAtomic) (fitChoice, error) {
	c := fitChoice{ParagraphAlternative: a, locked: slices.Clone(locked)}
	var err error
	c.Checkpoint, err = cloneFitPayload(a.Checkpoint)
	if err == nil {
		c.Output, err = cloneFitPayload(a.Output)
	}
	if err != nil {
		return fitChoice{}, err
	}
	c.Atomics = slices.Clone(a.Atomics)
	n := len(locked) + len(a.Atomics)
	if n > len(items) || a.Complete && n != len(items) {
		return fitChoice{}, fmt.Errorf("%w: incomplete or repeated atomic consumption", ErrFitProtocol)
	}
	expected := make(map[BoxID]*fitAtomic, len(a.Atomics))
	for _, item := range items[len(locked):n] {
		expected[item.item.BoxID] = item
	}
	for _, place := range a.Atomics {
		item := expected[place.BoxID]
		if item == nil || !finite(place.X) || !finite(place.Y) {
			return fitChoice{}, fmt.Errorf("%w: invalid atomic placement or source order", ErrFitProtocol)
		}
		delete(expected, place.BoxID)
		c.accepted = append(c.accepted, AtomicFragment{item, owner, place})
	}
	c.locked = append(c.locked, items[len(locked):n]...)
	return c, nil
}

func (r *fitRun) groupAtomics(group BoxID, locked []*fitAtomic, base UsedValuesTable) ([]*fitAtomic, UsedValuesTable, error) {
	ids := r.fitter.program.atomics[group]
	used := maps.Clone(base)
	items := make([]*fitAtomic, 0, len(ids))
	for i, id := range ids {
		if !r.check(id, true) {
			return nil, nil, r.err
		}
		var a *fitAtomic
		if i < len(locked) {
			a = locked[i]
		} else {
			var err error
			a, err = r.realizeAtomic(id, base)
			if err != nil {
				return nil, nil, err
			}
			if r.status != FitExhausted {
				return nil, nil, r.err
			}
		}
		items = append(items, a)
		maps.Copy(used, a.used)
	}
	return items, used, nil
}

func (r *fitRun) realizeAtomic(id BoxID, base UsedValuesTable) (*fitAtomic, error) {
	node := r.fitter.program.nodes[id]
	used, err := finalizeAutoWidths(node, base, r.fitter.options.Intrinsic, r.metrics)
	if err != nil {
		return nil, fmt.Errorf("%w: atomic %d: %w", ErrInvalidFit, id, err)
	}
	markers := newMarkerPass(node)
	markers.metrics = r.metrics
	if err := markers.measure(used, r.fitter.options.Markers); err != nil {
		return nil, err
	}
	collector := fitCompleteInline{run: r, used: used, geometry: LayoutGeometryTable{}, markers: markers}
	_, err = layoutBlockContainer(node, used, collector.geometry, &collector, r.fitter.options.Intrinsic, false, markers)
	if err != nil {
		return nil, fmt.Errorf("%w: atomic %d: %w", ErrInvalidFit, id, err)
	}
	return r.snapshotAtomic(id, used, collector.geometry, collector.paragraphs, markers)
}

// Complete atomic interiors or table cells through the paragraph protocol.
// Core realizes contained atomics first, so callbacks see definite dimensions
// and matching frozen output.
type fitCompleteInline struct {
	run        *fitRun
	used       UsedValuesTable
	geometry   LayoutGeometryTable
	paragraphs []ParagraphFragment
	markers    *markerPass
	tableCells bool
}

func (c *fitCompleteInline) LayoutInline(req InlineRequest) (InlineResult, error) {
	r := c.run
	if c.tableCells && !r.check(req.OwnerID, true) {
		return InlineResult{}, fmt.Errorf("table cell completion interrupted")
	}
	var items []*fitAtomic
	for _, id := range r.fitter.program.atomics[req.Group.BoxID] {
		if c.tableCells && !r.check(id, true) {
			return InlineResult{}, fmt.Errorf("table image completion interrupted")
		}
		a, err := r.snapshotAtomic(id, c.used, c.geometry, c.paragraphs, c.markers)
		if err != nil {
			return InlineResult{}, err
		}
		items = append(items, a)
	}
	choices := r.enumerateParagraph(ParagraphFitRequest{Root: r.fitter.program.root, Group: req.Group.BoxID, Owner: req.OwnerID, AllowTextOverflow: req.AllowTextOverflow, Width: req.ContentWidth, Complete: true, Used: req.Used, Atomics: atomicFitInputs(items, nil), Markers: req.Markers, FirstLine: req.FirstLine}, items, nil)
	if r.status != FitExhausted {
		// The run already records Stopped or Failed. This internal error only
		// unwinds FlowLayout; it must not turn voluntary interruption into failure.
		return InlineResult{}, fmt.Errorf("complete interior enumeration interrupted")
	}
	if len(choices) == 0 || !choices[0].Complete {
		return InlineResult{}, fmt.Errorf("%w: interior requires a complete paragraph", ErrFitProtocol)
	}
	a := choices[0]
	c.paragraphs = append(c.paragraphs, ParagraphFragment{Group: req.Group.BoxID, Owner: req.OwnerID, To: a.End, Complete: true, Extent: a.Extent, TextBounds: *a.TextBounds, AllowTextOverflow: req.AllowTextOverflow, Output: a.Output, allowsMarginCollapse: a.AllowsMarginCollapse, atomics: a.accepted, firstLine: a.FirstLine, markers: a.inside, placements: a.Markers})
	return InlineResult{Extent: a.Extent, TextBounds: a.TextBounds, Atomics: a.Atomics, Markers: a.Markers, FirstLine: a.FirstLine, AllowsMarginCollapse: a.AllowsMarginCollapse}, nil
}

func (r *fitRun) snapshotAtomic(id BoxID, used UsedValuesTable, geometry LayoutGeometryTable, paragraphs []ParagraphFragment, markers *markerPass) (*fitAtomic, error) {
	a := &fitAtomic{used: UsedValuesTable{}, geometry: LayoutGeometryTable{}}
	var copyTree func(*LayoutNode)
	copyTree = func(n *LayoutNode) {
		if u, ok := used[n.BoxID]; ok {
			a.used[n.BoxID] = u
		}
		if g, ok := geometry[n.BoxID]; ok {
			a.geometry[n.BoxID] = g
		}
		for _, child := range n.Children {
			copyTree(child)
		}
	}
	copyTree(r.fitter.program.nodes[id])
	g := a.geometry[id]
	// The snapshot's root is local even when inspected after outer placement.
	g.Content.X -= g.Frame.X
	g.Content.Y -= g.Frame.Y
	g.Frame.X, g.Frame.Y, g.RelativeTo = 0, 0, 0
	a.geometry[id] = g
	a.item = RealizedAtomic{id, g.Frame.W, g.Frame.H}
	for _, p := range paragraphs {
		if _, ok := a.used[p.Group]; ok {
			p.X, p.Y = fitContentOrigin(p.Owner, a.geometry)
			a.paragraphs = append(a.paragraphs, p)
		}
	}
	subset := *markers
	subset.items = nil
	for _, m := range markers.items {
		if _, ok := a.used[m.occurrence.Item]; ok {
			subset.items = append(subset.items, m)
		}
	}
	var err error
	a.markers, err = subset.geometry(a.used, a.geometry)
	if err != nil {
		return nil, err
	}
	return a, nil
}
