package layout

import "context"

// FragmenterExecutor supplies the splitting policy for a sequence with a
// [Capability]. Call yield synchronously, once per fitting cut of the exact
// request Box. Use [SplitCuts] with [SplitAt], or delegate to [EnumerateSplits].
// Return [FitStopped] when yield returns false. Claim [FitExhausted] only after
// offering every fitting cut. The fitter verifies that claim before returning.
type FragmenterExecutor interface {
	EnumerateFragments(context.Context, Capability, SplitRequest, func(SplitAlternative) bool) (FitEnumeration, error)
}

// Only sequences with an explicit client capability delegate enumeration.
// WithVerticalBreaks also assigns an identity, but its cuts are built in.
func executeSplits(ctx context.Context, req SplitRequest, executor FragmenterExecutor, yield func(SplitAlternative) bool) (FitEnumeration, error) {
	seq := req.Box.Sequence()
	if !seq.Valid() || !seq.data.capability.Valid() {
		return EnumerateSplits(ctx, req, yield)
	}
	key := seq.data.capability
	if nilInterfaceValue(executor) {
		return FitFailed, &ExtensionError{key, "fragment", ErrUnsupportedCapability}
	}

	seen := make(map[uint64]bool)
	stopped := false
	var protocol error
	status, err := executor.EnumerateFragments(ctx, key, req, func(a SplitAlternative) bool {
		if stopped {
			protocol = ErrFitProtocol
			return false
		}
		protocol = checkFragment(ctx, req, a, seen)
		if protocol != nil {
			stopped = true
			return false
		}
		seen[a.Progress()] = true
		stopped = !yield(a)
		return !stopped
	})
	// A provider can still fail after the visitor stops. Do not mask that error.
	if protocol != nil {
		return FitFailed, protocol
	}
	if err != nil {
		return FitFailed, err
	}
	if err := ctx.Err(); err != nil {
		return FitFailed, err
	}
	if status == FitStopped {
		return FitStopped, nil
	}
	if stopped || status != FitExhausted {
		return FitFailed, ErrFitProtocol
	}
	return verifySplitCoverage(ctx, req, seen)
}

func checkFragment(ctx context.Context, req SplitRequest, a SplitAlternative, seen map[uint64]bool) error {
	if !a.Matches(req.Box) || a.Progress() == 0 || seen[a.Progress()] {
		return ErrFitProtocol
	}
	if err := ChargeWork(ctx); err != nil {
		return err
	}
	fits, err := req.accepts(a)
	if err != nil {
		return err
	}
	if !fits {
		return ErrFitProtocol
	}
	return nil
}

// For one input, progress uniquely identifies a cut even when zero-height
// units give two prefixes identical geometry. A missing cut stops this private
// enumeration and invalidates the provider's claim of exhaustion.
func verifySplitCoverage(ctx context.Context, req SplitRequest, seen map[uint64]bool) (FitEnumeration, error) {
	status, err := EnumerateSplits(ctx, req, func(a SplitAlternative) bool {
		return seen[a.Progress()]
	})
	if status == FitStopped {
		return FitFailed, ErrFitProtocol
	}
	return status, err
}
