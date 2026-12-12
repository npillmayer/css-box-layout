package layout

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
)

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
	FitExhausted FitEnumeration = iota + 1
	FitStopped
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
type FitError struct {
	Box BoxID
	Err error
}

func (e *FitError) Error() string { return fmt.Sprintf("structural fit box %d: %v", e.Box, e.Err) }
func (e *FitError) Unwrap() error { return e.Err }
func fitError(box BoxID, kind error, message string) error {
	return &FitError{box, fmt.Errorf("%w: %s", kind, message)}
}

type fitOpKind uint8

const (
	fitEnter fitOpKind = iota
	fitGroup
	fitExit
	fitCustom
	fitTable // One indivisible operation; its internal boundaries are provenance only.
)

type fitOp struct {
	kind       fitOpKind
	box, owner BoxID
}
type fitEdge struct {
	box  BoxID
	edge BoundaryEdge
}
type fitCut struct {
	index    int
	boundary StructuralBoundary
}
type fitProgram struct {
	root BoxID
	// Nonzero for a detached paragraph. Its undecorated owner is private scratch
	// structure, excluded from published geometry and container occurrences.
	paragraphOwner BoxID
	// Source-font context survives projection into a child subtree.
	fontSizePx  float32
	ops         []fitOp
	cuts        map[fitEdge]fitCut
	all         map[fitEdge]StructuralBoundary
	tree        *LayoutNode
	nodes       map[BoxID]*LayoutNode
	atomics     map[BoxID][]BoxID
	markers     map[BoxID]fitMarker
	markerFonts map[BoxID]float32 // source item, including items outside a paragraph envelope
	markerOrder []BoxID
}

func (p *fitProgram) start() fitCursor {
	if p.paragraphOwner != 0 {
		return fitCursor{index: 1, open: []OpenContainer{{Box: p.paragraphOwner, OpeningPending: true, ClosingPending: true}}}
	}
	return fitCursor{}
}

// StructuralFitter binds one immutable structural snapshot to one paragraph
// service. Concurrent calls require concurrency-safe execution services;
// all core traversal scratch is local to Enumerate.
type StructuralFitter struct {
	program    *fitProgram
	paragraphs ParagraphFitter
	options    StructuralFitOptions
}

// StructuralFitOptions supplies intrinsic measurement for auto-width atomics/tables,
// visible-marker metrics, custom-container execution and a source-font fallback.
// Services never enter results.
type StructuralFitOptions struct {
	Fragments  FragmenterExecutor // optional per-call fixed-geometry fragmenter
	Containers ContainerExecutor
	Intrinsic  IntrinsicMeasurer
	FontSizePx float32
	Markers    MarkerMeasurer
}

// NewStructuralFitter snapshots normalized static flow. It supports resolved
// CSS widths/edges, margin collapse, indivisible atomics, tables and custom blocks.
// A paragraph service is required only if the scope has paragraph/table operations. Use
// NewStructuralFitterWithOptions for auto-width intrinsics or visible markers.
func NewStructuralFitter(root *LayoutNode, paragraphs ParagraphFitter) (*StructuralFitter, error) {
	return NewStructuralFitterWithOptions(root, paragraphs, StructuralFitOptions{})
}

// NewStructuralFitterWithOptions supplies optional intrinsic/marker measurement
// and a source-font fallback. Em lengths and visible markers need a positive font.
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

// FitBoundary is qualified by its immutable program, not just a numeric BoxID. The zero
// value means no explicit stop. After-cuts include any closing ancestors whose
// last child was consumed; they cannot defer an edge-only closing fragment.
type FitBoundary struct {
	program *fitProgram
	cut     fitCut
}

func (b FitBoundary) Info() StructuralBoundary { return b.cut.boundary }
func (f *StructuralFitter) Boundary(box BoxID, edge BoundaryEdge) (FitBoundary, error) {
	if f == nil || f.program == nil {
		return FitBoundary{}, fitError(box, ErrInvalidFit, "invalid fitter")
	}
	if cut, ok := f.program.cuts[fitEdge{box, edge}]; ok {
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

// FitContinuation is opaque resumption authority for one immutable program. Zero
// starts at the beginning. It retains a private structural snapshot, never caller nodes or the paragraph
// service; its checkpoint payload obeys FitPayload's snapshot contract. It keeps
// only consumed atomic realizations needed to validate this group's prefix.
type FitContinuation struct {
	program *fitProgram
	cursor  fitCursor
}
type FitCursorInfo struct {
	Next           BoxID
	Paragraph      ParagraphPosition
	CustomProgress uint64 // consumed immediate units of Next, independent of height
	Open           []OpenContainer
	Complete       bool
}

func (c FitContinuation) Valid() bool { return c.program != nil }
func (c FitContinuation) Info() FitCursorInfo {
	if !c.Valid() {
		return FitCursorInfo{}
	}
	out := FitCursorInfo{Paragraph: c.cursor.point, CustomProgress: c.cursor.customProgress, Open: slices.Clone(c.cursor.open), Complete: c.cursor.index == len(c.program.ops)}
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
type FitPositionInfo struct {
	Next           BoxID
	Paragraph      ParagraphPosition
	CustomProgress uint64 // consumed immediate units of Next, independent of height
	Complete       bool
}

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
	Continuation FitContinuation
	Stop         FitBoundary
	IncludeEmpty bool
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
	customs                         map[BoxID]Box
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

func (a FitAlternative) Progress() bool    { return a.result != nil && a.result.progress }
func (a FitAlternative) Complete() bool    { return a.result != nil && a.result.next.Info().Complete }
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
func (a FitAlternative) End() FitPosition {
	if a.result == nil {
		return FitPosition{}
	}
	c := a.result.next
	return FitPosition{c.program, c.cursor.index, c.cursor.point, c.cursor.customProgress}
}
func (a FitAlternative) Continuation() FitContinuation {
	if a.result == nil {
		return FitContinuation{}
	}
	return a.result.next
}
func (a FitAlternative) Containers() []ContainerFragment {
	if a.result == nil {
		return nil
	}
	return slices.Clone(a.result.containers)
}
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
