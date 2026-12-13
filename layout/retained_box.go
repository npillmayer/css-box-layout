package layout

import (
	"fmt"
	"slices"
)

// BoxSourceScope qualifies local source IDs without retaining a source tree.
// Copies share identity. The zero value is invalid. Adapters allocate one scope
// per source/build namespace and preserve it across preparations and trials.
type BoxSourceScope struct{ token *boxSourceScope }

// NewBoxSourceScope creates a distinct namespace for one build’s local IDs.
func NewBoxSourceScope() BoxSourceScope { return BoxSourceScope{&boxSourceScope{}} }

// Valid reports whether the scope has been initialized.
func (s BoxSourceScope) Valid() bool { return s.token != nil }

// Ref qualifies a local identifier. It is not logical consumption authority.
func (s BoxSourceScope) Ref(id BoxID) BoxSourceRef {
	return BoxSourceRef{boxSourceRef{scope: s.token, local: id}}
}

// BoxSourceRef is comparable source identity, independent of placement identity.
// Neither the reference nor its scope has a back-reference to source material.
type BoxSourceRef struct{ ref boxSourceRef }

// Valid reports whether r belongs to an initialized source scope.
func (r BoxSourceRef) Valid() bool { return r.ref.scope != nil }

// ID returns the local identifier. Compare the full reference across builds.
func (r BoxSourceRef) ID() BoxID { return r.ref.local }

// Scope returns the namespace that qualifies the local identifier.
func (r BoxSourceRef) Scope() BoxSourceScope { return BoxSourceScope{r.ref.scope} }

// RetainedAllocation is an actual structural/atomic allocation in Box-local
// coordinates. It must not be a previously rounded aggregate bounds rectangle.
type RetainedAllocation struct {
	Source BoxSourceRef
	Bounds Rect
	// X/Y retain accumulated native parent origins before float32 publication.
	// Bounds keeps the original published local rectangle.
	X, Y float64
}

// RetainedParagraph preserves an exact owner's allocation and text-fit facts.
// X/Y are Box-local; TextBounds is paragraph-local. OwnerWidth and permission
// describe this owner, never an enclosing or neighboring allocation.
type RetainedParagraph struct {
	Owner             BoxSourceRef
	X, Y              float32
	Extent            InlineExtent
	TextBounds        Rect
	OwnerWidth        float32
	AllowTextOverflow bool
}

// BoxAttachment is a neutral adapter snapshot. Payload must follow FitPayload's
// clone contract and retain only detached source facts and immutable resources,
// never source/layout nodes, checkpoints, fitters, services or preparation state.
// It supplies no asserted aggregate bounds or logical consumption authority.
type BoxAttachment struct {
	Allocations []RetainedAllocation
	Paragraphs  []RetainedParagraph
	Payload     FitPayload
}

// NewRetainedBox is the checked native-adapter boundary. It uses Compose's
// allocation/placement rules and snapshots the attachment before publication.
// Ordinary manual composition should use Compose. Payload cloning must be
// effect-free; errors publish no Box and preserve the original cause.
func NewRetainedBox(spec CompositionSpec, attachment BoxAttachment) (Box, error) {
	r := boxRetained{output: attachment.Payload}
	for _, a := range attachment.Allocations {
		r.allocations = append(r.allocations, boxAllocation{source: a.Source.ref, bounds: a.Bounds, x: a.X, y: a.Y})
	}
	for _, p := range attachment.Paragraphs {
		r.paragraphs = append(r.paragraphs, boxParagraph{owner: p.Owner.ref, x: p.X, y: p.Y,
			extent: p.Extent, textBounds: p.TextBounds, ownerWidth: p.OwnerWidth, allowTextOverflow: p.AllowTextOverflow})
	}
	return composeBox(spec, r)
}

// Attachment returns a detached snapshot of this Box's own adapter facts and a
// cloned payload. Descendant attachments remain on their respective children.
// A plain composition has an empty attachment; an invalid Box returns an error.
func (b Box) Attachment() (BoxAttachment, error) {
	if !b.Valid() {
		return BoxAttachment{}, invalidBox(fmt.Errorf("invalid receiver"))
	}
	r, err := b.retainedCopy()
	if err != nil {
		return BoxAttachment{}, err
	}
	a := BoxAttachment{Payload: r.output}
	for _, v := range r.allocations {
		a.Allocations = append(a.Allocations, RetainedAllocation{Source: BoxSourceRef{v.source}, Bounds: v.bounds, X: v.x, Y: v.y})
	}
	for _, p := range r.paragraphs {
		a.Paragraphs = append(a.Paragraphs, RetainedParagraph{BoxSourceRef{p.owner}, p.x, p.y,
			p.extent, p.textBounds, p.ownerWidth, p.allowTextOverflow})
	}
	return a, nil
}

// BoxOccurrence qualifies a full placement path by its containing root.
// It is presentation identity, never source coverage or resumption authority.
type BoxOccurrence struct{ value boxOccurrence }

// Valid reports whether o identifies a placement in a tree.
func (o BoxOccurrence) Valid() bool { return o.value.root != nil }

// Equal reports whether both occurrences have the same valid root and path.
func (o BoxOccurrence) Equal(p BoxOccurrence) bool {
	return o.Valid() && p.Valid() && o.value.equal(p.value)
}

// Path returns a copy of the zero-based child indices from the root to o.
// The root has an empty path.
func (o BoxOccurrence) Path() []int { return slices.Clone(o.value.path) }

// BoxVisit describes one occurrence in declaration order. X/Y accumulate the
// published local placements in float64; consumers perform their own checked
// coordinate publication or unit conversion. The values may be retained.
type BoxVisit struct {
	Box        Box
	X, Y       float64
	Occurrence BoxOccurrence
}

// WalkBox visits the root and every nested occurrence in declared preorder.
// Reusing a subtree visits it once per placement, with distinct full paths.
// Callback errors stop traversal unchanged; no layout or payload clone occurs.
func WalkBox(root Box, visit func(BoxVisit) error) error {
	if !root.Valid() || visit == nil {
		return invalidBox(fmt.Errorf("valid root and callback required"))
	}
	return walkBox(root, func(b Box, x, y float64, path []int) error {
		return visit(BoxVisit{b, x, y, BoxOccurrence{occurrenceAt(root, path)}})
	})
}
