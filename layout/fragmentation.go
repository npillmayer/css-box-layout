package layout

import (
	"context"
	"fmt"
)

// Fragmentation is an immutable declaration of shallow vertical cuts. Its
// capability is an identity, not an execution service. The zero value declares
// no cuts. A remainder retains the capability and exact remaining child handles.
type Fragmentation struct{ data *verticalFragmentation }
type verticalFragmentation struct{ capability Capability }

func (f Fragmentation) Valid() bool { return f.data != nil }
func (f Fragmentation) Capability() Capability {
	if !f.Valid() {
		return Capability{}
	}
	return f.data.capability
}
func (b Box) Fragmentation() Fragmentation {
	if !b.Valid() {
		return Fragmentation{}
	}
	return Fragmentation{b.data.fragmentation}
}

// WithVerticalBreaks explicitly permits immediate-child cuts in a finished
// vertical assembly. The outer Box must be an undecorated, baseline-free VBox
// (or identical placement); nested Boxes remain indivisible here. No source
// claims or painted payload may be attached to the outer assembly itself.
// Standalone empty children are spacers: neither adjacent boundary is admitted.
// The whole assembly can still complete, without dropping any spacer.
func WithVerticalBreaks(b Box) (Box, error) {
	if b.Fragmentation().Valid() {
		return b, nil
	}
	if !b.Valid() || len(b.data.children) == 0 || b.data.info.Baseline.Present || hasBoxRetention(b) {
		return Box{}, invalidBox(fmt.Errorf("nonempty undecorated vertical assembly required"))
	}
	var y, w float32
	for _, p := range b.data.children {
		if p.X != 0 || p.Y != y {
			return Box{}, invalidBox(fmt.Errorf("immediate children must be vertically packed"))
		}
		i, _ := p.Box.Info()
		y = packedAdvance(y, i.Height)
		w = max(w, i.Width)
	}
	if y != b.data.info.Height || w != b.data.info.Width {
		return Box{}, invalidBox(fmt.Errorf("allocation must match vertical packing"))
	}
	data := *b.data
	capability, _ := NewCapability("vertical assembly")
	data.fragmentation = &verticalFragmentation{capability}
	return Box{&data}, nil
}
func hasBoxRetention(b Box) bool {
	r := b.data.retained
	return len(r.allocations) > 0 || len(r.paragraphs) > 0 || !nilInterfaceValue(r.output)
}
func standaloneSpacer(b Box) bool { return len(b.data.children) == 0 && !hasBoxRetention(b) }

// SplitCut is authority for one immediate-child boundary of one exact Box.
// It cannot be constructed from a height, child count or another Box's cut.
type SplitCut struct {
	input Box
	end   int
}

// SplitCuts returns copied cut handles, longest first, including completion.
// Plain Boxes have only their whole-box completion cut. No empty prefix is issued.
func SplitCuts(b Box) []SplitCut {
	if !b.Valid() {
		return nil
	}
	if !b.Fragmentation().Valid() {
		return []SplitCut{{b, 1}}
	}
	if seq := b.Sequence(); seq.Valid() {
		var out []SplitCut
		for i := len(seq.data.cuts) - 1; i >= 0; i-- {
			out = append(out, SplitCut{b, seq.data.cuts[i]})
		}
		return out
	}
	children := b.data.children
	out := []SplitCut{{b, len(children)}}
	for i := len(children) - 1; i > 0; i-- {
		if !standaloneSpacer(children[i-1].Box) && !standaloneSpacer(children[i].Box) {
			out = append(out, SplitCut{b, i})
		}
	}
	return out
}

// SplitAlternative seals an exact input, prefix, remainder and logical advance.
// The remainder is already a finished Box and is the continuation: it needs no
// offset reconstruction or callback. A complete alternative has an invalid Rest.
type SplitAlternative struct {
	input, box, rest Box
	progress         uint64
}

func (a SplitAlternative) Box() Box           { return a.box }
func (a SplitAlternative) Rest() Box          { return a.rest }
func (a SplitAlternative) Progress() uint64   { return a.progress }
func (a SplitAlternative) Complete() bool     { return a.box.Valid() && !a.rest.Valid() }
func (a SplitAlternative) Matches(b Box) bool { return a.box.Valid() && b == a.input }

// SplitAt checks exact ownership before building a prefix/remainder pair. Child
// geometry and order are retained; only the outer placements restart at zero.
// Declared sequences repeat their fixed prefix; content adapters validate source
// repetition separately. Every fragment keeps its fixed allocation width. No
// recursive cuts, clipping, spacer disposal or execution are involved.
func SplitAt(b Box, cut SplitCut) (SplitAlternative, error) {
	if !b.Valid() || cut.input != b {
		return SplitAlternative{}, fmt.Errorf("%w: foreign or stale split cut", ErrFitProtocol)
	}
	if !b.Fragmentation().Valid() {
		if cut.end != 1 {
			return SplitAlternative{}, ErrFitProtocol
		}
		return SplitAlternative{input: b, box: b, progress: 1}, nil
	}
	if b.Sequence().Valid() {
		return splitSequence(b, cut.end)
	}
	n := len(b.data.children)
	if cut.end <= 0 || cut.end > n || cut.end < n && (standaloneSpacer(b.data.children[cut.end-1].Box) || standaloneSpacer(b.data.children[cut.end].Box)) {
		return SplitAlternative{}, ErrFitProtocol
	}
	if cut.end == n {
		return SplitAlternative{input: b, box: b, progress: uint64(n)}, nil
	}
	prefix, err := verticalPart(b, b.data.children[:cut.end], false)
	if err != nil {
		return SplitAlternative{}, err
	}
	rest, err := verticalPart(b, b.data.children[cut.end:], true)
	if err != nil {
		return SplitAlternative{}, err
	}
	return SplitAlternative{b, prefix, rest, uint64(cut.end)}, nil
}
func verticalPart(b Box, source []Placement, continued bool) (Box, error) {
	children := make([]Placement, len(source))
	var y float32
	for i, p := range source {
		children[i] = Placement{Box: p.Box, Y: y}
		info, _ := p.Box.Info()
		y = packedAdvance(y, info.Height)
	}
	out, err := Compose(CompositionSpec{Width: b.data.info.Width, Height: y, Children: children})
	if err == nil && continued {
		out.data.fragmentation = b.data.fragmentation
	}
	return out, err
}

// SplitRequest supplies the actual usable interior budget. Complete ignores
// physical bounds and requires Height zero. MaxSteps zero imposes no local cap.
type SplitRequest struct {
	Box           Box
	Width, Height float32
	Complete      bool
	MaxSteps      uint64
}

// EnumerateSplits visits every fitting declared prefix, longest first. A false
// visitor stops immediately. Cancellation and limits are failures, never an
// exhaustive no-fit result. Published alternatives retain no service or trial.
func EnumerateSplits(ctx context.Context, req SplitRequest, yield func(SplitAlternative) bool) (FitEnumeration, error) {
	if ctx == nil || yield == nil || !req.Box.Valid() || !finite(req.Width) || !finite(req.Height) || req.Width < 0 || req.Height < 0 || req.Complete && req.Height != 0 {
		return FitFailed, ErrInvalidFit
	}
	var steps uint64
	for _, cut := range SplitCuts(req.Box) {
		if err := ctx.Err(); err != nil {
			return FitFailed, err
		}
		if req.MaxSteps > 0 && steps >= req.MaxSteps {
			return FitFailed, ErrFitLimit
		}
		steps++
		if err := ChargeWork(ctx); err != nil {
			return FitFailed, err
		}
		a, err := SplitAt(req.Box, cut)
		if err != nil {
			return FitFailed, err
		}
		if req.Complete && !a.Complete() {
			continue
		}
		fits := req.Complete
		if !fits {
			fits, err = BoxFits(a.Box(), req.Width, req.Height)
			if err != nil {
				return FitFailed, err
			}
		}
		if fits {
			if !yield(a) {
				return FitStopped, nil
			}
		}
		if err := ctx.Err(); err != nil {
			return FitFailed, err
		}
		if req.Complete {
			break
		}
	}
	return FitExhausted, nil
}
