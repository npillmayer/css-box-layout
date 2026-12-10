package layout

import (
	"context"
	"errors"
	"maps"
	"math"
	"reflect"
	"sync"
	"testing"
)

func finalizedTableFixture(t *testing.T, input *RenderNode, cells map[NodeID]tableCellFixture, available float32) (*LayoutNode, UsedValuesTable) {
	t.Helper()
	root := buildGroupFixture(t, input)
	before := copyTestTree(root)
	used, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: available}})
	if err != nil {
		t.Fatal(err)
	}
	saved := maps.Clone(used)
	var order []BoxID
	final, err := finalizeAutoWidths(root, used, tableFixtureMeasure(t, root, cells, &order), newMarkerMetrics(nil))
	if err != nil {
		t.Fatal(err)
	}
	tableMeasureOrder(t, root, order)
	if !reflect.DeepEqual(root, before) || !reflect.DeepEqual(used, saved) {
		t.Fatal("width finalization mutated inputs")
	}
	for id, u := range final {
		if u.WidthPending || u.EdgesPending {
			t.Fatal("unfinished width", id, u)
		}
	}
	return root, final
}

func TestTableAllocatedWidthFixtures(t *testing.T) {
	var cases []struct {
		ID          string
		Min, Max    []float32
		Edges       [4]float32
		Spacing     [2]float32
		Available   float32
		AutoMargins bool `json:"auto_margins"`
		Expected    struct {
			Width    float32
			Columns  []float32
			Overflow bool
			Margins  [2]float32
		}
	}
	readTableSection(t, "widths", &cases)
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			row := make([]tableCellFixture, len(tc.Min))
			for j := range row {
				row[j].bounds = &IntrinsicWidths{tc.Min[j], tc.Max[j]}
			}
			input, cells := tableSizingInput([][]tableCellFixture{row}, [2]Length{lenPx(tc.Spacing[0]), lenPx(tc.Spacing[1])}, tc.Edges)
			if tc.AutoMargins {
				input.Style.Margin = EdgeLengths{Left: lenAuto(), Right: lenAuto()}
			}
			root, used := finalizedTableFixture(t, input, cells, tc.Available)
			u := used[root.BoxID]
			if u.tableAllocation.width != tc.Expected.Width || (u.tableAllocation.width > tc.Available) != tc.Expected.Overflow || u.tableAllocation.x != 0 {
				t.Fatal("table allocation", u, tc.Expected)
			}
			if tc.AutoMargins && [2]float32{u.Margin.Left, u.Margin.Right} != tc.Expected.Margins {
				t.Fatal("auto margins", u.Margin, tc.Expected.Margins)
			}
			for j, cell := range root.Children[0].Children[0].Children {
				c := used[cell.BoxID]
				if c.tableAllocation.width != tc.Expected.Columns[j] || c.Margin != (Edges{}) {
					t.Fatal("column allocation", j, c, tc.Expected.Columns)
				}
			}
		})
	}
}

func TestTableFinalCellReceivers(t *testing.T) {
	var cases []struct {
		ID        string
		Available float32
		Edges     [4]float32
		Spacing   [2]float32
		Rows      [][]tableCellFixture
		Expected  struct {
			Width         float32
			Columns       []float32
			Receivers     [][]float32
			ColumnOrigins []float32 `json:"column_origins"`
		}
	}
	readTableSection(t, "tables", &cases)
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			input, cells := tableSizingInput(tc.Rows, [2]Length{lenPx(tc.Spacing[0]), lenPx(tc.Spacing[1])}, tc.Edges)
			root, used := finalizedTableFixture(t, input, cells, tc.Available)
			if used[root.BoxID].tableAllocation.width != tc.Expected.Width {
				t.Fatal("table width", used[root.BoxID])
			}
			i := 0
			for _, group := range root.Children {
				g := used[group.BoxID]
				if g.tableAllocation.x != tc.Spacing[0] || g.Margin != (Edges{}) {
					t.Fatal("group spacing", g)
				}
				for _, row := range group.Children {
					r := used[row.BoxID]
					if r.ContentWidth != g.ContentWidth || r.tableAllocation.width != g.tableAllocation.width || r.tableAllocation.x != 0 || r.Margin != (Edges{}) {
						t.Fatal("shared row allocation", r, g)
					}
					for j, cell := range row.Children {
						c := used[cell.BoxID]
						if c.tableAllocation.width != tc.Expected.Columns[j] || c.ContentWidth != tc.Expected.Receivers[i][j] || float32(float64(g.tableAllocation.x)+float64(c.tableAllocation.x)) != tc.Expected.ColumnOrigins[j] || c.Margin != (Edges{}) {
							t.Fatal("cell allocation", i, j, c, tc.Expected)
						}
						if float64(c.tableAllocation.x)+float64(c.tableAllocation.width) > float64(r.tableAllocation.width) || float32(float64(c.tableAllocation.contentX)+float64(c.ContentWidth)+float64(c.Padding.Right)+float64(c.Border.Right)) > float32(float64(c.tableAllocation.x)+float64(c.tableAllocation.width)) {
							t.Fatal("published enclosure", c, r)
						}
						var descendants func(*LayoutNode)
						descendants = func(n *LayoutNode) {
							u := used[n.BoxID]
							if u.containingWidth != c.ContentWidth || u.WidthPending || u.EdgesPending {
								t.Fatal("descendant did not receive cell width", u, c)
							}
							if n.Replaced != nil && u.ContentWidth != n.Style.Width.Value {
								t.Fatal("image width changed", u)
							}
							for _, child := range n.Children {
								descendants(child)
							}
						}
						for _, child := range cell.Children {
							descendants(child)
						}
					}
					i++
				}
			}
		})
	}
}

func TestTableContentReceiverFixtures(t *testing.T) {
	var cases []struct {
		ID            string
		Track, Origin float32
		Edges         [4]float32
		Expected      struct {
			FrameWidth            float32 `json:"frame_width"`
			ContentX              float32 `json:"content_x"`
			ContentWidth          float32 `json:"content_width"`
			OrdinaryRecomposition float32 `json:"ordinary_recomposition"`
		}
	}
	readTableSection(t, "cell_receivers", &cases)
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			padding := Edges{tc.Edges[0], tc.Edges[1], tc.Edges[2], tc.Edges[3]}
			x, width, err := tableContentReceiver(tc.Origin, tc.Track, padding, Edges{})
			if err != nil || x != tc.Expected.ContentX || width != tc.Expected.ContentWidth || tc.Track != tc.Expected.FrameWidth {
				t.Fatal(x, width, err, tc.Expected)
			}
			if got := borderBoxWidth(UsedValues{ContentWidth: width, Padding: padding}); got != tc.Expected.OrdinaryRecomposition {
				t.Fatal("ordinary arithmetic changed", got, tc.Expected)
			}
		})
	}
}

func TestTableWidthMarginsAndContainingBlock(t *testing.T) {
	for _, tc := range []struct {
		name        string
		containing  float32
		left, right Length
		width       float32
		margins     [2]float32
	}{
		{"specified-budget", 100, lenPx(7), lenPx(13), 80, [2]float32{7, 13}},
		{"signed-budget", 100, lenPx(-10), lenPx(0), 110, [2]float32{-10, 0}},
		{"left-auto", 500, lenAuto(), lenPx(10), 200, [2]float32{290, 10}},
		{"right-auto", 500, lenPx(10), lenAuto(), 200, [2]float32{10, 290}},
		{"both-auto", 500, lenAuto(), lenAuto(), 200, [2]float32{150, 150}},
		{"auto-overflow", 20, lenAuto(), lenAuto(), 40, [2]float32{0, -20}},
		{"negative-budget", 20, lenPx(30), lenPx(30), 40, [2]float32{30, -50}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input, cells := tableSizingInput([][]tableCellFixture{{{bounds: &IntrinsicWidths{40, 200}}}}, [2]Length{}, [4]float32{})
			input.Style.Margin = EdgeLengths{Left: tc.left, Right: tc.right}
			parent := newRenderElement(1, blockDisplay, input)
			parent.Style = &ComputedStyle{Width: lenPx(tc.containing)}
			root, used := finalizedTableFixture(t, parent, cells, 800)
			u := used[root.Children[0].BoxID]
			if u.tableAllocation.width != tc.width || [2]float32{u.Margin.Left, u.Margin.Right} != tc.margins || u.containingWidth != tc.containing || u.tableAllocation.x != 0 {
				t.Fatal(u, tc)
			}
			// Finalizing an already finalized table must start with source margins.
			var order []BoxID
			again, err := finalizeAutoWidths(root, used, tableFixtureMeasure(t, root, cells, &order), newMarkerMetrics(nil))
			if err != nil || !reflect.DeepEqual(used, again) {
				t.Fatal("repeat finalization", err, again)
			}
		})
	}
}

func TestTableWidthFailureIsolation(t *testing.T) {
	serviceErr := errors.New("last cell failed")
	for _, tc := range []string{"missing-used", "invalid-used", "bad-late-style", "service", "nonfinite-answer", "overflow", "margin-overflow", "canceled", "canceled-in-service"} {
		t.Run(tc, func(t *testing.T) {
			input, _ := tableSizingInput([][]tableCellFixture{{{}, {}}}, [2]Length{}, [4]float32{})
			root := buildGroupFixture(t, input)
			used, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: 100}})
			if err != nil {
				t.Fatal(err)
			}
			last := root.Children[0].Children[0].Children[1]
			call, cancel := context.WithCancel(context.Background())
			defer cancel()
			wantCalls := 0
			var cause error
			switch tc {
			case "missing-used":
				delete(used, last.BoxID)
			case "invalid-used":
				u := used[last.BoxID]
				u.Padding.Right = float32(math.NaN())
				used[last.BoxID] = u
			case "bad-late-style":
				last.Style.Padding.Right = Length{Kind: LenPercent, Value: 0.1}
				cause = ErrUnsupportedTable
			case "service":
				wantCalls = 2
				cause = serviceErr
			case "nonfinite-answer":
				wantCalls = 2
			case "overflow":
				wantCalls = 2
				cause = ErrInvalidTable
			case "margin-overflow":
				root.Style.Margin.Left = lenPx(-math.MaxFloat32)
				root.Style.Margin.Right = lenPx(-math.MaxFloat32)
				wantCalls = 2
				cause = ErrInvalidTable
			case "canceled":
				cancel()
				cause = context.Canceled
			case "canceled-in-service":
				wantCalls = 2
				cause = context.Canceled
			}
			before := copyTestTree(root)
			saved := maps.Clone(used)
			calls := 0
			measure := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) {
				calls++
				if tc == "overflow" {
					return IntrinsicWidths{math.MaxFloat32, math.MaxFloat32}, nil
				}
				if calls == 2 {
					if tc == "canceled-in-service" {
						cancel()
					}
					if tc == "service" {
						return IntrinsicWidths{}, serviceErr
					}
					if tc == "nonfinite-answer" {
						return IntrinsicWidths{0, float32(math.Inf(1))}, nil
					}
				}
				return IntrinsicWidths{10, 20}, nil
			})
			pass := intrinsicPass{call: call, measure: measure, markers: newMarkerMetrics(nil), bounds: map[BoxID]IntrinsicWidths{}}
			out, err := pass.finalizeAutoWidths(root, used)
			if err == nil || out != nil || calls != wantCalls || cause != nil && !errors.Is(err, cause) {
				t.Fatal(out, err, calls, wantCalls, cause)
			}
			// NaN is deliberately present in invalid-used; compare that record
			// separately, then the rest of the map with ordinary value equality.
			if tc == "invalid-used" {
				if !math.IsNaN(float64(used[last.BoxID].Padding.Right)) {
					t.Fatal("NaN was repaired in place")
				}
				delete(saved, last.BoxID)
				copyUsed := maps.Clone(used)
				delete(copyUsed, last.BoxID)
				if !reflect.DeepEqual(saved, copyUsed) {
					t.Fatal("used input mutation")
				}
			} else if !reflect.DeepEqual(saved, used) {
				t.Fatal("used input mutation")
			}
			if !reflect.DeepEqual(before, root) {
				t.Fatal("source mutation")
			}
		})
	}
}

func TestTableAllocatedEnclosureOverflow(t *testing.T) {
	// Independent float32 oracle: interpolation fits 6.8, but enclosing the
	// published origins/widths requires its next float32 neighbor. Keep it.
	row := []tableCellFixture{
		{bounds: &IntrinsicWidths{1.2, 4.3}},
		{bounds: &IntrinsicWidths{2, 5.4}},
		{bounds: &IntrinsicWidths{2.5, 5.4}},
	}
	input, cells := tableSizingInput([][]tableCellFixture{row}, [2]Length{lenPx(0.1), lenPx(0)}, [4]float32{0, 0.4, 0, 0.2})
	input.Style.Margin = EdgeLengths{Left: lenAuto(), Right: lenAuto()}
	root, used := finalizedTableFixture(t, input, cells, 6.8)
	u := used[root.BoxID]
	if u.tableAllocation.width != 6.8000006675720215 || u.Margin.Left != 0 || u.Margin.Right != -4.76837158203125e-7 {
		t.Fatal("finite enclosure overflow hidden", u)
	}
	want := []float32{1.2329787015914917, 2.036170244216919, 2.530850887298584}
	for j, cell := range root.Children[0].Children[0].Children {
		if got := used[cell.BoxID].tableAllocation.width; got != want[j] {
			t.Fatal("interpolated column", j, got, want[j])
		}
	}
}

func TestTableAllocatedMaximumFiniteSpacing(t *testing.T) {
	// The ideal eleven-gap sum exceeds MaxFloat32; the frozen published-origin
	// enclosure is finite. Final allocation must agree with intrinsic sizing.
	input, cells := tableSizingInput([][]tableCellFixture{make([]tableCellFixture, 10)}, [2]Length{lenPx(3.0934759015802733e+37), lenPx(0)}, [4]float32{})
	root, used := finalizedTableFixture(t, input, cells, 100)
	if u := used[root.BoxID]; u.tableAllocation.width != math.MaxFloat32 || u.WidthPending {
		t.Fatal("finite gap enclosure rejected", u)
	}
}

func TestTableWidthDescendantResolution(t *testing.T) {
	root := manualTable()
	root.Style.Table = &TableStyle{lenEm(0.5), lenEm(0.25)}
	header := root.Children[0]
	row := header.Children[0]
	cell := row.Children[0]
	h, r, c := DefaultComputedStyle(), DefaultComputedStyle(), DefaultComputedStyle()
	h.FontSizePx, r.FontSizePx = 20, 30
	c.Padding.Left, c.Border.Right = lenEm(0.5), lenEm(0.25)
	header.Style, row.Style, cell.Style = &h, &r, &c
	inlineStyle := DefaultComputedStyle()
	inlineStyle.FontSizePx = 10
	inlineStyle.Padding.Left = lenEm(0.1)
	imageStyle := DefaultComputedStyle()
	imageStyle.Width = lenPx(12)
	imageStyle.Border.Right = lenEm(0.2)
	image := &LayoutNode{BoxID: 7, NodeID: 7, Box: BoxInlineBlock, FC: FCNone, Replaced: &ReplacedContent{Height: 8}, Style: &imageStyle}
	inline := &LayoutNode{BoxID: 6, NodeID: 6, Box: BoxInline, FC: FCInline, Style: &inlineStyle, Children: []*LayoutNode{image}}
	cell.Children[0].Children = []*LayoutNode{inline}
	for _, available := range []float32{50, 100} {
		ctx := ResolveContext{ContainingBlock: Rect{W: available}, FontSizePx: 16}
		used, err := ResolveUsedValues(root, ctx)
		if err != nil {
			t.Fatal(err)
		}
		final, err := finalizeAutoWidths(root, used, measureFunc(func(r InlineMeasureRequest) (IntrinsicWidths, error) {
			a, ok := r.Atomics.Lookup(image.BoxID)
			if !ok || a.BorderWidths != (IntrinsicWidths{14, 14}) {
				t.Fatal("image intrinsic edges", a)
			}
			return IntrinsicWidths{15, 40}, nil
		}), newMarkerMetrics(nil))
		if err != nil {
			t.Fatal(err)
		}
		want := float32(40)
		if available == 50 {
			want = 15
		} // Below MIN: retain intrinsic overflow.
		if final[cell.BoxID].ContentWidth != want || final[cell.BoxID].fontSizePx != 30 || final[root.BoxID].tableSpacing != (tableSpacing{8, 4}) {
			t.Fatal("cell/spacing inheritance", final)
		}
		if u := final[inline.BoxID]; u.containingWidth != want || u.Padding.Left != 1 || u.fontSizePx != 10 || u.EdgesPending || u.WidthPending {
			t.Fatal("inline descendant resolution", u)
		}
		if u := final[image.BoxID]; u.containingWidth != want || u.ContentWidth != 12 || u.Border.Right != 2 || u.fontSizePx != 10 || u.WidthPending {
			t.Fatal("image descendant resolution", u)
		}
	}
}

func TestTableFinalWidthsCanEnterFlow(t *testing.T) {
	input, cells := tableSizingInput([][]tableCellFixture{{{}}}, [2]Length{}, [4]float32{})
	root, used := finalizedTableFixture(t, input, cells, 100)
	calls := 0
	var order []BoxID
	result, err := FlowLayout(root, used, resultFunc(func(InlineRequest) (InlineResult, error) { calls++; return InlineResult{}, nil }), tableFixtureMeasure(t, root, cells, &order), LayoutContext{}, LayoutOptions{})
	if err != nil || result == nil || calls != 1 {
		t.Fatal("final widths could not enter public layout", err, calls)
	}
}

func TestTableWidthCacheAndConcurrentIsolation(t *testing.T) {
	input, cells := tableSizingInput([][]tableCellFixture{{{bounds: &IntrinsicWidths{40, 80}}, {bounds: &IntrinsicWidths{60, 120}}}}, [2]Length{}, [4]float32{})
	root := buildGroupFixture(t, input)
	ctx := ResolveContext{ContainingBlock: Rect{W: 150}}
	used, err := ResolveUsedValues(root, ctx)
	if err != nil {
		t.Fatal(err)
	}
	var order []BoxID
	pass := intrinsicPass{measure: tableFixtureMeasure(t, root, cells, &order), markers: newMarkerMetrics(nil), bounds: map[BoxID]IntrinsicWidths{}}
	if _, _, err := pass.border(root, ctx); err != nil {
		t.Fatal(err)
	}
	final, err := pass.finalizeAutoWidths(root, used)
	if err != nil {
		t.Fatal(err)
	}
	tableMeasureOrder(t, root, order) // Finalization reused both cell measurements.
	saved := maps.Clone(final)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var calls []BoxID
			out, err := finalizeAutoWidths(root, used, tableFixtureMeasure(t, root, cells, &calls), newMarkerMetrics(nil))
			if err != nil || !reflect.DeepEqual(out, saved) {
				t.Error("independent finalization", out, err)
				return
			}
			out[root.BoxID] = UsedValues{}
		}()
	}
	wg.Wait()
	if !reflect.DeepEqual(final, saved) || !used[root.BoxID].WidthPending {
		t.Fatal("result aliasing")
	}
}
