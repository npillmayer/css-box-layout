package layout

import (
	"context"
	"fmt"
)

// MeasureIntrinsic returns a normalized block container or table's intrinsic border-box
// widths in CSS pixels, excluding its own margins. A definite width contributes
// that width plus padding/borders; auto width recursively measures content.
// ctx supplies a definite containing width for the root's percentages and a
// fallback font size. Descendants of an auto width have no percentage basis.
// Core rounds intrinsic contributions outward. These are conservative width
// bounds, not a finite-frame fit certificate: signed margins, outside markers,
// overflowing descendants of definite-width boxes and height still need fitting.
//
// Each call owns fresh scratch. No used-value table, final heights, line layout
// or geometry is produced. Input and callback views are read-only; views are
// borrowed for the callback only. Failure returns zero widths and preserves
// callback causes. Nil input is empty. The normal-flow atomic profile applies.
// markers is required only when inside-marker content is measured; outside
// markers and definite-width shortcuts do not invoke it. Pass nil otherwise.
func MeasureIntrinsic(root *LayoutNode, ctx ResolveContext, measure IntrinsicMeasurer, markers MarkerMeasurer) (IntrinsicWidths, error) {
	return measureIntrinsic(context.Background(), root, ctx, measure, markers)
}

func measureIntrinsic(call context.Context, root *LayoutNode, ctx ResolveContext, measure IntrinsicMeasurer, markers MarkerMeasurer) (IntrinsicWidths, error) {
	return MeasureIntrinsicWithContainers(call, root, ctx, measure, markers, nil)
}

// MeasureIntrinsicWithContainers adds explicit custom measurement services to the
// ordinary intrinsic pass. No formatter composition or text layout occurs.
func MeasureIntrinsicWithContainers(call context.Context, root *LayoutNode, ctx ResolveContext, measure IntrinsicMeasurer, markers MarkerMeasurer, containers ContainerExecutor) (IntrinsicWidths, error) {
	if call == nil {
		return IntrinsicWidths{}, ErrInvalidFit
	}
	if err := call.Err(); err != nil {
		return IntrinsicWidths{}, err
	}
	if root == nil {
		return IntrinsicWidths{}, nil
	}
	if _, err := validateTableTree(root); err != nil {
		return IntrinsicWidths{}, err
	}
	if err := validateCustomTree(root, false); err != nil {
		return IntrinsicWidths{}, err
	}
	if (!IsBlockContainer(root.Box) && root.Box != BoxTable) || !finite(ctx.ContainingBlock.W) || ctx.ContainingBlock.W < 0 || !finite(ctx.FontSizePx) || ctx.FontSizePx < 0 {
		return IntrinsicWidths{}, fmt.Errorf("invalid intrinsic root or context")
	}
	if err := validateMarkerTrees(root); err != nil {
		return IntrinsicWidths{}, err
	}
	if err := validateMeasureTree(root, make(map[BoxID]bool)); err != nil {
		return IntrinsicWidths{}, err
	}
	if err := validateAtomicWidths(root); err != nil {
		return IntrinsicWidths{}, err
	}
	if err := validateTableResolution(root, ctx); err != nil {
		return IntrinsicWidths{}, err
	}
	metrics := newMarkerMetrics(markers)
	metrics.resolveFonts(root, ctx.FontSizePx)
	pass := intrinsicPass{customs: containers, customWidth: ctx.ContainingBlock.W, call: call, measure: measure, markers: metrics, bounds: make(map[BoxID]IntrinsicWidths)}
	w, _, err := pass.border(root, ctx)
	if err != nil {
		return IntrinsicWidths{}, err
	}
	return w, nil
}

func validateMeasureTree(n *LayoutNode, seen map[BoxID]bool) error {
	if n == nil {
		return nil
	}
	if n.BoxID == 0 || seen[n.BoxID] {
		return fmt.Errorf("invalid or repeated intrinsic box %d", n.BoxID)
	}
	seen[n.BoxID] = true
	if err := validateCustomNode(n); err != nil {
		return err
	}
	if err := validateListNode(n); err != nil {
		return fmt.Errorf("box %d: %w", n.BoxID, err)
	}
	s := styleOrDefault(n.Style)
	if err := validateComputedStyle(s); err != nil {
		return fmt.Errorf("box %d: %w", n.BoxID, err)
	}
	if s.Position != PositionStatic {
		return fmt.Errorf("box %d: %w", n.BoxID, ErrFixedLayoutRequired)
	}
	for _, child := range n.Children {
		if err := validateMeasureTree(child, seen); err != nil {
			return err
		}
	}
	return nil
}

type intrinsicAtoms map[BoxID]IntrinsicAtomic

func (v intrinsicAtoms) Lookup(id BoxID) (IntrinsicAtomic, bool) { a, ok := v[id]; return a, ok }

type intrinsicEdges map[BoxID]BoxEdges

func (v intrinsicEdges) Lookup(id BoxID) (BoxEdges, bool) { e, ok := v[id]; return e, ok }

func percentEdges(s ComputedStyle) bool {
	for _, e := range []EdgeLengths{s.Margin, s.Padding, s.Border} {
		for _, l := range []Length{e.Top, e.Right, e.Bottom, e.Left} {
			if l.Kind == LenPercent {
				return true
			}
		}
	}
	return false
}

func validIntrinsic(w IntrinsicWidths) bool {
	return finite(w.MinContent) && finite(w.MaxContent) && w.MinContent >= 0 && w.MaxContent >= w.MinContent
}

func addIntrinsic(w IntrinsicWidths, extra float64) (IntrinsicWidths, error) {
	w.MinContent = widthUp(max(0, float64(w.MinContent)+extra))
	w.MaxContent = widthUp(max(0, float64(w.MaxContent)+extra))
	if !finiteCSS(extra) || !validIntrinsic(w) {
		return IntrinsicWidths{}, fmt.Errorf("invalid intrinsic contribution")
	}
	return w, nil
}

type intrinsicPass struct {
	customs     ContainerExecutor
	customWidth float32
	call        context.Context
	measure     IntrinsicMeasurer
	markers     *markerMetrics
	bounds      map[BoxID]IntrinsicWidths // Content bounds only; no retained layout payload.
}

func (p *intrinsicPass) canceled() error {
	if p.call != nil {
		return ChargeWork(p.call)
	}
	return nil
}

func measureEdges(n *LayoutNode, ctx ResolveContext) (BoxEdges, ResolveContext, error) {
	e, next, err := resolveStyleEdges(styleOrDefault(n.Style), ctx)
	if err != nil {
		return BoxEdges{}, next, fmt.Errorf("box %d: %w", n.BoxID, err)
	}
	return e, next, nil
}

// resolveStyleEdges checks resolved edges without a tree or measurement service.
// The same conversion/validation serves intrinsic traversal and fixed geometry.
func resolveStyleEdges(s ComputedStyle, ctx ResolveContext) (BoxEdges, ResolveContext, error) {
	if s.FontSizePx > 0 {
		ctx.FontSizePx = s.FontSizePx
	}
	if ctx.widthUnresolved && percentEdges(s) {
		return BoxEdges{}, ctx, fmt.Errorf("percentage edges depend on unresolved auto width")
	}
	m, p, b, _ := resolveEdges(s, ctx)
	e := BoxEdges{m, p, b}
	for _, g := range []struct {
		e      Edges
		signed bool
	}{{m, true}, {p, false}, {b, false}} {
		for _, v := range []float32{g.e.Top, g.e.Right, g.e.Bottom, g.e.Left} {
			if !finite(v) || (!g.signed && v < 0) {
				return BoxEdges{}, ctx, fmt.Errorf("invalid measurement edges")
			}
		}
	}
	return e, ctx, nil
}

func (p *intrinsicPass) border(n *LayoutNode, ctx ResolveContext) (IntrinsicWidths, BoxEdges, error) {
	if err := p.canceled(); err != nil {
		return IntrinsicWidths{}, BoxEdges{}, err
	}
	e, ctx, err := measureEdges(n, ctx)
	if err != nil {
		return IntrinsicWidths{}, e, err
	}
	s := styleOrDefault(n.Style)
	var w IntrinsicWidths
	if s.Width.Kind == LenAuto {
		w, err = p.content(n, ctx.FontSizePx, e)
	} else {
		if s.Width.Kind == LenPercent && ctx.widthUnresolved {
			return w, e, fmt.Errorf("box %d: percentage width depends on unresolved auto width", n.BoxID)
		}
		width, auto := resolveLength(s.Width, ctx)
		if auto || !finite(width) || width < 0 {
			return w, e, fmt.Errorf("box %d: invalid intrinsic width", n.BoxID)
		}
		w = IntrinsicWidths{width, width}
	}
	if err != nil {
		return w, e, err
	}
	w, err = addIntrinsic(w, horizontal(e.Padding)+horizontal(e.Border))
	return w, e, err
}

func (p *intrinsicPass) content(n *LayoutNode, font float32, own BoxEdges) (IntrinsicWidths, error) {
	if w, ok := p.bounds[n.BoxID]; ok {
		return w, nil
	}
	ctx := ResolveContext{FontSizePx: font, widthUnresolved: true}
	var w IntrinsicWidths
	var err error
	switch {
	case n.Box == BoxCustom:
		w, err = p.customContent(n.Custom)
	case n.Box == BoxTable:
		w, err = p.tableContent(n, font)
	case isInlineOnlyBlockContainer(n):
		w, err = p.inlineContent(n, ctx, own)
	default:
		w, err = p.blockContent(n, ctx)
	}
	if err != nil {
		return IntrinsicWidths{}, err
	}
	if err := p.canceled(); err != nil {
		return IntrinsicWidths{}, err
	}
	if !validIntrinsic(w) {
		return w, fmt.Errorf("box %d: invalid intrinsic bounds %+v", n.BoxID, w)
	}
	p.bounds[n.BoxID] = w
	return w, nil
}

func (p *intrinsicPass) customContent(block CustomBlock) (IntrinsicWidths, error) {
	if box := block.Fixed(); box.Valid() {
		return FixedBoxIntrinsic(box)
	}
	if nilInterfaceValue(p.customs) {
		return IntrinsicWidths{}, ErrUnsupportedCapability
	}
	call := p.call
	if call == nil {
		call = context.Background()
	}
	w, err := p.customs.MeasureContainer(call, block.Capability(), ContainerRequest{Width: p.customWidth})
	if err != nil {
		return IntrinsicWidths{}, err
	}
	if !validIntrinsic(w) {
		return IntrinsicWidths{}, ErrInvalidBox
	}
	return w, nil
}

func (p *intrinsicPass) inlineContent(n *LayoutNode, ctx ResolveContext, own BoxEdges) (IntrinsicWidths, error) {
	if nilInterfaceValue(p.measure) {
		return IntrinsicWidths{}, fmt.Errorf("box %d: intrinsic measurer required for auto width", n.BoxID)
	}
	group := n.Children[0]
	atoms := intrinsicAtoms{}
	edges := intrinsicEdges{n.BoxID: own}
	if err := p.collectInlineWidths(group, group.BoxID, ctx, atoms, edges); err != nil {
		return IntrinsicWidths{}, err
	}
	markers, err := p.markers.inline(group)
	if err != nil {
		return IntrinsicWidths{}, err
	}
	w, err := p.measure.MeasureInline(InlineMeasureRequest{
		Group: group, OwnerID: n.BoxID, Edges: edges, Atomics: atoms, Markers: markers,
	})
	if err != nil {
		return IntrinsicWidths{}, fmt.Errorf("measure inline group %d (owner %d): %w", group.BoxID, n.BoxID, err)
	}
	return w, nil
}

// Stop at each atomic boundary. Its own intrinsic pass measures the interior,
// so the enclosing paragraph sees only the border widths and separate edges.
func (p *intrinsicPass) collectInlineWidths(c *LayoutNode, group BoxID, ctx ResolveContext, atoms intrinsicAtoms, edges intrinsicEdges) error {
	if err := p.canceled(); err != nil {
		return err
	}
	if c == nil || c.Box == BoxMarker {
		return nil // Generated marker metrics have no box edges.
	}
	if c.Box == BoxInlineBlock {
		b, e, err := p.border(c, ctx)
		if err != nil {
			return err
		}
		atoms[c.BoxID] = IntrinsicAtomic{c.BoxID, b}
		edges[c.BoxID] = e
		return nil
	}
	if c.Box != BoxInline && c.Box != BoxAnonymousInline && c.Box != BoxText {
		return fmt.Errorf("group %d contains block-flow box %d", group, c.BoxID)
	}
	e, next, err := measureEdges(c, ctx)
	if err != nil {
		return err
	}
	edges[c.BoxID] = e
	for _, child := range c.Children {
		if err := p.collectInlineWidths(child, group, next, atoms, edges); err != nil {
			return err
		}
	}
	return nil
}

// Each child contributes its outer width. Vertically stacked children
// compete for the same horizontal space, so take the maximum on each bound.
func (p *intrinsicPass) blockContent(n *LayoutNode, ctx ResolveContext) (IntrinsicWidths, error) {
	var w IntrinsicWidths
	for _, child := range n.Children {
		if child == nil {
			continue
		}
		b, e, err := p.border(child, ctx)
		if err != nil {
			return w, err
		}
		b, err = addIntrinsic(b, horizontal(e.Margin))
		if err != nil {
			return w, err
		}
		w.MinContent = max(w.MinContent, b.MinContent)
		w.MaxContent = max(w.MaxContent, b.MaxContent)
	}
	return w, nil
}

// Work only on a private copy. Complete late resolution before any final layout
// call, so callbacks cannot observe a partially updated used-values view.
func finalizeAutoWidths(root *LayoutNode, input UsedValuesTable, measure IntrinsicMeasurer, markers *markerMetrics) (UsedValuesTable, error) {
	pass := intrinsicPass{measure: measure, markers: markers, bounds: map[BoxID]IntrinsicWidths{}}
	return pass.finalizeAutoWidths(root, input)
}

func (pass *intrinsicPass) finalizeAutoWidths(root *LayoutNode, input UsedValuesTable) (UsedValuesTable, error) {
	if err := pass.canceled(); err != nil {
		return nil, err
	}
	if hasTable, err := validateTableTree(root); err != nil {
		return nil, err
	} else if hasTable {
		// Finalization is private but still must reject a bad late table/record
		// before measuring an earlier cell. Never repair malformed input in place.
		if err := validateUsedValues(root, input); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidTable, err)
		}
		u := input[root.BoxID]
		if err := validateTableResolution(root, ResolveContext{ContainingBlock: Rect{W: u.containingWidth}, FontSizePx: u.fontSizePx}); err != nil {
			return nil, err
		}
	}
	used := make(UsedValuesTable, len(input))
	for id, u := range input {
		used[id] = u
	}
	var visit func(*LayoutNode, ResolveContext, bool) error
	visit = func(n *LayoutNode, ctx ResolveContext, refresh bool) error {
		if n == nil || n.Box == BoxMarker {
			return nil
		}
		if refresh {
			if err := resolveUsedValues(n, ctx, used); err != nil {
				return err
			}
		}
		if n.Box == BoxTable {
			return pass.finalizeTableWidths(n, ctx, used)
		}
		u := used[n.BoxID]
		if u.EdgesPending {
			return fmt.Errorf("box %d: unresolved edges", n.BoxID)
		}
		auto := n.Box == BoxInlineBlock && styleOrDefault(n.Style).Width.Kind == LenAuto
		if auto {
			w, err := pass.content(n, u.fontSizePx, BoxEdges{u.Margin, u.Padding, u.Border})
			if err != nil {
				return err
			}
			available := availableWidth(ctx.ContainingBlock.W, u.Margin, u.Padding, u.Border)
			if !finite(available) {
				return fmt.Errorf("box %d: invalid available width", n.BoxID)
			}
			available = max(float32(0), available)
			u.ContentWidth = min(max(w.MinContent, available), w.MaxContent)
			u.WidthPending = false
			used[n.BoxID] = u
		}
		if u.WidthPending {
			return fmt.Errorf("box %d: unresolved content width", n.BoxID)
		}
		next := childResolveContext(n, ctx, u)
		next.FontSizePx = u.fontSizePx
		for _, c := range n.Children {
			if err := visit(c, next, auto); err != nil {
				return err
			}
		}
		return nil
	}
	u := used[root.BoxID]
	if err := visit(root, ResolveContext{ContainingBlock: Rect{W: u.containingWidth}, FontSizePx: u.fontSizePx}, false); err != nil {
		return nil, err
	}
	if err := validateUsedValues(root, used); err != nil {
		return nil, err
	}
	return used, nil
}
