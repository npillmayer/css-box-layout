package layout

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"
)

func splitUnit(t *testing.T, w, h float32) Box {
	t.Helper()
	b, err := NewRetainedBox(CompositionSpec{Width: w, Height: h}, BoxAttachment{Allocations: []RetainedAllocation{{Source: NewBoxSourceScope().Ref(1), Bounds: Rect{W: w, H: h}}}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func splitVBox(t *testing.T, children ...Box) Box {
	t.Helper()
	b, err := VBox(children...)
	if err == nil {
		b, err = WithVerticalBreaks(b)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func splitChoices(t *testing.T, b Box, w, h float32) []SplitAlternative {
	t.Helper()
	var out []SplitAlternative
	status, err := EnumerateSplits(t.Context(), SplitRequest{Box: b, Width: w, Height: h}, func(a SplitAlternative) bool { out = append(out, a); return true })
	if status != FitExhausted || err != nil {
		t.Fatal(status, err)
	}
	return out
}
func splitHeights(choices []SplitAlternative) []float32 {
	var heights []float32
	for _, a := range choices {
		i, _ := a.Box().Info()
		heights = append(heights, i.Height)
	}
	return heights
}
func TestShallowSplitsKeepNestedGroupsAndExactChildren(t *testing.T) {
	a, b, c := splitUnit(t, 10, 20), splitUnit(t, 10, 30), splitUnit(t, 10, 40)
	flat := splitVBox(t, a, b, c)
	nested := splitVBox(t, splitVBox(t, a, b), c)
	plain, _ := VBox(a, b, c)
	for _, tc := range []struct {
		box    Box
		height float32
		want   []float32
	}{{flat, 55, []float32{50, 20}}, {nested, 55, []float32{50}}, {flat, 25, []float32{20}}, {nested, 25, nil}, {plain, 55, nil}, {flat, 90, []float32{90, 50, 20}}} {
		if got := splitHeights(splitChoices(t, tc.box, 10, tc.height)); !reflect.DeepEqual(got, tc.want) {
			t.Fatal(got, tc.want)
		}
	}
	selected := splitChoices(t, flat, 10, 55)[0]
	if !selected.Matches(flat) || selected.Progress() != 2 || selected.Rest().Children()[0].Box != c {
		t.Fatal("incorrect remainder")
	}
	if selected.Rest().Fragmentation().Capability() != flat.Fragmentation().Capability() {
		t.Fatal("capability changed")
	}
	if got := splitChoices(t, selected.Rest(), 9, 100); len(got) != 0 {
		t.Fatal("fixed width reflowed")
	}
	last := splitChoices(t, selected.Rest(), 30, 40)[0]
	info, _ := last.Box().Info()
	if !last.Complete() || last.Rest().Valid() || info.Width != 10 || last.Box().Children()[0].Box != c {
		t.Fatal("incorrect completion")
	}
	if selected.Box().Children()[0].Box != a || selected.Box().Children()[1].Box != b {
		t.Fatal("accepted geometry changed")
	}
	for _, foreign := range []Box{selected.Rest(), splitVBox(t, a, b, c), plain} {
		if _, err := SplitAt(foreign, SplitCuts(flat)[1]); !errors.Is(err, ErrFitProtocol) {
			t.Fatal("foreign/stale cut", err)
		}
	}
	if _, err := SplitAt(flat, SplitCut{}); !errors.Is(err, ErrFitProtocol) {
		t.Fatal("fabricated cut", err)
	}
	if (SplitAlternative{}).Matches(flat) {
		t.Fatal("fabricated alternative")
	}
}
func TestSplitSpacersZeroHeightAndNumericBounds(t *testing.T) {
	a, b, c := splitUnit(t, 10, 20), splitUnit(t, 10, 30), splitUnit(t, 10, 40)
	gap, _ := VSpace(5)
	box := splitVBox(t, a, gap, b, c)
	if got := splitHeights(splitChoices(t, box, 10, 90)); !reflect.DeepEqual(got, []float32{55}) {
		t.Fatal(got)
	}
	if i, _ := box.Info(); i.Height != 95 || box.Children()[1].Box != gap {
		t.Fatal("spacer discarded")
	}
	zero := splitUnit(t, 10, 0)
	z := splitChoices(t, splitVBox(t, zero, c), 10, 0)
	if len(z) != 1 || z[0].Progress() != 1 || z[0].Complete() {
		t.Fatal("lost logical zero-height unit")
	}
	frac := splitVBox(t, splitUnit(t, 10, .1), splitUnit(t, 10, .2), c)
	cuts := splitChoices(t, frac, 10, .31)
	info, _ := cuts[0].Box().Info()
	if len(splitChoices(t, frac, 10, math.Nextafter32(info.Height, 0))) != 1 {
		t.Fatal("fit tolerance introduced")
	}
	// Completion and partial cuts retain the original width, including a wider
	// child which has already been consumed.
	wide := splitVBox(t, splitUnit(t, 20, 1), c)
	rest := splitChoices(t, wide, 20, 1)[0].Rest()
	if i, _ := rest.Info(); i.Width != 20 {
		t.Fatal("remainder width shrank")
	}
	overflow, _ := Compose(CompositionSpec{Width: 10, Height: 5, Children: []Placement{{Box: a}}})
	if len(splitChoices(t, splitVBox(t, overflow, c), 10, 5)) != 0 {
		t.Fatal("hidden overflow fitted")
	}
	for _, bad := range []Box{a, Box{}, gap} {
		if _, err := WithVerticalBreaks(bad); err == nil {
			t.Fatal("invalid assembly admitted")
		}
	}
	horizontal, _ := HBox(a, b)
	if _, err := WithVerticalBreaks(horizontal); err == nil {
		t.Fatal("horizontal assembly admitted")
	}
}
func TestSplitEnumerationOutcomes(t *testing.T) {
	box := splitVBox(t, splitUnit(t, 1, 1), splitUnit(t, 1, 2), splitUnit(t, 1, 3))
	visits := 0
	status, err := EnumerateSplits(t.Context(), SplitRequest{Box: box, Width: 1, Height: 6}, func(SplitAlternative) bool { visits++; return false })
	if status != FitStopped || err != nil || visits != 1 {
		t.Fatal(status, err, visits)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	status, err = EnumerateSplits(ctx, SplitRequest{Box: box, Width: 1, Height: 6}, func(SplitAlternative) bool { cancel(); return true })
	if status != FitFailed || !errors.Is(err, context.Canceled) {
		t.Fatal(status, err)
	}
	visits = 0
	status, err = EnumerateSplits(t.Context(), SplitRequest{Box: box, Width: 1, Height: 6, MaxSteps: 1}, func(SplitAlternative) bool { visits++; return true })
	if status != FitFailed || !errors.Is(err, ErrFitLimit) || visits != 1 {
		t.Fatal(status, err, visits)
	}
	status, err = EnumerateSplits(t.Context(), SplitRequest{Box: box, Width: 1, Complete: true, MaxSteps: 1}, func(a SplitAlternative) bool {
		if !a.Complete() {
			t.Fatal("partial completion")
		}
		return true
	})
	if status != FitExhausted || err != nil {
		t.Fatal(status, err)
	}
	status, err = EnumerateSplits(t.Context(), SplitRequest{Box: box, Width: float32(math.NaN())}, func(SplitAlternative) bool { return true })
	if status != FitFailed || !errors.Is(err, ErrInvalidFit) {
		t.Fatal(status, err)
	}
}

type splittingExecutor struct {
	box   Box
	calls int
	fail  bool
}

func (e *splittingExecutor) ComposeContainer(context.Context, Capability, ContainerRequest) (Box, error) {
	e.calls++
	if e.fail {
		return Box{}, ErrUnsupportedCapability
	}
	return e.box, nil
}
func (e *splittingExecutor) MeasureContainer(context.Context, Capability, ContainerRequest) (IntrinsicWidths, error) {
	if e.fail {
		return IntrinsicWidths{}, ErrUnsupportedCapability
	}
	i, _ := e.box.Info()
	return IntrinsicWidths{i.Width, i.Width}, nil
}
func TestCustomSplitContinuationBudgetsEdgesAndProjection(t *testing.T) {
	a, b, c := splitUnit(t, 10, 20), splitUnit(t, 10, 30), splitUnit(t, 10, 40)
	ex := &splittingExecutor{box: splitVBox(t, a, b, c)}
	node := customNode(t, 3, 0, 0)
	cap, _ := NewCapability("split formatter")
	node.Custom, _ = FormattedBlock(cap)
	node.Style.Padding.Top = Length{Value: 2}
	node.Style.Border.Bottom = Length{Value: 3}
	prior := customNode(t, 2, 10, 5)
	style := DefaultComputedStyle()
	root := &LayoutNode{BoxID: 1, Box: BoxBlock, FC: FCBlock, EstablishesBFC: true, Style: &style, Children: []*LayoutNode{prior, node}}
	f, err := NewStructuralFitterWithOptions(root, nil, StructuralFitOptions{Containers: ex})
	if err != nil {
		t.Fatal(err)
	}
	choices := customFits(t, f, 10, 57)
	if len(choices) != 3 {
		t.Fatal(len(choices))
	}
	first := choices[0]
	sel := first.CustomSelections()[3]
	if first.Extent().H != 57 || !sel.First() || sel.Last() || sel.Progress() != 2 || !sel.Matches(node.Custom) {
		t.Fatal(first.Extent(), sel)
	}
	if first.Continuation().Info().CustomProgress != 2 {
		t.Fatal("lost position")
	}
	shorter := choices[1]
	cmp, ok := first.End().Compare(shorter.End())
	if !ok || cmp <= 0 {
		t.Fatal(cmp, ok)
	}
	ex.fail = true
	calls := ex.calls
	var last FitAlternative
	status, err := f.Enumerate(t.Context(), FitRequest{Width: 20, Height: 43, Continuation: first.Continuation()}, func(a FitAlternative) bool { last = a; return true })
	if status != FitExhausted || err != nil || !last.Complete() || ex.calls != calls {
		t.Fatal(status, err, ex.calls)
	}
	if sel := last.CustomSelections()[3]; sel.First() || !sel.Last() || sel.Box().Children()[0].Box != c {
		t.Fatal("remainder or wrapper edges changed")
	}
	if last.Extent().H != 43 {
		t.Fatal(last.Extent())
	}
	scope, err := first.Continuation().BlockChild(3)
	if err != nil {
		t.Fatal(err)
	}
	child, err := NewStructuralFitterFrom(scope, nil, StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var got []FitAlternative
	_, err = child.Enumerate(t.Context(), FitRequest{Width: 10, Height: 43, Continuation: scope}, func(a FitAlternative) bool { got = append(got, a); return true })
	if err != nil || len(got) != 1 || !got[0].Complete() {
		t.Fatal(err, len(got))
	}
	iw, err := f.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 20, Continuation: first.Continuation()}, nil)
	if err != nil || iw.MaxContent != 10 {
		t.Fatal(iw, err)
	}
	foreign, _ := NewStructuralFitter(root, nil)
	if _, err := foreign.Enumerate(t.Context(), FitRequest{Width: 10, Height: 90, Continuation: first.Continuation()}, func(FitAlternative) bool { return true }); !errors.Is(err, ErrInvalidFit) {
		t.Fatal("foreign continuation", err)
	}
	// Closing edges must fit with the last unit. No edge-only continuation.
	got = nil
	_, err = f.Enumerate(t.Context(), FitRequest{Width: 10, Height: 42, Continuation: first.Continuation()}, func(a FitAlternative) bool { got = append(got, a); return true })
	if err != nil || len(got) != 0 {
		t.Fatal(err, len(got))
	}
}
