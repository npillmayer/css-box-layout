package layout

import (
	"errors"
	"fmt"
	"slices"

	"github.com/npillmayer/css-box-layout/text"
)

// GeneratedContent supplies one or more paragraphs to an empty static block
// flow or flow-root element. The host retains its source identity and style.
// The builder copies the inputs and creates ordinary paragraph owners.
type GeneratedContent struct {
	Paragraphs []GeneratedParagraph
	Keeps      []ParagraphKeep
}

// GeneratedParagraph describes a single nonempty range of decoded text.
// FontSizePx is positive and SpaceBefore is a nonnegative top margin in CSS
// pixels. Supply normal whitespace with AllowTextOverflow false, or pre with
// AllowTextOverflow true. Only the paragraph owner receives this permission.
type GeneratedParagraph struct {
	Text              text.TextRef
	FontSizePx        float32
	WhiteSpace        text.WhiteSpace
	SpaceBefore       float32
	AllowTextOverflow bool
}

// ParagraphKeep is a nonempty half-open range of zero-based paragraph
// ordinals in one host. Ranges must be ordered and disjoint. Adjacent ranges
// are separate keeps. Structural fitting permits a break before or after
// the range. Each paragraph still wraps at the receiving width.
type ParagraphKeep struct{ Start, End int }

// ErrInvalidGeneratedContent identifies invalid host, paragraph or keep input.
// A failed text read also preserves the reader's error.
var ErrInvalidGeneratedContent = errors.New("invalid generated content")

func validateGeneratedHost(r *RenderNode) error {
	d := r.Display
	if d.Kind != DisplayBox || d.Outer != OuterBlock ||
		(d.Inner != InnerFlow && d.Inner != InnerFlowRoot) || d.ListItem ||
		r.Style != nil && r.Style.Position != PositionStatic || r.Custom.Valid() ||
		r.Text != nil || r.Replaced != nil || len(r.Children()) != 0 {
		return buildError(r.ID, fmt.Errorf("%w: expected an empty static block flow or flow-root host", ErrInvalidGeneratedContent))
	}
	return nil
}

func (b *treeBuilder) buildGeneratedParagraphs(host *LayoutNode, input *GeneratedContent) (*LayoutNode, error) {
	fail := func(err error) (*LayoutNode, error) {
		return nil, buildError(host.NodeID, fmt.Errorf("%w: %w", ErrInvalidGeneratedContent, err))
	}
	if b.ancestry.outsideStaticBlockFlow() || b.ancestry.hoistedOrMarked {
		return fail(errors.New("host requires static block ancestry without visible list markers"))
	}
	if len(input.Paragraphs) == 0 || b.options.ReadText == nil {
		return fail(errors.New("paragraphs and a text reader are required"))
	}
	if err := ValidateParagraphKeeps(input.Keeps, len(input.Paragraphs)); err != nil {
		return nil, buildError(host.NodeID, err)
	}
	if len(input.Keeps) != 0 {
		host.keepShape = generatedOwners
		host.paragraphKeeps = slices.Clone(input.Keeps)
	}
	for i, p := range input.Paragraphs {
		leaf, err := p.textLeaf(b.options)
		if err != nil {
			return fail(fmt.Errorf("paragraph %d: %w", i, err))
		}
		owner := wrapInlineRunAsAnonymousBlock(b.boxIDGen, host.BoxID, []*LayoutNode{leaf})
		group := owner.Children[0]
		leaf.BoxID = b.newChild(group.BoxID)
		group.Style = leaf.Style
		style := *leaf.Style
		style.Margin.Top = Length{Kind: LenPx, Value: p.SpaceBefore}
		owner.Style = &style
		owner.AllowTextOverflow = p.AllowTextOverflow
		host.Children = append(host.Children, owner)
		if b.trace != nil {
			b.trace.generated = append(b.trace.generated, GeneratedParagraphBoxes{
				Host: host.NodeID, HostBox: host.BoxID, Ordinal: i,
				Owner: owner.BoxID, Group: group.BoxID, Leaf: leaf.BoxID,
			})
		}
	}
	return host, nil
}

// ValidateParagraphKeeps checks the ordered, disjoint ranges for count
// paragraphs. Adjacent ranges remain independent. It checks only the
// ranges, so adapters can validate them before allocating text sources.
// A negative count or an invalid range wraps [ErrInvalidGeneratedContent].
func ValidateParagraphKeeps(keeps []ParagraphKeep, count int) error {
	if count < 0 {
		return fmt.Errorf("%w: negative paragraph count", ErrInvalidGeneratedContent)
	}
	end := 0
	for i, k := range keeps {
		if k.Start < end || k.Start >= k.End || k.End > count {
			return fmt.Errorf("%w: invalid keep %d [%d,%d)", ErrInvalidGeneratedContent, i, k.Start, k.End)
		}
		end = k.End
	}
	return nil
}

func (p GeneratedParagraph) textLeaf(opts BuildOptions) (*LayoutNode, error) {
	if p.Text.Range.Start >= p.Text.Range.End {
		return nil, errors.New("nonempty text range required")
	}
	if !finite(p.FontSizePx) || p.FontSizePx <= 0 || !validDimension(p.SpaceBefore) {
		return nil, errors.New("invalid font size or spacing")
	}
	if p.WhiteSpace != text.WhiteSpaceNormal && p.WhiteSpace != text.WhiteSpacePre ||
		p.AllowTextOverflow != (p.WhiteSpace == text.WhiteSpacePre) {
		return nil, errors.New("invalid whitespace or overflow policy")
	}
	leaf, err := readTextLeaf(p.Text, "", opts, p.WhiteSpace)
	if err != nil {
		return nil, err
	}
	if leaf.collapsibleText {
		return nil, errors.New("paragraph collapses entirely")
	}
	style := DefaultComputedStyle()
	style.FontSizePx, style.WhiteSpace = p.FontSizePx, p.WhiteSpace
	leaf.Style, leaf.GeneratedText = &style, true
	return leaf, nil
}
