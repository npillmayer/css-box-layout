package layout

import (
	"context"
	"fmt"
	"maps"
	"slices"
)

// Enumerate visits fitting alternatives depth first, trying extensions before
// their shorter block prefix. Within each paragraph it tries complete choices
// first, then descending End, preserving provider order for ties. A
// [ParagraphKeep] permits only whole ranges in a prefix. IncludeEmpty
// offers the unchanged cursor last. A cursor already at the stop or end is
// reported even without IncludeEmpty. Complete requests retain finite overflow.
//
// Return false from yield to stop. Only [FitExhausted] certifies that all
// alternatives were visited. A visitor or service can return [FitStopped].
// Errors, cancellation and work limits return [FitFailed]. Previously yielded
// snapshots remain valid in every case.
func (f *StructuralFitter) Enumerate(ctx context.Context, req FitRequest, yield func(FitAlternative) bool) (FitEnumeration, error) {
	if f == nil || f.program == nil || ctx == nil || yield == nil {
		return FitFailed, fitError(0, ErrInvalidFit, "fitter, context and visitor required")
	}
	p := f.program
	if req.Complete && (req.Height != 0 || req.Stop.program != nil || req.IncludeEmpty || req.DeferVerticalBounds) {
		return FitFailed, fitError(p.root, ErrInvalidFit, "completion requires no finite height, stop or fitting options")
	}
	if !validDimension(req.Width) || !validDimension(req.Height) {
		return FitFailed, fitError(p.root, ErrInvalidFit, "finite nonnegative receiving dimensions required")
	}
	c := p.start()
	if req.Continuation.Valid() {
		if req.Continuation.program != p {
			return FitFailed, fitError(p.root, ErrInvalidFit, "foreign continuation")
		}
		c = req.Continuation.cursor
		c.open = slices.Clone(c.open)
		if c.fontSizePx > 0 && c.fontSizePx != f.options.FontSizePx {
			return FitFailed, fitError(p.root, ErrInvalidFit, "retained source-font context cannot change")
		}
	}
	c.fontSizePx = f.options.FontSizePx
	stop := len(p.ops)
	if req.Stop.program != nil {
		if req.Stop.program != p {
			return FitFailed, fitError(p.root, ErrInvalidFit, "foreign stop boundary")
		}
		stop = req.Stop.cut.index
	}
	if stop < c.index || stop == c.index && (c.point != (ParagraphPosition{}) || c.custom.Valid()) {
		return FitFailed, fitError(p.root, ErrInvalidFit, "stop precedes continuation")
	}
	// The program was validated and owns its snapshot. A paragraph envelope
	// may retain an inside occurrence whose principal is outside this scope.
	used := UsedValuesTable{}
	if err := resolveUsedValues(p.tree, ResolveContext{ContainingBlock: Rect{W: req.Width}, FontSizePx: f.options.FontSizePx}, used); err != nil {
		return FitFailed, &FitError{p.root, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	for _, a := range c.locked {
		maps.Copy(used, a.used)
	}
	if err := validateUsedValues(p.tree, used); err != nil {
		return FitFailed, &FitError{p.root, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	r := fitRun{metrics: f.markerMetrics(), used: used, ctx: ctx, fitter: f, req: req, stop: stop, yield: yield, status: FitExhausted}
	r.explore(fitState{cursor: c}, req.IncludeEmpty)
	return r.status, r.err
}

type fitState struct {
	customSelections map[BoxID]CustomSelection
	cursor           fitCursor
	paragraphs       []ParagraphFragment
	containers       []ContainerFragment
	tables           []*fitTableFragment // Frozen only for the current fragment, never a partial cursor.
	progress         bool
}

func (s fitState) fork() fitState {
	s.cursor.open = slices.Clone(s.cursor.open)
	s.cursor.consumedMarkers = maps.Clone(s.cursor.consumedMarkers)
	s.paragraphs = slices.Clone(s.paragraphs)
	s.containers = slices.Clone(s.containers)
	s.tables = slices.Clone(s.tables)
	s.customSelections = maps.Clone(s.customSelections)
	return s
}

type fitRun struct {
	ctx     context.Context
	fitter  *StructuralFitter
	req     FitRequest
	stop    int
	yield   func(FitAlternative) bool
	steps   uint64
	status  FitEnumeration
	err     error
	used    UsedValuesTable
	metrics *markerMetrics
}

func (r *fitRun) fail(box BoxID, err error) {
	if r.status == FitExhausted {
		r.status, r.err = FitFailed, &FitError{box, err}
	}
}

func (r *fitRun) check(box BoxID, step bool) bool {
	if r.status != FitExhausted {
		return false
	}
	if err := r.ctx.Err(); err != nil {
		r.fail(box, err)
		return false
	}
	if step {
		if err := ChargeWork(r.ctx); err != nil {
			r.fail(box, err)
			return false
		}
		if r.req.MaxSteps > 0 && r.steps >= r.req.MaxSteps {
			r.fail(box, ErrFitLimit)
			return false
		}
		r.steps++
	}
	return true
}

func (r *fitRun) publish(s fitState) {
	r.publishAt(s, r.fitter.program.root)
}

// Attribute a failed replay to the operation that requested the fit check.
func (r *fitRun) publishAt(s fitState, box BoxID) {
	p := r.fitter.program
	if !r.check(p.root, false) {
		return
	}
	if !p.canEnd(s.cursor.index, s.cursor.point) || r.req.Complete && s.cursor.index != len(p.ops) {
		return
	}
	result, fits, err := r.fragmentGeometry(s)
	if err != nil {
		r.fail(box, err)
		return
	}
	if !fits && !r.req.Complete {
		return
	}
	// All slices and backend payloads in s are private snapshots. Neither later
	// exploration nor accessors hand out a writable reference to them.
	result.next = FitContinuation{p, s.cursor}
	result.progress, result.stop = s.progress, s.cursor.index == r.stop
	a := FitAlternative{result}
	if !r.yield(a) {
		r.status = FitStopped
	} else {
		r.check(p.root, false)
	}
}

func (r *fitRun) explore(base fitState, offer bool) {
	p := r.fitter.program
	if !r.check(p.root, false) {
		return
	}
	s := base.fork()
	// Opening a container consumes no material. Speculative entries are not
	// published when the next group fails to fit; an explicit stop may retain
	// them with OpeningPending still set.
	for s.cursor.index < r.stop && p.ops[s.cursor.index].kind == fitEnter {
		op := p.ops[s.cursor.index]
		if !r.check(op.box, true) {
			return
		}
		s.cursor.open = append(s.cursor.open, OpenContainer{Box: op.box, OpeningPending: true, ClosingPending: true})
		s.cursor.index++
	}
	if s.cursor.index == r.stop {
		r.publish(s)
		return
	}
	op := p.ops[s.cursor.index]
	if !r.check(op.box, true) {
		return
	}
	if op.kind == fitCustom {
		r.exploreCustom(base, s, op, offer)
		return
	}
	if op.kind == fitTable {
		r.exploreTable(base, s, op, offer)
		return
	}
	choices := r.paragraphs(s, op)
	if r.status != FitExhausted {
		return
	}
	for _, choice := range choices {
		next := s.fork()
		consumeOpenContainers(&next)
		next.paragraphs = append(next.paragraphs, ParagraphFragment{
			Group: op.box, Owner: op.owner, From: s.cursor.point, To: choice.End,
			Complete: choice.Complete, Extent: choice.Extent, TextBounds: *choice.TextBounds, AllowTextOverflow: p.nodes[op.owner].AllowTextOverflow, Output: choice.Output,
			allowsMarginCollapse: choice.AllowsMarginCollapse, atomics: choice.accepted,
			firstLine: choice.FirstLine, markers: choice.inside, placements: choice.Markers, outside: choice.outside,
		})
		if next.cursor.consumedMarkers == nil {
			next.cursor.consumedMarkers = map[BoxID]bool{}
		}
		for _, m := range choice.inside {
			next.cursor.consumedMarkers[m.Marker.ID] = true
		}
		for _, m := range choice.outside {
			next.cursor.consumedMarkers[m.occurrence.ID] = true
		}
		next.progress = true // completing an empty group is structural progress
		if !choice.Complete {
			next.cursor.point, next.cursor.checkpoint = choice.End, choice.Checkpoint
			next.cursor.locked = choice.locked
			r.publish(next)
		} else {
			if !r.finishChild(&next) {
				return
			}
			r.explore(next, true)
		}
		if r.status != FitExhausted {
			return
		}
	}
	if offer {
		r.publish(base)
	}
}

func consumeOpenContainers(s *fitState) {
	for i := range s.cursor.open {
		frame := &s.cursor.open[i]
		if slices.IndexFunc(s.containers, func(c ContainerFragment) bool { return c.Box == frame.Box }) < 0 {
			s.containers = append(s.containers, ContainerFragment{Box: frame.Box, First: frame.OpeningPending})
		}
		frame.OpeningPending = false
	}
}

// Closing ancestors belong to the last consumed child, never to an edge-only
// later fragment. A table root is already a complete operation with no open stack.
func (r *fitRun) finishChild(s *fitState) bool {
	p := r.fitter.program
	s.cursor.index++
	s.cursor.point, s.cursor.checkpoint, s.cursor.locked = ParagraphPosition{}, nil, nil
	if len(s.cursor.open) > 0 {
		s.cursor.open[len(s.cursor.open)-1].NextChild++
	}
	for s.cursor.index < len(p.ops) && p.ops[s.cursor.index].kind == fitExit {
		exit := p.ops[s.cursor.index]
		if !r.check(exit.box, true) {
			return false
		}
		if i := slices.IndexFunc(s.containers, func(c ContainerFragment) bool { return c.Box == exit.box }); i >= 0 {
			s.containers[i].Last = true
		}
		s.cursor.open = s.cursor.open[:len(s.cursor.open)-1]
		if len(s.cursor.open) > 0 {
			s.cursor.open[len(s.cursor.open)-1].NextChild++
		}
		s.cursor.index++
	}
	return true
}

func (r *fitRun) paragraphs(s fitState, op fitOp) []fitChoice {
	if nilInterfaceValue(r.fitter.paragraphs) {
		r.fail(op.box, ErrUnsupportedFit)
		return nil
	}
	checkpoint, err := cloneFitPayload(s.cursor.checkpoint)
	if err != nil {
		r.fail(op.box, err)
		return nil
	}
	items, used, err := r.groupAtomics(op.box, s.cursor.locked, r.used)
	if err != nil {
		r.fail(op.box, err)
		return nil
	}
	if r.status != FitExhausted {
		return nil
	}
	req := ParagraphFitRequest{Root: r.fitter.program.root, Group: op.box, Owner: op.owner,
		AllowTextOverflow: r.fitter.program.nodes[op.owner].AllowTextOverflow, Width: used[op.owner].ContentWidth, Height: r.req.Height, Complete: r.req.Complete, From: s.cursor.point, Checkpoint: checkpoint,
		Used: usedValuesView{used}, Atomics: atomicFitInputs(items, s.cursor.locked)}
	outside, err := r.paragraphMarkers(&req, s.cursor.consumedMarkers)
	if err != nil {
		r.fail(op.box, err)
		return nil
	}
	choices := r.enumerateParagraph(req, items, s.cursor.locked)
	for i := range choices {
		choices[i].outside = slices.Clone(outside)
	}
	return choices
}

// Collect all choices before traversal so provider order cannot truncate shorter
// alternatives. Atomics are realized once for this call and shared immutably.
func (r *fitRun) enumerateParagraph(req ParagraphFitRequest, items []*fitAtomic, locked []*fitAtomic) []fitChoice {
	// Kept paragraphs still use the finite receiver. Charge and validate
	// every offer, including discarded partial choices.
	requireWhole := req.Complete || r.fitter.program.keepFirst[req.Owner] != 0
	var choices []fitChoice
	refused := false
	borrowed := req
	borrowed.Markers, borrowed.ConsumedMarkers = slices.Clone(req.Markers), slices.Clone(req.ConsumedMarkers)
	status, err := r.fitter.paragraphs.EnumerateParagraph(r.ctx, borrowed, func(a ParagraphAlternative) bool {
		if refused {
			r.fail(req.Group, fmt.Errorf("%w: callback continued after false yield", ErrFitProtocol))
			return false
		}
		accept := func() bool {
			if !r.check(req.Group, true) {
				return false
			}
			if !finite(a.Extent.W) || !finite(a.Extent.H) || a.Extent.W < 0 || a.Extent.H < 0 ||
				a.End.Compare(req.From) < 0 || (!a.Complete && a.End.Compare(req.From) == 0) ||
				a.Complete != nilInterfaceValue(a.Checkpoint) || nilInterfaceValue(a.Output) ||
				a.AllowsMarginCollapse && (a.Extent.H != 0 || len(a.Atomics) != 0) {
				r.fail(req.Group, fmt.Errorf("%w: invalid extent, progress, collapse or payload association", ErrFitProtocol))
				return false
			}
			bounds, err := paragraphTextBounds(a.Extent, a.TextBounds)
			if err != nil {
				r.fail(req.Group, fmt.Errorf("%w: %w", ErrFitProtocol, err))
				return false
			}
			a.TextBounds = &bounds // own the reported value before the provider resumes
			choice, err := freezeFitChoice(a, req.Owner, items, locked)
			if err != nil {
				r.fail(req.Group, err)
				return false
			}
			if err := freezeFitMarkers(req, &choice); err != nil {
				r.fail(req.Group, err)
				return false
			}
			if requireWhole && !a.Complete {
				return true
			}
			// Completion retains overflow, including in atomic interiors.
			// Finite requests still check physical bounds on the outer fragment.
			if !req.Complete && (a.Extent.W > req.Width || a.Extent.H > req.Height || !req.AllowTextOverflow && !textFitsWidth(bounds, req.Width)) {
				return true
			}
			choices = append(choices, choice)
			return true
		}
		ok := accept()
		refused = !ok
		return ok
	})
	if !r.check(req.Group, false) {
		return nil
	}
	if err != nil {
		r.fail(req.Group, err)
		return nil
	}
	switch status {
	case FitExhausted:
	case FitStopped:
		r.status = FitStopped
		return nil
	default:
		r.fail(req.Group, fmt.Errorf("%w: invalid paragraph enumeration status without error", ErrFitProtocol))
		return nil
	}
	if req.Complete && len(choices) == 0 {
		r.fail(req.Group, fmt.Errorf("%w: completion requires a complete paragraph", ErrFitProtocol))
		return nil
	}
	slices.SortStableFunc(choices, func(a, b fitChoice) int {
		if a.Complete != b.Complete {
			if a.Complete {
				return -1
			}
			return 1
		}
		return b.End.Compare(a.End)
	})
	return choices
}
