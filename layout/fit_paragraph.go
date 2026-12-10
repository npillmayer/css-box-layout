package layout

import "fmt"

// NewParagraphContinuation snapshots the whole paragraph of a normalized
// normal-flow block owner. The owner must have exactly one anonymous inline
// group. No services are called. Bind the returned program with
// NewStructuralFitterFrom to fill the paragraph independently.
//
// The group and source owner identities remain unchanged. Receiving width is
// the paragraph's line measure: owner width, margins, padding and borders do not
// apply. The private undecorated owner is never published as selected material.
func NewParagraphContinuation(owner *LayoutNode) (FitContinuation, error) {
	p, err := snapshotParagraphProgram(owner, 0)
	if err != nil {
		return FitContinuation{}, err
	}
	return FitContinuation{p, p.start()}, nil
}

// ParagraphChild extracts the exact available immediate paragraph group of a
// block program. It preserves the opaque paragraph checkpoint, within-offset
// progress and accepted atomic interiors, without invoking services. Consumed
// groups, nonchildren and paragraph programs fail. The result has a new program
// identity, bound explicitly through NewStructuralFitterFrom.
func (c FitContinuation) ParagraphChild(child BoxID) (FitContinuation, error) {
	if !c.Valid() || c.program.paragraphOwner != 0 {
		return FitContinuation{}, fitError(child, ErrInvalidFit, "block continuation required")
	}
	p := c.program
	if p.tree.Box == BoxTable {
		return FitContinuation{}, fitError(child, ErrUnsupportedFit, "table cell paragraphs cannot be detached")
	}
	if len(p.tree.Children) != 1 || p.tree.Children[0].BoxID != child || p.tree.Children[0].Box != BoxAnonymousInline {
		return FitContinuation{}, fitError(child, ErrInvalidFit, "immediate paragraph group required")
	}
	start := p.cuts[fitEdge{child, BoundaryBefore}].index
	if c.cursor.index > start {
		return FitContinuation{}, fitError(child, ErrInvalidFit, "paragraph is consumed")
	}
	font := p.fontSizePx
	if c.cursor.fontSizePx > 0 {
		font = c.cursor.fontSizePx
	}
	q, err := snapshotParagraphProgram(p.tree, font)
	if err != nil {
		return FitContinuation{}, err
	}
	cursor := q.start()
	if c.cursor.index == start {
		cursor.point, cursor.checkpoint, cursor.locked = c.cursor.point, c.cursor.checkpoint, c.cursor.locked
	}
	for item := range q.markerFonts {
		if font, ok := p.markerFonts[item]; ok {
			q.markerFonts[item] = font
		}
	}
	cursor.consumedMarkers = q.retainedMarkers(c.cursor.consumedMarkers)
	return FitContinuation{q, cursor}, nil
}

func snapshotParagraphProgram(owner *LayoutNode, fallbackFont float32) (*fitProgram, error) {
	if err := rejectTableFit(owner); err != nil {
		return nil, err
	}
	if owner == nil || !IsBlockLevel(owner.Box) || len(owner.Children) != 1 || owner.Children[0] == nil || owner.Children[0].Box != BoxAnonymousInline {
		return nil, fitError(0, ErrInvalidFit, "normal-flow owner with one paragraph group required")
	}
	if err := validateListNode(owner); err != nil {
		return nil, &FitError{owner.BoxID, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	var detached *MarkerOccurrence
	if leaf := firstInsideLeaf(owner); owner.Box == BoxAnonymousBlock && leaf != nil && leaf.Box == BoxMarker {
		detached = leaf.Marker
	}
	if err := validateMarkerTreesWithDetached(detached, owner); err != nil {
		return nil, &FitError{owner.BoxID, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	// Preserve source typography, replacing only the owner's layout role. The
	// snapshot owns this envelope and all descendants; caller nodes stay intact.
	envelope := *owner
	source := styleOrDefault(owner.Style)
	if err := validateComputedStyle(source); err != nil {
		return nil, &FitError{owner.BoxID, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	if source.Position != PositionStatic {
		return nil, fitError(owner.BoxID, ErrUnsupportedFit, "positioned paragraph owner")
	}
	style := DefaultComputedStyle()
	style.FontSizePx, style.WhiteSpace = source.FontSizePx, source.WhiteSpace
	envelope.Marker = nil
	if source.List != nil && source.List.Type != ListMarkerNone && source.List.Position == ListPositionInside {
		style.List, envelope.Marker = source.List, owner.Marker
	}
	envelope.Style = &style
	p, err := snapshotFitProgramWithDetached(&envelope, fallbackFont, detached)
	if err != nil {
		return nil, err
	}
	p.paragraphOwner, p.root = owner.BoxID, owner.Children[0].BoxID
	base := p.all[fitEdge{p.root, BoundaryBefore}].Order
	for edge, boundary := range p.all {
		if edge.box == owner.BoxID {
			delete(p.all, edge)
			delete(p.cuts, edge)
			continue
		}
		boundary.Root, boundary.Order = p.root, boundary.Order-base+1
		p.all[edge] = boundary
		if cut, ok := p.cuts[edge]; ok {
			cut.boundary = boundary
			p.cuts[edge] = cut
		}
	}
	return p, nil
}
