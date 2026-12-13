package layout

import (
	"context"
	"fmt"
)

// BuildLayoutTree builds normal-flow input. Use BuildLayoutTrees when fixed
// boxes may occur: this entry point returns ErrFixedLayoutRequired rather than
// silently discarding that branch. A static root must be a non-replaced block
// flow, block flow-root or block table element. Nil/display:none returns (nil, nil).
// Errors are *BuildError values and retain errors.Is/errors.As causes. BoxIDs
// are scoped to this build; qualify them with the caller's tree identity.
func BuildLayoutTree(renderRoot *RenderNode, opts BuildOptions) (*LayoutNode, error) {
	trees, err := BuildLayoutTrees(renderRoot, opts)
	if err != nil {
		return nil, err
	}
	if len(trees.Fixed) != 0 {
		return nil, buildRootError(renderRoot.ID, buildError(trees.Fixed[0].NodeID, fmt.Errorf("%w: use BuildLayoutTrees", ErrFixedLayoutRequired)))
	}
	return trees.Flow, nil
}

// ResolveUsedValues resolves normal-flow edges and widths into a fresh table
// keyed by BoxID. Available auto content widths round inward to CSS float32;
// a representational remainder does not become an auto margin. Auto inline-block
// widths and dependent values remain pending until intrinsic sizing in FlowLayout.
// Neither the input tree nor its styles are modified.
// Table edges/spacing resolve, but shared widths and auto margins remain pending.
func ResolveUsedValues(root *LayoutNode, ctx ResolveContext) (UsedValuesTable, error) {
	if err := validateNormalFlowParticipants(root); err != nil {
		return nil, err
	}
	used := make(UsedValuesTable)
	if root == nil {
		return used, nil
	}
	if err := validateTableResolution(root, ctx); err != nil {
		return nil, err
	}
	if err := resolveUsedValues(root, ctx, used); err != nil {
		return nil, err
	}
	return used, nil
}

// LayoutOptions supplies services used by [FlowLayout]. Containers is needed
// for formatted custom blocks. Markers measures visible list markers.
type LayoutOptions struct {
	Context    context.Context   // custom execution; nil uses context.Background
	Containers ContainerExecutor // borrowed only for this call
	Markers    MarkerMeasurer
}

// FlowLayout computes fresh geometry without mutating root or used. Callbacks
// must honor the read-only input contract and keep retained results per invocation.
// On failure no result is returned; previous results and inputs remain unchanged.
// Ordinary border widths use one nearest conversion of content plus edges;
// tables retain shared track allocations separately from inward receivers.
// Complete layout retains actual overflow; finite-frame fitting checks enclosure
// separately and does not clamp overflowing material.
//
// Supply an [InlineLayouter] for each tree containing inline groups, even
// empty ones. Auto-width inline blocks and tables also need an
// [IntrinsicMeasurer]. The containing width comes from [ResolveUsedValues].
func FlowLayout(
	root *LayoutNode,
	used UsedValuesTable,
	inline InlineLayouter,
	intrinsic IntrinsicMeasurer,
	ctx LayoutContext,
	opts LayoutOptions,
) (*LayoutResult, error) {
	if root == nil {
		return &LayoutResult{
			Root:     nil,
			Geometry: make(LayoutGeometryTable),
			Markers:  make(MarkerGeometryTable),
		}, nil
	}
	if err := validateNormalFlowParticipants(root); err != nil {
		return nil, err
	}
	if err := validateUsedValues(root, used); err != nil {
		return nil, err
	}
	if err := validateAtomicWidths(root); err != nil {
		return nil, err
	}
	markers := newMarkerPass(root)
	markers.metrics = newMarkerMetrics(opts.Markers)
	markers.metrics.usedFonts(used)
	resolved, err := finalizeAutoWidths(root, used, intrinsic, markers.metrics)
	if err != nil {
		return nil, err
	}
	used = resolved
	if err := markers.measure(used, opts.Markers); err != nil {
		return nil, err
	}
	call := opts.Context
	if call == nil {
		call = context.Background()
	}
	custom := &customFlow{InlineLayouter: inline, ctx: call, executor: opts.Containers, boxes: map[BoxID]Box{}}
	inline = custom
	geom := make(LayoutGeometryTable)
	_, err = layoutBlockContainer(root, used, geom, inline, intrinsic, true, markers)
	if err != nil {
		return nil, err
	}
	markerGeometry, err := markers.geometry(used, geom)
	if err != nil {
		return nil, err
	}
	return &LayoutResult{
		Custom:   custom.boxes,
		Root:     root,
		Geometry: geom,
		Markers:  markerGeometry,
	}, nil
}

// ComputeLayoutWithConstraints is kept for compatibility; prefer FlowLayout.
func ComputeLayoutWithConstraints(
	root *LayoutNode,
	used UsedValuesTable,
	inline InlineLayouter,
	intrinsic IntrinsicMeasurer,
	ctx LayoutContext,
	opts LayoutOptions,
) (*LayoutResult, error) {
	return FlowLayout(root, used, inline, intrinsic, ctx, opts)
}

// LayoutResult owns fresh box/marker geometry tables and shares the immutable structural
// root. Treat results as read-only; use a new tree for changed styles/structure.
// FlowLayout does not retain or mutate the caller's used-values table.
type LayoutResult struct {
	Custom   map[BoxID]Box // frozen interiors; positions are the owning content origins
	Root     *LayoutNode
	Geometry LayoutGeometryTable
	Markers  MarkerGeometryTable
}

func layoutBlockContainer(
	node *LayoutNode,
	used UsedValuesTable,
	geom LayoutGeometryTable,
	inline InlineLayouter,
	intrinsic IntrinsicMeasurer,
	isRoot bool,
	markers *markerPass,
) (blockMarginSummary, error) {
	if node == nil {
		return blockMarginSummary{}, nil
	}
	if node.Box == BoxTable {
		return layoutTable(node, used, geom, inline, intrinsic, markers)
	}
	u := used[node.BoxID]
	content := Rect{
		X: u.Border.Left + u.Padding.Left,
		Y: u.Border.Top + u.Padding.Top,
		W: u.ContentWidth,
	}
	frame := Rect{
		X: 0,
		Y: 0,
		W: borderBoxWidth(u),
	}

	interior, err := layoutBlockContent(node, used, geom, inline, intrinsic, isRoot, markers)
	if err != nil {
		return blockMarginSummary{}, err
	}
	interior = markers.fallback(node.BoxID, interior)
	content.H = interior.Height
	frame.H = content.H + u.Padding.Top + u.Padding.Bottom + u.Border.Top + u.Border.Bottom

	if !finite(frame.W) || !finite(frame.H) {
		return blockMarginSummary{}, fmt.Errorf("box %d: non-finite layout dimensions", node.BoxID)
	}
	geom[node.BoxID] = LayoutGeometry{Frame: frame, Content: content}
	eligibility := blockCollapseEligibility(node, u, isRoot, interior.Through)
	return summarizeBlockMargins(u, eligibility, interior.Margins, frame), nil
}

type blockContentResult struct {
	Height  float32
	Through bool
	Margins childMarginSummary
}

// Lay out the interior and descendant geometry without constructing the owner's
// frame. Normal flow uses the natural height; fixed roots apply their own height
// constraints before constructing and validating their final geometry.
func layoutBlockContent(
	node *LayoutNode,
	used UsedValuesTable,
	geom LayoutGeometryTable,
	inline InlineLayouter,
	intrinsic IntrinsicMeasurer,
	isRoot bool,
	markers *markerPass,
) (blockContentResult, error) {
	if node.Box == BoxCustom {
		p, ok := inline.(customLayout)
		if !ok {
			return blockContentResult{}, ErrUnsupportedCapability
		}
		b, err := p.customBox(node, used[node.BoxID].ContentWidth)
		if err != nil {
			return blockContentResult{}, err
		}
		i, _ := b.Info()
		return blockContentResult{Height: i.Height}, nil
	}
	if node.Replaced != nil {
		return blockContentResult{Height: node.Replaced.Height}, nil
	}
	if isInlineOnlyBlockContainer(node) {
		return layoutInlineContent(node, used, geom, inline, intrinsic, markers)
	}
	h, margins, err := layoutBlockChildrenVertical(node, used, geom, inline, intrinsic, isRoot, markers)
	if err != nil {
		return blockContentResult{}, err
	}
	return blockContentResult{Height: h, Through: margins.Through, Margins: margins}, nil
}

// Defer each adjoining group until a non-through child or the owner boundary.
// Empty boxes get their own CSS hypothetical-border origin; they never advance
// the flow cursor. Children retain coordinates relative to this owner's content.
func layoutBlockChildrenVertical(
	owner *LayoutNode,
	used UsedValuesTable,
	geom LayoutGeometryTable,
	inline InlineLayouter,
	intrinsic IntrinsicMeasurer,
	isRoot bool,
	markers *markerPass,
) (contentHeight float32, margins childMarginSummary, err error) {
	edges := blockCollapseEligibility(owner, used[owner.BoxID], isRoot, false)
	var y float64
	var pending marginStrut
	atTop := true
	margins.Through = true
	for _, child := range owner.Children {
		if child == nil {
			continue
		}
		summary, err := layoutBlockContainer(child, used, geom, inline, intrinsic, false, markers)
		if err != nil {
			return 0, childMarginSummary{}, err
		}
		margins = margins.append(summary)
		var childY float64
		if summary.Through {
			if !(atTop && edges.TopWithChildren) {
				childY = y + float64(pending.merge(summary.BeforeBottom).value())
			}
			pending = pending.merge(summary.Leading)
		} else {
			pending = pending.merge(summary.Leading)
			if !(atTop && edges.TopWithChildren) {
				childY = y + float64(pending.value())
			}
			y = childY + float64(summary.BorderHeight)
			pending = summary.Trailing
			atTop = false
		}
		if err := placeBlockChild(child.BoxID, owner.BoxID, used[child.BoxID].Margin.Left, childY, geom); err != nil {
			return 0, childMarginSummary{}, err
		}
		if child.Box == BoxTable {
			if err := placeTableContent(child.BoxID, used[child.BoxID], geom); err != nil {
				return 0, childMarginSummary{}, err
			}
		}
	}
	// The trailing group is outside an open bottom boundary. If every child
	// collapses through an open top, that same group has already escaped there.
	if !edges.BottomWithChildren && !(atTop && edges.TopWithChildren) {
		y += float64(pending.value())
	}
	height := float32(max(0, y))
	if !finite(height) {
		return 0, childMarginSummary{}, fmt.Errorf("box %d: content height overflow", owner.BoxID)
	}
	return height, margins, nil
}

func placeBlockChild(id, owner BoxID, x float32, y float64, geom LayoutGeometryTable) error {
	g := geom[id]
	contentX := float32(float64(g.Content.X) + float64(x) - float64(g.Frame.X))
	contentY := float32(float64(g.Content.Y) + y - float64(g.Frame.Y))
	if !finite(x) || !finiteCSS(y) || !finite(contentX) || !finite(contentY) {
		return fmt.Errorf("box %d: block coordinate overflow", id)
	}
	g.RelativeTo = owner
	g.Frame.X, g.Frame.Y = x, float32(y)
	g.Content.X, g.Content.Y = contentX, contentY
	geom[id] = g
	return nil
}
