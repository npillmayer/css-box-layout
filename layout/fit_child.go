package layout

import (
	"maps"
	"slices"
)

// BlockChild projects the exact available part of an immediate normal-flow block
// child into its own immutable fitting program. Consumed children, nonchildren
// and invalid continuations fail. Use ParagraphChild for paragraph groups.
// A later untouched child starts at its beginning, independently of earlier items.
//
// Projection preserves the child's open descendants, paragraph checkpoint and
// accepted atomic realizations. It excludes enclosing ancestors and siblings;
// completion means this child's end. It calls no services and changes no input.
// The returned continuation has a new program identity. Bind it explicitly with
// NewStructuralFitterFrom; it is not accepted by the parent's fitter.
func (c FitContinuation) BlockChild(child BoxID) (FitContinuation, error) {
	if !c.Valid() {
		return FitContinuation{}, fitError(child, ErrInvalidFit, "exact parent continuation required")
	}
	p := c.program
	var node *LayoutNode
	for _, n := range p.tree.Children {
		if n.BoxID == child {
			node = n
			break
		}
	}
	if node == nil {
		return FitContinuation{}, fitError(child, ErrInvalidFit, "not an immediate child")
	}
	if !IsBlockLevel(node.Box) {
		return FitContinuation{}, fitError(child, ErrUnsupportedFit, "block child required")
	}
	start := p.cuts[fitEdge{child, BoundaryBefore}].index
	// Public after-cuts include adjoining ancestor exits. Find this block's own
	// exit so the projected program cannot execute any of those parent edges.
	// Tables and custom blocks consist of one operation with no separate exit.
	// Partial custom progress is retained inside that operation.
	end := start + 1
	if node.Box != BoxTable && node.Box != BoxCustom {
		for end <= len(p.ops) && (p.ops[end-1].kind != fitExit || p.ops[end-1].box != child) {
			end++
		}
	}
	if end > len(p.ops) || c.cursor.index >= end {
		return FitContinuation{}, fitError(child, ErrInvalidFit, "child is unavailable")
	}
	font := p.fontSizePx
	if c.cursor.fontSizePx > 0 {
		font = c.cursor.fontSizePx
	}
	if p.tree.Style.FontSizePx > 0 {
		font = p.tree.Style.FontSizePx
	}
	q := &fitProgram{root: child, fontSizePx: font, tree: node,
		ops: slices.Clone(p.ops[start:end]), cuts: map[fitEdge]fitCut{},
		all: map[fitEdge]StructuralBoundary{}, nodes: map[BoxID]*LayoutNode{}, atomics: map[BoxID][]BoxID{}, markerFonts: maps.Clone(p.markerFonts)}
	var collect func(*LayoutNode)
	collect = func(n *LayoutNode) {
		q.nodes[n.BoxID] = n // source snapshots and their styles are immutable
		// Retain keeps declared within this subtree. A paragraph owner
		// detached from its host has no obligation to its former siblings.
		q.indexParagraphKeeps(n)
		if atoms, ok := p.atomics[n.BoxID]; ok {
			q.atomics[n.BoxID] = atoms
		}
		for _, n := range n.Children {
			collect(n)
		}
	}
	collect(node)
	base := p.all[fitEdge{child, BoundaryBefore}].Order
	for edge, boundary := range p.all {
		if _, ok := q.nodes[edge.box]; !ok {
			continue
		}
		boundary.Root, boundary.Order = child, boundary.Order-base+1
		q.all[edge] = boundary
		if cut, ok := p.cuts[edge]; ok {
			q.cuts[edge] = fitCut{min(cut.index, end) - start, boundary}
		}
	}
	var cursor fitCursor
	if c.cursor.index == start && node.Box == BoxCustom {
		cursor = c.cursor
		cursor.index = 0
		cursor.open = nil
	} else if c.cursor.index > start {
		at := slices.IndexFunc(c.cursor.open, func(o OpenContainer) bool { return o.Box == child })
		if at < 0 {
			return FitContinuation{}, fitError(child, ErrInvalidFit, "continued child is not open")
		}
		cursor = c.cursor
		cursor.index -= start
		cursor.open = slices.Clone(c.cursor.open[at:])
		// Checkpoint payloads and accepted atomics are retained frozen, then
		// cloned/borrowed under the ordinary enumeration protocol on execution.
	}
	q.initMarkers()
	cursor.consumedMarkers = q.retainedMarkers(c.cursor.consumedMarkers)
	cursor.fontSizePx = font
	return FitContinuation{q, cursor}, nil
}

// NewStructuralFitterFrom binds explicit services to a retained exact program,
// including block and paragraph scopes, without resnapshotting source or
// rebuilding a checkpoint from coordinates. The source-font context is retained
// by that continuation. A zero options.FontSizePx inherits that context; a new
// positive fallback may be supplied only when no positive context was retained.
// No service is called or stored in the continuation.
// Subsequent enumeration must pass the intended continuation; zero starts at
// this program's root. Normal independently constructed fitters remain distinct.
func NewStructuralFitterFrom(from FitContinuation, paragraphs ParagraphFitter, options StructuralFitOptions) (*StructuralFitter, error) {
	if !from.Valid() || !finite(options.FontSizePx) || options.FontSizePx < 0 {
		return nil, fitError(0, ErrInvalidFit, "continuation, paragraph service and valid source font required")
	}
	if nilInterfaceValue(paragraphs) {
		for _, op := range from.program.ops {
			if op.kind == fitGroup || op.kind == fitTable {
				return nil, ErrInvalidFit
			}
		}
	}
	font := from.program.fontSizePx
	if from.cursor.fontSizePx > 0 {
		font = from.cursor.fontSizePx
	}
	if font > 0 {
		if options.FontSizePx != 0 && options.FontSizePx != font {
			return nil, fitError(0, ErrInvalidFit, "retained source-font context cannot change")
		}
		options.FontSizePx = font
	}
	if nilInterfaceValue(options.Intrinsic) {
		options.Intrinsic = nil
	}
	if nilInterfaceValue(options.Markers) {
		options.Markers = nil
	}
	return &StructuralFitter{program: from.program, paragraphs: paragraphs, options: options}, nil
}
