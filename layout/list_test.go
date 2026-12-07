package layout

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"testing"

	"golang.org/x/net/html"
)

func markerlessItem(id NodeID, position ListMarkerPosition, children ...*RenderNode) *RenderNode {
	display := blockDisplay
	display.ListItem = true
	n := newRenderElement(id, display, children...)
	s := DefaultComputedStyle()
	s.List = &ListStyle{Type: ListMarkerNone, Position: position}
	n.Style = &s
	return n
}

func TestListDisplayAndDefaults(t *testing.T) {
	if got := DefaultListStyle(); got != (ListStyle{ListMarkerDisc, ListPositionOutside}) || DefaultComputedStyle().List != nil {
		t.Fatal("implicit item/default changed", got)
	}
	for _, d := range []Display{blockDisplay, inlineDisplay, flowRootDisplay, inlineBlockDisplay} {
		want := d.String() + " list-item"
		d.ListItem = true
		if err := d.Validate(); err != nil || d.String() != want {
			t.Fatal("structural flag or diagnostic", d, err)
		}
	}
	for _, d := range []Display{{ListItem: true}, {Kind: DisplayNone, ListItem: true}} {
		if err := d.Validate(); !errors.Is(err, ErrInvalidDisplay) {
			t.Fatal("invalid flag structure", err)
		}
	}
}

func TestListBuildErrors(t *testing.T) {
	cases := []struct {
		name   string
		change func(*RenderNode)
		cause  error
	}{
		{"missing-style", func(n *RenderNode) { n.Style = nil }, ErrInvalidList},
		{"missing-list", func(n *RenderNode) { n.Style.List = nil }, ErrInvalidList},
		{"nonitem", func(n *RenderNode) { n.Display.ListItem = false }, ErrInvalidList},
		{"zero-type", func(n *RenderNode) { n.Style.List.Type = ListMarkerInvalid }, ErrInvalidList},
		{"unknown-type", func(n *RenderNode) { n.Style.List.Type = 99 }, ErrInvalidList},
		{"zero-position", func(n *RenderNode) { n.Style.List.Position = ListPositionInvalid }, ErrInvalidList},
		{"unknown-position", func(n *RenderNode) { n.Style.List.Position = 99 }, ErrInvalidList},
		{"disc", func(n *RenderNode) { n.Style.List.Type = ListMarkerDisc; n.Style.List.Position = ListPositionInside }, ErrUnsupportedList},
		{"circle", func(n *RenderNode) { n.Style.List.Type = ListMarkerCircle; n.Style.List.Position = ListPositionInside }, ErrUnsupportedList},
		{"square", func(n *RenderNode) { n.Style.List.Type = ListMarkerSquare; n.Style.List.Position = ListPositionInside }, ErrUnsupportedList},
		{"inline", func(n *RenderNode) { n.Display.Outer = OuterInline }, ErrUnsupportedList},
		{"flow-root", func(n *RenderNode) { n.Display.Inner = InnerFlowRoot }, ErrUnsupportedList},
		{"replaced", func(n *RenderNode) { n.Replaced = &ReplacedContent{} }, ErrUnsupportedList},
		{"fixed", func(n *RenderNode) { n.Style.Position = PositionFixed }, ErrUnsupportedList},
		{"text-style", func(n *RenderNode) { n.HTML.Type = html.TextNode; n.Display = Display{} }, ErrInvalidList},
	}
	for _, prop := range []string{"list-style", "list-style-type", "list-style-position", "list-style-image"} {
		cases = append(cases, struct {
			name   string
			change func(*RenderNode)
			cause  error
		}{prop, func(n *RenderNode) { n.Styles[prop] = "none" }, ErrInvalidList})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, atRoot := range []bool{false, true} {
				n := markerlessItem(20, ListPositionOutside)
				tc.change(n)
				root := n
				if !atRoot {
					root = newRenderElement(10, blockDisplay, newRenderElement(11, blockDisplay), n)
				}
				// Text is invalid as a supplied root before style processing.
				cause := tc.cause
				if atRoot && tc.name == "text-style" {
					cause = ErrInvalidRoot
				}
				check := func(err error) {
					t.Helper()
					var located *BuildError
					if !errors.Is(err, cause) || !errors.As(err, &located) || located.RootID != root.ID || !located.HasNode || located.NodeID != n.ID {
						t.Fatalf("wrong cause/source: %v", err)
					}
				}
				got, err := BuildLayoutTree(root, BuildOptions{})
				if got != nil {
					t.Fatal("partial tree")
				}
				check(err)
				trees, provenance, err := BuildLayoutTreesWithProvenance(root, BuildOptions{})
				if trees != nil || provenance != nil {
					t.Fatal("partial trees/provenance")
				}
				check(err)
			}
		})
	}
}

func TestMarkerlessListSnapshotsAndSuppression(t *testing.T) {
	child := markerlessItem(2, ListPositionInside, newRenderText(3, "text"))
	root := markerlessItem(1, ListPositionOutside, child, newRenderElement(4, blockDisplay))
	// Sharing source style pointers must not make either published item mutable.
	child.Style.List = root.Style.List
	built := buildGroupFixture(t, root)
	for _, n := range []*LayoutNode{built, built.Children[0]} {
		if n.Style.List == root.Style.List || n.Box != BoxBlock || n.EstablishesBFC {
			t.Fatal("item snapshot or block role", n)
		}
	}
	if built.Style.List == built.Children[0].Style.List {
		t.Fatal("items share mutable style storage")
	}
	root.Style.List.Type = ListMarkerDisc
	if built.Style.List.Type != ListMarkerNone || built.Children[0].Style.List.Type != ListMarkerNone {
		t.Fatal("source edit escaped snapshot")
	}
	if built.Children[1].Style.List != nil || built.Children[0].Children[0].Style.List != nil {
		t.Fatal("item style inherited by ordinary/anonymous child")
	}

	hidden := newRenderElement(5, noneDisplay, root)
	hidden.Style = &ComputedStyle{List: &ListStyle{}}
	hidden.Styles["list-style"] = "unsupported"
	trees, err := BuildLayoutTrees(hidden, BuildOptions{})
	if err != nil || trees.Flow != nil || len(trees.Fixed) != 0 {
		t.Fatal("suppressed style/descendants validated", trees, err)
	}
}

func listControlInput(marked bool, position ListMarkerPosition, itemRoot bool) *RenderNode {
	item := func(id NodeID, children ...*RenderNode) *RenderNode {
		n := markerlessItem(id, position, children...)
		if !marked {
			n.Display.ListItem = false
			n.Style.List = nil
		}
		return n
	}
	first := item(2, newRenderText(3, "first"))
	first.Style.Margin = EdgeLengths{Top: lenPx(6), Bottom: lenPx(8), Left: lenPx(2)}
	first.Style.Padding.Left, first.Style.Border.Top = lenPx(3), lenPx(1)
	second := item(4, newRenderElement(5, blockDisplay, item(6, newRenderText(7, "nested"))))
	empty := item(8)
	empty.Style.Margin.Top = lenPx(5)
	root := item(1, first, second, empty)
	if !itemRoot {
		root.Display.ListItem = false
		root.Style.List = nil
	}
	root.Style.Padding.Left = lenPx(24)
	return root
}

func TestMarkerlessListBlockControls(t *testing.T) {
	for _, position := range []ListMarkerPosition{ListPositionOutside, ListPositionInside} {
		for _, itemRoot := range []bool{false, true} {
			listed, lp, err := BuildLayoutTreesWithProvenance(listControlInput(true, position, itemRoot), BuildOptions{})
			if err != nil {
				t.Fatal(err)
			}
			plain, pp, err := BuildLayoutTreesWithProvenance(listControlInput(false, position, itemRoot), BuildOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(lp, pp) {
				t.Fatal("markerless items changed provenance/IDs")
			}
			stripped := copyTestTree(listed.Flow)
			var strip func(*LayoutNode)
			strip = func(n *LayoutNode) {
				n.Style.List = nil
				for _, c := range n.Children {
					strip(c)
				}
			}
			strip(stripped)
			if !reflect.DeepEqual(stripped, plain.Flow) {
				t.Fatal("different normalization")
			}
			before := copyTestTree(listed.Flow)
			for _, width := range []float32{100, 60} {
				ctx := ResolveContext{ContainingBlock: Rect{W: width}, FontSizePx: 16}
				var controls []LayoutGeometryTable
				var values []UsedValuesTable
				var intrinsic []IntrinsicWidths
				var requests [][]BoxID
				for _, root := range []*LayoutNode{plain.Flow, listed.Flow} {
					used, err := ResolveUsedValues(root, ctx)
					if err != nil {
						t.Fatal(err)
					}
					var calls []BoxID
					result, err := FlowLayout(root, used, resultFunc(func(req InlineRequest) (InlineResult, error) {
						calls = append(calls, req.Group.BoxID)
						if len(req.Group.Children) == 0 {
							return InlineResult{AllowsMarginCollapse: true}, nil
						}
						return InlineResult{Extent: InlineExtent{W: 12, H: 7}}, nil
					}), nil, LayoutContext{}, LayoutOptions{})
					if err != nil {
						t.Fatal(err)
					}
					bounds, err := MeasureIntrinsic(root, ctx, measureFunc(func(req InlineMeasureRequest) (IntrinsicWidths, error) {
						if len(req.Group.Children) == 0 {
							return IntrinsicWidths{}, nil
						}
						return IntrinsicWidths{5, 12}, nil
					}))
					if err != nil {
						t.Fatal(err)
					}
					controls = append(controls, result.Geometry)
					values = append(values, used)
					intrinsic = append(intrinsic, bounds)
					requests = append(requests, calls)
				}
				if !reflect.DeepEqual(controls[0], controls[1]) || !reflect.DeepEqual(values[0], values[1]) || intrinsic[0] != intrinsic[1] || !slices.Equal(requests[0], requests[1]) {
					t.Fatal("list changed block geometry, intrinsics or callbacks")
				}
				first := listed.Flow.Children[0]
				if values[1][listed.Flow.BoxID].Padding.Left != 24 || values[1][first.BoxID].ContentWidth != width-29 || controls[1][first.BoxID].Frame.X != 2 {
					t.Fatal("caller indentation/edges lost", values[1], controls[1])
				}
			}
			if !reflect.DeepEqual(before, listed.Flow) {
				t.Fatal("layout mutated item input")
			}
		}
	}
}

func TestMarkerlessListContractFixture(t *testing.T) {
	// Execute BOX-LIST-00's markerless oracle through real public entry points.
	data, err := os.ReadFile("testdata/lists/box-list-00.json")
	if err != nil {
		t.Fatal(err)
	}
	type fixture struct {
		ID       string
		Expected struct {
			PaddingLeft      float32    `json:"padding_left"`
			ContentIntrinsic [2]float32 `json:"content_intrinsic"`
			BorderIntrinsic  [2]float32 `json:"border_intrinsic"`
		}
	}
	var fixtures struct{ Normalization []fixture }
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(fixtures.Normalization, func(f fixture) bool { return f.ID == "none-block-control" })
	if at < 0 {
		t.Fatal("missing markerless fixture")
	}
	want := fixtures.Normalization[at].Expected
	r := markerlessItem(1, ListPositionOutside, newRenderText(2, "word word"))
	r.Style.Padding.Left = lenPx(want.PaddingLeft)
	root := buildGroupFixture(t, r)
	if len(root.Children) != 1 || len(root.Children[0].Children) != 1 || root.Children[0].Children[0].Box != BoxText {
		t.Fatal("generated marker/source leaf")
	}
	got, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: 100}}, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) {
		return IntrinsicWidths{want.ContentIntrinsic[0], want.ContentIntrinsic[1]}, nil
	}))
	if err != nil || got != (IntrinsicWidths{want.BorderIntrinsic[0], want.BorderIntrinsic[1]}) {
		t.Fatal("content vs border bounds", got, err)
	}
}
