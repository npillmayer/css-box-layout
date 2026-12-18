package layout

import (
	"fmt"
	"unicode/utf8"

	"github.com/npillmayer/css-box-layout/text"
	"golang.org/x/net/html"
)

// FlowKind identifies how a child participates in its parent’s flow.
type FlowKind uint8

const (
	FlowInline FlowKind = iota
	FlowBlock
)

// FlowItem pairs a node with its participation before anonymous grouping.
type FlowItem struct {
	Kind FlowKind
	Node *LayoutNode
}

// InlineItem marks n for inclusion in an inline run.
func InlineItem(n *LayoutNode) FlowItem { return FlowItem{Kind: FlowInline, Node: n} }

// BlockItem marks n as a block separating adjacent inline runs.
func BlockItem(n *LayoutNode) FlowItem { return FlowItem{Kind: FlowBlock, Node: n} }

func buildBlockContainer(gen *treeBuilder, r *RenderNode, box BoxKind, boxID BoxID) (*LayoutNode, error) {
	if r == nil {
		return nil, nil
	}
	if r.Replaced != nil {
		return nil, buildError(r.ID, fmt.Errorf("replaced leaf cannot be a block container"))
	}
	style, err := buildStyle(r, 0, text.WhiteSpaceNormal)
	if err != nil {
		return nil, err
	}
	return buildBlockContainerWithStyle(gen, r, box, boxID, style)
}

func buildBlockContainerWithStyle(gen *treeBuilder, r *RenderNode, box BoxKind, boxID BoxID, style *ComputedStyle) (*LayoutNode, error) {
	previous := gen.ancestry
	gen.ancestry.inline = false
	gen.ancestry.atomicOrPositioned = previous.atomicOrPositioned || box == BoxInlineBlock || style.Position != PositionStatic
	gen.ancestry.cell = previous.cell || box == BoxTableCell
	defer func() { gen.ancestry = previous }()
	var marker *MarkerOccurrence
	if style.List != nil && style.List.Type != ListMarkerNone {
		marker = &MarkerOccurrence{ID: gen.newChild(boxID), Item: boxID, Source: r.ID, Type: style.List.Type, Position: style.List.Position}
	}
	gen.ancestry.hoistedOrMarked = previous.hoistedOrMarked || previous.inline || marker != nil
	block := &LayoutNode{
		Style:          style,
		Marker:         marker,
		BoxID:          boxID,
		NodeID:         r.ID,
		Box:            box,
		FC:             FCBlock,
		EstablishesBFC: r.Display.Inner == InnerFlowRoot || style.Position == PositionFixed,
	}
	if r.Generated != nil {
		// Generated owners already have explicit styles and paragraph boundaries.
		return gen.buildGeneratedParagraphs(block, r.Generated)
	}
	flow := make([]FlowItem, 0, len(r.Children()))
	if marker != nil && marker.Position == ListPositionInside {
		flow = append(flow, InlineItem(&LayoutNode{BoxID: marker.ID, Box: BoxMarker, FC: FCInline, Marker: marker, markerFontSizePx: style.FontSizePx}))
	}
	for _, child := range r.Children() {
		items, err := buildInlineFlowWithFont(gen, child, boxID, style.FontSizePx, style.WhiteSpace)
		if err != nil {
			return nil, err
		}
		flow = append(flow, items...)
	}
	children, err := normalizeBlockChildren(gen.boxIDGen, flow, boxID)
	if err != nil {
		return nil, buildError(r.ID, err)
	}
	setAnonymousStyles(children, style.FontSizePx, style.WhiteSpace)
	block.Children = children
	return block, nil
}

func buildInlineFlow(gen *treeBuilder, r *RenderNode, parentBoxID BoxID) ([]FlowItem, error) {
	return buildInlineFlowWithFont(gen, r, parentBoxID, 0, text.WhiteSpaceNormal)
}

// Record the complete emitted run for this source before the parent groups
// it. An inline element may emit several fragments and hoisted blocks.
func buildInlineFlowWithFont(gen *treeBuilder, r *RenderNode, parentBoxID BoxID, inheritedFont float32, inheritedWhitespace text.WhiteSpace) ([]FlowItem, error) {
	if r == nil {
		return nil, nil
	}

	if err := validateRenderNode(r); err != nil {
		return nil, err
	}
	if r.Display.Kind == DisplayNone {
		return nil, nil
	}

	style, err := buildStyle(r, inheritedFont, inheritedWhitespace)
	if err != nil {
		return nil, err
	}
	var items []FlowItem
	if isTextNode(r.HTMLNode()) {
		items, err = gen.textFlow(r, parentBoxID, style)
	} else {
		items, err = gen.elementFlow(r, parentBoxID, style)
	}
	if err == nil && gen.trace != nil {
		for _, item := range items {
			gen.trace.record(r.ID, item.Node)
		}
	}
	return items, err
}

func (gen *treeBuilder) textFlow(r *RenderNode, parentBoxID BoxID, style *ComputedStyle) ([]FlowItem, error) {
	if r.Custom.Valid() {
		return nil, buildError(r.ID, ErrUnsupportedCapability)
	}
	leaf, err := buildText(r, gen.options, style.WhiteSpace)
	if err != nil {
		return nil, err
	}
	if leaf == nil {
		return nil, nil
	}
	leaf.Style = style
	leaf.BoxID = gen.newChild(parentBoxID)
	leaf.NodeID = r.ID
	return []FlowItem{InlineItem(leaf)}, nil
}

// Handle source ancestry restrictions before fixed diversion or inline
// splitting can remove an enclosing node from the normalized tree.
func (gen *treeBuilder) elementFlow(r *RenderNode, parentBoxID BoxID, style *ComputedStyle) ([]FlowItem, error) {
	display := r.Display
	if gen.ancestry.cell && (display.Kind != DisplayBox || display.Outer != OuterInline || style.Position != PositionStatic || (display.Inner != InnerFlow && r.Replaced == nil)) {
		return nil, buildError(r.ID, fmt.Errorf("%w: cells accept inline content and sized replaced leaves only", ErrUnsupportedTable))
	}
	if r.Custom.Valid() {
		if gen.ancestry.outsideStaticBlockFlow() {
			return nil, buildError(r.ID, ErrUnsupportedCapability)
		}
		node, err := buildCustomNode(r, gen.newChild(parentBoxID), style)
		if err != nil {
			return nil, err
		}
		return []FlowItem{BlockItem(node)}, nil
	}
	if display.Kind == DisplayInternal {
		return nil, buildError(r.ID, fmt.Errorf("%w: internal role outside its table parent", ErrInvalidTable))
	}
	if display.Inner == InnerTable {
		if gen.ancestry.outsideStaticBlockFlow() {
			return nil, buildError(r.ID, fmt.Errorf("%w: table inside inline, positioned or atomic content", ErrUnsupportedTable))
		}
		node, err := gen.buildTableNode(r, BoxTable, gen.newChild(parentBoxID), style)
		if err != nil {
			return nil, err
		}
		return []FlowItem{BlockItem(node)}, nil
	}

	if style.Position == PositionFixed {
		if err := gen.divertFixed(r, gen.newChild(parentBoxID), style); err != nil {
			return nil, err
		}
		return nil, nil
	}

	return gen.normalFlow(r, parentBoxID, style)
}

func (gen *treeBuilder) normalFlow(r *RenderNode, parentBoxID BoxID, style *ComputedStyle) ([]FlowItem, error) {
	display := r.Display
	if r.Replaced != nil {
		if display.Outer != OuterInline || len(r.Children()) != 0 || style.Width.Kind != LenPx ||
			!validDimension(style.Width.Value) || !validDimension(r.Replaced.Height) {
			return nil, buildError(r.ID, fmt.Errorf("replaced leaf requires inline display, no children and finite nonnegative fixed dimensions"))
		}
		size := *r.Replaced
		return []FlowItem{InlineItem(&LayoutNode{BoxID: gen.newChild(parentBoxID), NodeID: r.ID, Box: BoxInlineBlock, Style: style, Replaced: &size})}, nil
	}
	switch display {
	case Display{Kind: DisplayBox, Outer: OuterInline, Inner: InnerFlow}:
		return gen.inlineElement(r, parentBoxID, style)
	case Display{Kind: DisplayBox, Outer: OuterInline, Inner: InnerFlowRoot}:
		boxID := gen.newChild(parentBoxID)
		node, err := buildBlockContainerWithStyle(gen, r, BoxInlineBlock, boxID, style)
		if err != nil {
			return nil, err
		}
		return []FlowItem{InlineItem(node)}, nil
	case Display{Kind: DisplayBox, Outer: OuterBlock, Inner: InnerFlow},
		Display{Kind: DisplayBox, Outer: OuterBlock, Inner: InnerFlow, ListItem: true},
		Display{Kind: DisplayBox, Outer: OuterBlock, Inner: InnerFlowRoot}:
		boxID := gen.newChild(parentBoxID)
		node, err := buildBlockContainerWithStyle(gen, r, BoxBlock, boxID, style)
		if err != nil {
			return nil, err
		}
		return []FlowItem{BlockItem(node)}, nil
	default:
		return nil, buildError(r.ID, fmt.Errorf("%w: %s", ErrUnsupportedDisplay, display))
	}
}

func (gen *treeBuilder) inlineElement(r *RenderNode, parentBoxID BoxID, style *ComputedStyle) ([]FlowItem, error) {
	previous := gen.ancestry
	gen.ancestry.inline = true
	defer func() { gen.ancestry = previous }()
	flow := make([]FlowItem, 0, len(r.Children()))
	for _, child := range r.Children() {
		items, err := buildInlineFlowWithFont(gen, child, parentBoxID, style.FontSizePx, style.WhiteSpace)
		if err != nil {
			return nil, err
		}
		flow = append(flow, items...)
	}
	if containsBlockFlow(flow) {
		proto := &LayoutNode{Style: style, NodeID: r.ID, Box: BoxInline, FC: FCInline}
		return wrapInlineRunsForElement(gen.boxIDGen, proto, flow, parentBoxID), nil
	}
	boxID := gen.newChild(parentBoxID)
	return []FlowItem{InlineItem(&LayoutNode{
		Style:    style,
		BoxID:    boxID,
		NodeID:   r.ID,
		Box:      BoxInline,
		FC:       FCInline,
		Children: inlineChildren(flow),
	})}, nil
}

func buildText(r *RenderNode, opts BuildOptions, whitespace text.WhiteSpace) (*LayoutNode, error) {
	if r == nil || r.HTMLNode() == nil {
		return nil, nil
	}
	if r.Text == nil {
		if r.HTMLNode().Data == "" {
			return nil, nil
		}
		return nil, buildError(r.ID, fmt.Errorf("nonempty text requires a source TextRef"))
	}
	ref := *r.Text
	if ref.Range.End < ref.Range.Start {
		return nil, buildError(r.ID, fmt.Errorf("reversed text range"))
	}
	if ref.Range.End == ref.Range.Start {
		return nil, nil
	}
	leaf, err := readTextLeaf(ref, r.HTMLNode().Data, opts, whitespace)
	if err != nil {
		return nil, buildError(r.ID, err)
	}
	return leaf, nil
}

// Both sources supply a checked, nonempty range. Only authored text can
// fall back to HTML data when a reader is absent.
func readTextLeaf(ref text.TextRef, content string, opts BuildOptions, whitespace text.WhiteSpace) (*LayoutNode, error) {
	if opts.ReadText != nil {
		var err error
		content, err = opts.ReadText(ref)
		if err != nil {
			return nil, fmt.Errorf("read text: %w", err)
		}
	}
	if uint64(len(content)) != ref.Range.End-ref.Range.Start || !utf8.ValidString(content) {
		return nil, fmt.Errorf("text reader must supply the referenced UTF-8 range")
	}
	return &LayoutNode{Box: BoxText, Text: ref, collapsibleText: whitespace.CollapsesEntirely(content)}, nil
}

// An empty or inline-only container keeps one paragraph group. Once a block
// occurs, every surviving inline run needs its own anonymous block owner.
// Suppress collapsible whitespace only in that mixed-flow case.
func normalizeBlockChildren(gen *boxIDGen, flow []FlowItem, parentBoxID BoxID) ([]*LayoutNode, error) {
	if len(flow) == 0 {
		return []*LayoutNode{wrapInAnonymousInline(gen, parentBoxID, nil)}, nil
	}

	hasBlock := false
	hasInline := false
	for _, item := range flow {
		if item.Kind == FlowBlock {
			hasBlock = true
		} else {
			hasInline = true
		}
	}

	if hasBlock && !hasInline {
		children := make([]*LayoutNode, 0, len(flow))
		for _, item := range flow {
			children = append(children, item.Node)
		}
		return children, nil
	}

	if hasInline && !hasBlock {
		inlines := make([]*LayoutNode, 0, len(flow))
		for _, item := range flow {
			inlines = append(inlines, item.Node)
		}
		return []*LayoutNode{wrapInAnonymousInline(gen, parentBoxID, inlines)}, nil
	}

	children := make([]*LayoutNode, 0, len(flow))
	inlineRun := make([]*LayoutNode, 0, len(flow))
	flushInlineRun := func() {
		if len(inlineRun) == 0 {
			return
		}
		if onlyCollapsibleInlineRun(inlineRun) {
			inlineRun = inlineRun[:0]
			return
		}
		// Retained runs must not share the buffer reused for subsequent children.
		run := append([]*LayoutNode(nil), inlineRun...)
		children = append(children, wrapInlineRunAsAnonymousBlock(gen, parentBoxID, run))
		inlineRun = inlineRun[:0]
	}

	for _, item := range flow {
		if item.Kind == FlowInline {
			inlineRun = append(inlineRun, item.Node)
			continue
		}
		flushInlineRun()
		children = append(children, item.Node)
	}
	flushInlineRun()

	return children, nil
}

func wrapInAnonymousInline(gen *boxIDGen, parentBoxID BoxID, inlines []*LayoutNode) *LayoutNode {
	return &LayoutNode{
		BoxID:    gen.newChild(parentBoxID),
		NodeID:   0,
		Box:      BoxAnonymousInline,
		FC:       FCInline,
		Children: inlines,
	}
}

func wrapInlineRunAsAnonymousBlock(gen *boxIDGen, parentBoxID BoxID, inlines []*LayoutNode) *LayoutNode {
	anonBlockID := gen.newChild(parentBoxID)
	ai := wrapInAnonymousInline(gen, anonBlockID, inlines)
	return &LayoutNode{
		BoxID:    anonBlockID,
		NodeID:   0,
		Box:      BoxAnonymousBlock,
		FC:       FCBlock,
		Children: []*LayoutNode{ai},
	}
}

// Hoist blocks out of an inline element. Each intervening inline run gets
// a distinct BoxID while retaining the source NodeID and computed style.
func wrapInlineRunsForElement(gen *boxIDGen, proto *LayoutNode, flow []FlowItem, parentBoxID BoxID) []FlowItem {
	if proto == nil {
		return nil
	}
	out := make([]FlowItem, 0, len(flow))
	run := make([]*LayoutNode, 0, len(flow))

	flush := func() {
		if len(run) == 0 {
			return
		}
		out = append(out, InlineItem(&LayoutNode{
			BoxID:    gen.newChild(parentBoxID),
			NodeID:   proto.NodeID,
			Style:    proto.Style,
			Box:      proto.Box,
			FC:       proto.FC,
			Children: append([]*LayoutNode(nil), run...),
		}))
		run = run[:0]
	}

	for _, item := range flow {
		if item.Kind == FlowInline {
			run = append(run, item.Node)
			continue
		}
		flush()
		out = append(out, item)
	}
	flush()
	return out
}

func isTextNode(n *html.Node) bool {
	return n != nil && n.Type == html.TextNode
}

func containsBlockFlow(flow []FlowItem) bool {
	for _, item := range flow {
		if item.Kind == FlowBlock {
			return true
		}
	}
	return false
}

func inlineChildren(flow []FlowItem) []*LayoutNode {
	children := make([]*LayoutNode, 0, len(flow))
	for _, item := range flow {
		if item.Kind == FlowInline {
			children = append(children, item.Node)
		}
	}
	return children
}

// Suppress only complete inline runs in mixed block/inline flow. Inline-only
// containers (including explicitly empty paragraphs) keep their normal group.
func onlyCollapsibleInlineRun(nodes []*LayoutNode) bool {
	for _, n := range nodes {
		switch n.Box {
		case BoxText:
			if !n.collapsibleText {
				return false
			}
		case BoxInline:
			if hasInlineEdges(n.Style) || !onlyCollapsibleInlineRun(n.Children) {
				return false
			}
		default:
			return false // Atomics remain significant even at zero size.
		}
	}
	return true
}
