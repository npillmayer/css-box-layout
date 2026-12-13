package layout

import "slices"

// TableSnapshot is detached structural and geometric inspection of one completed
// native table. It retains no tree, paragraphs, services or continuation. Rows
// preserve header/body association; a body group does not imply keep-together.
type TableSnapshot struct{ data *tableSnapshot }
type tableSnapshot struct {
	table, header, body       BoxID
	width, spacingX, spacingY float32
	columns                   []float32
	rows                      []TableRowSnapshot
}

// TableRowSnapshot describes one row in source order. Frame is relative to
// the content origin of Group. Cells lists box IDs in column order.
type TableRowSnapshot struct {
	Row, Group BoxID
	Header     bool
	Frame      Rect
	Cells      []BoxID
}

// Valid reports whether t describes a completed table.
func (t TableSnapshot) Valid() bool { return t.data != nil }

// Table returns the table principal’s box ID.
func (t TableSnapshot) Table() BoxID {
	if !t.Valid() {
		return 0
	}
	return t.data.table
}

// HeaderGroup returns the ID of the group containing the header row.
func (t TableSnapshot) HeaderGroup() BoxID {
	if !t.Valid() {
		return 0
	}
	return t.data.header
}

// BodyGroup returns the body group ID, or zero for a header-only table.
func (t TableSnapshot) BodyGroup() BoxID {
	if !t.Valid() {
		return 0
	}
	return t.data.body
}

// Width returns the table content width in CSS pixels, including grid spacing.
func (t TableSnapshot) Width() float32 {
	if !t.Valid() {
		return 0
	}
	return t.data.width
}

// Spacing returns horizontal and vertical border spacing in CSS pixels.
func (t TableSnapshot) Spacing() (float32, float32) {
	if !t.Valid() {
		return 0, 0
	}
	return t.data.spacingX, t.data.spacingY
}

// Columns returns a copy of the column widths, measured between the outer
// border edges of each cell and excluding intercolumn spacing.
func (t TableSnapshot) Columns() []float32 {
	if !t.Valid() {
		return nil
	}
	return slices.Clone(t.data.columns)
}

// Rows returns the header followed by body rows. The caller owns the
// returned slice and each row’s Cells slice.
func (t TableSnapshot) Rows() []TableRowSnapshot {
	if !t.Valid() {
		return nil
	}
	out := slices.Clone(t.data.rows)
	for i := range out {
		out[i].Cells = slices.Clone(out[i].Cells)
	}
	return out
}

// SnapshotTable records the row identities and column allocations of a
// completed native table. Pass the normalized table root together with
// [FitAlternative.UsedValues] and [FitAlternative.Geometry] from the same
// selection. [ResolveUsedValues] alone leaves table widths pending.
//
// The snapshot owns copies of the data. To repeat a header, assemble the
// finished header and row boxes separately with [NewFragmentSequence].
func SnapshotTable(root *LayoutNode, used UsedValuesTable, geometry LayoutGeometryTable) (TableSnapshot, error) {
	if root == nil || root.Box != BoxTable {
		return TableSnapshot{}, ErrInvalidTable
	}
	if _, err := validateTableTree(root); err != nil {
		return TableSnapshot{}, err
	}
	u, ok := used[root.BoxID]
	if !ok || u.WidthPending || u.EdgesPending {
		return TableSnapshot{}, ErrInvalidTable
	}
	s := &tableSnapshot{
		table: root.BoxID, header: root.Children[0].BoxID,
		width: u.ContentWidth, spacingX: u.tableSpacing.x, spacingY: u.tableSpacing.y,
	}
	for _, group := range root.Children {
		if group.Box == BoxTableRowGroup {
			s.body = group.BoxID
		}
		for _, row := range group.Children {
			if err := s.appendRow(group, row, geometry); err != nil {
				return TableSnapshot{}, err
			}
		}
	}
	return TableSnapshot{s}, nil
}

// Validation guarantees a rectangular grid with the header first. Use the
// published cell frames to recover the shared tracks. Reconstructing them
// from content widths would lose the inward rounding of cell receivers.
func (s *tableSnapshot) appendRow(group, row *LayoutNode, geometry LayoutGeometryTable) error {
	g, ok := geometry[row.BoxID]
	if !ok || !validBoundsRect(g.Frame) {
		return ErrInvalidTable
	}
	r := TableRowSnapshot{
		Row: row.BoxID, Group: group.BoxID, Header: group.Box == BoxTableHeaderGroup,
		Frame: g.Frame, Cells: make([]BoxID, len(row.Children)),
	}
	for i, cell := range row.Children {
		c, ok := geometry[cell.BoxID]
		if !ok || !validBoundsRect(c.Frame) || !validBoundsRect(c.Content) {
			return ErrInvalidTable
		}
		if r.Header {
			s.columns = append(s.columns, c.Frame.W)
		} else if c.Frame.W != s.columns[i] {
			return ErrInvalidTable
		}
		r.Cells[i] = cell.BoxID
	}
	s.rows = append(s.rows, r)
	return nil
}
