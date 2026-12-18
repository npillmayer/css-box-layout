package layout

import (
	"github.com/npillmayer/css-box-layout/text"
	"golang.org/x/net/html"
)

// NodeID identifies a render node in the caller's source. Zero is valid.
// A split inline can produce several boxes with the same NodeID.
type NodeID uint64

// ReplacedContent is an explicitly sized, non-text inline leaf. Width comes
// from Style.Width (fixed px); Height is content height in CSS pixels.
// Payload ownership stays with the adapter/renderer. Zero dimensions are valid.
type ReplacedContent struct{ Height float32 }

// RenderNode is the adapter's render-tree projection for both layout builders.
// HTML must identify an element or text node; other DOM nodes are filtered by
// the adapter. Display must be explicit for elements and zero for text nodes.
type RenderNode struct {
	Custom CustomBlock // typed admission; no source children
	// Generated supplies paragraph children for an empty static block.
	// The adapter owns the text and must supply BuildOptions.ReadText.
	Generated *GeneratedContent
	Replaced  *ReplacedContent
	ID        NodeID
	HTML      *html.Node
	Display   Display
	Styles    map[string]string // adapter metadata; display and box-value strings are rejected
	// Style is a complete typed box style. Nil selects defaults and inherits
	// the source parent's white-space and font size.
	// List items require explicit Style.List; other nodes must leave it nil.
	// Table principals require explicit Style.Table; other nodes leave it nil.
	// FontSizePx == 0 inherits the source parent's size or ResolveContext fallback.
	Style *ComputedStyle
	// Text identifies source bytes for a text node. The adapter owns source lookup.
	// ReadText in BuildOptions supplies that range when HTML.Data does not.
	Text          *text.TextRef
	ChildrenNodes []*RenderNode
}

// Children returns the borrowed child slice in source order, or nil for a nil node.
func (r *RenderNode) Children() []*RenderNode {
	if r == nil {
		return nil
	}
	return r.ChildrenNodes
}

// HTMLNode returns the underlying HTML node, or nil for a nil receiver.
func (r *RenderNode) HTMLNode() *html.Node {
	if r == nil {
		return nil
	}
	return r.HTML
}

// Check the projection before suppression, fixed diversion or specialized
// builders can bypass ordinary block construction.
func validateRenderNode(r *RenderNode) error {
	if err := validateRenderDisplay(r); err != nil {
		return err
	}
	if r.Generated != nil {
		return validateGeneratedHost(r)
	}
	return nil
}
