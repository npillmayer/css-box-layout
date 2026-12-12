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
type TableRowSnapshot struct {
	Row, Group BoxID
	Header     bool
	Frame      Rect
	Cells      []BoxID
}

func (t TableSnapshot) Valid() bool { return t.data != nil }
func (t TableSnapshot) Table() BoxID {
	if !t.Valid() {
		return 0
	}
	return t.data.table
}
func (t TableSnapshot) HeaderGroup() BoxID {
	if !t.Valid() {
		return 0
	}
	return t.data.header
}
func (t TableSnapshot) BodyGroup() BoxID {
	if !t.Valid() {
		return 0
	}
	return t.data.body
}
func (t TableSnapshot) Width() float32 {
	if !t.Valid() {
		return 0
	}
	return t.data.width
}
func (t TableSnapshot) Spacing() (float32, float32) {
	if !t.Valid() {
		return 0, 0
	}
	return t.data.spacingX, t.data.spacingY
}
func (t TableSnapshot) Columns() []float32 {
	if !t.Valid() {
		return nil
	}
	return slices.Clone(t.data.columns)
}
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

// SnapshotTable records a completed native table from its normalized input and
// final result maps. It performs no sizing and grants no fragmentation authority.
// Inputs must remain immutable during this call; output does not retain them.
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
	s := &tableSnapshot{table: root.BoxID, header: root.Children[0].BoxID, width: u.ContentWidth, spacingX: u.tableSpacing.x, spacingY: u.tableSpacing.y}
	for gi, group := range root.Children {
		if gi > 0 {
			s.body = group.BoxID
		}
		for _, row := range group.Children {
			g, ok := geometry[row.BoxID]
			if !ok || !validBoundsRect(g.Frame) {
				return TableSnapshot{}, ErrInvalidTable
			}
			r := TableRowSnapshot{Row: row.BoxID, Group: group.BoxID, Header: gi == 0, Frame: g.Frame}
			for ci, cell := range row.Children {
				c, ok := geometry[cell.BoxID]
				if !ok || !validBoundsRect(c.Frame) || !validBoundsRect(c.Content) {
					return TableSnapshot{}, ErrInvalidTable
				}
				if len(s.rows) == 0 {
					s.columns = append(s.columns, c.Frame.W)
				} else if c.Frame.W != s.columns[ci] {
					return TableSnapshot{}, ErrInvalidTable
				}
				r.Cells = append(r.Cells, cell.BoxID)
			}
			s.rows = append(s.rows, r)
		}
	}
	return TableSnapshot{s}, nil
}
