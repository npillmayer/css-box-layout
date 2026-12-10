package layout

import (
	"fmt"
	"math"
)

// Fitting can supply a previously completed table without repeating its cell
// services or sizing. Ordinary whole-tree layout has no replay implementation.
type tableGeometryReplay interface {
	replayTable(*LayoutNode, UsedValuesTable, LayoutGeometryTable) (blockMarginSummary, error)
}

// Whole-table coordination starts only after every width in the invocation has
// been finalized. Each cell uses the ordinary inline/image contract exactly
// once. All geometry is private invocation scratch until FlowLayout succeeds.
func layoutTable(node *LayoutNode, used UsedValuesTable, geom LayoutGeometryTable, inline InlineLayouter, intrinsic IntrinsicMeasurer, markers *markerPass) (blockMarginSummary, error) {
	if replay, ok := inline.(tableGeometryReplay); ok {
		return replay.replayTable(node, used, geom)
	}
	u := used[node.BoxID]
	sy := float64(u.tableSpacing.y)
	var prefix, gridFar, groupFar float64
	rowIndex := 0
	for _, group := range node.Children {
		// Row positions are published from the flattened grid prefix. Rebase
		// them onto the group's first published row, without another gap.
		base := float32(prefix + float64(rowIndex)*sy)
		groupY := float32(sy + float64(base))
		var localFar float64
		for _, row := range group.Children {
			rowHeight := float32(0)
			for _, cell := range row.Children {
				paragraph, err := layoutBlockContent(cell, used, geom, inline, intrinsic, false, markers)
				if err != nil {
					return blockMarginSummary{}, err
				}
				c := used[cell.BoxID]
				height, err := tableBorderHeight(paragraph.Height, float64(c.Padding.Top)+float64(c.Border.Top), float64(c.Padding.Bottom)+float64(c.Border.Bottom))
				if err != nil {
					return blockMarginSummary{}, fmt.Errorf("cell %d: %w", cell.BoxID, err)
				}
				rowHeight = max(rowHeight, height)
			}
			gridY := float32(prefix + float64(rowIndex)*sy)
			rowY := float32(float64(gridY) - float64(base))
			rowFrame := Rect{Y: rowY, W: used[row.BoxID].tableAllocation.width, H: rowHeight}
			geom[row.BoxID] = LayoutGeometry{RelativeTo: group.BoxID, Frame: rowFrame, Content: rowFrame}
			for _, cell := range row.Children {
				c := used[cell.BoxID]
				y, height, err := tableAxisReceiver(0, rowHeight, float64(c.Padding.Top)+float64(c.Border.Top), float64(c.Padding.Bottom)+float64(c.Border.Bottom))
				if err != nil {
					return blockMarginSummary{}, fmt.Errorf("cell %d: %w", cell.BoxID, err)
				}
				geom[cell.BoxID] = LayoutGeometry{
					RelativeTo: row.BoxID,
					Frame:      Rect{X: c.tableAllocation.x, W: c.tableAllocation.width, H: rowHeight},
					Content:    Rect{X: c.tableAllocation.contentX, Y: y, W: c.ContentWidth, H: height},
				}
			}
			localFar = max(localFar, float64(rowY)+float64(rowHeight))
			gridFar = max(gridFar, float64(gridY)+float64(rowHeight))
			prefix += float64(rowHeight)
			rowIndex++
		}
		frame := Rect{X: u.tableSpacing.x, Y: groupY, W: used[group.BoxID].tableAllocation.width, H: widthUp(localFar)}
		if !finite(base) || !finite(frame.Y) || !finite(frame.H) {
			return blockMarginSummary{}, fmt.Errorf("group %d: %w: vertical grid overflow", group.BoxID, ErrInvalidTable)
		}
		geom[group.BoxID] = LayoutGeometry{RelativeTo: node.BoxID, Frame: frame, Content: frame}
		groupFar = max(groupFar, float64(groupY)+float64(frame.H))
	}
	// Enclose both the flattened grid and its published structural groups. A
	// group's outward envelope may add a representational remainder, not a gap.
	contentHeight := max(widthUp(sy+float64(widthUp(gridFar))+sy), widthUp(groupFar+sy))
	frameHeight, err := tableBorderHeight(contentHeight, float64(u.Padding.Top)+float64(u.Border.Top), float64(u.Padding.Bottom)+float64(u.Border.Bottom))
	if err != nil {
		return blockMarginSummary{}, fmt.Errorf("table %d: %w", node.BoxID, err)
	}
	frame := Rect{W: u.tableAllocation.width, H: frameHeight}
	geom[node.BoxID] = LayoutGeometry{Frame: frame, Content: Rect{W: u.ContentWidth, H: frameHeight}}
	if err := placeTableContent(node.BoxID, u, geom); err != nil {
		return blockMarginSummary{}, err
	}
	// A table never collapses through, even at zero height. Only its own outer
	// margins participate in the ordinary surrounding block-flow equation.
	return summarizeBlockMargins(u, collapseEligibility{}, childMarginSummary{}, frame), nil
}

// Natural border heights use one nearest publication, enlarged outward whenever
// needed to enclose the paragraph after publishing the leading content edge.
func tableBorderHeight(content float32, leading, trailing float64) (float32, error) {
	ideal := float64(content) + leading + trailing
	height := max(float32(ideal), widthUp(max(ideal, float64(float32(leading))+float64(content)+trailing)))
	_, receiver, err := tableAxisReceiver(0, height, leading, trailing)
	if finite(height) && finite(content) && content >= 0 && (err != nil || receiver < content) {
		// An extreme edge/content ratio can lose a small positive content height
		// even in float64. One outward float32 step restores strict enclosure.
		height = math.Nextafter32(height, float32(math.Inf(1)))
		_, receiver, err = tableAxisReceiver(0, height, leading, trailing)
	}
	if err != nil || !finite(content) || content < 0 || !finite(height) || receiver < content {
		return 0, fmt.Errorf("%w: vertical allocation overflow", ErrInvalidTable)
	}
	return height, nil
}

// Re-publish table content from its final frame origin (root or ordinary block
// placement). Placement can only narrow its content receiver; child frames and
// retained paragraphs remain intact, including finite overflow.
func placeTableContent(id BoxID, u UsedValues, geom LayoutGeometryTable) error {
	g := geom[id]
	x, width, err := tableContentReceiver(g.Frame.X, g.Frame.W, u.Padding, u.Border)
	if err != nil {
		return fmt.Errorf("table %d: %w", id, err)
	}
	y, height, err := tableAxisReceiver(g.Frame.Y, g.Frame.H, float64(u.Padding.Top)+float64(u.Border.Top), float64(u.Padding.Bottom)+float64(u.Border.Bottom))
	if err != nil {
		return fmt.Errorf("table %d: %w", id, err)
	}
	g.Content = Rect{X: x, Y: y, W: min(u.ContentWidth, width), H: min(g.Content.H, height)}
	geom[id] = g
	return nil
}
