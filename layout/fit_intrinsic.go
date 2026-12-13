package layout

import (
	"context"
	"slices"
)

// IntrinsicRequest selects the exact available scope and supplies its definite
// containing width in CSS pixels. Width is not a paragraph line measure.
type IntrinsicRequest struct {
	Width        float32
	Continuation FitContinuation
}

// MeasureIntrinsic measures whole or continued block/paragraph contributions
// without layout or consumption. Blocks retain source widths and horizontal
// edges, excluding root margins; detached paragraphs exclude their owner box.
// Consumed children and atomics contribute nothing. Unresolved percentage
// dependencies remain errors. The service and its borrowed views are call-local.
func (f *StructuralFitter) MeasureIntrinsic(ctx context.Context, req IntrinsicRequest, measure IntrinsicMeasurer) (IntrinsicWidths, error) {
	if f == nil || f.program == nil || ctx == nil || !finite(req.Width) || req.Width < 0 {
		return IntrinsicWidths{}, fitError(0, ErrInvalidFit, "fitter, context, measurer and finite nonnegative width required")
	}
	p := f.program
	if err := ctx.Err(); err != nil {
		return IntrinsicWidths{}, err
	}
	c := p.start()
	if req.Continuation.Valid() {
		if req.Continuation.program != p {
			return IntrinsicWidths{}, fitError(p.root, ErrInvalidFit, "foreign measurement continuation")
		}
		c = req.Continuation.cursor
		if c.fontSizePx > 0 && c.fontSizePx != f.options.FontSizePx {
			return IntrinsicWidths{}, fitError(p.root, ErrInvalidFit, "retained source-font context cannot change")
		}
	}
	if c.index == len(p.ops) {
		return IntrinsicWidths{}, nil
	}
	scoped := p.remainingMeasurer(c, measure)
	root, err := p.remainingTree(ctx, c, scoped.consumed)
	if err != nil || root == nil {
		return IntrinsicWidths{}, err
	}
	pass := intrinsicPass{
		customs: f.options.Containers, customWidth: req.Width, call: ctx,
		measure: scoped, markers: f.markerMetrics(), bounds: map[BoxID]IntrinsicWidths{},
	}
	w, _, err := pass.border(root, ResolveContext{ContainingBlock: Rect{W: req.Width}, FontSizePx: f.options.FontSizePx})
	if err != nil {
		return IntrinsicWidths{}, err
	}
	return w, nil
}

// Only the first pending paragraph may have an accepted prefix. Preserve the
// source order of consumed occurrences for the backend's checkpoint.
func (p *fitProgram) remainingMeasurer(c fitCursor, measure IntrinsicMeasurer) scopeIntrinsicMeasurer {
	scoped := scopeIntrinsicMeasurer{inner: measure, point: c.point, checkpoint: c.checkpoint}
	for _, a := range c.locked {
		scoped.consumed = append(scoped.consumed, a.item.BoxID)
	}
	if p.ops[c.index].kind == fitGroup {
		scoped.group = p.ops[c.index].box
		for _, id := range p.markerOrder {
			m := p.markers[id]
			if m.group == scoped.group && m.occurrence.Position == ListPositionInside && c.consumedMarkers[id] {
				scoped.consumedMarkers = append(scoped.consumedMarkers, id)
			}
		}
	}
	return scoped
}

// Keep unconsumed leaves and their ancestors. Tables and atomic interiors
// are measured whole. A partially consumed custom block already has a fixed
// remainder, so measuring it must not invoke its original formatter.
func (p *fitProgram) remainingTree(ctx context.Context, c fitCursor, atomics []BoxID) (*LayoutNode, error) {
	pending := map[BoxID]bool{}
	for _, op := range p.ops[c.index:] {
		switch op.kind {
		case fitGroup, fitTable, fitCustom:
			pending[op.box] = true
		}
	}
	opened := map[BoxID]bool{}
	for _, o := range c.open {
		opened[o.Box] = !o.OpeningPending
	}
	consumed := map[BoxID]bool{}
	for _, id := range atomics {
		consumed[id] = true
	}
	var prune func(*LayoutNode) (*LayoutNode, error)
	prune = func(n *LayoutNode) (*LayoutNode, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if consumed[n.BoxID] || n.Box == BoxMarker && c.consumedMarkers[n.BoxID] {
			return nil, nil
		}
		switch n.Box {
		case BoxTable, BoxCustom:
			if !pending[n.BoxID] {
				return nil, nil
			}
			if n.Box == BoxCustom && n.BoxID == p.ops[c.index].box && c.custom.Valid() {
				copy := *n
				copy.Custom = c.custom
				return &copy, nil
			}
			return n, nil
		case BoxInlineBlock:
			return n, nil
		case BoxAnonymousInline:
			if !pending[n.BoxID] {
				return nil, nil
			}
		}
		copy := *n
		copy.Children = nil
		for _, child := range n.Children {
			kept, err := prune(child)
			if err != nil {
				return nil, err
			}
			if kept != nil {
				copy.Children = append(copy.Children, kept)
			}
		}
		if IsBlockLevel(n.Box) && len(copy.Children) == 0 {
			return nil, nil
		}
		if opened[n.BoxID] {
			style := styleOrDefault(n.Style)
			style.Margin.Top, style.Padding.Top, style.Border.Top = Length{}, Length{}, Length{}
			copy.Style = &style
		}
		return &copy, nil
	}
	return prune(p.tree)
}

type scopeIntrinsicMeasurer struct {
	inner           IntrinsicMeasurer
	group           BoxID
	point           ParagraphPosition
	checkpoint      FitPayload
	consumed        []BoxID
	consumedMarkers []BoxID
}

func (m scopeIntrinsicMeasurer) MeasureInline(req InlineMeasureRequest) (IntrinsicWidths, error) {
	if nilInterfaceValue(m.inner) {
		return IntrinsicWidths{}, ErrUnsupportedFit
	}
	if req.Group.BoxID == m.group {
		var err error
		req.Checkpoint, err = cloneFitPayload(m.checkpoint)
		if err != nil {
			return IntrinsicWidths{}, err
		}
		req.From = m.point
		req.ConsumedAtomics = slices.Clone(m.consumed)
		req.ConsumedMarkers = slices.Clone(m.consumedMarkers)
	}
	return m.inner.MeasureInline(req)
}
