package layout

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestScopedIntrinsicUsesExactRemainingProgram(t *testing.T) {
	root, groups, material := fitTestTree(t)
	material[groups[0].Group.BoxID] = "abcdefghi"
	f, err := NewStructuralFitter(root, fitTestParagraphs(material))
	if err != nil {
		t.Fatal(err)
	}
	original := copyTestTree(root)
	calls := 0
	measurer := measureFunc(func(r InlineMeasureRequest) (IntrinsicWidths, error) {
		calls++
		if r.Checkpoint != nil {
			cp, ok := r.Checkpoint.(*fitTestPayload)
			if !ok || cp.End != r.From.Offset {
				t.Fatal("wrong checkpoint", r.From, cp)
			}
			cp.End = 99999
		}
		n := float32(len(material[r.Group.BoxID]) - int(r.From.Offset))
		return IntrinsicWidths{n, n}, nil
	})
	whole, err := f.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 20}, measurer)
	if err != nil || whole != (IntrinsicWidths{9, 9}) {
		t.Fatal(whole, err)
	}
	first := collectFits(t, f, FitRequest{Width: 2, Height: 2})[0]
	if fitText(first) != "abcd" {
		t.Fatal("fixture", fitText(first))
	}
	for range 2 {
		w, e := f.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 10, Continuation: first.Continuation()}, measurer)
		if e != nil || w != (IntrinsicWidths{5, 5}) {
			t.Fatal("suffix", w, e)
		}
	}
	child, err := first.Continuation().BlockChild(root.Children[0].BoxID)
	if err != nil {
		t.Fatal(err)
	}
	cf, err := NewStructuralFitterFrom(child, fitTestParagraphs(material), StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if w, e := cf.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 10, Continuation: child}, measurer); e != nil || w != (IntrinsicWidths{5, 5}) {
		t.Fatal(w, e)
	}
	tail := collectFits(t, f, FitRequest{Width: 20, Height: 20, Continuation: first.Continuation()})[0]
	if fitText(first)+fitText(tail) != "abcdefghidefgh" {
		t.Fatal("measurement mutated continuation", fitText(tail))
	}
	before := calls
	if w, e := f.MeasureIntrinsic(t.Context(), IntrinsicRequest{Continuation: tail.Continuation()}, measurer); e != nil || w != (IntrinsicWidths{}) || calls != before {
		t.Fatal("exhaustion", w, e)
	}
	if !reflect.DeepEqual(root, original) {
		t.Fatal("source tree changed")
	}
	foreign, _ := NewStructuralFitter(root, fitTestParagraphs(material))
	if w, e := foreign.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 20, Continuation: first.Continuation()}, measurer); !errors.Is(e, ErrInvalidFit) || w != (IntrinsicWidths{}) {
		t.Fatal("foreign continuation", w, e)
	}
}

func TestScopedIntrinsicFailureDoesNotPublishPartialMaximum(t *testing.T) {
	root, _, material := fitTestTree(t)
	f, err := NewStructuralFitter(root, fitTestParagraphs(material))
	if err != nil {
		t.Fatal(err)
	}
	boom := errors.New("late measure failure")
	calls := 0
	bad := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) {
		calls++
		if calls == 2 {
			return IntrinsicWidths{}, boom
		}
		return IntrinsicWidths{10, 20}, nil
	})
	if w, e := f.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 100}, bad); !errors.Is(e, boom) || w != (IntrinsicWidths{}) {
		t.Fatal(w, e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	canceled := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { cancel(); return IntrinsicWidths{10, 20}, nil })
	if w, e := f.MeasureIntrinsic(ctx, IntrinsicRequest{Width: 100}, canceled); !errors.Is(e, context.Canceled) || w != (IntrinsicWidths{}) {
		t.Fatal(w, e)
	}
	invalid := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{20, 10}, nil })
	if w, e := f.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 100}, invalid); e == nil || w != (IntrinsicWidths{}) {
		t.Fatal(w, e)
	}
	for _, width := range []float32{-1, float32(math.NaN()), float32(math.Inf(1))} {
		if w, e := f.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: width}, bad); !errors.Is(e, ErrInvalidFit) || w != (IntrinsicWidths{}) {
			t.Fatal(w, e)
		}
	}
}
