package layout

import (
	"fmt"
	"slices"
)

// These private facts back the checked public BoxAttachment boundary. They retain
// neutral information needed by adapters/fitting, independently of paint/font
// implementations or source nodes. A source scope is an opaque non-zero-sized
// identity, with no back-reference to a document or execution service.
type boxSourceScope struct{ token byte }

type boxSourceRef struct {
	scope *boxSourceScope
	local BoxID
}

type boxAllocation struct {
	source boxSourceRef
	bounds Rect
	x, y   float64
}

// Geometry is relative to the retained Box. TextBounds is local to (x,y).
// Keep ownerWidth and the exact owner's permission even though complete
// composition does not perform finite fitting. An enclosing owner's permission
// cannot replace these facts or enlarge another owner's allocation.
type boxParagraph struct {
	owner             boxSourceRef
	x, y              float32
	extent            InlineExtent
	textBounds        Rect
	ownerWidth        float32
	allowTextOverflow bool
}

type boxRetained struct {
	allocations []boxAllocation
	paragraphs  []boxParagraph
	output      FitPayload
}

func (r boxRetained) validate() error {
	for _, a := range r.allocations {
		if a.source.scope == nil || !validBoundsRect(a.bounds) || !finiteCSS(a.x) || !finiteCSS(a.y) {
			return fmt.Errorf("invalid retained allocation or source qualification")
		}
	}
	for _, p := range r.paragraphs {
		if p.owner.scope == nil || !finite(p.x) || !finite(p.y) ||
			!finite(p.ownerWidth) || p.ownerWidth < 0 ||
			!validBoundsRect(Rect{W: p.extent.W, H: p.extent.H}) || !validBoundsRect(p.textBounds) {
			return fmt.Errorf("invalid retained paragraph or owner qualification")
		}
		// Native paragraph facts obey the existing vertical extent contract.
		// Horizontal permission remains an owner-specific fact for later fitting.
		if _, err := paragraphTextBounds(p.extent, &p.textBounds); err != nil {
			return fmt.Errorf("retained paragraph: %w", err)
		}
	}
	return nil
}

// retainedCopy is a detached snapshot for internal inspection/adaptation.
// Immutable native identity tokens are shared; output follows FitPayload's clone
// contract. It contains no resumable Content checkpoint or input tree.
func (b Box) retainedCopy() (boxRetained, error) {
	if !b.Valid() {
		return boxRetained{}, nil
	}
	r := b.data.retained
	r.allocations = slices.Clone(r.allocations)
	r.paragraphs = slices.Clone(r.paragraphs)
	output, err := cloneFitPayload(r.output)
	if err != nil {
		return boxRetained{}, invalidBox(err)
	}
	r.output = output
	return r, nil
}

// Source identity and presentation identity are different. Reusing the same
// child, including a shared composite subtree, preserves its source identity
// while each full root-qualified placement path identifies an occurrence.
// This key is internal and never establishes logical consumption or permission
// to duplicate source content; that authority belongs to the content adapter.
type boxOccurrence struct {
	root *boxData
	path []int
}

func occurrenceAt(root Box, path []int) boxOccurrence {
	return boxOccurrence{root: root.data, path: slices.Clone(path)}
}

func (o boxOccurrence) equal(other boxOccurrence) bool {
	return o.root == other.root && slices.Equal(o.path, other.path)
}
