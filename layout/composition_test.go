package layout

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"testing"
)

// Read the independently frozen expectations, rather than regenerate them with
// the construction code or its arithmetic helpers.
type compositionFixture struct {
	ID       string
	Size     [2]float32
	At       [2]float32
	Tag      string
	Children []compositionFixture
	Bounds   [4]float32
	Leaves   [][]any
}

type compositionFixtures struct {
	Packing []struct {
		ID, Axis string
		Children [][2]float32
		Size     [2]float32
		Origins  [][2]float32
	}
	Grouping []struct {
		ID               string
		Children         []packingGroupFixture
		Size             [2]float32
		ImmediateHeights []float32 `json:"immediate_heights"`
	}
	Composition []compositionFixture
	Baselines   []struct {
		ID         string
		Height     float32
		Present    bool
		Y          any
		Valid      bool
		PublishedY float32 `json:"published_y"`
	}
	Rejections []struct {
		ID, Operation, Cause string
		Input                map[string]any
		Child                *int
	}
	NativeEnvelopes []struct {
		ID     string
		Frame  [4]float32
		Extent [2]float32
		Bounds [4]float32
	} `json:"native_envelopes"`
}

func readCompositionFixtures(t *testing.T) compositionFixtures {
	t.Helper()
	data, err := os.ReadFile("testdata/extension/box-ext-00.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures compositionFixtures
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	return fixtures
}

func fixtureNumber(t *testing.T, value any) float32 {
	t.Helper()
	switch n := value.(type) {
	case float64:
		return float32(n)
	case string:
		v, err := strconv.ParseFloat(n, 32)
		if err != nil {
			t.Fatal(err)
		}
		return float32(v)
	default:
		t.Fatalf("unexpected fixture number: %v", value)
		return 0
	}
}

func mustCompose(t *testing.T, spec CompositionSpec) Box {
	t.Helper()
	b, err := Compose(spec)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func requireBoxError(t *testing.T, b Box, err error, child *int) {
	t.Helper()
	if b.Valid() || !errors.Is(err, ErrInvalidBox) {
		t.Fatalf("construction returned valid=%v, error=%v", b.Valid(), err)
	}
	var detail *BoxError
	if !errors.As(err, &detail) || detail.HasChild != (child != nil) ||
		(child != nil && detail.Child != *child) {
		t.Fatalf("wrong error location: %#v (wanted %v)", detail, child)
	}
}

func TestComposeFixtures(t *testing.T) {
	for _, fixture := range readCompositionFixtures(t).Composition {
		t.Run(fixture.ID, func(t *testing.T) {
			var build func(compositionFixture) Box
			build = func(f compositionFixture) Box {
				var children []Placement
				for _, c := range f.Children {
					children = append(children, Placement{Box: build(c), X: c.At[0], Y: c.At[1]})
				}
				var retained boxRetained
				if f.Tag != "" {
					retained.output = &compositionPayload{labels: []string{f.Tag}}
				}
				b, err := composeBox(CompositionSpec{Width: f.Size[0], Height: f.Size[1], Children: children}, retained)
				if err != nil {
					t.Fatal(err)
				}
				return b
			}
			b := build(fixture)
			info, ok := b.Info()
			want := Rect{fixture.Bounds[0], fixture.Bounds[1], fixture.Bounds[2], fixture.Bounds[3]}
			if !ok || info.Width != fixture.Size[0] || info.Height != fixture.Size[1] ||
				info.AllocationBounds != want || info.ContentBounds != want || info.Baseline.Present {
				t.Fatalf("info = %+v, wanted allocation %v and bounds %+v", info, fixture.Size, want)
			}
			var leaves [][]any
			if err := walkBox(b, func(part Box, x, y float64, _ []int) error {
				r, err := part.retainedCopy()
				if err == nil && r.output != nil {
					leaves = append(leaves, []any{r.output.(*compositionPayload).labels[0], x, y})
				}
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(leaves, fixture.Leaves) {
				t.Fatalf("payload order/origins = %v, want %v", leaves, fixture.Leaves)
			}
		})
	}
}

func TestComposeBaselineFixtures(t *testing.T) {
	for _, f := range readCompositionFixtures(t).Baselines {
		t.Run(f.ID, func(t *testing.T) {
			b, err := Compose(CompositionSpec{Height: f.Height, Baseline: OptionalBaseline{f.Present, fixtureNumber(t, f.Y)}})
			if !f.Valid {
				requireBoxError(t, b, err, nil)
				return
			}
			info, ok := b.Info()
			if err != nil || !ok || info.Baseline != (OptionalBaseline{f.Present, f.PublishedY}) {
				t.Fatalf("baseline = %+v, valid=%v, error=%v", info.Baseline, ok, err)
			}
		})
	}
}

func TestComposeRejectionFixtures(t *testing.T) {
	leaf := mustCompose(t, CompositionSpec{Width: 1, Height: 1})
	count := 0
	for _, f := range readCompositionFixtures(t).Rejections {
		if f.Operation == "hbox" { // The two packer rejections belong to BOX-EXT-02.
			continue
		}
		count++
		t.Run(f.ID, func(t *testing.T) {
			spec := CompositionSpec{}
			if size, ok := f.Input["size"].([]any); ok {
				// Childless Compose and EmptyBox share the same dimension contract.
				spec.Width, spec.Height = fixtureNumber(t, size[0]), fixtureNumber(t, size[1])
			}
			if at, ok := f.Input["at"].([]any); ok {
				spec.Children = []Placement{{Box: leaf, X: fixtureNumber(t, at[0]), Y: fixtureNumber(t, at[1])}}
			}
			if valid, ok := f.Input["child_valid"].(bool); ok && !valid {
				spec.Children = []Placement{{}}
			}
			if present, ok := f.Input["present"].(bool); ok {
				spec.Height = fixtureNumber(t, f.Input["height"])
				spec.Baseline = OptionalBaseline{present, fixtureNumber(t, f.Input["y"])}
			}
			if bits, ok := f.Input["x_bits"].(string); ok {
				x, err := strconv.ParseUint(bits, 16, 32)
				if err != nil {
					t.Fatal(err)
				}
				w, err := strconv.ParseUint(f.Input["width_bits"].(string), 16, 32)
				if err != nil {
					t.Fatal(err)
				}
				child := mustCompose(t, CompositionSpec{Width: math.Float32frombits(uint32(w))})
				spec.Children = []Placement{{Box: child, X: math.Float32frombits(uint32(x))}}
			}
			if f.Cause != "ErrInvalidBox" {
				t.Fatalf("unsupported fixture cause %q", f.Cause)
			}
			b, err := Compose(spec)
			requireBoxError(t, b, err, f.Child)
		})
	}
	if count != 11 {
		t.Fatalf("executed %d rejection fixtures, want 11", count)
	}
}

func TestComposeZeroAndCopiedInspection(t *testing.T) {
	var invalid Box
	if info, ok := invalid.Info(); ok || info != (BoxInfo{}) || invalid.Children() != nil {
		t.Fatal("zero Go value must be invalid and have empty inspection")
	}
	empty := mustCompose(t, CompositionSpec{Children: []Placement{}})
	if info, ok := empty.Info(); !ok || info != (BoxInfo{}) || empty.Children() != nil {
		t.Fatal("constructed zero allocation must be valid and childless")
	}
	a := mustCompose(t, CompositionSpec{Width: 12})
	b := mustCompose(t, CompositionSpec{Height: 8})
	placements := []Placement{{Box: a, X: -4}, {Box: b, Y: 7}}
	spec := CompositionSpec{Width: 8, Height: 2, Baseline: OptionalBaseline{true, 2}, Children: placements}
	box := mustCompose(t, spec)
	wantInfo, _ := box.Info()
	wantChildren := box.Children()
	alternative := mustCompose(t, CompositionSpec{Children: []Placement{{Box: box, X: 5}}})
	wantAlternative, _ := alternative.Info()
	placements[0], placements[1] = placements[1], Placement{}
	spec.Width, spec.Baseline.Y = 200, 1
	copyInfo, _ := box.Info()
	copyInfo.Width, copyInfo.Baseline.Y, copyInfo.ContentBounds.W = 100, 0, 100
	copyChildren := box.Children()
	copyChildren[0] = Placement{}
	gotInfo, _ := box.Info()
	gotAlternative, _ := alternative.Info()
	if gotInfo != wantInfo || gotAlternative != wantAlternative || !slices.Equal(box.Children(), wantChildren) {
		t.Fatal("input or inspection mutation changed an immutable Box")
	}
	if gotInfo.AllocationBounds != (Rect{X: -4, W: 12, H: 15}) || len(alternative.Children()) != 1 ||
		len(alternative.Children()[0].Box.Children()) != 2 {
		t.Fatalf("zero-axis allocation or nested group lost: %+v", gotInfo)
	}
	if gotAlternative.Baseline.Present {
		t.Fatal("composition inferred a child baseline")
	}
}

func TestComposeNumericPublication(t *testing.T) {
	// The middle aggregate rounds 1+2^-25 to 1+2^-23. Translating that
	// cached bound by 0.5+2^-24 would overstate the final width by one ULP.
	leaf := mustCompose(t, CompositionSpec{Width: 0x1p-25})
	middle := mustCompose(t, CompositionSpec{Children: []Placement{{Box: leaf, X: 1}}})
	outer := mustCompose(t, CompositionSpec{Children: []Placement{{Box: middle, X: 0.5 + 0x1p-24}}})
	info, _ := outer.Info()
	if got := math.Float32bits(info.AllocationBounds.W); got != 0x3fc00001 || info.ContentBounds != info.AllocationBounds {
		t.Fatalf("bounds must use original descendant facts, width bits=%08x, info=%+v", got, info)
	}
	// Keep wide intermediate translations; float32 addition would lose the 1.
	inner := mustCompose(t, CompositionSpec{Children: []Placement{{Box: leaf, X: -0x1p24}}})
	middle = mustCompose(t, CompositionSpec{Children: []Placement{{Box: inner, X: 1}}})
	outer = mustCompose(t, CompositionSpec{Children: []Placement{{Box: middle, X: 0x1p24}}})
	if err := walkBox(outer, func(part Box, x, y float64, path []int) error {
		if part == leaf && (x != 1 || len(path) != 3) {
			t.Errorf("lost nested translation: x=%v, path=%v", x, path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	zero := mustCompose(t, CompositionSpec{})
	maxBox := mustCompose(t, CompositionSpec{Width: math.MaxFloat32})
	for _, spec := range []CompositionSpec{
		{Children: []Placement{{Box: zero, X: -math.MaxFloat32}, {Box: zero, X: math.MaxFloat32}}},
		// Nearest publication stays finite; conservative outward publication cannot.
		{Children: []Placement{{Box: maxBox, X: 0x1p102}}},
		{Height: 10, Baseline: OptionalBaseline{true, float32(math.NaN())}},
		{Height: 10, Baseline: OptionalBaseline{true, math.Nextafter32(10, 11)}},
	} {
		b, err := Compose(spec)
		requireBoxError(t, b, err, nil)
	}
	for _, ignored := range []float32{float32(math.Inf(1)), float32(math.Inf(-1))} {
		b := mustCompose(t, CompositionSpec{Baseline: OptionalBaseline{Y: ignored}})
		if info, _ := b.Info(); info.Baseline != (OptionalBaseline{}) {
			t.Fatal("absent baseline was not canonicalized")
		}
	}
	bad := CompositionSpec{Children: []Placement{{Box: leaf}, {Box: Box{}}}}
	b, err := Compose(bad)
	index := 1
	requireBoxError(t, b, err, &index)
	if !bad.Children[0].Box.Valid() || bad.Children[1].Box.Valid() {
		t.Fatal("failure mutated input children")
	}
}

func TestComposeConcurrentReuse(t *testing.T) {
	leaf, err := composeBox(CompositionSpec{Width: 3, Height: 5}, boxRetained{output: &compositionPayload{labels: []string{"kept"}}})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				box, err := Compose(CompositionSpec{Children: []Placement{{Box: leaf, X: float32(j)}}})
				if err != nil {
					t.Error(err)
					return
				}
				box.Children()[0] = Placement{}
				r, err := leaf.retainedCopy()
				if err != nil {
					t.Error(err)
					return
				}
				r.output.(*compositionPayload).labels[0] = "mutated snapshot"
				if info, ok := leaf.Info(); !ok || info.Width != 3 || len(box.Children()) != 1 {
					t.Error("concurrent reuse changed original")
				}
			}
		}()
	}
	wg.Wait()
	r, err := leaf.retainedCopy()
	if err != nil || r.output.(*compositionPayload).labels[0] != "kept" {
		t.Fatalf("retained output changed: %+v, %v", r, err)
	}
}
