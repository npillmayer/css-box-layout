package layout

import (
	"context"
	"fmt"
	"slices"
)

// SequenceIdentity qualifies a declared fixed sequence across fragments. It
// retains no Boxes, source trees or services. Copies share immutable identity.
type SequenceIdentity struct{ token *sequenceIdentity }
type sequenceIdentity struct{ marker byte }

func (s SequenceIdentity) Valid() bool { return s.token != nil }

// FragmentSequenceSpec declares fixed logical units and a prefix presented on
// every fragment. Cuts are increasing unit-end boundaries, including len(Units).
// They describe semantic grouping, not a resumption offset. Empty Cuts admits
// every unit boundary. Spacing is fixed geometry, never discardable glue.
// A nonzero capability requires a call-local FragmenterExecutor during fitting.
// Native repetition permission remains the content adapter's responsibility.
type FragmentSequenceSpec struct {
	Tracks                  []float32 // optional fixed cross-axis allocations, copied for inspection
	Capability              Capability
	Prefix                  Box
	Units                   []Box
	Cuts                    []int
	Width, InsetX, SpacingY float32
}
type fragmentSequence struct {
	tracks                []float32
	id                    SequenceIdentity
	capability            Capability
	prefix                Box
	units                 []Box
	cuts                  []int
	width, inset, spacing float32
	first                 bool
}

// FragmentSequence is copied inspection of one available/placed fixed sequence.
// Prefix is shared across fragments. First distinguishes its original occurrence
// from repeated presentation. Unit geometry is never remeasured or resized.
type FragmentSequence struct{ data *fragmentSequence }

func (s FragmentSequence) Valid() bool { return s.data != nil }
func (s FragmentSequence) Identity() SequenceIdentity {
	if !s.Valid() {
		return SequenceIdentity{}
	}
	return s.data.id
}
func (s FragmentSequence) First() bool { return s.Valid() && s.data.first }
func (s FragmentSequence) Prefix() Box {
	if !s.Valid() {
		return Box{}
	}
	return s.data.prefix
}
func (s FragmentSequence) Units() []Box {
	if !s.Valid() {
		return nil
	}
	return slices.Clone(s.data.units)
}
func (b Box) Sequence() FragmentSequence {
	if !b.Valid() {
		return FragmentSequence{}
	}
	return FragmentSequence{b.data.sequence}
}

// Tracks returns copied fixed cross-axis allocations (table columns).
func (s FragmentSequence) Tracks() []float32 {
	if !s.Valid() {
		return nil
	}
	return slices.Clone(s.data.tracks)
}

// GroupSizes returns the declared whole-unit groups remaining in this fragment.
func (s FragmentSequence) GroupSizes() []int {
	if !s.Valid() {
		return nil
	}
	var out []int
	last := 0
	for _, cut := range s.data.cuts {
		out = append(out, cut-last)
		last = cut
	}
	return out
}

// NewFragmentSequence snapshots declared units and constructs the initial fixed
// Box. The initial prefix consumes its content normally; continuation prefixes
// have new presentation paths. No client continuation or arbitrary pair is accepted.
func NewFragmentSequence(spec FragmentSequenceSpec) (Box, error) {
	if !spec.Prefix.Valid() || len(spec.Units) == 0 || !finite(spec.Width) || spec.Width < 0 || !finite(spec.InsetX) || spec.InsetX < 0 || !finite(spec.SpacingY) || spec.SpacingY < 0 {
		return Box{}, ErrInvalidBox
	}
	for _, v := range spec.Tracks {
		if !finite(v) || v < 0 {
			return Box{}, ErrInvalidBox
		}
	}
	cuts := slices.Clone(spec.Cuts)
	if len(cuts) == 0 {
		for i := range spec.Units {
			cuts = append(cuts, i+1)
		}
	}
	previous := 0
	for _, cut := range cuts {
		if cut <= previous || cut > len(spec.Units) {
			return Box{}, ErrFitProtocol
		}
		previous = cut
	}
	if previous != len(spec.Units) {
		return Box{}, ErrFitProtocol
	}
	s := &fragmentSequence{tracks: slices.Clone(spec.Tracks), id: SequenceIdentity{&sequenceIdentity{}}, capability: spec.Capability, prefix: spec.Prefix, units: slices.Clone(spec.Units), cuts: cuts, width: spec.Width, inset: spec.InsetX, spacing: spec.SpacingY, first: true}
	return packFragmentSequence(s, true)
}
func packFragmentSequence(s *fragmentSequence, breakable bool) (Box, error) {
	children := make([]Placement, 0, 1+len(s.units))
	y := s.spacing
	for _, b := range append([]Box{s.prefix}, s.units...) {
		i, ok := b.Info()
		if !ok {
			return Box{}, ErrInvalidBox
		}
		if float64(s.inset)+float64(i.Width)+float64(s.inset) > float64(s.width) {
			return Box{}, invalidBox(fmt.Errorf("sequence child exceeds fixed width"))
		}
		children = append(children, Placement{Box: b, X: s.inset, Y: y})
		y = packedAdvance(packedAdvance(y, i.Height), s.spacing)
	}
	b, err := Compose(CompositionSpec{Width: s.width, Height: y, Children: children})
	if err != nil {
		return Box{}, err
	}
	b.data.sequence = s
	if breakable {
		b.data.fragmentation = &verticalFragmentation{capability: s.capability}
	}
	return b, nil
}
func splitSequence(b Box, end int) (SplitAlternative, error) {
	s := b.data.sequence
	if !slices.Contains(s.cuts, end) {
		return SplitAlternative{}, ErrFitProtocol
	}
	if end == len(s.units) {
		return SplitAlternative{input: b, box: b, progress: uint64(end)}, nil
	}
	prefix := *s
	prefix.units = slices.Clone(s.units[:end])
	prefix.cuts = slices.Clone(s.cuts[:slices.Index(s.cuts, end)+1])
	placed, err := packFragmentSequence(&prefix, false)
	if err != nil {
		return SplitAlternative{}, err
	}
	rest := *s
	rest.units = slices.Clone(s.units[end:])
	rest.first = false
	rest.cuts = nil
	for _, cut := range s.cuts {
		if cut > end {
			rest.cuts = append(rest.cuts, cut-end)
		}
	}
	remaining, err := packFragmentSequence(&rest, true)
	if err != nil {
		return SplitAlternative{}, err
	}
	return SplitAlternative{input: b, box: placed, rest: remaining, progress: uint64(end)}, nil
}

// FragmenterExecutor is a borrowed per-call service. It enumerates checked
// alternatives for the exact request Box, using SplitCuts/SplitAt or
// EnumerateSplits. It cannot invent pairs or silently omit admitted fitting cuts.
// No callback is retained in Boxes, selections or continuations.
type FragmenterExecutor interface {
	EnumerateFragments(context.Context, Capability, SplitRequest, func(SplitAlternative) bool) (FitEnumeration, error)
}

// executeSplits verifies a client's output and exhaustion claim. Built-in
// vertical declarations need no external executor. Previously yielded results
// remain immutable on failure; selecting consumers must await exhaustion.
func executeSplits(ctx context.Context, req SplitRequest, executor FragmenterExecutor, yield func(SplitAlternative) bool) (FitEnumeration, error) {
	s := req.Box.Sequence()
	if !s.Valid() || !s.data.capability.Valid() {
		return EnumerateSplits(ctx, req, yield)
	}
	cap := s.data.capability
	if nilInterfaceValue(executor) {
		return FitFailed, &ExtensionError{cap, "fragment", ErrUnsupportedCapability}
	}
	seen := map[uint64]bool{}
	stopped := false
	var protocol error
	status, err := executor.EnumerateFragments(ctx, cap, req, func(a SplitAlternative) bool {
		if stopped || !a.Matches(req.Box) || seen[a.Progress()] || a.Progress() == 0 {
			protocol = ErrFitProtocol
			stopped = true
			return false
		}
		if err := ChargeWork(ctx); err != nil {
			protocol = err
			stopped = true
			return false
		}
		if req.Complete && !a.Complete() {
			protocol = ErrFitProtocol
			stopped = true
			return false
		}
		fits := req.Complete
		if !fits {
			fits, protocol = BoxFits(a.Box(), req.Width, req.Height)
		}
		if protocol != nil || !fits {
			if protocol == nil {
				protocol = ErrFitProtocol
			}
			stopped = true
			return false
		}
		seen[a.Progress()] = true
		if !yield(a) {
			stopped = true
			return false
		}
		return true
	})
	if protocol != nil {
		return FitFailed, protocol
	}
	if err != nil {
		return FitFailed, err
	}
	if err := ctx.Err(); err != nil {
		return FitFailed, err
	}
	if stopped {
		if status != FitStopped {
			return FitFailed, ErrFitProtocol
		}
		return FitStopped, nil
	}
	if status == FitStopped {
		return FitStopped, nil
	}
	if status != FitExhausted {
		return FitFailed, ErrFitProtocol
	}
	// The declaration defines the legal set. Recheck completeness through the
	// same checked builder; distinct opaque results may have equal dimensions.
	status, err = EnumerateSplits(ctx, req, func(a SplitAlternative) bool {
		if !seen[a.Progress()] {
			protocol = ErrFitProtocol
			return false
		}
		return true
	})
	if protocol != nil {
		return FitFailed, protocol
	}
	return status, err
}
