package layout

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
)

// Structural fitting failures can be classified with [errors.Is].
var (
	ErrInvalidFit     = errors.New("invalid structural fit request")
	ErrUnsupportedFit = errors.New("unsupported structural fitting")
	ErrFitProtocol    = errors.New("paragraph fitting protocol violation")
	ErrFitLimit       = errors.New("structural fitting work limit")
)

// FitPayload clones opaque, backend-owned data. Clone must return an independent
// snapshot, or the same object only if it is immutable. It must not retain
// borrowed trial scratch. Core clones on receipt, inspection and resumption.
// Checkpoints and frozen output are separate payloads; neither is a font API.
// Payloads may retain immutable render resources, but must not capture source
// nodes or execution services.
type FitPayload interface{ Clone() FitPayload }

// ParagraphPosition is a backend-defined, width-independent logical coordinate.
// Offset and Step compare lexicographically; Step distinguishes logical states
// at one offset (such as discretionary carry). They are not line/height counts
// and cannot be used to reconstruct a checkpoint.
type ParagraphPosition struct{ Offset, Step uint64 }

// Compare returns -1, 0 or 1, comparing Offset first and then Step.
func (p ParagraphPosition) Compare(q ParagraphPosition) int {
	if c := cmp.Compare(p.Offset, q.Offset); c != 0 {
		return c
	}
	return cmp.Compare(p.Step, q.Step)
}

// ParagraphFitRequest asks for finite prefixes or completion of an exact suffix.
type ParagraphFitRequest struct {
	Root, Group, Owner BoxID
	// Width is the resolved owner content width. Height is a conservative
	// ceiling; core accounts for adjoining margins and fragment edges later.
	Width, Height     float32
	AllowTextOverflow bool // exact source owner policy; independent of Complete
	// Complete removes the height ceiling and physical width rejection. The
	// provider must include a complete suffix; partial choices may also be
	// yielded but are ignored. Height is zero in this mode.
	Complete   bool
	From       ParagraphPosition
	Checkpoint FitPayload
	// Used and Atomics are read-only, invocation-local inputs. Do not retain
	// either view in a checkpoint or output; copy required value data instead.
	Used UsedValuesView
	// Source ordered, including locked occurrences from an accepted prefix.
	Atomics         []ParagraphAtomic
	Markers         []InlineMarker // pending inside occurrences, in source order
	ConsumedMarkers []BoxID        // already consumed inside occurrences in this group
	FirstLine       FirstLineMinimum
}

// ParagraphAlternative associates a legal prefix with exactly its checkpoint
// and output. Complete choices have no checkpoint; partial choices require one.
// Extents are CSS pixels, relative to the offered receiving rectangle.
type ParagraphAlternative struct {
	End      ParagraphPosition
	Complete bool
	// Extent is allocated layout space. TextBounds may extend horizontally;
	// nil uses the allocation rectangle. Core copies the pointed-to value and
	// validates it before accepting a choice. Only the owner can grant overflow.
	TextBounds         *Rect
	Extent             InlineExtent
	Checkpoint, Output FitPayload
	// Only newly consumed occurrences, in physical placement order. Their IDs
	// must select a source-order prefix of the remaining atomic occurrences.
	Atomics   []AtomicPlacement
	Markers   []MarkerPlacement // newly consumed source-order prefix, in physical order
	FirstLine FirstLineAnchor
	// Certifies this selected prefix has no separating line boxes or atomics.
	// Zero height alone does not establish collapse permission.
	AllowsMarginCollapse bool
}

// FitEnumeration distinguishes a complete enumeration from an interrupted one.
// FitFailed always accompanies an error; FitStopped does not imply exhaustion.
type FitEnumeration uint8

const (
	// FitExhausted means every alternative was visited, possibly none.
	FitExhausted FitEnumeration = iota + 1
	// FitStopped means the visitor or service stopped early.
	FitStopped
	// FitFailed accompanies an error, including cancellation or a work limit.
	FitFailed
)

// ParagraphFitter enumerates legal whole-line prefixes, including shorter
// choices. Complete consumes the entire remaining group; partial choices need a
// strictly advancing End and checkpoint. Empty groups may complete at From.
// Output must be frozen/cloneable. A false yield must stop immediately and return
// FitStopped. Returning FitStopped voluntarily is interruption, not exhaustion.
// Call yield synchronously and serially, only during EnumerateParagraph.
type ParagraphFitter interface {
	EnumerateParagraph(context.Context, ParagraphFitRequest, func(ParagraphAlternative) bool) (FitEnumeration, error)
}

// FitError identifies the box at which fitting failed. Box is zero for
// errors without a specific box. Use [errors.Is] or [errors.As] on the cause.
type FitError struct {
	Box BoxID
	Err error
}

// Error describes the failed operation and its box ID.
func (e *FitError) Error() string { return fmt.Sprintf("structural fit box %d: %v", e.Box, e.Err) }

// Unwrap exposes the fitting or service error.
func (e *FitError) Unwrap() error { return e.Err }
func fitError(box BoxID, kind error, message string) error {
	return &FitError{box, fmt.Errorf("%w: %s", kind, message)}
}

// StructuralFitter binds a snapshot of a normalized tree to its services.
// Calls can run concurrently if the services support concurrent use.
type StructuralFitter struct {
	program    *fitProgram
	paragraphs ParagraphFitter
	options    StructuralFitOptions
}

// StructuralFitOptions binds services to a [StructuralFitter]. The fitter
// retains these services. Alternatives and continuations retain only results.
type StructuralFitOptions struct {
	Fragments  FragmenterExecutor // Sequences with an explicit capability.
	Containers ContainerExecutor  // Formatted custom blocks.
	Intrinsic  IntrinsicMeasurer  // Auto-width inline blocks and tables.
	FontSizePx float32            // Fallback for em lengths and visible markers.
	Markers    MarkerMeasurer     // Visible list markers.
}

// NewStructuralFitter snapshots normalized static flow. Supply paragraphs for
// inline groups and table cells. A tree of fixed custom blocks alone accepts nil.
// Inline atomics and native tables stay whole. A custom block can split at the
// boundaries declared by [WithVerticalBreaks] or [NewFragmentSequence].
// Use [NewStructuralFitterWithOptions] when the tree needs additional services.
func NewStructuralFitter(root *LayoutNode, paragraphs ParagraphFitter) (*StructuralFitter, error) {
	return NewStructuralFitterWithOptions(root, paragraphs, StructuralFitOptions{})
}

// NewStructuralFitterWithOptions works like [NewStructuralFitter] with the
// supplied measurement, custom block and fragmentation services. Provide a
// positive fallback font size for em lengths or markers without a source size.
func NewStructuralFitterWithOptions(root *LayoutNode, paragraphs ParagraphFitter, options StructuralFitOptions) (*StructuralFitter, error) {
	if _, err := validateTableTree(root); err != nil {
		return nil, tableFitError(root, err)
	}
	if err := validateCustomTree(root, false); err != nil {
		return nil, err
	}
	if root == nil || !IsBlockLevel(root.Box) || !finite(options.FontSizePx) || options.FontSizePx < 0 {
		return nil, fitError(0, ErrInvalidFit, "block root, paragraph service and valid font size required")
	}
	if nilInterfaceValue(options.Intrinsic) {
		options.Intrinsic = nil
	}
	if nilInterfaceValue(options.Markers) {
		options.Markers = nil
	}
	if err := validateTableResolution(root, ResolveContext{FontSizePx: options.FontSizePx}); err != nil {
		return nil, tableFitError(root, err)
	}
	p, err := snapshotFitProgram(root, options.FontSizePx)
	if err != nil {
		return nil, err
	}
	if nilInterfaceValue(paragraphs) {
		for _, op := range p.ops {
			if op.kind == fitGroup || op.kind == fitTable {
				return nil, fitError(op.box, ErrInvalidFit, "paragraph service required")
			}
		}
	}
	return &StructuralFitter{program: p, paragraphs: paragraphs, options: options}, nil
}

// FitBoundary selects a stop in one immutable fitting program. The zero
// value means no explicit stop. Stopping after a final child also closes
// the ancestors that end at that child.
type FitBoundary struct {
	program *fitProgram
	cut     fitCut
}

// Info returns the structural position of the boundary, or zero for no stop.
func (b FitBoundary) Info() StructuralBoundary { return b.cut.boundary }

// Boundary looks up an optional [FitRequest.Stop] in this fitter. A known
// boundary inside indivisible content or a [ParagraphKeep] returns
// [ErrUnsupportedFit]. An unknown box or edge returns [ErrInvalidFit].
func (f *StructuralFitter) Boundary(box BoxID, edge BoundaryEdge) (FitBoundary, error) {
	if f == nil || f.program == nil {
		return FitBoundary{}, fitError(box, ErrInvalidFit, "invalid fitter")
	}
	if cut, ok := f.program.cuts[fitEdge{box, edge}]; ok && f.program.canEnd(cut.index, ParagraphPosition{}) {
		return FitBoundary{f.program, cut}, nil
	}
	if _, ok := f.program.all[fitEdge{box, edge}]; ok {
		return FitBoundary{}, fitError(box, ErrUnsupportedFit, "cut inside indivisible material")
	}
	return FitBoundary{}, fitError(box, ErrInvalidFit, "unknown boundary")
}

// OpenContainer describes a suspended ancestor. NextChild is its normalized
// child index. Pending flags preserve unconsumed opening/closing edge and margin
// obligations. Actual values are resolved again at the receiving width.
type OpenContainer struct {
	Box                            BoxID
	NextChild                      int
	OpeningPending, ClosingPending bool
}
type fitCursor struct {
	index           int
	custom          CustomBlock
	customProgress  uint64
	point           ParagraphPosition
	checkpoint      FitPayload
	open            []OpenContainer
	locked          []*fitAtomic
	consumedMarkers map[BoxID]bool
	fontSizePx      float32 // retains a fallback supplied when binding a paragraph scope
}

// FitContinuation resumes one immutable program. The zero value starts at
// the beginning. A continuation retains a private tree snapshot and any
// paragraph checkpoint, accepted atomics or fixed custom remainder needed
// to resume. Bind services with [NewStructuralFitterFrom] to reuse the program.
type FitContinuation struct {
	program *fitProgram
	cursor  fitCursor
}

// FitCursorInfo describes the next operation and any suspended containers.
// Keep the [FitContinuation] itself to resume fitting.
type FitCursorInfo struct {
	Next           BoxID
	Paragraph      ParagraphPosition
	CustomProgress uint64 // consumed immediate units of Next, independent of height
	Open           []OpenContainer
	Complete       bool
}

// Valid reports whether c belongs to a program. A completed cursor is valid.
func (c FitContinuation) Valid() bool { return c.program != nil }

// Info returns a copy of the cursor state, including the open container slice.
func (c FitContinuation) Info() FitCursorInfo {
	if !c.Valid() {
		return FitCursorInfo{}
	}
	out := FitCursorInfo{
		Paragraph: c.cursor.point, CustomProgress: c.cursor.customProgress,
		Open: slices.Clone(c.cursor.open), Complete: c.cursor.index == len(c.program.ops),
	}
	if !out.Complete {
		out.Next = c.program.ops[c.cursor.index].box
	}
	return out
}

// FitPosition compares material progression within one program, independently of
// receiving width, line count or occupied extent. It cannot resume a fit.
type FitPosition struct {
	program        *fitProgram
	index          int
	paragraph      ParagraphPosition
	customProgress uint64
}

// FitPositionInfo describes progress at a fragment boundary. Next is zero
// after completion. Paragraph and CustomProgress are local to Next.
type FitPositionInfo struct {
	Next           BoxID
	Paragraph      ParagraphPosition
	CustomProgress uint64 // consumed immediate units of Next, independent of height
	Complete       bool
}

// Info returns the public coordinates of p, or zero for an invalid position.
func (p FitPosition) Info() FitPositionInfo {
	if p.program == nil {
		return FitPositionInfo{}
	}
	info := FitPositionInfo{Paragraph: p.paragraph, CustomProgress: p.customProgress, Complete: p.index == len(p.program.ops)}
	if !info.Complete {
		info.Next = p.program.ops[p.index].box
	}
	return info
}

// Compare returns -1, 0 or 1 in logical flow order. The second result is
// false if either position is invalid or the programs differ.
func (p FitPosition) Compare(q FitPosition) (int, bool) {
	if p.program == nil || p.program != q.program {
		return 0, false
	}
	if c := cmp.Compare(p.index, q.index); c != 0 {
		return c, true
	}
	if c := cmp.Compare(p.customProgress, q.customProgress); c != 0 {
		return c, true
	}
	return p.paragraph.Compare(q.paragraph), true
}

// FitRequest resolves source sizing against Width, the containing width in CSS
// pixels. Ordinary requests enumerate prefixes fitting a finite receiver.
type FitRequest struct {
	Width, Height float32
	// Complete lays out the entire available scope without a height cut or
	// physical bounds rejection. It requires zero Height, Stop, IncludeEmpty
	// and DeferVerticalBounds. Numeric validation and MaxSteps still apply.
	Complete     bool
	Continuation FitContinuation // Zero starts at the beginning of this program.
	Stop         FitBoundary     // Obtain an optional stop with StructuralFitter.Boundary.
	IncludeEmpty bool            // Also yield the unchanged cursor after progressing choices.
	// Zero means no local cap. Structural/atomic steps, table cell measurements
	// and completion requests, and paragraph alternatives count. Cancellation is
	// checked between steps and after callbacks.
	MaxSteps uint64
	// DeferVerticalBounds retains finite fragment geometry whose standalone
	// vertical bounds exceed the receiver. Use only when composing independently
	// rooted fragments in one receiver: adjoining margins can change their final
	// placement. Check the complete composition before accepting it. Horizontal
	// bounds, paragraph height ceilings and indivisible table heights remain checked.
	DeferVerticalBounds bool
}

// ParagraphFragment has its origin at (X,Y) in the receiving rectangle. Output
// belongs to precisely the prefix From..To. Paragraphs returns payload clones.
type ParagraphFragment struct {
	Group, Owner         BoxID
	From, To             ParagraphPosition
	Complete             bool
	X, Y                 float32
	Extent               InlineExtent // allocation, relative to (X,Y)
	TextBounds           Rect         // actual text layout bounds, relative to (X,Y)
	AllowTextOverflow    bool         // copied permission qualified by Owner
	Output               FitPayload
	allowsMarginCollapse bool
	atomics              []AtomicFragment
	firstLine            FirstLineAnchor
	markers              []InlineMarker // newly consumed metrics, frozen for replay
	placements           []MarkerPlacement
	outside              []fitOutsideMarker
}

// ContainerFragment records whether a consumed container has its opening and
// closing in this fragment. Geometry and Edges describe this fragment only;
// consumers apply source paint to these retained borders/content rectangles.
type ContainerFragment struct {
	Box         BoxID
	First, Last bool
	Geometry    LayoutGeometry
	Edges       BoxEdges
}
type fitResult struct {
	customSelections                map[BoxID]CustomSelection
	next                            FitContinuation
	fragments                       []ParagraphFragment
	containers                      []ContainerFragment
	extent                          InlineExtent
	allocationBounds, contentBounds Rect
	progress, stop                  bool
	geometry                        LayoutGeometryTable
	used                            UsedValuesTable
	markers                         MarkerGeometryTable
}

// FitAlternative is an immutable structural fragment and its exact remainder.
// A complete alternative may advance an empty group at zero occupied height;
// a non-progress alternative never consumes material. The zero value is empty.
type FitAlternative struct{ result *fitResult }

// Progress reports whether the fragment consumes material, even at zero height.
func (a FitAlternative) Progress() bool { return a.result != nil && a.result.progress }

// Complete reports whether the program has reached its end.
func (a FitAlternative) Complete() bool { return a.result != nil && a.result.next.Info().Complete }

// StopReached reports whether the requested boundary was reached.
// Without an explicit stop, the boundary is the end of the program.
func (a FitAlternative) StopReached() bool { return a.result != nil && a.result.stop }

// Extent is the nonnegative allocation advance, including structural/atomic/
// marker bounds and margins. Permitted text overflow does not enlarge it.
// ContentBounds retains that overflow for diagnostics and painting.
func (a FitAlternative) Extent() InlineExtent {
	if a.result == nil {
		return InlineExtent{}
	}
	return a.result.extent
}

// End returns a position for comparing how far candidates advance.
func (a FitAlternative) End() FitPosition {
	if a.result == nil {
		return FitPosition{}
	}
	c := a.result.next
	return FitPosition{c.program, c.cursor.index, c.cursor.point, c.cursor.customProgress}
}

// Continuation returns the exact checkpoint for the next [FitRequest].
func (a FitAlternative) Continuation() FitContinuation {
	if a.result == nil {
		return FitContinuation{}
	}
	return a.result.next
}

// Containers returns a copy of the selected containers and their fragment edges.
func (a FitAlternative) Containers() []ContainerFragment {
	if a.result == nil {
		return nil
	}
	return slices.Clone(a.result.containers)
}

// Paragraphs returns the selected paragraphs with cloned output payloads.
// Use [AtomicFragment.Paragraphs] for paragraphs inside inline atomics.
func (a FitAlternative) Paragraphs() []ParagraphFragment {
	if a.result == nil {
		return nil
	}
	return cloneFitParagraphs(a.result.fragments)
}
func cloneFitPayload(v FitPayload) (FitPayload, error) {
	if nilInterfaceValue(v) {
		return nil, nil
	}
	copy := v.Clone()
	if nilInterfaceValue(copy) {
		return nil, fitError(0, ErrFitProtocol, "payload Clone returned nil")
	}
	return copy, nil
}
