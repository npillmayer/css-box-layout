package layout

import (
	"math"
	"slices"
	"strconv"
	"testing"
)

type packingGroupFixture struct {
	Height   float32
	Children []packingGroupFixture
}

var boxPackers = []struct {
	name string
	pack func(...Box) (Box, error)
}{
	{"HBox", HBox},
	{"VBox", VBox},
}

func mustEmptyBox(t *testing.T, width, height float32) Box {
	t.Helper()
	b, err := EmptyBox(width, height)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSpacerConstruction(t *testing.T) {
	for _, constructor := range []struct {
		name string
		make func(float32) (Box, error)
		size func(float32) (float32, float32)
	}{
		{"HSpace", HSpace, func(n float32) (float32, float32) { return n, 0 }},
		{"VSpace", VSpace, func(n float32) (float32, float32) { return 0, n }},
	} {
		t.Run(constructor.name, func(t *testing.T) {
			for _, n := range []float32{0, 12, 0.1, math.SmallestNonzeroFloat32, math.MaxFloat32} {
				b, err := constructor.make(n)
				w, h := constructor.size(n)
				info, ok := b.Info()
				want := BoxInfo{Width: w, Height: h, AllocationBounds: Rect{W: w, H: h}, ContentBounds: Rect{W: w, H: h}}
				if err != nil || !ok || info != want || b.Children() != nil {
					t.Fatalf("spacer(%g) = %+v, %v; want %+v", n, info, err, want)
				}
				facts, err := b.retainedCopy()
				if err != nil || len(facts.allocations) != 0 || len(facts.paragraphs) != 0 || facts.output != nil {
					t.Fatalf("ordinary spacer retained native content: %+v, %v", facts, err)
				}
			}
			for _, n := range []float32{-1, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
				b, err := constructor.make(n)
				requireBoxError(t, b, err, nil)
			}
		})
	}
	for _, f := range readCompositionFixtures(t).Rejections {
		if f.Operation != "empty" {
			continue
		}
		t.Run(f.ID, func(t *testing.T) {
			size := f.Input["size"].([]any)
			b, err := EmptyBox(fixtureNumber(t, size[0]), fixtureNumber(t, size[1]))
			requireBoxError(t, b, err, nil)
		})
	}
}

func TestPackingFixtures(t *testing.T) {
	for _, f := range readCompositionFixtures(t).Packing {
		t.Run(f.ID, func(t *testing.T) {
			var boxes []Box
			for _, size := range f.Children {
				boxes = append(boxes, mustEmptyBox(t, size[0], size[1]))
			}
			pack := HBox
			if f.Axis == "v" {
				pack = VBox
			} else if f.Axis != "h" {
				t.Fatalf("unknown axis %q", f.Axis)
			}
			b, err := pack(boxes...)
			info, ok := b.Info()
			want := Rect{W: f.Size[0], H: f.Size[1]}
			if err != nil || !ok || info.Width != f.Size[0] || info.Height != f.Size[1] ||
				info.AllocationBounds != want || info.ContentBounds != want || info.Baseline != (OptionalBaseline{}) {
				t.Fatalf("packing = %+v, %v; want allocation/bounds %+v", info, err, want)
			}
			children := b.Children()
			if len(children) != len(f.Origins) || (len(boxes) == 0 && children != nil) {
				t.Fatalf("children = %v, want origins %v", children, f.Origins)
			}
			for i, p := range children {
				if p.Box != boxes[i] || p.X != f.Origins[i][0] || p.Y != f.Origins[i][1] {
					t.Fatalf("child %d = %+v, want original child at %v", i, p, f.Origins[i])
				}
			}
		})
	}
}

func TestPackingGroupingFixtures(t *testing.T) {
	for _, f := range readCompositionFixtures(t).Grouping {
		t.Run(f.ID, func(t *testing.T) {
			var build func(packingGroupFixture) Box
			build = func(node packingGroupFixture) Box {
				if node.Children == nil {
					return mustEmptyBox(t, 10, node.Height)
				}
				var children []Box
				for _, child := range node.Children {
					children = append(children, build(child))
				}
				b, err := VBox(children...)
				if err != nil {
					t.Fatal(err)
				}
				placements := b.Children()
				if len(placements) != len(children) {
					t.Fatalf("group flattened: %d children, want %d", len(placements), len(children))
				}
				for i, p := range placements {
					if p.Box != children[i] {
						t.Fatal("packing replaced a child group")
					}
				}
				return b
			}
			b := build(packingGroupFixture{Children: f.Children})
			info, _ := b.Info()
			var heights []float32
			for _, p := range b.Children() {
				childInfo, _ := p.Box.Info()
				heights = append(heights, childInfo.Height)
			}
			if info.Width != f.Size[0] || info.Height != f.Size[1] || !slices.Equal(heights, f.ImmediateHeights) {
				t.Fatalf("group = %+v, immediate heights %v; want %v, %v", info, heights, f.Size, f.ImmediateHeights)
			}
			// The fixture's future prefix heights are BOX-EXT-07 obligations.
		})
	}
}

func TestPackingNumericPublication(t *testing.T) {
	for _, packer := range boxPackers {
		t.Run(packer.name, func(t *testing.T) {
			for _, c := range []struct {
				name    string
				sizes   []float32
				origins []float32
				end     float32
			}{
				{"fractional", []float32{0.1, 0.2}, []float32{0, 0.1}, 0.30000001192092896},
				{"small-advances", []float32{1, 0x1p-24, 0x1p-24}, []float32{0, 1, 1 + 0x1p-23}, 1 + 0x1p-22},
				{"subnormal", []float32{0x1p-149, 0x1p-149}, []float32{0, 0x1p-149}, 0x1p-148},
				{"wide-sum-loses-small-child", []float32{1, 0x1p-149}, []float32{0, 1}, 1 + 0x1p-23},
				{"wide-sum-loses-small-cursor", []float32{0x1p-149, 1}, []float32{0, 0x1p-149}, 1 + 0x1p-23},
				{"zero-does-not-advance", []float32{0, 1, 0, 0}, []float32{0, 0, 1, 1}, 1},
				{"max-with-zero", []float32{math.MaxFloat32, 0}, []float32{0, math.MaxFloat32}, math.MaxFloat32},
			} {
				t.Run(c.name, func(t *testing.T) {
					var boxes []Box
					for _, size := range c.sizes {
						// Square allocations exercise the same publication on both axes.
						boxes = append(boxes, mustEmptyBox(t, size, size))
					}
					b, err := packer.pack(boxes...)
					if err != nil {
						t.Fatal(err)
					}
					info, _ := b.Info()
					main := info.Width
					if packer.name == "VBox" {
						main = info.Height
					}
					if main != c.end {
						t.Fatalf("extent bits=%08x, want %08x", math.Float32bits(main), math.Float32bits(c.end))
					}
					for i, p := range b.Children() {
						main, cross := p.X, p.Y
						if packer.name == "VBox" {
							main, cross = p.Y, p.X
						}
						if main != c.origins[i] || cross != 0 {
							t.Fatalf("origin %d = %+v, want advance %g", i, p, c.origins[i])
						}
					}
				})
			}
			// Nested packing uses the child's published allocation. Flattening
			// would produce 1+2^-22 instead of the smaller grouped result here.
			a, small := mustEmptyBox(t, 1, 1), mustEmptyBox(t, 0x1p-24, 0x1p-24)
			inner, err := packer.pack(small, small)
			if err != nil {
				t.Fatal(err)
			}
			outer, err := packer.pack(a, inner)
			if err != nil {
				t.Fatal(err)
			}
			info, _ := outer.Info()
			main := info.Width
			if packer.name == "VBox" {
				main = info.Height
			}
			if main != 1+0x1p-23 || len(outer.Children()) != 2 || outer.Children()[1].Box != inner {
				t.Fatalf("nested fractional group lost: %+v", info)
			}
		})
	}
}

func TestPackingFailuresPreserveInputs(t *testing.T) {
	for _, packer := range boxPackers {
		t.Run(packer.name, func(t *testing.T) {
			a := mustEmptyBox(t, 20, 10)
			earlier, err := packer.pack(a)
			if err != nil {
				t.Fatal(err)
			}
			before, _ := earlier.Info()
			inputs := []Box{a, {}, a}
			b, err := packer.pack(inputs...)
			index := 1
			requireBoxError(t, b, err, &index)
			if inputs[0] != a || inputs[1].Valid() || inputs[2] != a {
				t.Fatal("failed packing changed input")
			}
			for _, f := range readCompositionFixtures(t).Rejections {
				if f.Operation != "hbox" {
					continue
				}
				t.Run(f.ID, func(t *testing.T) {
					var boxes []Box
					for _, bits := range f.Input["width_bits"].([]any) {
						n, err := strconv.ParseUint(bits.(string), 16, 32)
						if err != nil {
							t.Fatal(err)
						}
						size := math.Float32frombits(uint32(n))
						boxes = append(boxes, mustEmptyBox(t, size, size))
					}
					b, err := packer.pack(boxes...)
					requireBoxError(t, b, err, nil)
				})
			}
			maxBox, tiny := mustEmptyBox(t, math.MaxFloat32, math.MaxFloat32), mustEmptyBox(t, 0x1p-149, 0x1p-149)
			for _, boxes := range [][]Box{{maxBox, tiny}, {tiny, maxBox}} {
				b, err := packer.pack(boxes...)
				requireBoxError(t, b, err, nil)
			}
			// The packed allocation itself is representable, but translating
			// an overflowing zero-allocation child's descendants is not.
			overflow := mustCompose(t, CompositionSpec{Children: []Placement{{Box: maxBox}}})
			b, err = packer.pack(maxBox, overflow)
			requireBoxError(t, b, err, nil)
			if after, _ := earlier.Info(); after != before || earlier.Children()[0].Box != a {
				t.Fatal("failure changed earlier assembly")
			}
		})
	}
}

func TestPackingOwnershipAndOverflow(t *testing.T) {
	ref := boxSourceRef{scope: &boxSourceScope{}, local: 7}
	a, err := composeBox(CompositionSpec{Width: 8, Height: 8, Baseline: OptionalBaseline{true, 3}}, boxRetained{
		allocations: []boxAllocation{{source: ref, bounds: Rect{X: -5, Y: 7, W: 20, H: 10}}},
		paragraphs:  []boxParagraph{{owner: ref, extent: InlineExtent{8, 8}, textBounds: Rect{X: -2, W: 20, H: 8}, ownerWidth: 8, allowTextOverflow: true}},
		output:      &compositionPayload{labels: []string{"kept"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	before, _ := a.Info()
	for _, packer := range boxPackers {
		t.Run(packer.name, func(t *testing.T) {
			zero, tail := mustEmptyBox(t, 0, 0), mustEmptyBox(t, 5, 2)
			inputs := []Box{a, zero, tail}
			b, err := packer.pack(inputs...)
			if err != nil {
				t.Fatal(err)
			}
			inputs[0] = Box{}
			b.Children()[0] = Placement{}
			info, _ := b.Info()
			w, h, x, y := float32(13), float32(8), float32(8), float32(0)
			if packer.name == "VBox" {
				w, h, x, y = 8, 10, 0, 8
			}
			children := b.Children()
			if info.Width != w || info.Height != h || info.Baseline != (OptionalBaseline{}) ||
				info.AllocationBounds != (Rect{X: -5, W: 20, H: 17}) || info.ContentBounds != (Rect{X: -5, W: 23, H: 17}) ||
				len(children) != 3 || children[0].Box != a || children[1].Box != zero || children[2] != (Placement{Box: tail, X: x, Y: y}) {
				t.Fatalf("allocation, overflow, order or ownership changed: %+v, %+v", info, children)
			}
			facts, err := children[0].Box.retainedCopy()
			if err != nil || facts.output.(*compositionPayload).labels[0] != "kept" || facts.paragraphs[0].owner != ref ||
				facts.paragraphs[0].ownerWidth != 8 || !facts.paragraphs[0].allowTextOverflow {
				t.Fatalf("packing lost retained child facts: %+v, %v", facts, err)
			}
			if after, _ := children[0].Box.Info(); after != before {
				t.Fatal("child baseline or bounds changed")
			}
		})
	}
}

func TestPackingRetainedNativeSpacing(t *testing.T) {
	// Retain already published fixture geometry. Real native adaptation and
	// rendering are BOX-EXT-03 work; packing must not recalculate these margins.
	native := make(map[string]Box)
	for _, f := range readCompositionFixtures(t).NativeEnvelopes {
		if f.ID != "native-a" && f.ID != "native-b" {
			continue
		}
		b, err := composeBox(CompositionSpec{Width: f.Extent[0], Height: f.Extent[1]}, boxRetained{
			allocations: []boxAllocation{{source: boxSourceRef{scope: &boxSourceScope{}, local: 7},
				bounds: Rect{f.Frame[0], f.Frame[1], f.Frame[2], f.Frame[3]}}},
			output: &compositionPayload{labels: []string{f.ID}},
		})
		if err != nil {
			t.Fatal(err)
		}
		native[f.ID] = b
	}
	space, err := HSpace(12)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name    string
		pack    func(...Box) (Box, error)
		boxes   []Box
		size    [2]float32
		origins [][2]float64
	}{
		{"horizontal", HBox, []Box{native["native-a"], space, native["native-b"]}, [2]float32{80, 27}, [][2]float64{{3, 5}, {44, 4}}},
		{"vertical", VBox, []Box{native["native-a"], native["native-b"]}, [2]float32{38, 53}, [][2]float64{{3, 5}, {2, 30}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			b, err := c.pack(c.boxes...)
			if err != nil {
				t.Fatal(err)
			}
			info, _ := b.Info()
			var origins [][2]float64
			var labels []string
			if err := walkBox(b, func(part Box, x, y float64, _ []int) error {
				facts, err := part.retainedCopy()
				for _, a := range facts.allocations {
					origins = append(origins, [2]float64{x + float64(a.bounds.X), y + float64(a.bounds.Y)})
				}
				if facts.output != nil {
					labels = append(labels, facts.output.(*compositionPayload).labels...)
				}
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if info.Width != c.size[0] || info.Height != c.size[1] || !slices.Equal(origins, c.origins) ||
				!slices.Equal(labels, []string{"native-a", "native-b"}) {
				t.Fatalf("native packing = %+v, frame origins %v, payload order %v", info, origins, labels)
			}
		})
	}
}
