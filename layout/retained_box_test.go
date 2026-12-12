package layout

import (
	"errors"
	"math"
	"slices"
	"testing"
)

func TestRetainedBoxPublicBoundary(t *testing.T) {
	scope := NewBoxSourceScope()
	ref := scope.Ref(7)
	if !scope.Valid() || !ref.Valid() || ref.ID() != 7 || ref.Scope() != scope || ref == NewBoxSourceScope().Ref(7) {
		t.Fatal("source qualification lost")
	}
	input := BoxAttachment{
		Allocations: []RetainedAllocation{{Source: ref, Bounds: Rect{X: -5, Y: 7, W: 20, H: 10}}},
		Paragraphs:  []RetainedParagraph{{Owner: ref, Extent: InlineExtent{8, 8}, TextBounds: Rect{X: -2, W: 20, H: 8}, OwnerWidth: 8, AllowTextOverflow: true}},
		Payload:     &compositionPayload{labels: []string{"kept"}},
	}
	b, err := NewRetainedBox(CompositionSpec{Width: 8, Height: 8}, input)
	if err != nil {
		t.Fatal(err)
	}
	info, _ := b.Info()
	if info.AllocationBounds != (Rect{X: -5, W: 20, H: 17}) || info.ContentBounds != (Rect{X: -5, W: 23, H: 17}) {
		t.Fatalf("bounds %+v", info)
	}
	input.Allocations[0].Bounds.W = 100
	input.Paragraphs[0].OwnerWidth = 100
	input.Payload.(*compositionPayload).labels[0] = "input changed"
	a, err := b.Attachment()
	if err != nil || a.Allocations[0].Bounds.W != 20 || a.Paragraphs[0].OwnerWidth != 8 || a.Payload.(*compositionPayload).labels[0] != "kept" {
		t.Fatalf("admission ownership: %+v, %v", a, err)
	}
	a.Allocations[0].Bounds.W = 200
	a.Payload.(*compositionPayload).labels[0] = "inspection changed"
	again, err := b.Attachment()
	if err != nil || again.Allocations[0].Bounds.W != 20 || again.Payload.(*compositionPayload).labels[0] != "kept" {
		t.Fatal("inspection leaked mutable storage")
	}
	for _, a := range []BoxAttachment{
		{Allocations: []RetainedAllocation{{Bounds: Rect{W: 1}}}},
		{Allocations: []RetainedAllocation{{Source: ref, X: math.Inf(1)}}},
		{Paragraphs: []RetainedParagraph{{Owner: ref, Extent: InlineExtent{1, 1}, TextBounds: Rect{H: 2}}}},
		{Payload: compositionNilPayload{}},
	} {
		bad, err := NewRetainedBox(CompositionSpec{}, a)
		requireBoxError(t, bad, err, nil)
	}
	if _, err := (Box{}).Attachment(); !errors.Is(err, ErrInvalidBox) {
		t.Fatal("invalid attachment inspection", err)
	}
}

func TestRetainedBoxWideNativeOrigins(t *testing.T) {
	// Retain the exact accumulated parent origin until final outward publication.
	// Rounding it first would move the right edge down to 1 instead of above it.
	b, err := NewRetainedBox(CompositionSpec{}, BoxAttachment{Allocations: []RetainedAllocation{{
		Source: NewBoxSourceScope().Ref(7), Bounds: Rect{W: 0x1p-25}, X: 1 + 0x1p-25,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	info, _ := b.Info()
	if info.AllocationBounds.W != 1+0x1p-23 {
		t.Fatalf("native origin narrowed too early: %+v", info)
	}
	attachment, _ := b.Attachment()
	if attachment.Allocations[0].X != 1+0x1p-25 {
		t.Fatal("native fact lost wide origin")
	}
}

func TestWalkBoxPublicOccurrences(t *testing.T) {
	leaf := mustCompose(t, CompositionSpec{Width: 1})
	group := mustCompose(t, CompositionSpec{Children: []Placement{{Box: leaf, X: -2, Y: 3}}})
	root := mustCompose(t, CompositionSpec{Children: []Placement{{Box: group, X: 4}, {Box: group, X: 10}}})
	var visits []BoxVisit
	if err := WalkBox(root, func(v BoxVisit) error { visits = append(visits, v); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(visits) != 5 || visits[2].X != 2 || visits[4].X != 8 || visits[2].Y != 3 || visits[4].Y != 3 ||
		!slices.Equal(visits[2].Occurrence.Path(), []int{0, 0}) || !slices.Equal(visits[4].Occurrence.Path(), []int{1, 0}) ||
		visits[2].Occurrence.Equal(visits[4].Occurrence) || !visits[0].Occurrence.Valid() {
		t.Fatalf("visits: %+v", visits)
	}
	visits[2].Occurrence.Path()[0] = 99
	if !slices.Equal(visits[2].Occurrence.Path(), []int{0, 0}) {
		t.Fatal("occurrence path leaked mutable storage")
	}
	sentinel, calls := errors.New("stop traversal"), 0
	err := WalkBox(root, func(BoxVisit) error { calls++; return sentinel })
	if !errors.Is(err, sentinel) || calls != 1 {
		t.Fatal("callback error changed or traversal continued", err, calls)
	}
	if err := WalkBox(root, nil); !errors.Is(err, ErrInvalidBox) {
		t.Fatal("nil callback", err)
	}
}
