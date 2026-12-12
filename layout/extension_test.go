package layout

import (
	"context"
	"errors"
	"testing"
)

func TestExtensionCapabilityAndFixedIntrinsic(t *testing.T) {
	a, err := NewCapability("columns")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewCapability("columns")
	if a == b || !a.Valid() || a.Name() != "columns" || (Capability{}).Valid() {
		t.Fatal("capability identity")
	}
	if _, err := NewCapability(" "); !errors.Is(err, ErrInvalidCapability) {
		t.Fatal(err)
	}
	child, _ := EmptyBox(50, 10)
	box, err := Compose(CompositionSpec{Width: 20, Height: 10, Children: []Placement{{Box: child, X: -5}}})
	if err != nil {
		t.Fatal(err)
	}
	w, err := FixedBoxIntrinsic(box)
	if err != nil || w != (IntrinsicWidths{MinContent: 20, MaxContent: 20}) {
		t.Fatal(w, err)
	}
	i, _ := box.Info()
	if i.AllocationBounds.W <= 20 {
		t.Fatal("overflow lost", i)
	}
	if _, err := FixedBoxIntrinsic(Box{}); !errors.Is(err, ErrInvalidBox) {
		t.Fatal(err)
	}
}

func TestSharedWorkBudget(t *testing.T) {
	ctx := WithWorkLimit(t.Context(), 2)
	if err := ChargeWork(ctx); err != nil {
		t.Fatal(err)
	}
	inner := WithWorkLimit(ctx, 100)
	if err := ChargeWork(inner); err != nil {
		t.Fatal(err)
	}
	if err := ChargeWork(inner); !errors.Is(err, ErrWorkLimit) {
		t.Fatal("inner reset outer budget", err)
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if err := ChargeWork(WithWorkLimit(canceled, 0)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
