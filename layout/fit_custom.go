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

func (s CustomSelection) Box() Box                       { return s.split.Box() }
func (s CustomSelection) Rest() CustomBlock              { return s.rest }
func (s CustomSelection) Progress() uint64               { return s.split.Progress() }
func (s CustomSelection) First() bool                    { return s.first }
func (s CustomSelection) Last() bool                     { return s.split.Complete() }
func (s CustomSelection) Matches(input CustomBlock) bool { return s.Box().Valid() && s.input == input }

// Custom returns copied associations to frozen custom interiors. Their origins
// are the corresponding container's content origin in Geometry; no executor,
// callback or trial continuation enters these Boxes.
func (a FitAlternative) Custom() map[BoxID]Box {
	if a.result == nil {
		return nil
	}
	return maps.Clone(a.result.customs)
}

// CustomSelections returns checked prefix/remainder associations for each custom
// block consumed by this alternative. Maps are copied; handles are immutable.
func (a FitAlternative) CustomSelections() map[BoxID]CustomSelection {
	if a.result == nil {
		return nil
	}
	return maps.Clone(a.result.customSelections)
}
func (p fitReplay) customBox(n *LayoutNode, width float32) (Box, error) {
	b, ok := p.customs[n.BoxID]
	if !ok {
		return Box{}, ErrFitProtocol
	}
	return b, nil
}
func (s *fitState) putCustom(id BoxID, selection CustomSelection) {
	if s.customs == nil {
		s.customs = map[BoxID]Box{}
		s.customSelections = map[BoxID]CustomSelection{}
	}
	s.customs[id] = selection.Box()
	s.customSelections[id] = selection
	s.containers = append(s.containers, ContainerFragment{Box: id, First: selection.First(), Last: selection.Last()})
}
func (r *fitRun) exploreCustom(base, s fitState, op fitOp, offer bool) {
	input := r.fitter.program.nodes[op.box].Custom
	if s.cursor.custom.Valid() {
		input = s.cursor.custom
	}
	width := r.used[op.box].ContentWidth
	b, err := input.complete(r.ctx, width, r.fitter.options.Containers)
	if err != nil {
		r.fail(op.box, err)
		return
	}
	first := !input.data.continuing
	// Replay an empty interior to locate the actual usable origin after previous
	// entries and opening CSS edges. Final candidates still validate all bounds,
	// including closing edges; this probe never constitutes a fit certificate.
	height := r.req.Height
	if !r.req.Complete && !r.req.DeferVerticalBounds {
		probe := s.fork()
		probe.progress = true // replay even when this is the first entry
		consumeOpenContainers(&probe)
		empty, _ := EmptyBox(0, 0)
		probe.putCustom(op.box, CustomSelection{input: input, split: SplitAlternative{box: empty, rest: b}, first: first})
		g, _, e := r.fragmentGeometry(probe)
		if e != nil {
			r.fail(op.box, e)
			return
		}
		_, y := fitContentOrigin(op.box, g.geometry)
		height = widthDown(max(0, float64(r.req.Height)-float64(y)))
	}
	status, splitErr := executeSplits(r.ctx, SplitRequest{Box: b, Width: width, Height: height, Complete: r.req.Complete, MaxSteps: r.req.MaxSteps}, r.fitter.options.Fragments, func(a SplitAlternative) bool {
		if !r.check(op.box, true) {
			return false
		}
		selection := CustomSelection{input: input, split: a, first: first}
		if !a.Complete() {
			selection.rest = CustomBlock{&customBlockData{fixed: a.Rest(), continuing: true}}
		}
		next := s.fork()
		consumeOpenContainers(&next)
		next.putCustom(op.box, selection)
		next.progress = true
		if a.Complete() {
			next.cursor.custom = CustomBlock{}
			next.cursor.customProgress = 0
			if !r.finishChild(&next) {
				return false
			}
		} else {
			next.cursor.custom = selection.Rest()
			next.cursor.customProgress += a.Progress()
		}
		_, fits, e := r.fragmentGeometry(next)
		if e != nil {
			r.fail(op.box, e)
			return false
		}
		if fits || r.req.Complete {
			if a.Complete() {
				r.explore(next, true)
			} else {
				r.publish(next)
			}
		}
		return r.status == FitExhausted
	})
	if r.status == FitFailed {
		return
	}
	if splitErr != nil {
		// A provider may fail (or violate the protocol) after the visitor stops.
		// Preserve an earlier structural failure, but never hide a provider error
		// behind an otherwise voluntary stop.
		r.status, r.err = FitFailed, &FitError{op.box, splitErr}
		return
	}
	if r.status != FitExhausted {
		return
	}
	if status != FitExhausted {
		r.status = status
		return
	}

	if offer && r.status == FitExhausted {
		r.publish(base)
	}
}
