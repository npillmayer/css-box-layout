package layout

import (
	"errors"
	"fmt"

	"github.com/npillmayer/css-box-layout/text"
)

// TableRole identifies an internal table participant, without outer/inner axes.
type TableRole uint8

const (
	TableRoleNone TableRole = iota
	TableRoleHeaderGroup
	TableRoleBodyGroup
	TableRoleRow
	TableRoleCell
)

// TableStyle supplies explicit separate-border spacing. Only finite nonnegative
// px/em lengths are supported. The zero value means zero px on both axes.
// Auto layout, top alignment and one grid slot per cell are profile invariants.
type TableStyle struct {
	BorderSpacingX Length
	BorderSpacingY Length
}

var (
	// ErrInvalidTable identifies malformed table structure, metadata or values.
	ErrInvalidTable = errors.New("invalid table input")
	// ErrUnsupportedTable identifies semantics or execution stages outside the profile.
	ErrUnsupportedTable = errors.New("unsupported table layout")
)

func isTableBox(box BoxKind) bool { return box >= BoxTable && box <= BoxTableCell }

// Zero is BoxBlock, never a table participant.
func renderTableBox(d Display) BoxKind {
	if d.Kind == DisplayBox && d.Inner == InnerTable {
		return BoxTable
	}
	if d.Kind == DisplayInternal {
		switch d.Internal {
		case TableRoleHeaderGroup:
			return BoxTableHeaderGroup
		case TableRoleBodyGroup:
			return BoxTableRowGroup
		case TableRoleRow:
			return BoxTableRow
		case TableRoleCell:
			return BoxTableCell
		}
	}
	return 0
}

func validateRenderTable(r *RenderNode, s ComputedStyle) error {
	box := renderTableBox(r.Display)
	if box == BoxTable && (r.Display.Outer != OuterBlock || r.Display.ListItem) {
		return fmt.Errorf("%w: only a block table without list semantics is supported", ErrUnsupportedTable)
	}
	if isTableBox(box) && r.Replaced != nil {
		return fmt.Errorf("%w: replaced table participant", ErrUnsupportedTable)
	}
	return validateTableStyle(box, s)
}

// Shared by source construction and hand-built normalized input. Font-dependent
// resolution belongs to BOX-TABLE-02; construction retains unresolved em values.
func validateTableStyle(box BoxKind, s ComputedStyle) error {
	if (box == BoxTable) != (s.Table != nil) {
		return fmt.Errorf("%w: Table style is required only on the table principal", ErrInvalidTable)
	}
	if !isTableBox(box) {
		return nil
	}
	if s.Position != PositionStatic || s.Fixed != nil || s.List != nil {
		return fmt.Errorf("%w: positioned or list table participant", ErrUnsupportedTable)
	}
	if err := validateComputedStyle(s); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidTable, err)
	}
	if s.Width.Kind != LenAuto {
		return fmt.Errorf("%w: table participant width must be auto", ErrUnsupportedTable)
	}
	length := func(l Length, auto, signed bool) error {
		if l.Kind > LenAuto || !finite(l.Value) || (!signed && l.Value < 0) {
			return fmt.Errorf("%w: invalid table length", ErrInvalidTable)
		}
		if l.Kind == LenPercent {
			return fmt.Errorf("%w: percentage table length", ErrUnsupportedTable)
		}
		if l.Kind == LenAuto && !auto {
			return fmt.Errorf("%w: auto table edge or spacing", ErrInvalidTable)
		}
		return nil
	}
	if s.Table != nil {
		for _, l := range []Length{s.Table.BorderSpacingX, s.Table.BorderSpacingY} {
			if err := length(l, false, false); err != nil {
				return err
			}
		}
	}
	for i, edges := range []EdgeLengths{s.Margin, s.Padding, s.Border} {
		for _, l := range []Length{edges.Top, edges.Right, edges.Bottom, edges.Left} {
			if err := length(l, i == 0 && box == BoxTable, i == 0); err != nil {
				return err
			}
			zero := box != BoxTable && (i == 0 || box != BoxTableCell)
			if zero && (l.Kind == LenAuto || l.Value != 0) {
				return fmt.Errorf("%w: cell margins and row/group edges must be zero", ErrInvalidTable)
			}
		}
	}
	return nil
}

// tableShape checks only immediate structure, except rectangularity at the table
// principal. It reports the offending source-bearing node for BuildError.
func tableShape(n *LayoutNode) (*LayoutNode, error) {
	fail := func(at *LayoutNode, message string) (*LayoutNode, error) {
		return at, fmt.Errorf("%w: %s", ErrInvalidTable, message)
	}
	for _, c := range n.Children {
		if c == nil {
			return fail(n, "nil table child")
		}
		if c.Box == BoxTable {
			return c, fmt.Errorf("%w: nested table", ErrUnsupportedTable)
		}
	}
	switch n.Box {
	case BoxTable:
		if len(n.Children) < 1 || len(n.Children) > 2 || n.Children[0].Box != BoxTableHeaderGroup || (len(n.Children) == 2 && n.Children[1].Box != BoxTableRowGroup) {
			return fail(n, "expected one header group followed by an optional body group")
		}
		columns := 0
		for _, group := range n.Children {
			if at, err := tableShape(group); err != nil {
				return at, err
			}
			for _, row := range group.Children {
				if at, err := tableShape(row); err != nil {
					return at, err
				}
				if columns == 0 {
					columns = len(row.Children)
				}
				if len(row.Children) != columns {
					return fail(row, "unequal row cell counts")
				}
			}
		}
	case BoxTableHeaderGroup, BoxTableRowGroup:
		if len(n.Children) == 0 || (n.Box == BoxTableHeaderGroup && len(n.Children) != 1) {
			return fail(n, "header requires one row; body requires at least one row")
		}
		for _, c := range n.Children {
			if c.Box != BoxTableRow {
				return fail(c, "group child must be a row")
			}
		}
	case BoxTableRow:
		if len(n.Children) == 0 {
			return fail(n, "row requires at least one cell")
		}
		for _, c := range n.Children {
			if c.Box != BoxTableCell {
				return fail(c, "row child must be a cell")
			}
		}
	case BoxTableCell:
		if len(n.Children) != 1 || n.Children[0].Box != BoxAnonymousInline {
			return fail(n, "cell requires exactly one anonymous inline group")
		}
	}
	return nil, nil
}

// validateTableTree is independent of execution. A successful construction is
// not permission for generic block algorithms to lay out table internals.
func validateTableTree(root *LayoutNode) (bool, error) {
	found := false
	seen := map[*LayoutNode]bool{}
	ids := map[BoxID]bool{}
	duplicate := false
	var visit func(*LayoutNode, *LayoutNode, bool, bool) error
	visit = func(n, parent *LayoutNode, forbidden, inCell bool) error {
		if n == nil {
			return nil
		}
		if seen[n] {
			duplicate = true
			return nil
		}
		seen[n] = true
		duplicate = duplicate || n.BoxID == 0 || ids[n.BoxID]
		ids[n.BoxID] = true
		s := styleOrDefault(n.Style)
		if err := validateTableStyle(n.Box, s); err != nil {
			return fmt.Errorf("box %d: %w", n.BoxID, err)
		}
		if isTableBox(n.Box) {
			found = true
			if n.Box == BoxTable && (forbidden || inCell || parent != nil && parent.Box != BoxBlock && parent.Box != BoxAnonymousBlock) {
				return fmt.Errorf("box %d: %w: incompatible table ancestry", n.BoxID, ErrUnsupportedTable)
			}
			if n.Box != BoxTable {
				valid := parent != nil && ((n.Box == BoxTableHeaderGroup || n.Box == BoxTableRowGroup) && parent.Box == BoxTable || n.Box == BoxTableRow && (parent.Box == BoxTableHeaderGroup || parent.Box == BoxTableRowGroup) || n.Box == BoxTableCell && parent.Box == BoxTableRow)
				if !valid {
					return fmt.Errorf("box %d: %w: internal role outside its table parent", n.BoxID, ErrInvalidTable)
				}
			}
			fc, bfc := FCNone, false
			if n.Box == BoxTable {
				fc, bfc = FCTable, true
			}
			if n.Box == BoxTableCell {
				fc, bfc = FCInline, true
			}
			if n.FC != fc || n.EstablishesBFC != bfc || n.Replaced != nil || n.Marker != nil || n.Text != (text.TextRef{}) || n.AllowTextOverflow && n.Box != BoxTableCell {
				return fmt.Errorf("box %d: %w: inconsistent table role metadata", n.BoxID, ErrInvalidTable)
			}
			if at, err := tableShape(n); err != nil {
				return fmt.Errorf("box %d: %w", at.BoxID, err)
			}
		}
		if inCell {
			if err := validateComputedStyle(s); err != nil {
				return fmt.Errorf("box %d: %w: %w", n.BoxID, ErrInvalidTable, err)
			}
			if n.AllowTextOverflow || n.Box == BoxAnonymousInline && (parent == nil || parent.Box != BoxTableCell) {
				return fmt.Errorf("box %d: %w: inconsistent cell inline group/owner", n.BoxID, ErrInvalidTable)
			}
			if n.Box != BoxAnonymousInline && n.Box != BoxInline && n.Box != BoxText && !(n.Box == BoxInlineBlock && n.Replaced != nil) || s.Position != PositionStatic || s.Fixed != nil || s.List != nil || n.Marker != nil {
				return fmt.Errorf("box %d: %w: unsupported cell content", n.BoxID, ErrUnsupportedTable)
			}
			if n.Replaced != nil && (n.Box != BoxInlineBlock || len(n.Children) != 0 || s.Width.Kind != LenPx || !finite(s.Width.Value) || s.Width.Value < 0 || !finite(n.Replaced.Height) || n.Replaced.Height < 0) {
				return fmt.Errorf("box %d: %w: invalid sized cell atomic", n.BoxID, ErrInvalidTable)
			}
			if n.Box == BoxText && (len(n.Children) != 0 || n.Text.Range.End <= n.Text.Range.Start) {
				return fmt.Errorf("box %d: %w: invalid cell text", n.BoxID, ErrInvalidTable)
			}
		}
		for _, child := range n.Children {
			if child == nil && (inCell || isTableBox(n.Box)) {
				return fmt.Errorf("%w: nil table child", ErrInvalidTable)
			}
			if err := visit(child, n, forbidden || n.Box == BoxInlineBlock || s.Position != PositionStatic, inCell || n.Box == BoxTableCell); err != nil {
				return err
			}
		}
		return nil
	}
	err := visit(root, nil, false, false)
	if err == nil && found && duplicate {
		err = fmt.Errorf("%w: zero or repeated table-tree identity", ErrInvalidTable)
	}
	return found, err
}

// Fixed layout and detached paragraph scopes reject table-bearing input.
func rejectTableExecution(root *LayoutNode) error {
	found, err := validateTableTree(root)
	if err != nil {
		return err
	}
	if found {
		return fmt.Errorf("%w: tables are unsupported in this execution path", ErrUnsupportedTable)
	}
	return nil
}

func rejectTableFit(root *LayoutNode) error {
	return tableFitError(root, rejectTableExecution(root))
}

func tableFitError(root *LayoutNode, err error) error {
	if err != nil {
		kind := ErrInvalidFit
		if errors.Is(err, ErrUnsupportedTable) {
			kind = ErrUnsupportedFit
		}
		var box BoxID
		if root != nil {
			box = root.BoxID
		}
		return &FitError{box, fmt.Errorf("%w: %w", kind, err)}
	}
	return nil
}
