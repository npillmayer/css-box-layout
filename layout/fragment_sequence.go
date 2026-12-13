package layout

import (
	"fmt"
	"slices"
)

// SequenceIdentity qualifies a declared fixed sequence across fragments. It
// retains no Boxes, source trees or services. Copies share immutable identity.
type SequenceIdentity struct{ token *sequenceIdentity }
type sequenceIdentity struct{ marker byte }

// Valid reports whether the identity comes from a constructed sequence.
func (s SequenceIdentity) Valid() bool { return s.token != nil }

// FragmentSequenceSpec describes a fixed-width column of finished boxes.
// Every fragment starts with Prefix and contains at least one unit. The
// caller must have permission to repeat the prefix's content.
//
// Width, InsetX, SpacingY and track widths are finite, nonnegative CSS pixels.
// Each child must fit between the two horizontal insets. SpacingY applies
// above the prefix, between boxes and below the last unit.
type FragmentSequenceSpec struct {
	// Tracks records optional column widths for inspection.
	Tracks []float32
	// Capability selects a [FragmenterExecutor] during structural fitting.
	// Leave it zero to use the built-in enumeration.
	Capability Capability
	Prefix     Box
	Units      []Box
	// Cuts contains strictly increasing counts of units, ending at len(Units).
	// For three rows, {2, 3} keeps the first two together. An empty slice
	// permits every unit boundary. The prefix never counts as a unit.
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

// FragmentSequence is a read-only view of the units in one [Box]. A placed
// fragment and its remainder share the original identity and prefix. Each
// view reports only the units and groups present in that box.
type FragmentSequence struct{ data *fragmentSequence }

// Valid reports whether this view describes a sequence.
func (s FragmentSequence) Valid() bool { return s.data != nil }

// Identity returns the identifier shared by all fragments of this sequence.
func (s FragmentSequence) Identity() SequenceIdentity {
	if !s.Valid() {
		return SequenceIdentity{}
	}
	return s.data.id
}

// First reports whether the prefix appears here for the first time.
func (s FragmentSequence) First() bool { return s.Valid() && s.data.first }

// Prefix returns the repeated box, or an invalid box for a zero view.
func (s FragmentSequence) Prefix() Box {
	if !s.Valid() {
		return Box{}
	}
	return s.data.prefix
}

// Units returns a copy of the ordered unit handles, excluding the prefix.
func (s FragmentSequence) Units() []Box {
	if !s.Valid() {
		return nil
	}
	return slices.Clone(s.data.units)
}

// Sequence returns the fixed sequence represented by b, if any.
// A placed prefix can still describe a sequence after its cuts are removed.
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

// NewFragmentSequence copies the specification and packs its prefix and units.
// Invalid geometry or missing boxes return [ErrInvalidBox]. Invalid group
// boundaries return [ErrFitProtocol]. Use [EnumerateSplits] to fit the result.
func NewFragmentSequence(spec FragmentSequenceSpec) (Box, error) {
	if !spec.Prefix.Valid() || len(spec.Units) == 0 ||
		!validDimension(spec.Width) || !validDimension(spec.InsetX) || !validDimension(spec.SpacingY) {
		return Box{}, ErrInvalidBox
	}
	for _, width := range spec.Tracks {
		if !validDimension(width) {
			return Box{}, ErrInvalidBox
		}
	}
	cuts, err := sequenceCuts(spec.Cuts, len(spec.Units))
	if err != nil {
		return Box{}, err
	}
	s := &fragmentSequence{
		id: SequenceIdentity{&sequenceIdentity{}}, first: true,
		capability: spec.Capability, prefix: spec.Prefix,
		tracks: slices.Clone(spec.Tracks), units: slices.Clone(spec.Units), cuts: cuts,
		width: spec.Width, inset: spec.InsetX, spacing: spec.SpacingY,
	}
	return packFragmentSequence(s, true)
}

func sequenceCuts(cuts []int, units int) ([]int, error) {
	if len(cuts) == 0 {
		cuts = make([]int, units)
		for i := range cuts {
			cuts[i] = i + 1
		}
		return cuts, nil
	}
	previous := 0
	for _, end := range cuts {
		if end <= previous || end > units {
			return nil, ErrFitProtocol
		}
		previous = end
	}
	if previous != units {
		return nil, ErrFitProtocol
	}
	return slices.Clone(cuts), nil
}

func packFragmentSequence(s *fragmentSequence, breakable bool) (Box, error) {
	children := make([]Placement, 0, 1+len(s.units))
	y := s.spacing
	for index := 0; index <= len(s.units); index++ {
		b := s.prefix
		if index > 0 {
			b = s.units[index-1]
		}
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
	index, found := slices.BinarySearch(s.cuts, end)
	if !found {
		return SplitAlternative{}, ErrFitProtocol
	}
	if end == len(s.units) {
		return SplitAlternative{input: b, box: b, progress: uint64(end)}, nil
	}
	prefix := *s
	prefix.units = slices.Clone(s.units[:end])
	prefix.cuts = slices.Clone(s.cuts[:index+1])
	placed, err := packFragmentSequence(&prefix, false)
	if err != nil {
		return SplitAlternative{}, err
	}
	rest := *s
	rest.units = slices.Clone(s.units[end:])
	rest.first = false
	// Cuts count units from the start of the box supplied to the next call.
	rest.cuts = slices.Clone(s.cuts[index+1:])
	for i := range rest.cuts {
		rest.cuts[i] -= end
	}
	remaining, err := packFragmentSequence(&rest, true)
	if err != nil {
		return SplitAlternative{}, err
	}
	return SplitAlternative{input: b, box: placed, rest: remaining, progress: uint64(end)}, nil
}
