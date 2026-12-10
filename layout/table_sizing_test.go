package layout

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"sync"
	"testing"
)

type tableCellFixture struct {
	Words      []float32
	Image      []float32
	Edges      [4]float32
	LineHeight float32          `json:"line_height"`
	bounds     *IntrinsicWidths // Already measured content bounds in the width fixtures.
}

func readTableSection(t *testing.T, section string, out any) {
	t.Helper()
	data, err := os.ReadFile("testdata/tables/box-table-00.json")
	if err != nil {
		t.Fatal(err)
	}
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(data, &sections); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(sections[section], out); err != nil {
		t.Fatal(err)
	}
}

func tableFixtureEdges(e [4]float32) EdgeLengths {
	return EdgeLengths{lenPx(e[0]), lenPx(e[1]), lenPx(e[2]), lenPx(e[3])}
}

// Every fixture goes through public construction; the service supplies only
// content/atomic bounds. Expected table bounds are literal independent JSON data.
func tableSizingInput(rows [][]tableCellFixture, spacing [2]Length, edges [4]float32) (*RenderNode, map[NodeID]tableCellFixture) {
	id := NodeID(10)
	next := func() NodeID { id++; return id }
	cells := map[NodeID]tableCellFixture{}
	table := newRenderElement(next(), tableDisplay)
	s := DefaultComputedStyle()
	s.Table = &TableStyle{spacing[0], spacing[1]}
	s.Padding = tableFixtureEdges(edges)
	table.Style = &s
	header := tablePart(next(), TableRoleHeaderGroup)
	table.ChildrenNodes = []*RenderNode{header}
	var body *RenderNode
	for i, rowData := range rows {
		row := tablePart(next(), TableRoleRow)
		for _, data := range rowData {
			cell := tablePart(next(), TableRoleCell)
			style := DefaultComputedStyle()
			style.Padding = tableFixtureEdges(data.Edges)
			cell.Style = &style
			cells[cell.ID] = data
			if data.Image != nil {
				image := newRenderElement(next(), inlineDisplay)
				image.Style = &ComputedStyle{Width: lenPx(data.Image[0])}
				image.Replaced = &ReplacedContent{Height: data.Image[1]}
				cell.ChildrenNodes = []*RenderNode{image}
			} else if len(data.Words) != 0 || data.bounds != nil {
				cell.ChildrenNodes = []*RenderNode{newRenderText(next(), "synthetic content")}
			}
			row.ChildrenNodes = append(row.ChildrenNodes, cell)
		}
		if i == 0 {
			header.ChildrenNodes = []*RenderNode{row}
		} else {
			if body == nil {
				body = tablePart(next(), TableRoleBodyGroup)
				table.ChildrenNodes = append(table.ChildrenNodes, body)
			}
			body.ChildrenNodes = append(body.ChildrenNodes, row)
		}
	}
	return table, cells
}

func tableFixtureMeasure(t *testing.T, root *LayoutNode, cells map[NodeID]tableCellFixture, order *[]BoxID) IntrinsicMeasurer {
	t.Helper()
	groups := map[BoxID]InlineGroup{}
	for g := range InlineGroups(root) {
		groups[g.Owner.BoxID] = g
	}
	return measureFunc(func(r InlineMeasureRequest) (IntrinsicWidths, error) {
		g, ok := groups[r.OwnerID]
		if !ok || g.Group != r.Group || g.Owner.Box != BoxTableCell || len(r.Markers) != 0 {
			t.Fatal("measurement was not a cell group", r)
		}
		*order = append(*order, r.OwnerID)
		data, ok := cells[g.Owner.NodeID]
		if !ok {
			t.Fatal("missing fixture cell", g.Owner.NodeID)
		}
		e, ok := r.Edges.Lookup(g.Owner.BoxID)
		wantEdges := Edges{data.Edges[0], data.Edges[1], data.Edges[2], data.Edges[3]}
		if !ok || e.Padding != wantEdges || e.Border != (Edges{}) || e.Margin != (Edges{}) {
			t.Fatal("owner edges", e, wantEdges)
		}
		if _, ok := r.Edges.Lookup(g.Group.BoxID); !ok {
			t.Fatal("group edges missing")
		}
		if data.bounds != nil {
			return *data.bounds, nil
		}
		if data.Image != nil {
			if len(g.Atomics) != 1 {
				t.Fatal("image not enumerated")
			}
			a, ok := r.Atomics.Lookup(g.Atomics[0].BoxID)
			if !ok || a.BorderWidths != (IntrinsicWidths{data.Image[0], data.Image[0]}) {
				t.Fatal("image intrinsic", a)
			}
			return a.BorderWidths, nil
		}
		var lo, hi float32
		for i, word := range data.Words {
			lo = max(lo, word)
			hi += word
			if i > 0 {
				hi += 4
			}
		}
		return IntrinsicWidths{lo, hi}, nil
	})
}

func tableMeasureOrder(t *testing.T, root *LayoutNode, got []BoxID) {
	t.Helper()
	var want []BoxID
	for g := range InlineGroups(root) {
		want = append(want, g.Owner.BoxID)
	}
	if !slices.Equal(got, want) {
		t.Fatal("expected each cell once in structural order", got, want)
	}
}

func TestTableIntrinsicWidthFixtures(t *testing.T) {
	var cases []struct {
		ID        string
		Min, Max  []float32
		Edges     [4]float32
		Spacing   [2]float32
		Available float32
		Expected  struct{ Intrinsic [2]float32 }
	}
	readTableSection(t, "widths", &cases)
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			row := make([]tableCellFixture, len(tc.Min))
			for i := range row {
				row[i].bounds = &IntrinsicWidths{tc.Min[i], tc.Max[i]}
			}
			input, cells := tableSizingInput([][]tableCellFixture{row}, [2]Length{lenPx(tc.Spacing[0]), lenPx(tc.Spacing[1])}, tc.Edges)
			// Root margins are excluded even when signed or auto; cells contribute
			// their own edges once and no table ancestor receives a paragraph call.
			input.Style.Margin = EdgeLengths{Left: lenPx(17), Right: lenPx(-3)}
			root := buildGroupFixture(t, input)
			before := copyTestTree(root)
			var order []BoxID
			got, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: tc.Available}}, tableFixtureMeasure(t, root, cells, &order), nil)
			want := IntrinsicWidths{tc.Expected.Intrinsic[0], tc.Expected.Intrinsic[1]}
			if err != nil || got != want {
				t.Fatal(got, want, err)
			}
			tableMeasureOrder(t, root, order)
			if !reflect.DeepEqual(root, before) {
				t.Fatal("intrinsic mutation")
			}
		})
	}
}

func TestTableIntrinsicContentFixtures(t *testing.T) {
	var cases []struct {
		ID        string
		Available float32
		Edges     [4]float32
		Spacing   [2]float32
		Rows      [][]tableCellFixture
		Expected  struct{ Intrinsic [2]float32 }
	}
	readTableSection(t, "tables", &cases)
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			input, cells := tableSizingInput(tc.Rows, [2]Length{lenPx(tc.Spacing[0]), lenPx(tc.Spacing[1])}, tc.Edges)
			root := buildGroupFixture(t, input)
			var order []BoxID
			got, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: tc.Available}}, tableFixtureMeasure(t, root, cells, &order), nil)
			if want := (IntrinsicWidths{tc.Expected.Intrinsic[0], tc.Expected.Intrinsic[1]}); err != nil || got != want {
				t.Fatal(got, want, err)
			}
			tableMeasureOrder(t, root, order)
		})
	}
}

func TestTableSpacingResolutionFixtures(t *testing.T) {
	var cases []struct {
		ID           string
		SourceFont   float32 `json:"source_font"`
		FallbackFont float32 `json:"fallback_font"`
		Spacing      [2][2]json.RawMessage
		Expected     [2]float32
	}
	readTableSection(t, "length_resolution", &cases)
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			var spacing [2]Length
			for i, l := range tc.Spacing {
				var kind string
				if err := json.Unmarshal(l[0], &kind); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(l[1], &spacing[i].Value); err != nil {
					t.Fatal(err)
				}
				switch kind {
				case "px":
					spacing[i].Kind = LenPx
				case "em":
					spacing[i].Kind = LenEm
				default:
					t.Fatal(kind)
				}
			}
			input, cells := tableSizingInput([][]tableCellFixture{{{}}}, spacing, [4]float32{})
			input.Style.FontSizePx = tc.SourceFont
			root := buildGroupFixture(t, input)
			ctx := ResolveContext{ContainingBlock: Rect{W: 100}, FontSizePx: tc.FallbackFont}
			used, err := ResolveUsedValues(root, ctx)
			if err != nil || used[root.BoxID].tableSpacing != (tableSpacing{tc.Expected[0], tc.Expected[1]}) {
				t.Fatal(used, err)
			}
			if !used[root.BoxID].WidthPending || used[root.BoxID].ContentWidth != 0 {
				t.Fatal("spacing resolution finalized width")
			}
			var order []BoxID
			bounds, err := MeasureIntrinsic(root, ctx, tableFixtureMeasure(t, root, cells, &order), nil)
			if want := 2 * tc.Expected[0]; err != nil || bounds != (IntrinsicWidths{want, want}) {
				t.Fatal(bounds, err)
			}
		})
	}
}

func TestTablePendingUsedValues(t *testing.T) {
	input := tableInput()
	input.Style.Margin = EdgeLengths{Top: lenEm(-0.5), Right: lenAuto(), Bottom: lenPx(2), Left: lenAuto()}
	input.Style.Padding = edges(lenEm(0.25))
	input.Style.Border = edges(lenPx(1))
	cell := input.ChildrenNodes[0].ChildrenNodes[0].ChildrenNodes[0]
	s := DefaultComputedStyle()
	s.Padding.Left = lenEm(0.5)
	s.Border.Right = lenPx(1)
	cell.Style = &s
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay, input))
	table := root.Children[0]
	before := copyTestTree(root)
	first, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: 200}, FontSizePx: 16})
	if err != nil {
		t.Fatal(err)
	}
	if first[root.BoxID].WidthPending || first[root.BoxID].ContentWidth != 200 {
		t.Fatal("ordinary parent width changed")
	}
	u := first[table.BoxID]
	if u.ContentWidth != 0 || !u.WidthPending || !u.EdgesPending || u.Margin != (Edges{Top: -6, Bottom: 2}) || u.Padding != (Edges{3, 3, 3, 3}) || u.Border != (Edges{1, 1, 1, 1}) || u.tableSpacing != (tableSpacing{6, 4}) || u.containingWidth != 200 {
		t.Fatal("table preliminary facts", u)
	}
	var walk func(*LayoutNode)
	walk = func(n *LayoutNode) {
		value, ok := first[n.BoxID]
		if !ok {
			t.Fatal("missing preliminary node", n.BoxID)
		}
		if n.Replaced != nil {
			if value.WidthPending || value.ContentWidth != 36 {
				t.Fatal("definite image width", value)
			}
		} else if !value.WidthPending || value.ContentWidth != 0 {
			t.Fatal("pending width exposed as definite", n.Box, value)
		}
		if n != table && (value.EdgesPending || value.containingWidth != 0 || value.tableSpacing != (tableSpacing{})) {
			t.Fatal("unresolved receiver leaked into child", n.Box, value)
		}
		if n.NodeID == 13 && (value.Padding.Left != 6 || value.Border.Right != 1) {
			t.Fatal("cell em edges", value)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(table)
	saved := UsedValuesTable{}
	for k, v := range first {
		saved[k] = v
	}
	second, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: 500}, FontSizePx: 20})
	if err != nil || second[table.BoxID].containingWidth != 500 || second[table.BoxID].tableSpacing != (tableSpacing{6, 4}) {
		t.Fatal(second, err)
	}
	second[table.BoxID] = UsedValues{}
	if !reflect.DeepEqual(first, saved) || !reflect.DeepEqual(root, before) {
		t.Fatal("resolution shared or mutated input/results")
	}
	// BOX-TABLE-03 privately finalizes these values without changing resolution's
	// pending records. BOX-TABLE-04 flow consumes the private finalized copy;
	// fixed-layout and detached-paragraph gates remain in table_gates_test.go.
	calls := 0
	final, err := finalizeAutoWidths(table, first, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { calls++; return IntrinsicWidths{36, 36}, nil }), newMarkerMetrics(nil))
	if err != nil || calls == 0 || final[table.BoxID].WidthPending || final[table.BoxID].EdgesPending || !reflect.DeepEqual(first, saved) {
		t.Fatal("private width finalization", err, calls)
	}
	for _, margins := range []EdgeLengths{{}, {Left: lenPx(-7), Right: lenPx(3)}} {
		root := manualTable()
		root.Style.Margin = margins
		used, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: 0}})
		if err != nil || used[root.BoxID].EdgesPending || !used[root.BoxID].WidthPending || used[root.BoxID].Margin.Left != margins.Left.Value || used[root.BoxID].Margin.Right != margins.Right.Value {
			t.Fatal("invented table margin", used, err)
		}
	}
}

func TestTableEffectiveFontsAndEdgeAccounting(t *testing.T) {
	// Hand-built styles exercise inheritance through structural roles, which do
	// not take the ordinary recursive block-width path during table measurement.
	root := manualTable()
	root.Style.Table = &TableStyle{lenEm(0.5), lenEm(0.25)}
	header := root.Children[0]
	row := header.Children[0]
	cell := row.Children[0]
	headerStyle := DefaultComputedStyle()
	headerStyle.FontSizePx = 20
	header.Style = &headerStyle
	rowStyle := DefaultComputedStyle()
	rowStyle.FontSizePx = 30
	row.Style = &rowStyle
	cellStyle := DefaultComputedStyle()
	cellStyle.Padding.Left = lenEm(0.5)
	cellStyle.Border.Right = lenEm(0.25)
	cell.Style = &cellStyle
	root.Style.Padding.Right = lenEm(0.25)
	root.Style.Border.Left = lenPx(2)
	root.Style.Margin.Left = lenEm(100) // Excluded from the root's border intrinsic.
	ctx := ResolveContext{ContainingBlock: Rect{W: 100}, FontSizePx: 16}
	used, err := ResolveUsedValues(root, ctx)
	if err != nil {
		t.Fatal(err)
	}
	if used[cell.BoxID].Padding.Left != 15 || used[cell.BoxID].Border.Right != 7.5 || used[cell.BoxID].fontSizePx != 30 || used[root.BoxID].tableSpacing != (tableSpacing{8, 4}) {
		t.Fatal(used)
	}
	w, err := MeasureIntrinsic(root, ctx, measureFunc(func(r InlineMeasureRequest) (IntrinsicWidths, error) {
		e, ok := r.Edges.Lookup(cell.BoxID)
		if !ok || e.Padding.Left != 15 || e.Border.Right != 7.5 || r.OwnerID != cell.BoxID {
			t.Fatal(r, e)
		}
		return IntrinsicWidths{10, 20}, nil
	}), nil)
	if err != nil || w != (IntrinsicWidths{54.5, 64.5}) {
		t.Fatal(w, err)
	} // 22.5 cell edges + 16 gaps + 6 table edges.
}

func TestTableIntrinsicOrdinaryAncestorsAndCache(t *testing.T) {
	input := tableInput()
	input.Style.Table = &TableStyle{}
	input.Style.Margin = EdgeLengths{Left: lenPx(7), Right: lenPx(3)}
	input.Style.Padding.Left = lenPx(2)
	outer := newRenderElement(1, blockDisplay, newRenderElement(2, blockDisplay, newRenderText(3, "before")), input)
	root := buildGroupFixture(t, outer)
	table := root.Children[1]
	calls := 0
	measure := measureFunc(func(r InlineMeasureRequest) (IntrinsicWidths, error) {
		calls++
		if r.OwnerID == root.Children[0].BoxID {
			return IntrinsicWidths{5, 9}, nil
		}
		return IntrinsicWidths{20, 40}, nil
	})
	w, err := MeasureIntrinsic(root, ResolveContext{}, measure, nil)
	if err != nil || w != (IntrinsicWidths{52, 92}) || calls != 5 {
		t.Fatal(w, err, calls)
	}
	// Same-pass reuse hits the existing content cache for the table and cells.
	pass := intrinsicPass{measure: measure, markers: newMarkerMetrics(nil), bounds: map[BoxID]IntrinsicWidths{}}
	calls = 0
	for range 2 {
		if w, _, err := pass.border(table, ResolveContext{}); err != nil || w != (IntrinsicWidths{42, 82}) {
			t.Fatal(w, err)
		}
	}
	if calls != 4 || len(pass.bounds) != 5 {
		t.Fatal("table did not reuse cell content cache", calls, len(pass.bounds))
	}
	root.Style.Width = lenPx(77)
	w, err = MeasureIntrinsic(root, ResolveContext{}, nil, nil)
	if err != nil || w != (IntrinsicWidths{77, 77}) {
		t.Fatal("definite ancestor shortcut changed", w, err)
	}
	// List-item and flow-root parents use the same recursive table measurement.
	for _, wrapper := range []*RenderNode{outsideItem(1, input), newRenderElement(1, flowRootDisplay, input)} {
		r := buildGroupFixture(t, wrapper)
		w, err := MeasureIntrinsic(r, ResolveContext{}, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{20, 40}, nil }), nil)
		if err != nil || w != (IntrinsicWidths{52, 92}) {
			t.Fatal(w, err)
		}
	}
}

type nilTableMeasurer struct{}

func (*nilTableMeasurer) MeasureInline(InlineMeasureRequest) (IntrinsicWidths, error) {
	panic("typed-nil measurer called")
}

func TestTableIntrinsicFailuresAndIsolation(t *testing.T) {
	root := buildGroupFixture(t, tableInput())
	before := copyTestTree(root)
	ctx := ResolveContext{ContainingBlock: Rect{W: 100}, FontSizePx: 16}
	for _, bounds := range []IntrinsicWidths{{-1, 2}, {2, 1}, {0, float32(math.NaN())}, {0, float32(math.Inf(1))}} {
		got, err := MeasureIntrinsic(root, ctx, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return bounds, nil }), nil)
		if err == nil || got != (IntrinsicWidths{}) {
			t.Fatal("invalid cell answer", got, err)
		}
	}
	var absent *nilTableMeasurer
	for _, m := range []IntrinsicMeasurer{nil, absent, measureFunc(nil)} {
		got, err := MeasureIntrinsic(root, ctx, m, nil)
		if err == nil || got != (IntrinsicWidths{}) {
			t.Fatal("missing measurer", got, err)
		}
	}
	first, err := MeasureIntrinsic(root, ctx, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{10, 30}, nil }), nil)
	if err != nil {
		t.Fatal(err)
	}
	used, err := ResolveUsedValues(root, ctx)
	if err != nil {
		t.Fatal(err)
	}
	saved := UsedValuesTable{}
	for k, v := range used {
		saved[k] = v
	}
	sentinel := errors.New("last cell failed")
	calls := 0
	got, err := MeasureIntrinsic(root, ctx, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) {
		calls++
		if calls == 4 {
			return IntrinsicWidths{999, 999}, sentinel
		}
		return IntrinsicWidths{12, 50}, nil
	}), nil)
	if !errors.Is(err, sentinel) || got != (IntrinsicWidths{}) || calls != 4 {
		t.Fatal("partial result or lost cause", got, err, calls)
	}
	second, err := MeasureIntrinsic(root, ctx, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{20, 40}, nil }), nil)
	if err != nil || first != (IntrinsicWidths{38, 78}) || second != (IntrinsicWidths{58, 98}) || !reflect.DeepEqual(root, before) || !reflect.DeepEqual(used, saved) {
		t.Fatal("stale cache or mutated input/results", first, second, err)
	}
	call, cancel := context.WithCancel(context.Background())
	got, err = measureIntrinsic(call, root, ctx, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { cancel(); return IntrinsicWidths{1, 1}, nil }), nil)
	if !errors.Is(err, context.Canceled) || got != (IntrinsicWidths{}) {
		t.Fatal("canceled result", got, err)
	}
}

func TestTableResolutionFailsBeforeAnyMeasurement(t *testing.T) {
	for _, name := range []string{"missing-spacing-font", "missing-cell-font", "missing-inline-font", "spacing-overflow", "cell-edge-overflow", "cell-edge-sum-overflow", "spacing-sum-overflow", "inline-percentage", "image-percentage", "invalid-context", "invalid-font-context"} {
		t.Run(name, func(t *testing.T) {
			input := tableInput()
			input.Style.FontSizePx = 0
			input.Style.Table = &TableStyle{}
			root := buildGroupFixture(t, newRenderElement(1, blockDisplay, newRenderElement(2, blockDisplay, newRenderText(3, "earlier")), input))
			table := root.Children[1]
			last := table.Children[1].Children[0].Children[1]
			imageCell := table.Children[1].Children[0].Children[0]
			ctx := ResolveContext{ContainingBlock: Rect{W: 100}}
			want := ErrInvalidTable
			switch name {
			case "missing-spacing-font":
				table.Style.Table.BorderSpacingX = lenEm(1)
			case "missing-cell-font":
				last.Style.Padding.Left = lenEm(1)
			case "missing-inline-font":
				last.Children[0].Children[0].Style.Padding.Left = lenEm(1)
			case "spacing-overflow":
				ctx.FontSizePx = 2
				table.Style.Table.BorderSpacingY = lenEm(math.MaxFloat32)
			case "cell-edge-overflow":
				ctx.FontSizePx = 2
				last.Style.Border.Bottom = lenEm(math.MaxFloat32)
			case "cell-edge-sum-overflow":
				last.Style.Padding.Left = lenPx(math.MaxFloat32)
				last.Style.Border.Right = lenPx(math.MaxFloat32)
			case "spacing-sum-overflow":
				table.Style.Table.BorderSpacingX = lenPx(math.MaxFloat32)
			case "inline-percentage":
				last.Children[0].Children[0].Style.Padding.Left = lenPct(0)
				want = ErrUnsupportedTable
			case "image-percentage":
				imageCell.Children[0].Children[0].Children[1].Style.Margin.Left = lenPct(0.1)
				want = ErrUnsupportedTable
			case "invalid-context":
				ctx.ContainingBlock.W = -1
			case "invalid-font-context":
				ctx.FontSizePx = float32(math.NaN())
			}
			used, err := ResolveUsedValues(root, ctx)
			if used != nil || !errors.Is(err, want) {
				t.Fatal("resolution", used, err, want)
			}
			calls := 0
			w, err := MeasureIntrinsic(root, ctx, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { calls++; return IntrinsicWidths{1, 1}, nil }), nil)
			if w != (IntrinsicWidths{}) || err == nil || calls != 0 {
				t.Fatal("invalid later input reached earlier measurement", w, err, calls)
			}
			// A definite ancestor may skip intrinsic callbacks, not input validation.
			root.Style.Width = lenPx(50)
			w, err = MeasureIntrinsic(root, ctx, nil, nil)
			if w != (IntrinsicWidths{}) || err == nil {
				t.Fatal("shortcut bypassed validation", w, err)
			}
		})
	}
}

func TestTableIntrinsicPublicationOverflow(t *testing.T) {
	root := buildGroupFixture(t, tableInput())
	root.Style.Table = &TableStyle{}
	w, err := MeasureIntrinsic(root, ResolveContext{}, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) {
		return IntrinsicWidths{math.MaxFloat32, math.MaxFloat32}, nil
	}), nil)
	if err == nil || w != (IntrinsicWidths{}) {
		t.Fatal("overflowed column aggregate", w, err)
	}
	root = manualTable()
	root.Style.Padding.Left = lenPx(math.MaxFloat32 / 2)
	w, err = MeasureIntrinsic(root, ResolveContext{}, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) {
		return IntrinsicWidths{math.MaxFloat32, math.MaxFloat32}, nil
	}), nil)
	if err == nil || w != (IntrinsicWidths{}) {
		t.Fatal("overflowed border contribution", w, err)
	}
}

func TestTablePublishedGapEnclosureAtLimit(t *testing.T) {
	// Independent float32 oracle: 11*s exceeds MaxFloat32, but rounding the
	// tenth zero-width cell's origin first leaves a finite published enclosure.
	const spacing float32 = 3.0934759015802733e+37
	input, _ := tableSizingInput([][]tableCellFixture{make([]tableCellFixture, 10)}, [2]Length{lenPx(spacing), lenPx(0)}, [4]float32{})
	root := buildGroupFixture(t, input)
	if used, err := ResolveUsedValues(root, ResolveContext{}); err != nil || !used[root.BoxID].WidthPending {
		t.Fatal(used, err)
	}
	calls := 0
	w, err := MeasureIntrinsic(root, ResolveContext{}, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { calls++; return IntrinsicWidths{}, nil }), nil)
	if err != nil || w != (IntrinsicWidths{math.MaxFloat32, math.MaxFloat32}) || calls != 10 {
		t.Fatal(w, err, calls)
	}
}

func TestTableImageEdgesAndMargins(t *testing.T) {
	input, _ := tableSizingInput([][]tableCellFixture{{{Image: []float32{36, 12}, Edges: [4]float32{0, 1, 0, 1}}}}, [2]Length{lenPx(2), lenPx(0)}, [4]float32{0, 4, 0, 3})
	image := input.ChildrenNodes[0].ChildrenNodes[0].ChildrenNodes[0].ChildrenNodes[0]
	image.Style.Padding = edges(lenPx(0.5))
	image.Style.Border = edges(lenPx(1))
	image.Style.Margin = EdgeLengths{Left: lenPx(2), Right: lenPx(3)}
	root := buildGroupFixture(t, input)
	g := slices.Collect(InlineGroups(root))[0]
	w, err := MeasureIntrinsic(root, ResolveContext{}, measureFunc(func(r InlineMeasureRequest) (IntrinsicWidths, error) {
		a, ok := r.Atomics.Lookup(g.Atomics[0].BoxID)
		e, present := r.Edges.Lookup(g.Atomics[0].BoxID)
		if !ok || !present || a.BorderWidths != (IntrinsicWidths{39, 39}) || e.Margin.Left != 2 || e.Margin.Right != 3 {
			t.Fatal(a, e)
		}
		return IntrinsicWidths{44, 44}, nil // Atomic border bounds plus its margins once.
	}), nil)
	if err != nil || w != (IntrinsicWidths{57, 57}) {
		t.Fatal(w, err)
	}
}

func TestTableResolutionRejectsOverflowedContainingWidth(t *testing.T) {
	input := newRenderElement(1, blockDisplay, tableInput())
	s := DefaultComputedStyle()
	s.Width = lenEm(math.MaxFloat32)
	s.FontSizePx = 2
	input.Style = &s
	root := buildGroupFixture(t, input)
	used, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: 100}})
	if used != nil || !errors.Is(err, ErrInvalidTable) {
		t.Fatal("partial result or invalid inherited receiver", used, err)
	}
}

func TestTableSizingConcurrentReuse(t *testing.T) {
	root := buildGroupFixture(t, tableInput())
	before := copyTestTree(root)
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Go(func() {
			for range 4 {
				ctx := ResolveContext{ContainingBlock: Rect{W: float32(100 + i*10)}, FontSizePx: 16}
				used, err := ResolveUsedValues(root, ctx)
				if err != nil || !used[root.BoxID].WidthPending {
					t.Error(fmt.Sprint(used, err))
					return
				}
				w, err := MeasureIntrinsic(root, ctx, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{10, 30}, nil }), nil)
				if err != nil || w != (IntrinsicWidths{38, 78}) {
					t.Error(w, err)
				}
			}
		})
	}
	wg.Wait()
	if !reflect.DeepEqual(root, before) {
		t.Fatal("shared tree changed")
	}
}
