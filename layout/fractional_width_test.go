package layout

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func fractionalWidthTree(t *testing.T, depth int, padding, border, margin Edges) (*LayoutNode, BoxID) {
	t.Helper()
	var child *RenderNode = newRenderText(100, "a")
	for i := depth; i > 0; i-- {
		n := newRenderElement(NodeID(i+1), blockDisplay, child)
		s := DefaultComputedStyle()
		s.Padding = EdgeLengths{Left: lenPx(padding.Left), Right: lenPx(padding.Right)}
		s.Border = EdgeLengths{Left: lenPx(border.Left), Right: lenPx(border.Right)}
		s.Margin = EdgeLengths{Left: lenPx(margin.Left), Right: lenPx(margin.Right)}
		n.Style = &s
		child = n
	}
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay, child))
	leaf := root
	for !isInlineOnlyBlockContainer(leaf) {
		leaf = leaf.Children[0]
	}
	return root, leaf.Children[0].BoxID
}

func TestFractionalAutoWidthEnclosure(t *testing.T) {
	// Include a resolved CSS 0.1px value, raw float32 inputs, and a receiver
	// adjacent to a representable width. No fonts or generated content participate.
	for _, edge := range []float32{0, float32(4915) / 49152, .1, .3, 1.1} {
		for _, box := range []struct {
			name                    string
			padding, border, margin Edges
		}{
			{"padding", Edges{Left: edge, Right: edge}, Edges{}, Edges{}},
			{"border", Edges{}, Edges{Left: edge, Right: edge}, Edges{}},
			{"mixed", Edges{Left: edge, Right: edge}, Edges{Left: edge / 3, Right: edge / 7}, Edges{Left: edge / 5, Right: edge / 2}},
		} {
			for _, width := range []float32{17.455019, 100, math.Nextafter32(100, 101)} {
				for depth := 1; depth <= 3; depth++ {
					t.Run(fmt.Sprintf("%s/%g/%g/depth%d", box.name, edge, width, depth), func(t *testing.T) {
						root, group := fractionalWidthTree(t, depth,
							box.padding, box.border, box.margin)
						before := copyTestTree(root)
						used, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: width}})
						if err != nil {
							t.Fatal(err)
						}
						saved := make(UsedValuesTable)
						for id, u := range used {
							saved[id] = u
						}
						out, err := FlowLayout(root, used, resultFunc(func(r InlineRequest) (InlineResult, error) {
							return InlineResult{Extent: InlineExtent{W: 1, H: 10}}, nil
						}), nil, LayoutContext{}, LayoutOptions{})
						if err != nil {
							t.Fatal(err)
						}
						for _, g := range out.Geometry {
							x, _ := fitContentOrigin(g.RelativeTo, out.Geometry)
							if x+g.Frame.X < 0 || x+g.Frame.X+g.Frame.W > width {
								t.Fatalf("auto box escaped %g receiver: origin=%g geometry=%+v", width, x, g)
							}
						}
						f, err := NewStructuralFitter(root, fitTenPixelLines(map[BoxID]string{group: "a"}))
						if err != nil {
							t.Fatal(err)
						}
						choices := collectFits(t, f, FitRequest{Width: width, Height: 1000})
						if len(choices) != 1 || !choices[0].Complete() {
							t.Fatal("false overflow", choices)
						}
						if !reflect.DeepEqual(root, before) || !reflect.DeepEqual(used, saved) {
							t.Fatal("input mutation")
						}
					})
				}
			}
		}
	}

}

func TestFractionalIntrinsicReceivers(t *testing.T) {
	for _, material := range []float32{.01, 10.050009, 17.255026, 100} {
		for depth := 1; depth <= 3; depth++ {
			root, group := fractionalWidthTree(t, depth, Edges{Left: .1, Right: .3}, Edges{Left: .07, Right: .11}, Edges{Left: .03, Right: .09})
			measure := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{material, material}, nil })
			w, err := MeasureIntrinsic(root, ResolveContext{}, measure, nil)
			if err != nil {
				t.Fatal(err)
			}
			// Independent total of physical contributions, with no float32 intermediate sums.
			needed := float64(material) + float64(depth)*(float64(float32(.1))+float64(float32(.3))+float64(float32(.07))+float64(float32(.11))+float64(float32(.03))+float64(float32(.09)))
			if float64(w.MinContent) < needed || w.MaxContent != w.MinContent {
				t.Fatal("inward intrinsic", material, depth, w, needed)
			}
			f, err := NewStructuralFitter(root, fitTestService(func(_ context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
				if r.Group != group {
					t.Fatal("unexpected group")
				}
				if r.Width < material {
					return FitExhausted, nil
				}
				if !yield(ParagraphAlternative{Complete: true, End: ParagraphPosition{Offset: 1}, Extent: InlineExtent{material, 10}, Output: &fitTestPayload{}}) {
					return FitStopped, nil
				}
				return FitExhausted, nil
			}))
			if err != nil {
				t.Fatal(err)
			}
			for _, width := range []float32{w.MinContent, w.MaxContent} {
				a := collectFits(t, f, FitRequest{Width: width, Height: 1000})
				if len(a) != 1 || !a[0].Complete() {
					t.Fatal("intrinsic width did not fit", material, depth, w)
				}
			}
		}
	}
}

func TestFractionalWidthDoesNotHideOverflow(t *testing.T) {
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay, newRenderText(2, "a")))
	f, err := NewStructuralFitter(root, fitTestService(func(_ context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		yield(ParagraphAlternative{Complete: true, End: ParagraphPosition{Offset: 1}, Extent: InlineExtent{math.Nextafter32(r.Width, float32(math.Inf(1))), 10}, Output: &fitTestPayload{}})
		return FitExhausted, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if a := collectFits(t, f, FitRequest{Width: 100, Height: 100}); len(a) != 0 {
		t.Fatal("actual overflow accepted", a)
	}
	if a := collectFits(t, f, FitRequest{Width: 100, Complete: true}); len(a) != 1 || a[0].Extent().W <= 100 {
		t.Fatal("diagnostic overflow clamped", a)
	}
	// Signed margins remain physical: a negative left edge cannot be made to fit.
	root, group := fractionalWidthTree(t, 1, Edges{}, Edges{}, Edges{Left: -.1, Right: .3})
	f, err = NewStructuralFitter(root, fitTenPixelLines(map[BoxID]string{group: "a"}))
	if err != nil {
		t.Fatal(err)
	}
	if a := collectFits(t, f, FitRequest{Width: 100, Height: 100}); len(a) != 0 {
		t.Fatal("negative physical edge accepted", a)
	}
	// True conversion overflow must stay non-finite, never saturate to MaxFloat32.
	huge := Edges{Left: -math.MaxFloat32, Right: -math.MaxFloat32}
	if finite(resolveContentWidth(BoxBlock, DefaultComputedStyle(), ResolveContext{ContainingBlock: Rect{W: 100}}, huge, Edges{}, Edges{})) {
		t.Fatal("overflow saturated to finite width")
	}
}

func TestFractionalContainedSignedMargins(t *testing.T) {
	root, group := fractionalWidthTree(t, 1, Edges{Left: .1, Right: .3}, Edges{}, Edges{Left: -.1, Right: .3})
	s := DefaultComputedStyle()
	s.Padding = EdgeLengths{Left: lenPx(1), Right: lenPx(1)}
	root.Style = &s
	before := copyTestTree(root)
	f, err := NewStructuralFitter(root, fitTenPixelLines(map[BoxID]string{group: "a"}))
	if err != nil {
		t.Fatal(err)
	}
	a := collectFits(t, f, FitRequest{Width: 100, Height: 1000})
	if len(a) != 1 || !a[0].Complete() {
		t.Fatal("contained negative margin rejected", a)
	}
	child := root.Children[0].BoxID
	if a[0].UsedValues()[child].Margin.Left != -.1 || a[0].Geometry()[child].Frame.X != -.1 {
		t.Fatal("signed margin clamped")
	}
	if !reflect.DeepEqual(before, root) {
		t.Fatal("input mutated")
	}
}
