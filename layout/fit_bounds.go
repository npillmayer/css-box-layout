package layout

import "fmt"

// fragmentBounds accumulates the physical allocation and the extra space
// occupied by text. Only allocation advances the flow cursor. A failed fit
// still needs complete bounds for callers requesting whole-scope layout.
type fragmentBounds struct {
	req                 FitRequest
	allocation, content boundsUnion
	extent              InlineExtent
	fits                bool
}

func (result *fitResult) checkBounds(root BoxID, req FitRequest) (bool, error) {
	// Root margins never collapse across frames. Seed the advance with those
	// margins, then include descendants that extend beyond a signed margin.
	frame := result.geometry[root].Frame
	margin := result.used[root].Margin
	b := fragmentBounds{req: req, fits: true}
	if err := b.include(Rect{
		W: max(float32(0), frame.X+frame.W+margin.Right),
		H: max(float32(0), frame.Y+frame.H+margin.Bottom),
	}); err != nil {
		return false, err
	}
	for _, g := range result.geometry {
		if err := b.includeRelative(g.Frame, g.RelativeTo, result.geometry); err != nil {
			return false, err
		}
	}
	if err := b.includeParagraphs(result); err != nil {
		return false, err
	}
	for _, marker := range result.markers {
		if err := validateMarkerGeometry(marker, result.geometry); err != nil {
			return false, err
		}
		if err := b.includeRelative(marker.Rect, marker.RelativeTo, result.geometry); err != nil {
			return false, err
		}
	}
	for id, selection := range result.customSelections {
		x, y := fitContentOrigin(id, result.geometry)
		if err := b.includeCustom(selection.Box(), float64(x), float64(y)); err != nil {
			return false, err
		}
	}

	var err error
	result.extent = b.extent
	result.allocationBounds, err = b.allocation.rect()
	if err != nil {
		return false, err
	}
	result.contentBounds, err = b.content.rect()
	if err != nil {
		return false, err
	}
	return b.fits && b.extent.W <= req.Width && (req.DeferVerticalBounds || b.extent.H <= req.Height), nil
}

func (b *fragmentBounds) includeRelative(rect Rect, parent BoxID, geometry LayoutGeometryTable) error {
	x, y := fitContentOrigin(parent, geometry)
	rect.X += x
	rect.Y += y
	return b.include(rect)
}

func (b *fragmentBounds) include(rect Rect) error {
	if err := b.allocation.add(rect, 0, 0); err != nil {
		return err
	}
	if err := b.content.add(rect, 0, 0); err != nil {
		return err
	}
	if rect.X < 0 || !b.req.DeferVerticalBounds && rect.Y < 0 {
		b.fits = false
	}
	b.extent.W = max(b.extent.W, rect.X+rect.W)
	b.extent.H = max(b.extent.H, rect.Y+rect.H)
	return nil
}

func (b *fragmentBounds) includeParagraphs(result *fitResult) error {
	for i := range result.fragments {
		p := &result.fragments[i]
		p.X, p.Y = fitContentOrigin(p.Owner, result.geometry)
		if err := b.includeParagraph(*p, result.used[p.Owner].ContentWidth); err != nil {
			return err
		}
		for _, a := range p.atomics {
			// Translate a copy. The same frozen interior can participate in
			// several candidates at different receiver-relative origins.
			for _, inner := range a.interior.paragraphs {
				inner.X, inner.Y = fitContentOrigin(inner.Owner, result.geometry)
				if err := b.includeParagraph(inner, result.used[inner.Owner].ContentWidth); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (b *fragmentBounds) includeParagraph(p ParagraphFragment, width float32) error {
	if err := b.include(Rect{p.X, p.Y, p.Extent.W, p.Extent.H}); err != nil {
		return err
	}
	text := p.TextBounds
	if err := b.content.add(text, float64(p.X), float64(p.Y)); err != nil {
		return err
	}
	// Atomic interiors were completed without finite checks. Restore each
	// paragraph's own overflow policy even if the outer owner allows overflow.
	if p.Extent.W > width || !p.AllowTextOverflow && !textFitsWidth(text, width) {
		b.fits = false
	}
	left, top := float64(p.X)+float64(text.X), float64(p.Y)+float64(text.Y)
	right, bottom := left+float64(text.W), top+float64(text.H)
	if !p.AllowTextOverflow && (left < 0 || right > float64(b.req.Width)) {
		b.fits = false
	}
	if !b.req.DeferVerticalBounds && (top < 0 || bottom > float64(b.req.Height)) {
		b.fits = false
	}
	return nil
}

func (b *fragmentBounds) includeCustom(box Box, x, y float64) error {
	// The wrapper already contributes its advance. Check retained descendants
	// at their original precision without growing the wrapper.
	if err := box.includeBounds(&b.allocation, &b.content, x, y); err != nil {
		return fmt.Errorf("%w: custom bounds: %w", ErrInvalidFit, err)
	}
	if !boxFitsAt(box, b.req.Width, b.req.Height, x, y, b.req.DeferVerticalBounds) {
		b.fits = false
	}
	return nil
}
