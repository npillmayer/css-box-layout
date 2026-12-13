package layout

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func sequenceFixture(t *testing.T, cap Capability, cuts []int) Box {
	t.Helper()
	units := []Box{}
	for range 5 {
		units = append(units, splitUnit(t, 20, 20))
	}
	b, err := NewFragmentSequence(FragmentSequenceSpec{Capability: cap, Prefix: splitUnit(t, 20, 10), Units: units, Cuts: cuts, Width: 20})
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func TestRepeatedPrefixSequenceExactUnitsAndGeometry(t *testing.T) {
	b := sequenceFixture(t, Capability{}, nil)
	a := splitChoices(t, b, 20, 70)
	if got := splitHeights(a); !reflect.DeepEqual(got, []float32{70, 50, 30}) {
		t.Fatal(got)
	}
	first := a[0]
	rest := first.Rest()
	s := rest.Sequence()
	if first.Progress() != 3 || s.First() || s.Identity() != b.Sequence().Identity() || s.Prefix() != b.Sequence().Prefix() || len(s.Units()) != 2 {
		t.Fatal("wrong continuation")
	}
	second := splitChoices(t, rest, 20, 30)[0]
	third := splitChoices(t, second.Rest(), 40, 30)[0]
	if !third.Complete() || third.Rest().Valid() || second.Progress() != 1 || third.Progress() != 1 {
		t.Fatal("completion")
	}
	for _, box := range []Box{first.Box(), second.Box(), third.Box()} {
		if box.Children()[0].Box != b.Sequence().Prefix() {
			t.Fatal("prefix was copied")
		}
	}
	if len(splitChoices(t, rest, 20, 29)) != 0 || len(splitChoices(t, rest, 19, 100)) != 0 {
		t.Fatal("header-only progress or reflow")
	}
	grouped := sequenceFixture(t, Capability{}, []int{2, 3, 5})
	if got := splitHeights(splitChoices(t, grouped, 20, 90)); !reflect.DeepEqual(got, []float32{70, 50}) {
		t.Fatal("group split", got)
	}
	if _, err := SplitAt(rest, SplitCuts(b)[2]); !errors.Is(err, ErrFitProtocol) {
		t.Fatal("stale cut", err)
	}
	copied := rest.Sequence().Units()
	copied[0] = Box{}
	if !rest.Sequence().Units()[0].Valid() {
		t.Fatal("mutable units")
	}
}

type testFragmenter func(context.Context, Capability, SplitRequest, func(SplitAlternative) bool) (FitEnumeration, error)

func (f testFragmenter) EnumerateFragments(c context.Context, k Capability, q SplitRequest, y func(SplitAlternative) bool) (FitEnumeration, error) {
	return f(c, k, q, y)
}
func TestClientFragmenterProtocolAndLocalBudget(t *testing.T) {
	cap, _ := NewCapability("table rows")
	b := sequenceFixture(t, cap, nil)
	n := customNode(t, 1, 0, 0)
	n.Custom, _ = FixedBlock(b)
	n.Style.Padding.Top = Length{Value: 2}
	n.Style.Border.Bottom = Length{Value: 3}
	good := testFragmenter(func(ctx context.Context, key Capability, q SplitRequest, y func(SplitAlternative) bool) (FitEnumeration, error) {
		if key != cap || q.Height != 70 {
			t.Fatal("wrong local budget", q)
		}
		return EnumerateSplits(ctx, q, y)
	})
	f, err := NewStructuralFitterWithOptions(n, nil, StructuralFitOptions{Fragments: good})
	if err != nil {
		t.Fatal(err)
	}
	if got := customFits(t, f, 20, 72); len(got) != 3 || got[0].Extent().H != 72 {
		t.Fatal(got)
	}
	cause := errors.New("fragmenter failed")
	for _, tc := range []struct {
		name     string
		provider FragmenterExecutor
		want     error
	}{
		{"missing", nil, ErrUnsupportedCapability},
		{"omitted", testFragmenter(func(context.Context, Capability, SplitRequest, func(SplitAlternative) bool) (FitEnumeration, error) {
			return FitExhausted, nil
		}), ErrFitProtocol},
		{"fabricated", testFragmenter(func(_ context.Context, _ Capability, _ SplitRequest, y func(SplitAlternative) bool) (FitEnumeration, error) {
			y(SplitAlternative{})
			return FitStopped, nil
		}), ErrFitProtocol},
		{"foreign", testFragmenter(func(_ context.Context, _ Capability, _ SplitRequest, y func(SplitAlternative) bool) (FitEnumeration, error) {
			other := sequenceFixture(t, cap, nil)
			a, _ := SplitAt(other, SplitCuts(other)[3])
			y(a)
			return FitStopped, nil
		}), ErrFitProtocol},
		{"duplicate", testFragmenter(func(_ context.Context, _ Capability, q SplitRequest, y func(SplitAlternative) bool) (FitEnumeration, error) {
			a, _ := SplitAt(q.Box, SplitCuts(q.Box)[2])
			y(a)
			y(a)
			return FitStopped, nil
		}), ErrFitProtocol},
		{"late error", testFragmenter(func(_ context.Context, _ Capability, q SplitRequest, y func(SplitAlternative) bool) (FitEnumeration, error) {
			a, _ := SplitAt(q.Box, SplitCuts(q.Box)[2])
			y(a)
			return FitFailed, cause
		}), cause},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, _ := NewStructuralFitterWithOptions(n, nil, StructuralFitOptions{Fragments: tc.provider})
			status, err := f.Enumerate(t.Context(), FitRequest{Width: 20, Height: 72}, func(FitAlternative) bool { return true })
			if status != FitFailed || !errors.Is(err, tc.want) {
				t.Fatal(status, err)
			}
		})
	}
}

func TestClientFragmenterInterruptionAndCopiedGrouping(t *testing.T) {
	cap, _ := NewCapability("row groups")
	b := sequenceFixture(t, cap, []int{2, 3, 5})
	groups := b.Sequence().GroupSizes()
	groups[0] = 100
	if !reflect.DeepEqual(b.Sequence().GroupSizes(), []int{2, 1, 2}) {
		t.Fatal("mutable grouping")
	}
	provider := testFragmenter(func(ctx context.Context, _ Capability, q SplitRequest, y func(SplitAlternative) bool) (FitEnumeration, error) {
		return EnumerateSplits(ctx, q, y)
	})
	q := SplitRequest{Box: b, Width: 20, Height: 90}
	visits := 0
	status, err := executeSplits(t.Context(), q, provider, func(SplitAlternative) bool { visits++; return false })
	if status != FitStopped || err != nil || visits != 1 {
		t.Fatal(status, err, visits)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	status, err = executeSplits(ctx, q, provider, func(SplitAlternative) bool { cancel(); return true })
	if status != FitFailed || !errors.Is(err, context.Canceled) {
		t.Fatal(status, err)
	}
	q.MaxSteps = 1
	status, err = executeSplits(t.Context(), q, provider, func(SplitAlternative) bool { return true })
	if status != FitFailed || !errors.Is(err, ErrFitLimit) {
		t.Fatal(status, err)
	}
	q.MaxSteps = 0
	var progress []uint64
	status, err = executeSplits(t.Context(), q, provider, func(a SplitAlternative) bool { progress = append(progress, a.Progress()); return true })
	if status != FitExhausted || err != nil || !reflect.DeepEqual(progress, []uint64{3, 2}) {
		t.Fatal("retry changed input", status, err, progress)
	}
}

func TestClientFragmenterFailureAfterVisitorStop(t *testing.T) {
	cap, _ := NewCapability("stopping rows")
	b := sequenceFixture(t, cap, nil)
	n := customNode(t, 1, 0, 0)
	n.Custom, _ = FixedBlock(b)
	cause := errors.New("failed after stop")
	provider := testFragmenter(func(_ context.Context, _ Capability, q SplitRequest, y func(SplitAlternative) bool) (FitEnumeration, error) {
		a, err := SplitAt(q.Box, SplitCuts(q.Box)[2])
		if err != nil {
			t.Fatal(err)
		}
		if y(a) {
			t.Fatal("visitor did not stop")
		}
		return FitFailed, cause
	})
	f, err := NewStructuralFitterWithOptions(n, nil, StructuralFitOptions{Fragments: provider})
	if err != nil {
		t.Fatal(err)
	}
	status, err := f.Enumerate(t.Context(), FitRequest{Width: 20, Height: 70}, func(FitAlternative) bool { return false })
	if status != FitFailed || !errors.Is(err, cause) {
		t.Fatal(status, err)
	}
}

func TestSequenceCutsValidateAndRebase(t *testing.T) {
	unit := splitUnit(t, 6, 2)
	spec := FragmentSequenceSpec{
		Prefix: unit, Units: []Box{unit, unit, unit, unit},
		Tracks: []float32{2, 4}, Width: 8, InsetX: 1, SpacingY: 1,
	}
	for _, cuts := range [][]int{{0, 4}, {1, 1, 4}, {3, 2, 4}, {1, 5}, {1, 2}} {
		spec.Cuts = cuts
		if b, err := NewFragmentSequence(spec); b.Valid() || !errors.Is(err, ErrFitProtocol) {
			t.Fatalf("invalid cuts %v: valid=%t, err=%v", cuts, b.Valid(), err)
		}
	}

	spec.Cuts = []int{1, 3, 4}
	box, err := NewFragmentSequence(spec)
	if err != nil {
		t.Fatal(err)
	}
	spec.Cuts[0], spec.Tracks[0], spec.Units[0] = 4, 0, Box{}
	choices := splitChoices(t, box, 8, 7) // Prefix, one unit and three gaps.
	if len(choices) != 1 || choices[0].Progress() != 1 {
		t.Fatalf("expected one unit, got %v", splitHeights(choices))
	}
	rest := choices[0].Rest().Sequence()
	if !reflect.DeepEqual(rest.GroupSizes(), []int{2, 1}) || !reflect.DeepEqual(rest.Tracks(), []float32{2, 4}) {
		t.Fatalf("remainder groups %v, tracks %v", rest.GroupSizes(), rest.Tracks())
	}
	if got := splitHeights(splitChoices(t, choices[0].Rest(), 8, 10)); !reflect.DeepEqual(got, []float32{10}) {
		t.Fatalf("expected the next pair to stay together, got %v", got)
	}
}

func TestFragmenterMustOfferDistinctZeroHeightCuts(t *testing.T) {
	key, err := NewCapability("rows")
	if err != nil {
		t.Fatal(err)
	}
	unit := splitUnit(t, 10, 0)
	box, err := NewFragmentSequence(FragmentSequenceSpec{
		Capability: key, Width: 10, Prefix: unit, Units: []Box{unit, unit},
	})
	if err != nil {
		t.Fatal(err)
	}
	// The whole sequence and its first unit have equal dimensions. Reporting
	// only the complete alternative must fail the coverage check.
	onlyWhole := testFragmenter(func(_ context.Context, _ Capability, q SplitRequest, yield func(SplitAlternative) bool) (FitEnumeration, error) {
		a, err := SplitAt(q.Box, SplitCuts(q.Box)[0])
		if err != nil {
			return FitFailed, err
		}
		if !yield(a) {
			return FitStopped, nil
		}
		return FitExhausted, nil
	})
	req := SplitRequest{Box: box, Width: 10}
	status, err := executeSplits(t.Context(), req, onlyWhole, func(SplitAlternative) bool { return true })
	if status != FitFailed || !errors.Is(err, ErrFitProtocol) {
		t.Fatalf("omitted equal-height cut: status=%v, err=%v", status, err)
	}
	req.Complete = true
	status, err = executeSplits(t.Context(), req, onlyWhole, func(SplitAlternative) bool { return true })
	if status != FitExhausted || err != nil {
		t.Fatalf("complete request: status=%v, err=%v", status, err)
	}
}
