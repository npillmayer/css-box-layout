package layout

import "fmt"

// This context follows source ancestry, before split/hoist or fixed diversion
// can erase an unsupported placement. Each recursive builder restores it.
type tableBuildContext struct{ forbidden, inline, cell bool }

func (b *treeBuilder) buildTableNode(r *RenderNode, box BoxKind, id BoxID, style *ComputedStyle) (*LayoutNode, error) {
	if box == BoxTableCell {
		n, err := buildBlockContainerWithStyle(b, r, box, id, style)
		if err != nil {
			return nil, err
		}
		n.FC, n.EstablishesBFC = FCInline, true
		return n, nil
	}
	n := &LayoutNode{BoxID: id, NodeID: r.ID, Box: box, Style: style}
	if box == BoxTable {
		n.FC, n.EstablishesBFC = FCTable, true
	}
	for _, child := range r.Children() {
		if child == nil {
			continue
		}
		if err := validateRenderDisplay(child); err != nil {
			return nil, err
		}
		if child.Display.Kind == DisplayNone {
			continue
		}
		s, err := buildStyle(child, style.FontSizePx, style.WhiteSpace)
		if err != nil {
			return nil, err
		}
		if isTextNode(child.HTMLNode()) {
			t, err := buildText(child, b.options, s.WhiteSpace)
			if err != nil {
				return nil, err
			}
			if t == nil {
				continue
			}
			if !t.collapsibleText {
				return nil, buildError(child.ID, fmt.Errorf("%w: structural table text", ErrUnsupportedTable))
			}
			// Record a discarded occurrence so provenance says omitted, not empty.
			t.BoxID = b.newChild(id)
			b.trace.record(child.ID, t)
			continue
		}
		childBox := renderTableBox(child.Display)
		if childBox == BoxTable {
			return nil, buildError(child.ID, fmt.Errorf("%w: nested table", ErrUnsupportedTable))
		}
		valid := box == BoxTable && (childBox == BoxTableHeaderGroup || childBox == BoxTableRowGroup) || (box == BoxTableHeaderGroup || box == BoxTableRowGroup) && childBox == BoxTableRow || box == BoxTableRow && childBox == BoxTableCell
		if !valid {
			return nil, buildError(child.ID, fmt.Errorf("%w: incompatible table child", ErrInvalidTable))
		}
		c, err := b.buildTableNode(child, childBox, b.newChild(id), s)
		if err != nil {
			return nil, err
		}
		n.Children = append(n.Children, c)
		b.trace.record(child.ID, c)
	}
	if at, err := tableShape(n); err != nil {
		return nil, buildError(at.NodeID, err)
	}
	return n, nil
}
