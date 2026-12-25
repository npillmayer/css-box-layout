package layout

import (
	"fmt"
	"slices"
)

type fitOpKind uint8

const (
	fitEnter fitOpKind = iota
	fitGroup
	fitExit
	fitCustom
	fitTable // One indivisible operation; its internal boundaries are provenance only.
)

type fitOp struct {
	kind       fitOpKind
	box, owner BoxID
}

type fitEdge struct {
	box  BoxID
	edge BoundaryEdge
}

type fitCut struct {
	index    int
	boundary StructuralBoundary
}

// fitProgram stores every source boundary in all. Only boundaries in cuts
// correspond to positions in the executable list of operations. canEnd
// checks whether a keep permits stopping at such a position.
type fitProgram struct {
	root BoxID
	// Nonzero for a detached paragraph. Its undecorated owner is private scratch
	// structure, excluded from published geometry and container occurrences.
	paragraphOwner BoxID
	// Source-font context survives projection into a child subtree.
	fontSizePx  float32
	ops         []fitOp
	cuts        map[fitEdge]fitCut
	all         map[fitEdge]StructuralBoundary
	keepFirst   map[BoxID]BoxID // Kept paragraph owner → first owner of its range.
	tree        *LayoutNode
	nodes       map[BoxID]*LayoutNode
	atomics     map[BoxID][]BoxID
	markers     map[BoxID]fitMarker
	markerFonts map[BoxID]float32 // source item, including items outside a paragraph envelope
	markerOrder []BoxID
}

// Owner entry and paragraph operations share the same owner ID. Keep the
// structural indices intact for child projection, including forbidden stops.
func (p *fitProgram) indexParagraphKeeps(host *LayoutNode) {
	if len(host.paragraphKeeps) == 0 {
		return
	}
	if p.keepFirst == nil {
		p.keepFirst = make(map[BoxID]BoxID)
	}
	for _, k := range host.paragraphKeeps {
		owners := host.Children[k.Start:k.End]
		for _, owner := range owners {
			p.keepFirst[owner.BoxID] = owners[0].BoxID
		}
	}
}

// Before the first owner or its group, opening edges are still pending.
// A partial first paragraph has the same operation index as its opening,
// but an advancing point. After-cuts already include all closing exits.
func (p *fitProgram) canEnd(index int, point ParagraphPosition) bool {
	if p.keepFirst == nil || index == len(p.ops) {
		return true
	}
	owner := p.ops[index].owner
	first := p.keepFirst[owner]
	return first == 0 || first == owner && point == (ParagraphPosition{})
}

func (p *fitProgram) start() fitCursor {
	if p.paragraphOwner != 0 {
		return fitCursor{index: 1, open: []OpenContainer{{Box: p.paragraphOwner, OpeningPending: true, ClosingPending: true}}}
	}
	return fitCursor{}
}

// Own the structure as well as the styles: continuations must survive edits to
// the caller's input. Atomic/table interiors get provenance, but no resumable cuts.
func snapshotFitProgram(root *LayoutNode, fallbackFont float32) (*fitProgram, error) {
	hasTable, err := validateTableTree(root)
	if err != nil {
		return nil, tableFitError(root, err)
	}
	if err := validateCustomTree(root, false); err != nil {
		return nil, err
	}
	if root == nil || !IsBlockLevel(root.Box) || !finite(fallbackFont) || fallbackFont < 0 {
		return nil, fitError(0, ErrInvalidFit, "block root, paragraph service and valid font size required")
	}
	// Only table-bearing trees have already passed the table walk's
	// topology checks. Other inputs may still contain cycles.
	if hasTable {
		if err := validateTableResolution(root, ResolveContext{FontSizePx: fallbackFont}); err != nil {
			return nil, tableFitError(root, err)
		}
	}
	return snapshotFitProgramWithDetached(root, fallbackFont, nil)
}

func snapshotFitProgramWithDetached(root *LayoutNode, fallbackFont float32, detached *MarkerOccurrence) (*fitProgram, error) {
	if err := validateMarkerTreesWithDetached(detached, root); err != nil {
		return nil, &FitError{root.BoxID, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	p := &fitProgram{
		root: root.BoxID, fontSizePx: fallbackFont,
		cuts: map[fitEdge]fitCut{}, all: map[fitEdge]StructuralBoundary{},
		nodes: map[BoxID]*LayoutNode{}, atomics: map[BoxID][]BoxID{},
		markerFonts: map[BoxID]float32{},
	}
	builder := fitSnapshotBuilder{program: p, descriptors: map[*MarkerOccurrence]*MarkerOccurrence{}}
	tree, err := builder.walk(root, fitAncestry{font: fallbackFont})
	if err != nil {
		return nil, err
	}
	p.tree = tree
	if err := validateAtomicWidths(p.tree); err != nil {
		return nil, &FitError{root.BoxID, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	// Closing edges travel with the last child. A stop cannot leave an
	// otherwise empty ancestor to be closed in the next frame.
	for key, cut := range p.cuts {
		if key.edge == BoundaryAfter {
			for cut.index < len(p.ops) && p.ops[cut.index].kind == fitExit {
				cut.index++
			}
			p.cuts[key] = cut
		}
	}
	p.initMarkers()
	return p, nil
}

// The marker descriptor map belongs only to construction. Retaining it on the
// program would also retain pointers into the caller's tree.
type fitSnapshotBuilder struct {
	program     *fitProgram
	descriptors map[*MarkerOccurrence]*MarkerOccurrence
	order       uint64
}

// Pass ancestry by value so entering an atomic or table cannot suppress
// boundaries or change the inherited font of a later sibling.
type fitAncestry struct {
	owner, group      BoxID
	interior, inTable bool
	font              float32
}

func (b *fitSnapshotBuilder) walk(src *LayoutNode, scope fitAncestry) (*LayoutNode, error) {
	if src != nil && src.keepShape != unconstrainedOwners {
		if err := validateParagraphKeepHost(src); err != nil {
			return nil, err
		}
	}
	n, err := b.copyNode(src, &scope)
	if err != nil || n.Box == BoxMarker {
		return n, err // Marker leaves alone are omitted from structural order.
	}
	if err := validateFitChildren(src); err != nil {
		return nil, err
	}

	p := b.program
	if n.Box == BoxInlineBlock {
		p.atomics[scope.group] = append(p.atomics[scope.group], n.BoxID)
		scope.interior = true
	}
	if IsBlockLevel(n.Box) || n.Box == BoxInlineBlock || n.Box == BoxTableCell {
		scope.owner = n.BoxID
	}
	if n.Box == BoxAnonymousInline {
		scope.group = n.BoxID
	}
	cut := !scope.interior && (IsBlockLevel(n.Box) || n.Box == BoxAnonymousInline)
	b.boundary(n.BoxID, scope.group, BoundaryBefore, cut)
	kind := fitOperation(n.Box)
	if cut {
		p.ops = append(p.ops, fitOp{kind, n.BoxID, scope.owner})
	}

	childScope := scope
	if n.Box == BoxInlineBlock {
		childScope.group = 0
	}
	if n.Box == BoxTable {
		childScope.interior = true
	}
	for _, c := range src.Children {
		child, err := b.walk(c, childScope)
		if err != nil {
			return nil, err
		}
		n.Children = append(n.Children, child)
	}
	p.indexParagraphKeeps(n)
	if cut && kind == fitEnter {
		p.ops = append(p.ops, fitOp{fitExit, n.BoxID, scope.owner})
	}
	b.boundary(n.BoxID, scope.group, BoundaryAfter, cut)
	return n, nil
}

// A group, table or custom block consumes one operation. Only ordinary
// containers need paired enter and exit operations around their children.
func fitOperation(box BoxKind) fitOpKind {
	switch box {
	case BoxAnonymousInline:
		return fitGroup
	case BoxCustom:
		return fitCustom
	case BoxTable:
		return fitTable
	default:
		return fitEnter
	}
}

func (b *fitSnapshotBuilder) boundary(box, group BoxID, edge BoundaryEdge, cut bool) {
	p := b.program
	b.order++
	key := fitEdge{box, edge}
	position := StructuralBoundary{Root: p.root, Box: box, Group: group, Edge: edge, Order: b.order}
	p.all[key] = position
	if cut {
		p.cuts[key] = fitCut{len(p.ops), position}
	}
}

func (b *fitSnapshotBuilder) copyNode(src *LayoutNode, scope *fitAncestry) (*LayoutNode, error) {
	if src == nil || src.BoxID == 0 || b.program.nodes[src.BoxID] != nil {
		return nil, fitError(0, ErrInvalidFit, "nil, duplicate or zero box identity")
	}
	if err := validateTextOverflowOwner(src); err != nil {
		return nil, &FitError{src.BoxID, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	if err := validateCustomNode(src); err != nil {
		return nil, err
	}
	n := *src
	n.paragraphKeeps = slices.Clone(src.paragraphKeeps)
	if err := validateListNode(src); err != nil {
		return nil, &FitError{n.BoxID, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	style := styleOrDefault(src.Style)
	if err := validateComputedStyle(style); err != nil {
		return nil, &FitError{n.BoxID, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	if style.Position != PositionStatic {
		return nil, fitError(n.BoxID, ErrUnsupportedFit, "positioned material")
	}
	if style.FontSizePx > 0 {
		scope.font = style.FontSizePx
	}
	scope.inTable = scope.inTable || src.Box == BoxTable
	// Table length preflight already checked its source-font chain and
	// permits zero-em edges without a font. Keep ordinary fitting's policy.
	if !scope.inTable && scope.font == 0 && fixedStyleUsesEm(style) {
		return nil, fitError(n.BoxID, ErrInvalidFit, "em length requires a positive font size")
	}
	style = cloneComputedStyle(style)
	n.Style, n.Children = &style, nil
	if src.Marker != nil {
		if b.descriptors[src.Marker] == nil {
			m := *src.Marker
			b.descriptors[src.Marker] = &m
		}
		n.Marker = b.descriptors[src.Marker]
		if src.Box != BoxMarker {
			b.program.markerFonts[src.BoxID] = scope.font
		}
	}
	if src.Replaced != nil {
		value := *src.Replaced
		n.Replaced = &value
	}
	b.program.nodes[n.BoxID] = &n
	if n.Box == BoxMarker {
		n.Style = nil
		if _, ok := b.program.markerFonts[n.Marker.Item]; !ok {
			// An anonymous wrapper is not the source item. Zero preserves
			// its need for explicit fallback context when bound independently.
			b.program.markerFonts[n.Marker.Item] = n.markerFontSizePx
		}
	}
	return &n, nil
}

func validateFitChildren(n *LayoutNode) error {
	switch {
	case n.Box == BoxCustom || isTableBox(n.Box):
		// Custom leaves and table participants have their own shape checks.
		return nil
	case IsBlockLevel(n.Box) || n.Box == BoxInlineBlock:
		if n.Replaced == nil && len(n.Children) == 0 {
			return fitError(n.BoxID, ErrInvalidFit, "normalized container needs an empty group")
		}
		inline := len(n.Children) == 1 && n.Children[0] != nil && n.Children[0].Box == BoxAnonymousInline
		for _, c := range n.Children {
			if c == nil || !inline && !IsBlockLevel(c.Box) {
				return fitError(n.BoxID, ErrInvalidFit, "mixed or unnormalized block children")
			}
		}
	case n.Box == BoxInline || n.Box == BoxAnonymousInline:
		for _, c := range n.Children {
			if c == nil || c.Box != BoxInline && c.Box != BoxText && c.Box != BoxInlineBlock && c.Box != BoxMarker {
				return fitError(n.BoxID, ErrInvalidFit, "unnormalized inline children")
			}
		}
	case n.Box == BoxText:
		if len(n.Children) != 0 || n.Text.Range.End < n.Text.Range.Start {
			return fitError(n.BoxID, ErrInvalidFit, "invalid text leaf")
		}
	default:
		return fitError(n.BoxID, ErrUnsupportedFit, "box kind")
	}
	return nil
}
