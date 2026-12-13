package layout

import (
	"errors"
	"slices"
	"testing"
)

func TestSnapshotTableCopiesCompletedGrid(t *testing.T) {
	var cases []tableLayoutFixture
	readTableSection(t, "tables", &cases)
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			root, fitter, _ := tableFixtureFitter(t, tc)
			whole := collectFits(t, fitter, FitRequest{Width: tc.Available, Complete: true})[0]
			used, geometry := whole.UsedValues(), whole.Geometry()
			snapshot, err := SnapshotTable(root, used, geometry)
			if err != nil {
				t.Fatal(err)
			}
			x, y := snapshot.Spacing()
			if !snapshot.Valid() || snapshot.Table() != root.BoxID || snapshot.Width() != used[root.BoxID].ContentWidth ||
				[2]float32{x, y} != tc.Spacing || !slices.Equal(snapshot.Columns(), tc.Expected.Columns) {
				t.Fatalf("unexpected grid width %g, spacing (%g,%g), columns %v", snapshot.Width(), x, y, snapshot.Columns())
			}
			rows := snapshot.Rows()
			if len(rows) != len(tc.Rows) || snapshot.HeaderGroup() != root.Children[0].BoxID {
				t.Fatal("missing rows or header")
			}
			var body BoxID
			if len(root.Children) > 1 {
				body = root.Children[1].BoxID
			}
			if snapshot.BodyGroup() != body {
				t.Fatal("wrong body group")
			}
			index := 0
			for i, group := range root.Children {
				for _, row := range group.Children {
					r := rows[index]
					if r.Group != group.BoxID || r.Row != row.BoxID || r.Header != (i == 0) ||
						r.Frame != geometry[row.BoxID].Frame || len(r.Cells) != len(row.Children) {
						t.Fatalf("row %d: %+v", index, r)
					}
					for j, cell := range row.Children {
						if r.Cells[j] != cell.BoxID {
							t.Fatalf("row %d, cell %d: got %d, want %d", index, j, r.Cells[j], cell.BoxID)
						}
					}
					index++
				}
			}

			// Both inspection slices and the nested cell slices belong to the caller.
			snapshot.Columns()[0] = -1
			rows[0].Cells[0] = 0
			rows[0].Row = 0
			first := snapshot.Rows()[0]
			if first.Row == 0 || first.Cells[0] == 0 || snapshot.Columns()[0] < 0 {
				t.Fatal("inspection modified the snapshot")
			}
		})
	}
}

func TestSnapshotTableRejectsIncompleteGrid(t *testing.T) {
	root, fitter, _ := tableFixtureFitter(t, tableLayoutFixture{Rows: [][]tableCellFixture{{{}}, {{}}}})
	whole := collectFits(t, fitter, FitRequest{Width: 100, Complete: true})[0]
	used, geometry := whole.UsedValues(), whole.Geometry()
	pending, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: 100}})
	if err != nil {
		t.Fatal(err)
	}
	check := func(values UsedValuesTable) {
		t.Helper()
		if s, err := SnapshotTable(root, values, geometry); s.Valid() || !errors.Is(err, ErrInvalidTable) {
			t.Fatalf("incomplete grid returned valid=%t, err=%v", s.Valid(), err)
		}
	}
	check(pending)
	cell := root.Children[1].Children[0].Children[0].BoxID
	g := geometry[cell]
	g.Frame.W++
	geometry[cell] = g
	check(used)
	delete(geometry, cell)
	check(used)
}
