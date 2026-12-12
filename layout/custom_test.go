package layout

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"

	"golang.org/x/net/html"
)

type customExecutor struct {
	calls  int
	widths []float32
	err    error
	wrong  bool
}

func (e *customExecutor) ComposeContainer(ctx context.Context, _ Capability, q ContainerRequest) (Box, error) {
	e.calls++
	e.widths = append(e.widths, q.Width)
	if e.err != nil {
		return Box{}, e.err
	}
	w := q.Width
	if e.wrong {
		w++
	}
	return EmptyBox(w, 10)
}
func (e *customExecutor) MeasureContainer(context.Context, Capability, ContainerRequest) (IntrinsicWidths, error) {
	return IntrinsicWidths{MinContent: 5, MaxContent: 20}, e.err
}
func customNode(t *testing.T, id BoxID, w, h float32) *LayoutNode {
	t.Helper()
	b, err := EmptyBox(w, h)
	if err != nil {
		t.Fatal(err)
	}
	fixed, err := FixedBlock(b)
	if err != nil {
		t.Fatal(err)
	}
	s := DefaultComputedStyle()
	return &LayoutNode{BoxID: id, Box: BoxCustom, FC: FCBlock, EstablishesBFC: true, Style: &s, Custom: fixed}
}
func customFits(t *testing.T, f *StructuralFitter, w, h float32) []FitAlternative {
	t.Helper()
	var out []FitAlternative
	status, err := f.Enumerate(t.Context(), FitRequest{Width: w, Height: h}, func(a FitAlternative) bool { out = append(out, a); return true })
	if err != nil || status != FitExhausted {
		t.Fatal(status, err)
	}
	return out
}

func TestCustomNormalizationAndSnapshot(t *testing.T) {
	key, _ := NewCapability("panel")
	ref := NewBoxSourceScope().Ref(9)
	inputs := []BoxSourceRef{ref}
	c, _ := FormattedBlock(key, inputs...)
	inputs[0] = BoxSourceRef{}
	r := &RenderNode{ID: 5, HTML: &html.Node{Type: html.ElementNode, Data: "div"}, Display: Display{Kind: DisplayBox, Outer: OuterBlock, Inner: InnerFlow}, Custom: c}
	n, err := BuildLayoutTree(r, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if n.Box != BoxCustom || !n.EstablishesBFC || len(n.Children) != 0 || n.Custom.Capability() != key || !reflect.DeepEqual(n.Custom.Children(), []BoxSourceRef{ref}) {
		t.Fatal(n)
	}
	ex := &customExecutor{}
	f, err := NewStructuralFitterWithOptions(n, nil, StructuralFitOptions{Containers: ex})
	if err != nil {
		t.Fatal(err)
	}
	n.Custom = CustomBlock{}
	n.Style.Width = Length{Value: 500}
	a := customFits(t, f, 100, 10)
	if len(a) != 1 || !a[0].Progress() || len(a[0].Custom()) != 1 || ex.calls != 1 {
		t.Fatal(len(a), ex)
	}
	copy := a[0].Custom()
	delete(copy, n.BoxID)
	if len(a[0].Custom()) != 1 {
		t.Fatal("mutable custom output map")
	}
	for _, bad := range []func(*RenderNode){func(r *RenderNode) { r.Display.Outer = OuterInline }, func(r *RenderNode) { r.ChildrenNodes = []*RenderNode{{}} }, func(r *RenderNode) { s := DefaultComputedStyle(); s.Position = PositionFixed; r.Style = &s }} {
		x := *r
		bad(&x)
		if _, err := BuildLayoutTree(&x, BuildOptions{}); err == nil {
			t.Fatal("unsupported custom admission")
		}
	}
}

func TestCustomFiniteFlowAndReplay(t *testing.T) {
	s := DefaultComputedStyle()
	a, b := customNode(t, 2, 20, 10), customNode(t, 3, 20, 10)
	b.Style.Padding.Top = Length{Value: 2}
	b.Style.Border.Bottom = Length{Value: 3}
	root := &LayoutNode{BoxID: 1, Box: BoxBlock, FC: FCBlock, Style: &s, Children: []*LayoutNode{a, b}}
	f, err := NewStructuralFitter(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		w, h float32
		want int
	}{{100, 25, 2}, {100, 24, 1}, {19, 25, 0}, {100, 9, 0}} {
		out := customFits(t, f, tc.w, tc.h)
		got := 0
		if len(out) > 0 {
			got = len(out[0].Custom())
		}
		if got != tc.want {
			t.Fatal(tc, got)
		}
	}
	used, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: 100}})
	if err != nil {
		t.Fatal(err)
	}
	before := used[3]
	full, err := FlowLayout(root, used, nil, nil, LayoutContext{}, LayoutOptions{})
	if err != nil {
		t.Fatal(err)
	}
	selected := customFits(t, f, 100, 25)[0]
	if !reflect.DeepEqual(full.Geometry, selected.Geometry()) || used[3] != before || len(full.Custom) != 2 {
		t.Fatal(full.Geometry, selected.Geometry())
	}
	// An accepted first prefix resumes at the second indivisible operation.
	first := customFits(t, f, 100, 10)[0]
	var resumed []FitAlternative
	_, err = f.Enumerate(t.Context(), FitRequest{Width: 100, Height: 15, Continuation: first.Continuation()}, func(a FitAlternative) bool { resumed = append(resumed, a); return true })
	if err != nil || len(resumed) != 1 || len(resumed[0].Custom()) != 1 || !resumed[0].Complete() {
		t.Fatal(resumed, err)
	}
	zero := customNode(t, 1, 0, 0)
	zf, err := NewStructuralFitter(zero, nil)
	if err != nil {
		t.Fatal(err)
	}
	z := customFits(t, zf, 0, 0)
	if len(z) != 1 || !z[0].Progress() || !z[0].Complete() {
		t.Fatal("lost zero-height progress")
	}
}

func TestCustomFormatterWidthsFailuresAndIntrinsic(t *testing.T) {
	n := customNode(t, 1, 0, 0)
	key, _ := NewCapability("responsive")
	n.Custom, _ = FormattedBlock(key)
	n.Style.Padding.Left = Length{Value: 3}
	n.Style.Border.Right = Length{Value: 2}
	ex := &customExecutor{}
	f, err := NewStructuralFitterWithOptions(n, nil, StructuralFitOptions{Containers: ex})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []float32{100, 150} {
		if len(customFits(t, f, w, 10)) != 1 {
			t.Fatal("fit")
		}
	}
	if !reflect.DeepEqual(ex.widths, []float32{95, 145}) {
		t.Fatal(ex.widths)
	}
	w, err := f.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 100}, nil)
	if err != nil || w != (IntrinsicWidths{MinContent: 10, MaxContent: 25}) {
		t.Fatal(w, err)
	}
	ex.wrong = true
	if _, err = f.Enumerate(t.Context(), FitRequest{Width: 100, Height: 10}, func(FitAlternative) bool { t.Fatal("invalid allocation published"); return true }); !errors.Is(err, ErrInvalidBox) {
		t.Fatal(err)
	}
	ex.wrong = false
	ex.err = errors.New("producer failure")
	if _, err = f.Enumerate(t.Context(), FitRequest{Width: 100, Height: 10}, func(FitAlternative) bool { return true }); !errors.Is(err, ex.err) {
		t.Fatal(err)
	}
	ex.err = nil
	if _, err = f.Enumerate(WithWorkLimit(t.Context(), 1), FitRequest{Width: 100, Height: 10}, func(FitAlternative) bool { return true }); !errors.Is(err, ErrWorkLimit) {
		t.Fatal(err)
	}
}

func TestBoxFitsRestoresRetainedOwnerPolicy(t *testing.T) {
	s := NewBoxSourceScope().Ref(1)
	for _, allow := range []bool{false, true} {
		b, err := NewRetainedBox(CompositionSpec{Width: 20, Height: 10}, BoxAttachment{Paragraphs: []RetainedParagraph{{Owner: s, Extent: InlineExtent{W: 20, H: 10}, TextBounds: Rect{W: 40, H: 10}, OwnerWidth: 20, AllowTextOverflow: allow}}})
		if err != nil {
			t.Fatal(err)
		}
		fit, err := BoxFits(b, 20, 10)
		if err != nil || fit != allow {
			t.Fatal(fit, err)
		}
		if fit, _ := BoxFits(b, 20, 9); fit {
			t.Fatal("permission relaxed vertical fit")
		}
	}
	leaf, _ := EmptyBox(21, 10)
	hidden, _ := Compose(CompositionSpec{Width: 20, Height: 10, Children: []Placement{{Box: leaf}}})
	if fit, _ := BoxFits(hidden, 20, 10); fit {
		t.Fatal("hidden structural overflow accepted")
	}
	if _, err := BoxFits(hidden, float32(math.NaN()), 10); err == nil {
		t.Fatal("invalid receiver")
	}
	n := customNode(t, 1, 0, 0)
	n.Custom, _ = FixedBlock(hidden)
	f, _ := NewStructuralFitter(n, nil)
	if len(customFits(t, f, 20, 10)) != 0 {
		t.Fatal("structural overflow accepted through custom flow")
	}
}
