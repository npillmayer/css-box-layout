package layout

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func listFitFixture(t *testing.T, marked bool) (*LayoutNode, map[BoxID]string) {
	t.Helper()
	first := markerlessItem(2, ListPositionOutside, newRenderText(3, "abcde"))
	last := markerlessItem(4, ListPositionInside, newRenderText(5, "fgh"))
	first.Style.Margin.Top = lenPx(1)
	first.Style.Padding.Left = lenPx(1)
	first.Style.Border.Top, first.Style.Border.Bottom = lenPx(1), lenPx(1)
	if !marked {
		for _, n := range []*RenderNode{first, last} {
			n.Display.ListItem = false
			n.Style.List = nil
		}
	}
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay, first, last))
	groups := slices.Collect(InlineGroups(root))
	return root, map[BoxID]string{groups[0].Group.BoxID: "abcde", groups[1].Group.BoxID: "fgh"}
}

func compareListFits(t *testing.T, plain, listed []FitAlternative) {
	t.Helper()
	if len(plain) != len(listed) {
		t.Fatalf("alternative counts %d != %d", len(plain), len(listed))
	}
	for i, a := range listed {
		b := plain[i]
		if a.Progress() != b.Progress() || a.Complete() != b.Complete() || a.Extent() != b.Extent() || fitText(a) != fitText(b) || !reflect.DeepEqual(a.Geometry(), b.Geometry()) || !reflect.DeepEqual(a.UsedValues(), b.UsedValues()) || !reflect.DeepEqual(a.Containers(), b.Containers()) || !reflect.DeepEqual(a.Paragraphs(), b.Paragraphs()) {
			t.Fatalf("list fitting differs at alternative %d", i)
		}
	}
}

func TestMarkerlessListFittingControls(t *testing.T) {
	plain, material := listFitFixture(t, false)
	listed, _ := listFitFixture(t, true)
	service := fitTestParagraphs(material)
	pf, err := NewStructuralFitter(plain, service)
	if err != nil {
		t.Fatal(err)
	}
	lf, err := NewStructuralFitter(listed, service)
	if err != nil {
		t.Fatal(err)
	}
	before := copyTestTree(listed)
	firstReq := FitRequest{Width: 3, Height: 3}
	pa, la := collectFits(t, pf, firstReq), collectFits(t, lf, firstReq)
	compareListFits(t, pa, la)
	if len(la) == 0 || fitText(la[0]) != "ab" || la[0].Complete() {
		t.Fatal("fixture did not cut inside first item")
	}
	measure := measureFunc(func(req InlineMeasureRequest) (IntrinsicWidths, error) {
		n := len(material[req.Group.BoxID]) - int(req.From.Offset)
		return IntrinsicWidths{float32(min(1, n)), float32(n)}, nil
	})
	for i, a := range la {
		b := pa[i]
		bounds, err := lf.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 6, Continuation: a.Continuation()}, measure)
		if err != nil {
			t.Fatal(err)
		}
		control, err := pf.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 6, Continuation: b.Continuation()}, measure)
		if err != nil || bounds != control {
			t.Fatal("suffix intrinsic", bounds, control, err)
		}
		compareListFits(t, collectFits(t, pf, FitRequest{Width: 6, Height: 100, Continuation: b.Continuation()}), collectFits(t, lf, FitRequest{Width: 6, Height: 100, Continuation: a.Continuation()}))
	}
	compareListFits(t, collectFits(t, pf, FitRequest{Width: 3, Complete: true}), collectFits(t, lf, FitRequest{Width: 3, Complete: true}))
	// Project both an exact block suffix and its immediate paragraph suffix.
	pc, err := pa[0].Continuation().BlockChild(plain.Children[0].BoxID)
	if err != nil {
		t.Fatal(err)
	}
	lc, err := la[0].Continuation().BlockChild(listed.Children[0].BoxID)
	if err != nil {
		t.Fatal(err)
	}
	for _, paragraph := range []bool{false, true} {
		p, l := pc, lc
		if paragraph {
			p, err = p.ParagraphChild(plain.Children[0].Children[0].BoxID)
			if err != nil {
				t.Fatal(err)
			}
			l, err = l.ParagraphChild(listed.Children[0].Children[0].BoxID)
			if err != nil {
				t.Fatal(err)
			}
		}
		pfit, err := NewStructuralFitterFrom(p, service, nil)
		if err != nil {
			t.Fatal(err)
		}
		lfit, err := NewStructuralFitterFrom(l, service, nil)
		if err != nil {
			t.Fatal(err)
		}
		pout := collectFits(t, pfit, FitRequest{Width: 10, Complete: true, Continuation: p})
		lout := collectFits(t, lfit, FitRequest{Width: 10, Complete: true, Continuation: l})
		compareListFits(t, pout, lout)
		if fitText(lout[0]) != "cde" {
			t.Fatal("scope escaped item", fitText(lout[0]))
		}
	}
	var paragraphResults [][]FitAlternative
	for _, root := range []*LayoutNode{plain, listed} {
		c, err := NewParagraphContinuation(root.Children[0])
		if err != nil {
			t.Fatal(err)
		}
		f, err := NewStructuralFitterFrom(c, service, nil)
		if err != nil {
			t.Fatal(err)
		}
		paragraphResults = append(paragraphResults, collectFits(t, f, FitRequest{Width: 2, Height: 1, Continuation: c}))
	}
	compareListFits(t, paragraphResults[0], paragraphResults[1])
	if fitText(paragraphResults[1][0]) != "ab" || len(paragraphResults[1][0].Geometry()) != 0 {
		t.Fatal("paragraph retained owner decoration")
	}
	if !reflect.DeepEqual(before, listed) {
		t.Fatal("fitting mutated input")
	}
	// Fitter snapshots must not retain this new pointer-valued style member.
	listed.Children[0].Style.List.Type = ListMarkerDisc
	compareListFits(t, pa, collectFits(t, lf, firstReq))
	if got, err := NewStructuralFitter(listed, service); got != nil || !errors.Is(err, ErrUnsupportedList) {
		t.Fatal("new input was not independently validated", err)
	}
}

func TestMarkerlessListHandwrittenValidation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*LayoutNode)
		cause  error
	}{
		{"inside-visible", func(n *LayoutNode) { n.Style.List.Type = ListMarkerDisc; n.Style.List.Position = ListPositionInside }, ErrUnsupportedList},
		{"bad-position", func(n *LayoutNode) { n.Style.List.Position = 0 }, ErrInvalidList},
		{"anonymous", func(n *LayoutNode) { n.Box = BoxAnonymousBlock }, ErrInvalidList},
		{"inline", func(n *LayoutNode) { n.Box = BoxInline }, ErrInvalidList},
		{"bfc", func(n *LayoutNode) { n.EstablishesBFC = true }, ErrUnsupportedList},
		{"replaced", func(n *LayoutNode) { n.Replaced = &ReplacedContent{} }, ErrUnsupportedList},
		{"positioned", func(n *LayoutNode) { n.Style.Position = PositionFixed }, ErrUnsupportedList},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _ := listFitFixture(t, true)
			ctx := ResolveContext{ContainingBlock: Rect{W: 100}}
			used, err := ResolveUsedValues(root, ctx)
			if err != nil {
				t.Fatal(err)
			}
			bad := root.Children[1]
			tc.mutate(bad)
			calls := 0
			inline := resultFunc(func(InlineRequest) (InlineResult, error) { calls++; return InlineResult{}, nil })
			measure := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { calls++; return IntrinsicWidths{}, nil })
			check := func(err error) {
				t.Helper()
				if !errors.Is(err, tc.cause) {
					t.Fatalf("lost cause %v: %v", tc.cause, err)
				}
			}
			if got, err := ResolveUsedValues(root, ctx); got != nil {
				t.Fatal("partial used values")
			} else {
				check(err)
			}
			if got, err := FlowLayout(root, used, inline, measure, LayoutContext{}, LayoutOptions{}); got != nil {
				t.Fatal("partial flow result")
			} else {
				check(err)
			}
			if got, err := MeasureIntrinsic(root, ctx, measure); got != (IntrinsicWidths{}) {
				t.Fatal("partial intrinsic result")
			} else {
				check(err)
			}
			if got, err := NewStructuralFitter(root, fitTestParagraphs(nil)); got != nil {
				t.Fatal("invalid snapshot")
			} else if tc.name == "inline" {
				// The parent detects mixed block/inline children before visiting
				// this malformed descendant's item role.
				if !errors.Is(err, ErrInvalidFit) {
					t.Fatal(err)
				}
			} else {
				check(err)
			}
			if IsBlockLevel(bad.Box) {
				if got, err := NewParagraphContinuation(bad); got.Valid() {
					t.Fatal("invalid role stripped before validation")
				} else {
					check(err)
				}
			}
			// Validate a bad descendant before any earlier fixed-branch callback.
			root.Style.Position = PositionFixed
			if got, err := FixedLayout([]*LayoutNode{root}, Rect{W: 100, H: 100}, inline, measure, FixedLayoutOptions{}); got != nil {
				t.Fatal("partial fixed result")
			} else if tc.name == "inline" {
				if err == nil {
					t.Fatal("invalid fixed child structure accepted")
				}
			} else {
				check(err)
			}
			if calls != 0 {
				t.Fatal("invalid list reached callbacks", calls)
			}
		})
	}
	s := DefaultComputedStyle()
	s.Position = PositionFixed
	s.List = &ListStyle{ListMarkerNone, ListPositionOutside}
	if got, err := ResolveFixedGeometry(s, Rect{W: 100, H: 100}, FixedLayoutOptions{}); got != (LayoutGeometry{}) || !errors.Is(err, ErrUnsupportedList) {
		t.Fatal("tree-free positioned item accepted", err)
	}
}

func TestMarkerlessListFixedInterior(t *testing.T) {
	var controls []LayoutGeometryTable
	for _, marked := range []bool{false, true} {
		r := listControlInput(marked, ListPositionOutside, false)
		r.Style.Position = PositionFixed
		fixed := DefaultFixedStyle()
		fixed.Insets.Top, fixed.Insets.Left = lenPx(0), lenPx(0)
		r.Style.Fixed = &fixed
		r.Style.Width = lenPx(100)
		trees, err := BuildLayoutTrees(r, BuildOptions{})
		if err != nil {
			t.Fatal(err)
		}
		got, err := FixedLayout(trees.Fixed, Rect{W: 200, H: 200}, fakeInlineLayouter{InlineExtent{W: 10, H: 7}}, nil, FixedLayoutOptions{})
		if err != nil {
			t.Fatal(err)
		}
		controls = append(controls, got.Geometry)
	}
	if !reflect.DeepEqual(controls[0], controls[1]) {
		t.Fatal("list changed fixed interior geometry")
	}
}

func TestMarkerlessListAtomicInterior(t *testing.T) {
	var geometry []LayoutGeometryTable
	var fits [][]FitAlternative
	for _, marked := range []bool{false, true} {
		item := markerlessItem(3, ListPositionInside, newRenderText(4, "word"))
		item.Style.Padding.Left = lenPx(2)
		if !marked {
			item.Display.ListItem = false
			item.Style.List = nil
		}
		root, atom := autoFixture(t, item)
		measure := measureFunc(func(req InlineMeasureRequest) (IntrinsicWidths, error) {
			return IntrinsicWidths{20, 20}, nil
		})
		used, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: 100}})
		if err != nil {
			t.Fatal(err)
		}
		got, err := FlowLayout(root, used, newAtomicFake(t), measure, LayoutContext{}, LayoutOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if got.Geometry[atom.BoxID].Content.W != 22 {
			t.Fatal("auto width lost item padding", got.Geometry[atom.BoxID])
		}
		geometry = append(geometry, got.Geometry)
		f, err := NewStructuralFitterWithOptions(root, fitAtomicParagraphs(nil), StructuralFitOptions{Intrinsic: measure})
		if err != nil {
			t.Fatal(err)
		}
		fits = append(fits, collectFits(t, f, FitRequest{Width: 100, Height: 100}))
	}
	if !reflect.DeepEqual(geometry[0], geometry[1]) {
		t.Fatal("list changed atomic interior geometry")
	}
	compareListFits(t, fits[0], fits[1])
}
