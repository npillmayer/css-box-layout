package layout

import "maps"

// CustomSelection seals a fitted custom interior and its exact remaining block.
// First/Last describe CSS wrapper edges, not the retained child's own edges.
// Logical progress counts immediate units, including zero-height units.
type CustomSelection struct {
	input CustomBlock
	split SplitAlternative
	rest  CustomBlock
	first bool
}

// Box returns the interior placed in this fragment, excluding the CSS wrapper.
func (s CustomSelection) Box() Box { return s.split.Box() }

// Rest returns the fixed remainder, or a zero [CustomBlock] after completion.
func (s CustomSelection) Rest() CustomBlock { return s.rest }

// Progress counts the units consumed by this selection alone.
func (s CustomSelection) Progress() uint64 { return s.split.Progress() }

// First reports whether the wrapper includes its opening edges.
func (s CustomSelection) First() bool { return s.first }

// Last reports whether the wrapper includes its closing edges.
func (s CustomSelection) Last() bool { return s.split.Complete() }

// Matches reports whether this selection was made from input.
// For a continuation, pass the preceding selection’s [CustomSelection.Rest].
func (s CustomSelection) Matches(input CustomBlock) bool { return s.Box().Valid() && s.input == input }

// Custom returns copied associations to frozen custom interiors. Their origins
// are the corresponding container's content origin in Geometry; no executor,
// callback or trial continuation enters these Boxes.
func (a FitAlternative) Custom() map[BoxID]Box {
	if a.result == nil || a.result.customSelections == nil {
		return nil
	}
	boxes := make(map[BoxID]Box, len(a.result.customSelections))
	for id, selection := range a.result.customSelections {
		boxes[id] = selection.Box()
	}
	return boxes
}

// CustomSelections returns checked prefix/remainder associations for each custom
// block consumed by this alternative. Maps are copied; handles are immutable.
func (a FitAlternative) CustomSelections() map[BoxID]CustomSelection {
	if a.result == nil {
		return nil
	}
	return maps.Clone(a.result.customSelections)
}

func (p fitReplay) customBox(n *LayoutNode, _ float32) (Box, error) {
	selection, ok := p.customs[n.BoxID]
	if !ok {
		return Box{}, ErrFitProtocol
	}
	return selection.Box(), nil
}

func (s *fitState) putCustom(id BoxID, selection CustomSelection) {
	if s.customSelections == nil {
		s.customSelections = map[BoxID]CustomSelection{}
	}
	s.customSelections[id] = selection
	s.containers = append(s.containers, ContainerFragment{Box: id, First: selection.First(), Last: selection.Last()})
}

func (r *fitRun) exploreCustom(base, s fitState, op fitOp, offer bool) {
	input := r.fitter.program.nodes[op.box].Custom
	if s.cursor.custom.Valid() {
		// Once a prefix has been placed, the remainder has a fixed width.
		// Even a wider receiver must reuse it without invoking the formatter.
		input = s.cursor.custom
	}
	req, err := r.customSplitRequest(s, op.box, input)
	if err != nil {
		r.fail(op.box, err)
		return
	}
	status, err := executeSplits(r.ctx, req, r.fitter.options.Fragments, func(a SplitAlternative) bool {
		return r.visitCustomSplit(s, op.box, input, a)
	})
	if r.status == FitFailed {
		return
	}
	if err != nil {
		// Preserve structural failures above, but a provider error takes
		// precedence over a voluntary visitor stop.
		r.status, r.err = FitFailed, &FitError{op.box, err}
		return
	}
	if r.status == FitExhausted {
		r.status = status
	}
	if offer && r.status == FitExhausted {
		r.publish(base)
	}
}

func (r *fitRun) customSplitRequest(s fitState, id BoxID, input CustomBlock) (SplitRequest, error) {
	width := r.used[id].ContentWidth
	box, err := input.complete(r.ctx, width, r.fitter.options.Containers)
	if err != nil {
		return SplitRequest{}, err
	}
	req := SplitRequest{Box: box, Width: width, Height: r.req.Height, Complete: r.req.Complete, MaxSteps: r.req.MaxSteps}
	if req.Complete || r.req.DeferVerticalBounds {
		return req, nil
	}

	// Replay an empty interior to locate the content origin after preceding
	// flow, margin collapse and opening edges. Leave closing edges for the
	// final fit check because only the last fragment pays for them.
	probe := s.fork()
	probe.progress = true
	consumeOpenContainers(&probe)
	empty, _ := EmptyBox(0, 0)
	probe.putCustom(id, CustomSelection{
		input: input, first: !input.data.continuing,
		split: SplitAlternative{box: empty, rest: box},
	})
	result, _, err := r.fragmentGeometry(probe)
	if err != nil {
		return SplitRequest{}, err
	}
	_, y := fitContentOrigin(id, result.geometry)
	req.Height = widthDown(max(0, float64(req.Height)-float64(y)))
	return req, nil
}

func (r *fitRun) visitCustomSplit(s fitState, id BoxID, input CustomBlock, a SplitAlternative) bool {
	if !r.check(id, true) {
		return false
	}
	next := s.fork()
	consumeOpenContainers(&next)
	selection := CustomSelection{input: input, split: a, first: !input.data.continuing}
	if !a.Complete() {
		selection.rest = CustomBlock{&customBlockData{fixed: a.Rest(), continuing: true}}
	}
	next.putCustom(id, selection)
	next.progress = true
	if !a.Complete() {
		// A partial cut ends the fragment without advancing to a sibling.
		next.cursor.custom = selection.Rest()
		next.cursor.customProgress += a.Progress()
		r.publishAt(next, id)
		return r.status == FitExhausted
	}

	next.cursor.custom = CustomBlock{}
	next.cursor.customProgress = 0
	if !r.finishChild(&next) {
		return false
	}
	_, fits, err := r.fragmentGeometry(next)
	if err != nil {
		r.fail(id, err)
		return false
	}
	if fits || r.req.Complete {
		r.explore(next, true)
	}
	return r.status == FitExhausted
}
