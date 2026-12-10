package layout

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"
)

// Deliberately independent of the render builder: public execution must inspect
// caller-supplied table structure before any generic block shortcut or callback.
func manualTable() *LayoutNode {
	s := DefaultComputedStyle()
	s.Table = &TableStyle{}
	group := &LayoutNode{BoxID: 5, Box: BoxAnonymousInline, FC: FCInline}
	cell := &LayoutNode{BoxID: 4, NodeID: 4, Box: BoxTableCell, FC: FCInline, EstablishesBFC: true, Children: []*LayoutNode{group}}
	row := &LayoutNode{BoxID: 3, NodeID: 3, Box: BoxTableRow, Children: []*LayoutNode{cell}}
	header := &LayoutNode{BoxID: 2, NodeID: 2, Box: BoxTableHeaderGroup, Children: []*LayoutNode{row}}
	return &LayoutNode{BoxID: 1, NodeID: 1, Box: BoxTable, FC: FCTable, EstablishesBFC: true, Style: &s, Children: []*LayoutNode{header}}
}

func tableExecutionGates(t *testing.T, root *LayoutNode, cause error, sizingSupported bool) {
	t.Helper()
	calls := 0
	inline := resultFunc(func(InlineRequest) (InlineResult, error) { calls++; return InlineResult{}, nil })
	measure := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { calls++; return IntrinsicWidths{}, nil })
	markers := markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { calls++; return MarkerMetrics{}, nil })
	paragraphs := fitTestService(func(context.Context, ParagraphFitRequest, func(ParagraphAlternative) bool) (FitEnumeration, error) {
		calls++
		return FitExhausted, nil
	})
	check := func(err error) {
		t.Helper()
		if !errors.Is(err, cause) {
			t.Fatalf("got %v, want %v", err, cause)
		}
		if calls != 0 {
			t.Fatal("table reached a service", calls)
		}
	}
	ctx := ResolveContext{ContainingBlock: Rect{W: 100}, FontSizePx: 16}
	used, err := ResolveUsedValues(root, ctx)
	if sizingSupported {
		if err != nil || len(used) == 0 {
			t.Fatal("preliminary table resolution", used, err)
		}
		if _, err := MeasureIntrinsic(root, ctx, measure, markers); err != nil {
			t.Fatal("table intrinsic measurement", err)
		}
		calls = 0
	} else {
		if used != nil {
			t.Fatal("published used values")
		}
		check(err)
		w, err := MeasureIntrinsic(root, ctx, measure, markers)
		if w != (IntrinsicWidths{}) {
			t.Fatal("published widths", w)
		}
		check(err)
	}
	for _, layout := range []func(*LayoutNode, UsedValuesTable, InlineLayouter, IntrinsicMeasurer, LayoutContext, LayoutOptions) (*LayoutResult, error){FlowLayout, ComputeLayoutWithConstraints} {
		// Valid table flow is exercised with real cell/image answers by the
		// BOX-TABLE-04 layout fixtures. Invalid profiles must still fail early.
		if sizingSupported {
			continue
		}
		result, err := layout(root, used, inline, measure, LayoutContext{}, LayoutOptions{Markers: markers})
		if result != nil {
			t.Fatal("published geometry")
		}
		check(err)
	}
	result, err := FixedLayout([]*LayoutNode{root}, Rect{W: 100, H: 100}, inline, measure, FixedLayoutOptions{FontSizePx: 16, Markers: markers})
	if result != nil {
		t.Fatal("published fixed geometry")
	}
	check(err)
	fitCheck := func(err error) {
		t.Helper()
		check(err)
		category := ErrInvalidFit
		if errors.Is(cause, ErrUnsupportedTable) {
			category = ErrUnsupportedFit
		}
		var fit *FitError
		if !errors.Is(err, category) || !errors.As(err, &fit) {
			t.Fatal("lost fit cause", err)
		}
	}
	f, err := NewStructuralFitter(root, paragraphs)
	if sizingSupported {
		if f == nil || err != nil {
			t.Fatal("table fitting constructor", f, err)
		}
	} else {
		if f != nil {
			t.Fatal("published fitter")
		}
		fitCheck(err)
	}
	f, err = NewStructuralFitterWithOptions(root, paragraphs, StructuralFitOptions{FontSizePx: 16, Intrinsic: measure, Markers: markers})
	if sizingSupported {
		if f == nil || err != nil {
			t.Fatal("table fitting constructor", f, err)
		}
	} else {
		if f != nil {
			t.Fatal("published fitter")
		}
		fitCheck(err)
	}
	c, err := NewParagraphContinuation(root)
	if c.Valid() {
		t.Fatal("published paragraph scope")
	}
	fitCheck(err)
}

func TestTableExecutionGates(t *testing.T) {
	for _, source := range []string{"built", "manual", "late-table", "definite-parent", "cell-text-overflow"} {
		t.Run(source, func(t *testing.T) {
			root := manualTable()
			switch source {
			case "built":
				root = buildGroupFixture(t, tableInput())
			case "late-table", "definite-parent":
				s := DefaultComputedStyle()
				if source == "definite-parent" {
					s.Width = lenPx(100)
				}
				prefix := &LayoutNode{BoxID: 101, Box: BoxBlock, FC: FCBlock, Children: []*LayoutNode{{BoxID: 102, Box: BoxAnonymousInline, FC: FCInline}}}
				root = &LayoutNode{BoxID: 100, Box: BoxBlock, FC: FCBlock, Style: &s, Children: []*LayoutNode{prefix, root}}
			case "cell-text-overflow":
				root.Children[0].Children[0].Children[0].AllowTextOverflow = true
			}
			before := copyTestTree(root)
			tableExecutionGates(t, root, ErrUnsupportedTable, true)
			if !reflect.DeepEqual(root, before) {
				t.Fatal("gate changed input")
			}
		})
	}
}

func TestTableManualInputValidation(t *testing.T) {
	for _, name := range []string{"missing-style", "stray-style", "nan-spacing", "negative-spacing", "percent-spacing", "empty-header", "empty-row", "missing-cell-group", "wrong-cell-child", "row-width", "row-edge", "cell-margin", "table-context", "cell-context", "group-bfc", "marker", "replaced-principal", "positioned-table", "zero-id", "duplicate-id", "cycle", "nil-child", "atomic-interior", "fixed-ancestor", "inline-parent", "block-cell-child", "non-replaced-atomic", "bad-replaced-size", "nested-group", "nested-table", "inline-overflow", "invalid-inline-style", "cell-root", "row-root"} {
		t.Run(name, func(t *testing.T) {
			root := manualTable()
			header := root.Children[0]
			row := header.Children[0]
			cell := row.Children[0]
			group := cell.Children[0]
			cause := ErrInvalidTable
			setStyle := func(n *LayoutNode) *ComputedStyle { s := DefaultComputedStyle(); n.Style = &s; return n.Style }
			switch name {
			case "missing-style":
				root.Style.Table = nil
			case "stray-style":
				setStyle(group).Table = &TableStyle{}
			case "nan-spacing":
				root.Style.Table.BorderSpacingX.Value = float32(math.NaN())
			case "negative-spacing":
				root.Style.Table.BorderSpacingY.Value = -1
			case "percent-spacing":
				root.Style.Table.BorderSpacingY.Kind = LenPercent
				cause = ErrUnsupportedTable
			case "empty-header":
				header.Children = nil
			case "empty-row":
				row.Children = nil
			case "missing-cell-group":
				cell.Children = nil
			case "wrong-cell-child":
				group.Box = BoxBlock
			case "row-width":
				setStyle(row).Width = lenPx(5)
				cause = ErrUnsupportedTable
			case "row-edge":
				setStyle(row).Border.Top = lenPx(1)
			case "cell-margin":
				setStyle(cell).Margin.Left = lenPx(1)
			case "table-context":
				root.FC = FCBlock
			case "cell-context":
				cell.EstablishesBFC = false
			case "group-bfc":
				header.EstablishesBFC = true
			case "marker":
				row.Marker = &MarkerOccurrence{}
			case "replaced-principal":
				cell.Replaced = &ReplacedContent{}
			case "positioned-table":
				root.Style.Position = PositionFixed
				cause = ErrUnsupportedTable
			case "zero-id":
				group.BoxID = 0
			case "duplicate-id":
				group.BoxID = cell.BoxID
			case "cycle":
				group.Children = []*LayoutNode{root}
			case "nil-child":
				group.Children = []*LayoutNode{nil}
			case "atomic-interior", "fixed-ancestor", "inline-parent":
				kind := BoxBlock
				if name == "atomic-interior" {
					kind = BoxInlineBlock
				}
				if name == "inline-parent" {
					kind = BoxInline
				}
				root = &LayoutNode{BoxID: 10, Box: kind, Children: []*LayoutNode{root}}
				if name == "fixed-ancestor" {
					setStyle(root).Position = PositionFixed
				}
				cause = ErrUnsupportedTable
			case "block-cell-child":
				group.Children = []*LayoutNode{{BoxID: 10, Box: BoxBlock}}
				cause = ErrUnsupportedTable
			case "non-replaced-atomic":
				group.Children = []*LayoutNode{{BoxID: 10, Box: BoxInlineBlock}}
				cause = ErrUnsupportedTable
			case "bad-replaced-size":
				atom := &LayoutNode{BoxID: 10, Box: BoxInlineBlock, Replaced: &ReplacedContent{Height: -1}}
				setStyle(atom).Width = lenPx(10)
				group.Children = []*LayoutNode{atom}
			case "cell-root":
				root = cell
			case "nested-group":
				group.Children = []*LayoutNode{{BoxID: 10, Box: BoxAnonymousInline, FC: FCInline}}
			case "nested-table":
				root.Children = append(root.Children, &LayoutNode{BoxID: 10, Box: BoxTable, Style: root.Style, FC: FCTable, EstablishesBFC: true})
				cause = ErrUnsupportedTable
			case "inline-overflow":
				group.AllowTextOverflow = true
			case "invalid-inline-style":
				setStyle(group).FontSizePx = -1
			case "row-root":
				root = row
			}
			tableExecutionGates(t, root, cause, false)
		})
	}
}

func TestTableFixedForestGateAndStyleOnlyGeometry(t *testing.T) {
	calls := 0
	inline := resultFunc(func(InlineRequest) (InlineResult, error) { calls++; return InlineResult{}, nil })
	measure := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { calls++; return IntrinsicWidths{}, nil })
	s := DefaultComputedStyle()
	s.Position = PositionFixed
	first := &LayoutNode{BoxID: 100, Box: BoxBlock, Style: &s, EstablishesBFC: true, Children: []*LayoutNode{{BoxID: 101, Box: BoxAnonymousInline, FC: FCInline}}}
	result, err := FixedLayout([]*LayoutNode{first, manualTable()}, Rect{W: 100, H: 100}, inline, measure, FixedLayoutOptions{})
	if result != nil || !errors.Is(err, ErrUnsupportedTable) || calls != 0 {
		t.Fatal("late table reached callbacks", result, err, calls)
	}
	s.Table = &TableStyle{}
	g, err := ResolveFixedGeometry(s, Rect{W: 100, H: 100}, FixedLayoutOptions{})
	if g != (LayoutGeometry{}) || !errors.Is(err, ErrUnsupportedTable) {
		t.Fatal(g, err)
	}
}

func TestTableCannotEnterExistingFitSnapshots(t *testing.T) {
	// Rebinding/enumeration/scopes only accept programs made by gated constructors.
	// Later edits to the source cannot insert a table into a retained program.
	root := buildGroupFixture(t, newRenderElement(100, blockDisplay, newRenderElement(101, blockDisplay)))
	f, err := NewStructuralFitter(root, fitTestParagraphs(nil))
	if err != nil {
		t.Fatal(err)
	}
	child := root.Children[0].BoxID
	root.Children = append(root.Children, manualTable())
	var from FitContinuation
	status, err := f.Enumerate(context.Background(), FitRequest{Width: 100, Height: 100, IncludeEmpty: true}, func(a FitAlternative) bool {
		if !a.Progress() {
			from = a.Continuation()
		}
		return true
	})
	if err != nil || status != FitExhausted || !from.Valid() {
		t.Fatal(status, err)
	}
	scope, err := from.BlockChild(child)
	if err != nil {
		t.Fatal(err)
	}
	bound, err := NewStructuralFitterFrom(scope, fitTestParagraphs(nil), StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	status, err = bound.Enumerate(context.Background(), FitRequest{Width: 100, Complete: true, Continuation: scope}, func(FitAlternative) bool { return true })
	if err != nil || status != FitExhausted {
		t.Fatal(status, err)
	}
}
