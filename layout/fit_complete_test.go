package layout

import (
	"context"
	"errors"
	"math"
	"testing"
)

func TestStructuralCompletionConservesEveryCut(t *testing.T) {
	root, _, material := fitTestTree(t)
	backend := fitTestParagraphs(material)
	f, err := NewStructuralFitter(root, fitTestService(func(ctx context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		if r.Complete && r.Height != 0 {
			t.Fatal("completion uses a height ceiling")
		}
		return backend(ctx, r, yield)
	}))
	if err != nil {
		t.Fatal(err)
	}
	cuts := collectFits(t, f, FitRequest{Width: 2, Height: 2, IncludeEmpty: true})
	for _, cut := range cuts {
		completed := collectFits(t, f, FitRequest{Width: 1, Complete: true, Continuation: cut.Continuation()})
		if len(completed) != 1 || !completed[0].Complete() || fitText(cut)+fitText(completed[0]) != "abcdefgh" {
			t.Fatal("completion lost or repeated material", fitText(cut), completed)
		}
	}
	whole := collectFits(t, f, FitRequest{Width: 1, Complete: true})
	if len(whole) != 1 || fitText(whole[0]) != "abcdefgh" {
		t.Fatal("completion published partial alternatives")
	}
}

func TestStructuralCompletionValidation(t *testing.T) {
	root, _, material := fitTestTree(t)
	calls := 0
	backend := fitTestParagraphs(material)
	f, err := NewStructuralFitter(root, fitTestService(func(ctx context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		calls++
		return backend(ctx, r, yield)
	}))
	if err != nil {
		t.Fatal(err)
	}
	stop, err := f.Boundary(root.BoxID, BoundaryAfter)
	if err != nil {
		t.Fatal("root boundary")
	}
	for _, req := range []FitRequest{
		{Width: 2, Complete: true, Height: 1},
		{Width: 2, Complete: true, IncludeEmpty: true},
		{Width: 2, Complete: true, DeferVerticalBounds: true},
		{Width: 2, Complete: true, Stop: stop},
	} {
		status, err := f.Enumerate(t.Context(), req, func(FitAlternative) bool { t.Fatal("invalid request published"); return true })
		if status != FitFailed || !errors.Is(err, ErrInvalidFit) || calls != 0 {
			t.Fatal(status, err, calls)
		}
	}
	for _, scenario := range []string{"no complete choice", "invalid geometry"} {
		t.Run(scenario, func(t *testing.T) {
			f, err := NewStructuralFitter(root, fitTestService(func(ctx context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
				return backend(ctx, r, func(a ParagraphAlternative) bool {
					if scenario == "no complete choice" && a.Complete {
						return true
					}
					if scenario == "invalid geometry" {
						a.Extent.H = float32(math.Inf(1))
					}
					return yield(a)
				})
			}))
			if err != nil {
				t.Fatal(err)
			}
			status, err := f.Enumerate(t.Context(), FitRequest{Width: 1, Complete: true}, func(FitAlternative) bool { t.Fatal("invalid completion published"); return true })
			if status != FitFailed || !errors.Is(err, ErrFitProtocol) {
				t.Fatal(status, err)
			}
		})
	}
}
