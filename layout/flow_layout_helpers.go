package layout

import "fmt"

func isInlineOnlyBlockContainer(n *LayoutNode) bool {
	if n == nil || !IsBlockContainer(n.Box) {
		return false
	}
	if len(n.Children) != 1 {
		return false
	}
	return n.Children[0] != nil && n.Children[0].Box == BoxAnonymousInline
}

// Realize atomic interiors before delegating the enclosing paragraph. Copy
// marker inputs because the original metrics are needed to check placements.
func layoutInlineContent(
	node *LayoutNode,
	used UsedValuesTable,
	geom LayoutGeometryTable,
	inline InlineLayouter,
	intrinsic IntrinsicMeasurer,
	markers *markerPass,
) (blockContentResult, error) {
	if nilInterfaceValue(inline) {
		return blockContentResult{}, fmt.Errorf("box %d: inline layouter required", node.BoxID)
	}
	inlineRoot := node.Children[0]
	inside, err := markers.inline(inlineRoot)
	if err != nil {
		return blockContentResult{}, err
	}
	items, err := layoutAtomicInteriors(inlineRoot, used, geom, inline, intrinsic, markers)
	if err != nil {
		return blockContentResult{}, err
	}
	result, err := inline.LayoutInline(InlineRequest{
		Group: inlineRoot, OwnerID: node.BoxID,
		AllowTextOverflow: node.AllowTextOverflow,
		ContentWidth:      used[node.BoxID].ContentWidth,
		Used:              usedValuesView{table: used},
		Atomics:           realizedAtomicsView{items: items},
		FirstLine:         markers.minimum(node.BoxID),
		Markers:           append([]InlineMarker(nil), inside...),
	})
	if err != nil {
		return blockContentResult{}, fmt.Errorf("inline group %d (owner %d): %w", inlineRoot.BoxID, node.BoxID, err)
	}
	extent := result.Extent
	if !validDimension(extent.W) || !validDimension(extent.H) {
		return blockContentResult{}, fmt.Errorf("inline group %d: invalid layout extent %+v", inlineRoot.BoxID, extent)
	}
	if _, err := paragraphTextBounds(extent, result.TextBounds); err != nil {
		return blockContentResult{}, fmt.Errorf("inline group %d: %w", inlineRoot.BoxID, err)
	}
	if err := markers.acceptAnchor(node.BoxID, result); err != nil {
		return blockContentResult{}, fmt.Errorf("inline group %d (owner %d): %w", inlineRoot.BoxID, node.BoxID, err)
	}
	if err := markers.acceptInside(node.BoxID, inside, result); err != nil {
		return blockContentResult{}, fmt.Errorf("inline group %d (owner %d): %w", inlineRoot.BoxID, node.BoxID, err)
	}
	if result.AllowsMarginCollapse && (extent.H != 0 || len(items) != 0 || len(result.Atomics) != 0) {
		return blockContentResult{}, fmt.Errorf("inline group %d: margin collapse requires zero height and no atomics", inlineRoot.BoxID)
	}
	if err := placeAtomics(result.Atomics, items, node.BoxID, geom); err != nil {
		return blockContentResult{}, fmt.Errorf("inline group %d: %w", inlineRoot.BoxID, err)
	}
	return blockContentResult{Height: extent.H, Through: result.AllowsMarginCollapse}, nil
}
