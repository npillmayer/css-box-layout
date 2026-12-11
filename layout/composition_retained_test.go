package layout

import (
	"errors"
	"math"
	"slices"
	"testing"
)

// Models borrowed backend scratch. Clone retains only detached output, dropping
// the execution-side spy; a real adapter must likewise detach execution state.
type compositionPayload struct {
	labels []string
	clones *int
}

func (p *compositionPayload) Clone() FitPayload {
	if p.clones != nil {
		(*p.clones)++
	}
	return &compositionPayload{labels: slices.Clone(p.labels)}
}

type compositionNilPayload struct{ typed bool }

func (p compositionNilPayload) Clone() FitPayload {
	if p.typed {
		return (*compositionPayload)(nil)
	}
	return nil
}

func TestComposeRetainedOwnershipAndOwnerFacts(t *testing.T) {
	source := boxSourceRef{scope: &boxSourceScope{}, local: 7}
	otherSource := boxSourceRef{scope: &boxSourceScope{}, local: 7}
	calls := 0
	scratch := &compositionPayload{labels: []string{"paragraph", "image"}, clones: &calls}
	input := boxRetained{
		allocations: []boxAllocation{{source: source, bounds: Rect{W: 40, H: 10}}},
		paragraphs: []boxParagraph{{owner: source, extent: InlineExtent{40, 10},
			textBounds: Rect{X: -2, W: 47, H: 10}, ownerWidth: 40, allowTextOverflow: true}},
		output: scratch,
	}
	b, err := composeBox(CompositionSpec{Width: 40, Height: 10}, input)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := b.Info()
	if before.AllocationBounds != (Rect{W: 40, H: 10}) || before.ContentBounds != (Rect{X: -2, W: 47, H: 10}) {
		t.Fatalf("text overflow changed allocation or lost signed bounds: %+v", before)
	}
	neighbor, err := composeBox(CompositionSpec{Width: 8, Height: 10}, boxRetained{
		paragraphs: []boxParagraph{{owner: otherSource, extent: InlineExtent{8, 10}, textBounds: Rect{W: 8, H: 10}, ownerWidth: 8}},
	})
	if err != nil {
		t.Fatal(err)
	}
	joined := mustCompose(t, CompositionSpec{Width: 48, Height: 10, Children: []Placement{{Box: b}, {Box: neighbor, X: 40}}})
	if calls != 1 {
		t.Fatalf("reuse invoked source payload Clone %d times, want one admission", calls)
	}
	// Simulate overwriting scratch and ending the original execution.
	scratch.labels[0] = "scratch overwritten"
	input.allocations[0].bounds.W = 400
	input.paragraphs[0].ownerWidth, input.paragraphs[0].allowTextOverflow = 400, false
	snapshot, err := b.retainedCopy()
	if err != nil {
		t.Fatal(err)
	}
	payload := snapshot.output.(*compositionPayload)
	if !slices.Equal(payload.labels, []string{"paragraph", "image"}) || payload.clones != nil ||
		snapshot.allocations[0].bounds.W != 40 || snapshot.paragraphs[0].ownerWidth != 40 || !snapshot.paragraphs[0].allowTextOverflow {
		t.Fatalf("retained scratch or lost owner facts: %+v, %+v", snapshot, payload)
	}
	payload.labels[0] = "snapshot overwritten"
	snapshot.allocations[0].bounds.W = 500
	snapshot.paragraphs[0].ownerWidth = 500
	copyAgain, err := b.retainedCopy()
	if err != nil {
		t.Fatal(err)
	}
	if copyAgain.output.(*compositionPayload).labels[0] != "paragraph" || copyAgain.allocations[0].bounds.W != 40 || copyAgain.paragraphs[0].ownerWidth != 40 {
		t.Fatal("inspection leaked retained mutable storage")
	}
	permission := map[boxSourceRef]bool{}
	if err := walkBox(joined, func(part Box, x, y float64, _ []int) error {
		facts, err := part.retainedCopy()
		for _, p := range facts.paragraphs {
			permission[p.owner] = p.allowTextOverflow
			if p.owner == otherSource && (p.ownerWidth != 8 || x != 40) {
				t.Errorf("neighbor's own receiver lost: %+v, x=%v", p, x)
			}
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(permission) != 2 || !permission[source] || permission[otherSource] {
		t.Fatalf("text overflow permission leaked across owners: %v", permission)
	}
	if after, _ := b.Info(); after != before {
		t.Fatal("reuse or snapshot mutation changed earlier metrics")
	}
}

func TestComposeQualifiedIdentity(t *testing.T) {
	refs := []boxSourceRef{{scope: &boxSourceScope{}, local: 7}, {scope: &boxSourceScope{}, local: 7}}
	var children []Placement
	for _, ref := range refs {
		b, err := composeBox(CompositionSpec{Width: 1}, boxRetained{
			allocations: []boxAllocation{{source: ref, bounds: Rect{W: 1}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		children = append(children, Placement{Box: b})
	}
	subtree := mustCompose(t, CompositionSpec{Children: children})
	root := mustCompose(t, CompositionSpec{Children: []Placement{{Box: subtree}, {Box: subtree, X: 2}}})
	var occurrences []boxOccurrence
	var sources []boxSourceRef
	if err := walkBox(root, func(part Box, x, y float64, path []int) error {
		facts, err := part.retainedCopy()
		for _, a := range facts.allocations {
			occurrences = append(occurrences, occurrenceAt(root, path))
			sources = append(sources, a.source)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(occurrences) != 4 || sources[0] == sources[1] || sources[0] != sources[2] || sources[1] != sources[3] {
		t.Fatalf("independent sources collided or changed on reuse: %v", sources)
	}
	paths := [][]int{{0, 0}, {0, 1}, {1, 0}, {1, 1}}
	for i, occurrence := range occurrences {
		if !slices.Equal(occurrence.path, paths[i]) {
			t.Fatalf("occurrence path %v, want %v", occurrence.path, paths[i])
		}
		for j := 0; j < i; j++ {
			if occurrence.equal(occurrences[j]) {
				t.Fatal("shared subtree occurrences collided")
			}
		}
	}
	alternative := mustCompose(t, CompositionSpec{Children: root.Children()})
	if occurrences[0].equal(occurrenceAt(alternative, paths[0])) || !occurrences[0].equal(occurrenceAt(root, paths[0])) {
		t.Fatal("occurrence was not qualified by composition root")
	}
	paths[0][0] = 100
	if occurrences[0].path[0] != 0 {
		t.Fatal("occurrence retained caller-owned path")
	}
	// There is deliberately no source checkpoint to advance here. The original
	// leaf's source qualification survives all alternative presentations.
	facts, err := children[0].Box.retainedCopy()
	if err != nil || facts.allocations[0].source != refs[0] {
		t.Fatalf("assembly changed source qualification: %+v, %v", facts, err)
	}
}

func TestComposeRetainedEnvelopeFixtures(t *testing.T) {
	// These are already published native facts, not an implementation of native
	// adaptation (BOX-EXT-03). Margins are already included in fixture Extent.
	for _, f := range readCompositionFixtures(t).NativeEnvelopes {
		t.Run(f.ID, func(t *testing.T) {
			b, err := composeBox(CompositionSpec{Width: f.Extent[0], Height: f.Extent[1]}, boxRetained{
				allocations: []boxAllocation{{source: boxSourceRef{scope: &boxSourceScope{}, local: 7},
					bounds: Rect{f.Frame[0], f.Frame[1], f.Frame[2], f.Frame[3]}}},
			})
			info, ok := b.Info()
			want := Rect{f.Bounds[0], f.Bounds[1], f.Bounds[2], f.Bounds[3]}
			if err != nil || !ok || info.Width != f.Extent[0] || info.Height != f.Extent[1] ||
				info.AllocationBounds != want || info.ContentBounds != want {
				t.Fatalf("retained envelope: %+v, %v; want %+v", info, err, want)
			}
		})
	}
}

func TestComposeRetentionFailures(t *testing.T) {
	for _, output := range []FitPayload{compositionNilPayload{}, compositionNilPayload{typed: true}} {
		b, err := composeBox(CompositionSpec{}, boxRetained{output: output})
		requireBoxError(t, b, err, nil)
		if !errors.Is(err, ErrFitProtocol) {
			t.Fatalf("payload clone cause lost: %v", err)
		}
	}
	calls := 0
	payload := &compositionPayload{labels: []string{"unchanged"}, clones: &calls}
	ref := boxSourceRef{scope: &boxSourceScope{}, local: 7}
	for _, retained := range []boxRetained{
		{allocations: []boxAllocation{{bounds: Rect{W: 1}}}},
		{allocations: []boxAllocation{{source: ref, bounds: Rect{W: -1}}}},
		{paragraphs: []boxParagraph{{owner: ref, ownerWidth: -1}}},
		{paragraphs: []boxParagraph{{owner: ref, x: float32(math.NaN())}}},
		{paragraphs: []boxParagraph{{owner: ref, textBounds: Rect{H: -1}}}},
		{paragraphs: []boxParagraph{{owner: ref, extent: InlineExtent{1, 1}, textBounds: Rect{H: 2}}}},
		{paragraphs: []boxParagraph{{owner: ref, extent: InlineExtent{1, 1}, textBounds: Rect{Y: -1, H: 1}}}},
	} {
		retained.output = payload
		b, err := composeBox(CompositionSpec{}, retained)
		requireBoxError(t, b, err, nil)
	}
	b, err := composeBox(CompositionSpec{Width: -1}, boxRetained{output: payload})
	requireBoxError(t, b, err, nil)
	maxBox := mustCompose(t, CompositionSpec{Width: math.MaxFloat32})
	b, err = composeBox(CompositionSpec{Children: []Placement{{Box: maxBox, X: math.MaxFloat32}}}, boxRetained{output: payload})
	requireBoxError(t, b, err, nil)
	if calls != 0 || payload.labels[0] != "unchanged" {
		t.Fatal("invalid geometry invoked payload or changed input")
	}
	b, err = composeBox(CompositionSpec{}, boxRetained{output: (*compositionPayload)(nil)})
	if err != nil || !b.Valid() {
		t.Fatalf("typed nil payload should be absent: %v", err)
	}
}
