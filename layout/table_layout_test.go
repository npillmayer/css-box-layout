package layout

import (
	"errors"
	"maps"
	"math"
	"reflect"
	"slices"
	"sync"
	"testing"
)

type tableLayoutFixture struct {
	ID        string
	Available float32
	Edges     [4]float32
	Spacing   [2]float32
	Rows      [][]tableCellFixture
	Expected  struct {
		Width, Height float32
		Columns, Rows []float32
		Receivers     [][]float32
		Paragraphs    [][][2]float32
		ColumnOrigins []float32 `json:"column_origins"`
		RowOrigins    []float32 `json:"row_origins"`
	}
}

type tableParagraphCall struct {
	request InlineRequest
	extent  InlineExtent
}

// Deterministic fake paragraphs retain their natural extent separately from
// core's row allocation. No table/group/row ever becomes a paragraph owner.
func tableFixtureLayouter(t *testing.T, root *LayoutNode, cells map[NodeID]tableCellFixture, measured *[]BoxID, calls *[]tableParagraphCall) InlineLayouter {
	t.Helper()
	groups := slices.Collect(InlineGroups(root))
	byOwner := map[BoxID]InlineGroup{}
	for _, g := range groups {
		byOwner[g.Owner.BoxID] = g
	}
	return resultFunc(func(r InlineRequest) (InlineResult, error) {
		if len(*measured) != len(groups) {
			t.Fatal("final paragraph before all cell intrinsics", *measured)
		}
		g, ok := byOwner[r.OwnerID]
		if !ok || g.Owner.Box != BoxTableCell || g.Group != r.Group || r.FirstLine != (FirstLineMinimum{}) || len(r.Markers) != 0 {
			t.Fatal("invalid cell request", r)
		}
		for _, group := range groups {
			u, ok := r.Used.Lookup(group.Owner.BoxID)
			if !ok || u.WidthPending || u.EdgesPending {
				t.Fatal("unfinished cell width reached paragraph", u)
			}
		}
		u, _ := r.Used.Lookup(r.OwnerID)
		if u.ContentWidth != r.ContentWidth {
			t.Fatal("wrong paragraph receiver", r.ContentWidth, u)
		}
		data := cells[g.Owner.NodeID]
		result := InlineResult{}
		if data.Image != nil {
			if len(g.Atomics) != 1 {
				t.Fatal("missing fixture image")
			}
			a, ok := r.Atomics.Lookup(g.Atomics[0].BoxID)
			if !ok || a.BorderWidth != data.Image[0] || a.BorderHeight != data.Image[1] {
				t.Fatal("unrealized image", a)
			}
			result.Extent = InlineExtent{W: a.BorderWidth, H: max(float32(10), a.BorderHeight)}
			result.Atomics = []AtomicPlacement{{BoxID: a.BoxID}}
		} else if len(data.Words) > 0 {
			line, widest := float32(0), float32(0)
			lines := 1
			for i, word := range data.Words {
				candidate := word
				if i > 0 {
					candidate += line + 4
				}
				if i > 0 && candidate > r.ContentWidth {
					widest = max(widest, line)
					line = word
					lines++
				} else {
					line = candidate
				}
			}
			lineHeight := data.LineHeight
			if lineHeight == 0 {
				lineHeight = 10
			}
			result.Extent = InlineExtent{W: max(widest, line), H: float32(lines) * lineHeight}
		} else {
			result.AllowsMarginCollapse = true
		}
		*calls = append(*calls, tableParagraphCall{r, result.Extent})
		return result, nil
	})
}

func runTableLayoutFixture(t *testing.T, tc tableLayoutFixture) (*LayoutNode, *LayoutResult, []tableParagraphCall) {
	t.Helper()
	input, cells := tableSizingInput(tc.Rows, [2]Length{lenPx(tc.Spacing[0]), lenPx(tc.Spacing[1])}, tc.Edges)
	root := buildGroupFixture(t, input)
	before := copyTestTree(root)
	used, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: tc.Available}})
	if err != nil {
		t.Fatal(err)
	}
	saved := maps.Clone(used)
	var measured []BoxID
	var calls []tableParagraphCall
	out, err := FlowLayout(root, used, tableFixtureLayouter(t, root, cells, &measured, &calls), tableFixtureMeasure(t, root, cells, &measured), LayoutContext{}, LayoutOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(root, before) || !reflect.DeepEqual(used, saved) {
		t.Fatal("layout mutated source/used input")
	}
	tableMeasureOrder(t, root, measured)
	var finalOrder []BoxID
	for _, call := range calls {
		finalOrder = append(finalOrder, call.request.OwnerID)
	}
	tableMeasureOrder(t, root, finalOrder)
	return root, out, calls
}

func TestTableFlowFixtures(t *testing.T) {
	var cases []tableLayoutFixture
	readTableSection(t, "tables", &cases)
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			root, out, calls := runTableLayoutFixture(t, tc)
			table := out.Geometry[root.BoxID]
			if table.Frame != (Rect{W: tc.Expected.Width, H: tc.Expected.Height}) || table.RelativeTo != 0 {
				t.Fatal("table allocation", table, tc.Expected)
			}
			i, callIndex := 0, 0
			for _, group := range root.Children {
				g := out.Geometry[group.BoxID]
				if g.RelativeTo != root.BoxID || g.Frame != g.Content || g.Frame.X != tc.Spacing[0] {
					t.Fatal("group geometry", g)
				}
				var groupFar float64
				for _, row := range group.Children {
					r := out.Geometry[row.BoxID]
					if r.RelativeTo != group.BoxID || r.Frame != r.Content || r.Frame.H != tc.Expected.Rows[i] || float32(float64(g.Content.Y)+float64(r.Frame.Y)) != tc.Expected.RowOrigins[i] {
						t.Fatal("row geometry", r, tc.Expected)
					}
					groupFar = max(groupFar, float64(r.Frame.Y)+float64(r.Frame.H))
					for j, cell := range row.Children {
						c := out.Geometry[cell.BoxID]
						call := calls[callIndex]
						callIndex++
						if c.RelativeTo != row.BoxID || c.Frame.W != tc.Expected.Columns[j] || c.Frame.H != tc.Expected.Rows[i] || c.Content.W != tc.Expected.Receivers[i][j] || c.Content.Y != tc.Rows[i][j].Edges[0] || c.Frame.Y != 0 {
							t.Fatal("cell geometry", c, tc.Expected)
						}
						if float32(float64(g.Content.X)+float64(r.Content.X)+float64(c.Frame.X)) != tc.Expected.ColumnOrigins[j] {
							t.Fatal("column alignment", c)
						}
						if call.request.OwnerID != cell.BoxID || call.request.ContentWidth != c.Content.W || [2]float32{call.extent.W, call.extent.H} != tc.Expected.Paragraphs[i][j] || call.extent.H > c.Content.H {
							t.Fatal("natural paragraph extent", call, c, tc.Expected)
						}
						if tc.Rows[i][j].Image != nil {
							atom := slices.Collect(InlineGroups(cell))[0].Atomics[0]
							a := out.Geometry[atom.BoxID]
							if a.RelativeTo != cell.BoxID || a.Frame != (Rect{W: tc.Rows[i][j].Image[0], H: tc.Rows[i][j].Image[1]}) {
								t.Fatal("image is not cell-content-relative", a)
							}
						}
					}
					i++
				}
				if g.Frame.H != widthUp(groupFar) {
					t.Fatal("extra group gap", g, groupFar)
				}
			}
		})
	}
}

func TestTableStructuralGeometryOracle(t *testing.T) {
	var cases []tableLayoutFixture
	readTableSection(t, "tables", &cases)
	root, out, _ := runTableLayoutFixture(t, cases[0])
	var oracle struct {
		Records []struct {
			Box            string
			RelativeTo     *string `json:"relative_to"`
			Frame, Content [4]float32
		}
		Absolute [][4]float32 `json:"absolute_cell_frames"`
	}
	readTableSection(t, "geometry", &oracle)
	h, b := root.Children[0], root.Children[1]
	hr, br := h.Children[0], b.Children[0]
	ids := map[string]BoxID{"table": root.BoxID, "header": h.BoxID, "body": b.BoxID, "header-row": hr.BoxID, "body-row": br.BoxID, "header-a": hr.Children[0].BoxID, "header-b": hr.Children[1].BoxID, "body-a": br.Children[0].BoxID, "body-b": br.Children[1].BoxID}
	rect := func(a [4]float32) Rect { return Rect{a[0], a[1], a[2], a[3]} }
	if len(out.Geometry) != len(oracle.Records) {
		t.Fatal("synthetic paragraph geometry", out.Geometry)
	}
	for _, record := range oracle.Records {
		want := LayoutGeometry{Frame: rect(record.Frame), Content: rect(record.Content)}
		if record.RelativeTo != nil {
			want.RelativeTo = ids[*record.RelativeTo]
		}
		if got := out.Geometry[ids[record.Box]]; got != want {
			t.Fatal(record.Box, got, want)
		}
	}
	for i, name := range []string{"header-a", "header-b", "body-a", "body-b"} {
		g := out.Geometry[ids[name]]
		x, y, err := contentOffset(g.RelativeTo, 0, out.Geometry)
		if err != nil {
			t.Fatal(err)
		}
		if got := [4]float32{x + g.Frame.X, y + g.Frame.Y, g.Frame.W, g.Frame.H}; got != oracle.Absolute[i] {
			t.Fatal("composed cell frame", got, oracle.Absolute[i])
		}
	}
}

func TestTableMultipleBodyRows(t *testing.T) {
	tc := tableLayoutFixture{Available: 100, Spacing: [2]float32{2, 3}, Rows: [][]tableCellFixture{{{Words: []float32{10}, LineHeight: 4}}, {{Words: []float32{20}, LineHeight: 5}}, {{Words: []float32{30}, LineHeight: 6}}, {{Words: []float32{40}, LineHeight: 7}}}}
	root, out, _ := runTableLayoutFixture(t, tc)
	header, body := root.Children[0], root.Children[1]
	if g := out.Geometry[header.BoxID]; g.Frame != (Rect{X: 2, Y: 3, W: 40, H: 4}) {
		t.Fatal(g)
	}
	if g := out.Geometry[body.BoxID]; g.Frame != (Rect{X: 2, Y: 10, W: 40, H: 24}) {
		t.Fatal(g)
	}
	for i, row := range body.Children {
		if y := out.Geometry[row.BoxID].Frame.Y; y != []float32{0, 8, 17}[i] {
			t.Fatal("body-local row origin", i, y)
		}
	}
	if out.Geometry[root.BoxID].Frame != (Rect{W: 44, H: 37}) {
		t.Fatal(out.Geometry[root.BoxID])
	}
}

func TestTableZeroSpacingSeparateCellEdges(t *testing.T) {
	input, cells := tableSizingInput([][]tableCellFixture{{{}, {}}, {{}, {}}}, [2]Length{}, [4]float32{})
	for _, group := range input.ChildrenNodes {
		for _, row := range group.ChildrenNodes {
			for _, cell := range row.ChildrenNodes {
				cell.Style.Border = edges(lenPx(1))
			}
		}
	}
	root := buildGroupFixture(t, input)
	used := markerUsed(t, root, 100, 16)
	// Each empty cell still has its own pair of separate borders.
	measure := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil })
	calls := 0
	out, err := FlowLayout(root, used, resultFunc(func(InlineRequest) (InlineResult, error) {
		calls++
		return InlineResult{AllowsMarginCollapse: true}, nil
	}), measure, LayoutContext{}, LayoutOptions{})
	if err != nil || calls != len(cells) {
		t.Fatal(err, calls)
	}
	if out.Geometry[root.BoxID].Frame != (Rect{W: 4, H: 4}) {
		t.Fatal("borders collapsed", out.Geometry[root.BoxID])
	}
	for g := range InlineGroups(root) {
		if c := out.Geometry[g.Owner.BoxID]; c.Frame.W != 2 || c.Frame.H != 2 || c.Content.W != 0 || c.Content.H != 0 {
			t.Fatal(c)
		}
	}
}

func TestTableOuterFlowAndRootAnchoring(t *testing.T) {
	input, _ := tableSizingInput([][]tableCellFixture{{{bounds: &IntrinsicWidths{40, 80}}, {bounds: &IntrinsicWidths{80, 240}}, {bounds: &IntrinsicWidths{30, 30}}}}, [2]Length{}, [4]float32{0, 10, 0, 10})
	input.Style.Margin = EdgeLengths{Top: lenPx(5), Bottom: lenPx(11), Left: lenAuto(), Right: lenAuto()}
	before := newRenderElement(1, blockDisplay, newRenderText(2, "before"))
	before.Style = &ComputedStyle{Width: lenAuto(), Margin: EdgeLengths{Bottom: lenPx(7)}}
	after := newRenderElement(3, blockDisplay, newRenderText(4, "after"))
	after.Style = &ComputedStyle{Width: lenAuto(), Margin: EdgeLengths{Top: lenPx(13)}}
	parent := newRenderElement(5, blockDisplay, before, input, after)
	parent.Style = &ComputedStyle{Width: lenPx(500), Padding: EdgeLengths{Left: lenPx(2), Top: lenPx(3), Bottom: lenPx(1)}}
	root := buildGroupFixture(t, parent)
	table := root.Children[1]
	used := markerUsed(t, root, 700, 16)
	var measured, laid []BoxID
	measure := measureFunc(func(r InlineMeasureRequest) (IntrinsicWidths, error) {
		measured = append(measured, r.OwnerID)
		for i, cell := range table.Children[0].Children[0].Children {
			if cell.BoxID == r.OwnerID {
				return []IntrinsicWidths{{40, 80}, {80, 240}, {30, 30}}[i], nil
			}
		}
		t.Fatal("ordinary definite paragraphs need no intrinsic request", r.OwnerID)
		return IntrinsicWidths{}, nil
	})
	inline := resultFunc(func(r InlineRequest) (InlineResult, error) {
		if len(measured) != 3 {
			t.Fatal("all widths must precede even earlier sibling layout", measured)
		}
		laid = append(laid, r.OwnerID)
		h := float32(4)
		if r.OwnerID == root.Children[0].BoxID {
			h = 10
		} else if r.OwnerID == root.Children[2].BoxID {
			h = 8
		}
		return InlineResult{Extent: InlineExtent{W: 1, H: h}}, nil
	})
	out, err := ComputeLayoutWithConstraints(root, used, inline, measure, LayoutContext{}, LayoutOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if g := out.Geometry[table.BoxID]; g.RelativeTo != root.BoxID || g.Frame != (Rect{X: 65, Y: 17, W: 370, H: 4}) || g.Content != (Rect{X: 75, Y: 17, W: 350, H: 4}) {
		t.Fatal("table outer placement", g)
	}
	if g := out.Geometry[root.Children[2].BoxID]; g.Frame.Y != 34 {
		t.Fatal("following sibling", g)
	}
	if g := out.Geometry[root.BoxID]; g.Frame.H != 46 || g.Content.H != 42 {
		t.Fatal("parent extent", g)
	}
	wantOrder := []BoxID{root.Children[0].BoxID}
	for _, cell := range table.Children[0].Children[0].Children {
		wantOrder = append(wantOrder, cell.BoxID)
	}
	wantOrder = append(wantOrder, root.Children[2].BoxID)
	if !slices.Equal(laid, wantOrder) {
		t.Fatal(laid, wantOrder)
	}
	measured = nil
	laid = nil
	rooted, err := FlowLayout(table, used, inline, measure, LayoutContext{}, LayoutOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if g := rooted.Geometry[table.BoxID]; g.RelativeTo != 0 || g.Frame != (Rect{W: 370, H: 4}) || g.Content.X != 10 || g.Content.Y != 0 {
		t.Fatal("root margins moved table", g)
	}
}

func TestTableZeroHeightCollapseBarrier(t *testing.T) {
	table, _ := tableSizingInput([][]tableCellFixture{{{}}}, [2]Length{}, [4]float32{})
	table.Style.Margin = EdgeLengths{Top: lenPx(5), Bottom: lenPx(11)}
	before := newRenderElement(1, blockDisplay, newRenderText(2, "before"))
	before.Style = &ComputedStyle{Width: lenAuto(), Margin: EdgeLengths{Bottom: lenPx(7)}}
	after := newRenderElement(3, blockDisplay, newRenderText(4, "after"))
	after.Style = &ComputedStyle{Width: lenAuto(), Margin: EdgeLengths{Top: lenPx(13)}}
	root := buildGroupFixture(t, newRenderElement(5, blockDisplay, before, table, after))
	used := markerUsed(t, root, 100, 16)
	cell := root.Children[1].Children[0].Children[0].Children[0]
	out, err := FlowLayout(root, used, resultFunc(func(r InlineRequest) (InlineResult, error) {
		if r.OwnerID == cell.BoxID {
			return InlineResult{AllowsMarginCollapse: true}, nil
		}
		return InlineResult{Extent: InlineExtent{H: 10}}, nil
	}), measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil }), LayoutContext{}, LayoutOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if out.Geometry[root.Children[1].BoxID].Frame.Y != 17 || out.Geometry[root.Children[2].BoxID].Frame.Y != 30 || out.Geometry[root.BoxID].Content.H != 40 {
		t.Fatal("zero table collapsed through", out.Geometry)
	}
}

func TestTableOutsideMarkerStopsBeforeCells(t *testing.T) {
	for _, wrapped := range []bool{false, true} {
		t.Run(map[bool]string{false: "direct", true: "ordinary-wrapper"}[wrapped], func(t *testing.T) {
			table, _ := tableSizingInput([][]tableCellFixture{{{}}}, [2]Length{}, [4]float32{})
			child := table
			if wrapped {
				child = newRenderElement(2, blockDisplay, child)
			}
			root := buildGroupFixture(t, outsideItem(1, child))
			used := markerUsed(t, root, 100, 16)
			calls := 0
			out, err := FlowLayout(root, used, resultFunc(func(r InlineRequest) (InlineResult, error) {
				calls++
				if r.FirstLine.Active || len(r.Markers) != 0 {
					t.Fatal("marker entered cell", r)
				}
				return InlineResult{AllowsMarginCollapse: true}, nil
			}), measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil }), LayoutContext{}, LayoutOptions{Markers: markerMeasureFunc(testMarkerService)})
			if err != nil || calls != 1 {
				t.Fatal(err, calls)
			}
			if g := out.Markers[root.Marker.ID]; g.RelativeTo != root.BoxID || g.Rect != (Rect{X: -10, W: 6, H: 6}) {
				t.Fatal("marker fallback", g)
			}
			if out.Geometry[root.BoxID].Content.H != 6 {
				t.Fatal("fallback item height", out.Geometry)
			}
			for g := range InlineGroups(root) {
				if out.Geometry[g.Owner.BoxID].Frame.H != 0 {
					t.Fatal("marker inflated empty cell")
				}
			}
		})
	}
}

func TestTableFractionalVerticalEnclosure(t *testing.T) {
	input, _ := tableSizingInput([][]tableCellFixture{{{Edges: [4]float32{0.3, 0, 0, 0}}, {Edges: [4]float32{0.25, 0, 0, 0}}}}, [2]Length{}, [4]float32{})
	root := buildGroupFixture(t, input)
	used := markerUsed(t, root, 100, 16)
	out, err := FlowLayout(root, used, resultFunc(func(InlineRequest) (InlineResult, error) { return InlineResult{Extent: InlineExtent{H: 19.7}}, nil }), measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil }), LayoutContext{}, LayoutOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if out.Geometry[root.BoxID].Frame.H != 20.000001907348633 {
		t.Fatal("rounded paragraph excluded from row", out.Geometry)
	}
	for j, cell := range root.Children[0].Children[0].Children {
		g := out.Geometry[cell.BoxID]
		if g.Frame.H != 20.000001907348633 || g.Content.H != []float32{19.700000762939453, 19.750001907348633}[j] || float64(g.Content.Y)+float64(g.Content.H) > float64(g.Frame.H) {
			t.Fatal("vertical receiver", g)
		}
	}
	// Fractions in both groups exercise flattened origins and structural rebasing.
	tc := tableLayoutFixture{Available: 100, Edges: [4]float32{0.3, 0, 0.2, 0}, Spacing: [2]float32{0, 0.1}, Rows: [][]tableCellFixture{{{Words: []float32{1}, LineHeight: 0.1}}, {{Words: []float32{1}, LineHeight: 0.2}}, {{Words: []float32{1}, LineHeight: 0.3}}}}
	r, result, _ := runTableLayoutFixture(t, tc)
	if result.Geometry[r.BoxID].Frame.H != 1.500000238418579 {
		t.Fatal("fractional table height", result.Geometry[r.BoxID])
	}
	body := r.Children[1]
	if g := result.Geometry[body.BoxID]; g.Frame.Y != 0.30000001192092896 || g.Frame.H != 0.6000000238418579 {
		t.Fatal("body envelope", g)
	}
	if g := result.Geometry[body.Children[1].BoxID]; g.Frame.Y != 0.30000001192092896 {
		t.Fatal("rebased row", g)
	}
}

func TestTableExtremeVerticalEdgeRatio(t *testing.T) {
	// Float64 addition loses the 1px leading edge next to this trailing edge.
	// Subtraction exposes the deficit; grow the allocation, never the receiver.
	input, _ := tableSizingInput([][]tableCellFixture{{{Edges: [4]float32{1, 0, 1e20, 0}}}}, [2]Length{}, [4]float32{})
	root := buildGroupFixture(t, input)
	used := markerUsed(t, root, 100, 16)
	out, err := FlowLayout(root, used, resultFunc(func(InlineRequest) (InlineResult, error) { return InlineResult{AllowsMarginCollapse: true}, nil }), measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil }), LayoutContext{}, LayoutOptions{})
	if err != nil {
		t.Fatal(err)
	}
	cell := root.Children[0].Children[0].Children[0]
	if g := out.Geometry[cell.BoxID]; g.Frame.H != math.Nextafter32(1e20, float32(math.Inf(1))) || g.Content.H < 0 {
		t.Fatal("edge budget lost during addition", g)
	}
}

func TestTableCellTextOverflowPolicy(t *testing.T) {
	root := manualTable()
	cell := root.Children[0].Children[0].Children[0]
	cell.AllowTextOverflow = true
	used := markerUsed(t, root, 5, 16)
	calls := 0
	out, err := FlowLayout(root, used, resultFunc(func(r InlineRequest) (InlineResult, error) {
		calls++
		if !r.AllowTextOverflow || r.OwnerID != cell.BoxID || r.ContentWidth != 10 {
			t.Fatal("cell policy/receiver", r)
		}
		return InlineResult{Extent: InlineExtent{W: 10, H: 2}, TextBounds: &Rect{X: -5, W: 100, H: 2}}, nil
	}), measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{10, 10}, nil }), LayoutContext{}, LayoutOptions{})
	if err != nil || calls != 1 {
		t.Fatal(err, calls)
	}
	if out.Geometry[root.BoxID].Frame.W != 10 || out.Geometry[cell.BoxID].Frame.W != 10 {
		t.Fatal("text bounds changed allocation", out.Geometry)
	}
}

func TestTablePlacedContentUsesPublishedFarEdge(t *testing.T) {
	table, _ := tableSizingInput([][]tableCellFixture{{{}}}, [2]Length{}, [4]float32{0.3, 0, 0, 0})
	before := newRenderElement(1, blockDisplay, newRenderText(2, "before"))
	root := buildGroupFixture(t, newRenderElement(3, blockDisplay, before, table))
	used := markerUsed(t, root, 100, 16)
	out, err := FlowLayout(root, used, resultFunc(func(r InlineRequest) (InlineResult, error) {
		h := float32(0.7)
		if r.OwnerID == root.Children[0].BoxID {
			h = 64
		}
		return InlineResult{Extent: InlineExtent{H: h}}, nil
	}), measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil }), LayoutContext{}, LayoutOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if g := out.Geometry[root.Children[1].BoxID]; g.Frame.Y != 64 || g.Frame.H != 1 || g.Content.Y != 64.30000305175781 || g.Content.H != 0.6999969482421875 {
		t.Fatal("published content receiver", g)
	}
}

func TestTableFlowFailures(t *testing.T) {
	sentinel := errors.New("last cell failed")
	for _, mode := range []string{"service", "nan-extent", "negative-extent", "missing-image", "nan-placement", "invalid-text-bounds", "row-height-overflow", "spacing-overflow", "table-edge-overflow"} {
		t.Run(mode, func(t *testing.T) {
			input, cells := tableSizingInput([][]tableCellFixture{{{Words: []float32{10}}, {Image: []float32{20, 12}}}}, [2]Length{}, [4]float32{})
			if mode == "row-height-overflow" {
				input.ChildrenNodes[0].ChildrenNodes[0].ChildrenNodes[1].Style.Padding.Top = lenPx(math.MaxFloat32)
			}
			if mode == "spacing-overflow" {
				input.Style.Table.BorderSpacingY = lenPx(math.MaxFloat32)
			}
			if mode == "table-edge-overflow" {
				input.Style.Padding.Top = lenPx(math.MaxFloat32)
				input.Style.Border.Bottom = lenPx(math.MaxFloat32)
			}
			root := buildGroupFixture(t, input)
			before := copyTestTree(root)
			used := markerUsed(t, root, 100, 16)
			saved := maps.Clone(used)
			var measured []BoxID
			var calls []tableParagraphCall
			base := tableFixtureLayouter(t, root, cells, &measured, &calls)
			inline := resultFunc(func(r InlineRequest) (InlineResult, error) {
				result, err := base.LayoutInline(r)
				if len(calls) != 2 {
					return result, err
				}
				switch mode {
				case "service":
					return InlineResult{}, sentinel
				case "nan-extent":
					result.Extent.H = float32(math.NaN())
				case "negative-extent":
					result.Extent.W = -1
				case "missing-image":
					result.Atomics = nil
				case "nan-placement":
					result.Atomics[0].X = float32(math.Inf(1))
				case "invalid-text-bounds":
					result.TextBounds = &Rect{H: 13}
				case "row-height-overflow":
					result.Extent.H = math.MaxFloat32
				}
				return result, nil
			})
			// These injected padding values are outside the fake measurer's
			// edge fixture, so only its bounds are needed for failure isolation.
			measure := measureFunc(func(r InlineMeasureRequest) (IntrinsicWidths, error) {
				measured = append(measured, r.OwnerID)
				return IntrinsicWidths{20, 20}, nil
			})
			out, err := FlowLayout(root, used, inline, measure, LayoutContext{}, LayoutOptions{})
			if err == nil || out != nil || len(calls) != 2 || mode == "service" && !errors.Is(err, sentinel) {
				t.Fatal("failure published a result/lost cause", out, err, len(calls))
			}
			if !reflect.DeepEqual(root, before) || !reflect.DeepEqual(used, saved) {
				t.Fatal("failure mutated input")
			}
		})
	}
	root := manualTable()
	used := markerUsed(t, root, 100, 16)
	for _, inline := range []InlineLayouter{nil, resultFunc(nil)} {
		out, err := FlowLayout(root, used, inline, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil }), LayoutContext{}, LayoutOptions{})
		if err == nil || out != nil {
			t.Fatal("absent inline service", out, err)
		}
	}
}

func TestTableFlowResizeAndConcurrentIsolation(t *testing.T) {
	input, cells := tableSizingInput([][]tableCellFixture{{{Words: []float32{20, 16}}, {Words: []float32{20, 16}}}, {{Words: []float32{10}}, {Words: []float32{30}}}}, [2]Length{lenPx(1), lenPx(2)}, [4]float32{})
	root := buildGroupFixture(t, input)
	before := copyTestTree(root)
	run := func(width float32, fail bool) (*LayoutResult, UsedValuesTable, []tableParagraphCall, error) {
		used := markerUsed(t, root, width, 16)
		saved := maps.Clone(used)
		var measured []BoxID
		var calls []tableParagraphCall
		base := tableFixtureLayouter(t, root, cells, &measured, &calls)
		inline := resultFunc(func(r InlineRequest) (InlineResult, error) {
			if fail && len(calls) == 3 {
				return InlineResult{}, errors.New("last cell retry failure")
			}
			return base.LayoutInline(r)
		})
		out, err := FlowLayout(root, used, inline, tableFixtureMeasure(t, root, cells, &measured), LayoutContext{}, LayoutOptions{})
		if !reflect.DeepEqual(used, saved) {
			t.Error("mutated pending used values")
		}
		return out, used, calls, err
	}
	first, used, calls, err := run(100, false)
	if err != nil {
		t.Fatal(err)
	}
	savedGeom, savedUsed := maps.Clone(first.Geometry), maps.Clone(used)
	oldCell, _ := calls[0].request.Used.Lookup(calls[0].request.OwnerID)
	narrow, _, _, err := run(53, false)
	if err != nil || narrow.Geometry[root.BoxID].Frame.H <= first.Geometry[root.BoxID].Frame.H {
		t.Fatal("resize did not rewrap", narrow, err)
	}
	failed, _, _, err := run(70, true)
	if err == nil || failed != nil {
		t.Fatal(failed, err)
	}
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, _, _, err := run(100, false)
			if err != nil || !reflect.DeepEqual(out.Geometry, savedGeom) {
				t.Error("concurrent layout", err)
				return
			}
			out.Geometry[root.BoxID] = LayoutGeometry{}
		}()
	}
	wg.Wait()
	afterCell, _ := calls[0].request.Used.Lookup(calls[0].request.OwnerID)
	if oldCell != afterCell || !reflect.DeepEqual(first.Geometry, savedGeom) || !reflect.DeepEqual(used, savedUsed) || !reflect.DeepEqual(root, before) {
		t.Fatal("earlier result/request/input changed")
	}
}
