package layout

import (
	"fmt"

	"github.com/npillmayer/css-box-layout/text"
	"golang.org/x/net/html"
)

// BuildOptions supplies read-only access to text external to the render tree.
type BuildOptions struct {
	// ReadText returns exactly the UTF-8 bytes referenced by ref. When nil,
	// HTML.Data must contain exactly that referenced range (not the whole source).
	// Generated paragraphs have no HTML text node and always require ReadText.
	// Errors, invalid UTF-8 and incorrect lengths fail the build without a tree.
	ReadText func(ref text.TextRef) (string, error)
}

// LayoutTrees separates normal-flow input from fixed roots. IDs are unique
// across both branches of one build. Fixed roots are in source preorder;
// nested fixed boxes are separate roots, not children of another fixed root.
// Nodes, styles and child/root slices must remain read-only after publication.
// A separate build has a separate BoxID domain, even for identical source IDs.
type LayoutTrees struct {
	Flow  *LayoutNode
	Fixed []*LayoutNode
}

type treeBuilder struct {
	*boxIDGen
	options  BuildOptions
	fixed    []*LayoutNode
	trace    *normalizationTrace
	ancestry buildAncestry
}

// Follow source ancestry before normalization can hoist blocks or divert fixed
// roots. Each recursive builder restores the context on return.
type buildAncestry struct {
	atomicOrPositioned bool
	inline, cell       bool
	// Remains true through intervening blocks, even when inline resets.
	hoistedOrMarked bool
}

func (a buildAncestry) outsideStaticBlockFlow() bool {
	return a.atomicOrPositioned || a.inline || a.cell
}

// BuildLayoutTrees normalizes a render subtree and diverts fixed boxes before
// normal-flow grouping, without mutating input. Static roots follow the same
// restrictions as BuildLayoutTree. A non-replaced fixed element may use any
// supported display pair and produces a fixed-only result with Flow == nil.
// Nil or display:none input produces an empty result. Errors return nil, never
// partial branches. Fixed sizing and placement are not implemented by this pass.
// Every returned error is a *BuildError with the input root's source identity.
func BuildLayoutTrees(renderRoot *RenderNode, opts BuildOptions) (trees *LayoutTrees, err error) {
	return buildLayoutTrees(renderRoot, opts, nil)
}

func buildLayoutTrees(renderRoot *RenderNode, opts BuildOptions, trace *normalizationTrace) (trees *LayoutTrees, err error) {
	if renderRoot == nil {
		return &LayoutTrees{}, nil
	}
	defer func() { err = buildRootError(renderRoot.ID, err) }()
	if renderRoot.HTMLNode() == nil || renderRoot.HTMLNode().Type != html.ElementNode {
		return nil, buildError(renderRoot.ID, fmt.Errorf("%w: expected an HTML element", ErrInvalidRoot))
	}
	if err := validateRenderNode(renderRoot); err != nil {
		return nil, err
	}
	if renderRoot.Display.Kind == DisplayNone {
		return &LayoutTrees{}, nil
	}
	if renderRoot.Display.Kind == DisplayInternal {
		return nil, buildError(renderRoot.ID, fmt.Errorf("%w: %w: internal table role cannot be a root", ErrInvalidRoot, ErrInvalidTable))
	}
	style, err := buildStyle(renderRoot, 0, text.WhiteSpaceNormal)
	if err != nil {
		return nil, err
	}
	gen := &treeBuilder{boxIDGen: newBoxIDGen(), options: opts, trace: trace}
	rootID := gen.newRoot(renderRoot.ID)
	var root *LayoutNode
	if renderRoot.Custom.Valid() {
		root, err = buildCustomNode(renderRoot, rootID, style)
	} else if renderRoot.Display.Inner == InnerTable {
		root, err = gen.buildTableNode(renderRoot, BoxTable, rootID, style)
	} else if style.Position == PositionFixed {
		err = gen.divertFixed(renderRoot, rootID, style)
	} else {
		if renderRoot.Replaced != nil || renderRoot.Display.Outer != OuterBlock {
			return nil, buildError(renderRoot.ID, fmt.Errorf("%w: expected a non-replaced block flow or block flow-root element, got %s", ErrInvalidRoot, renderRoot.Display))
		}
		root, err = buildBlockContainerWithStyle(gen, renderRoot, BoxBlock, rootID, style)
	}
	if err != nil {
		return nil, err
	}
	if gen.err != nil {
		return nil, gen.err
	}
	if root != nil {
		gen.trace.record(renderRoot.ID, root)
	}
	return &LayoutTrees{Flow: root, Fixed: gen.fixed}, nil
}

func (b *treeBuilder) divertFixed(r *RenderNode, id BoxID, style *ComputedStyle) error {
	if r.Replaced != nil {
		return buildError(r.ID, fmt.Errorf("%w: fixed replaced elements", ErrUnsupportedPosition))
	}
	// Reserve the source-order slot before discovering nested fixed roots.
	index := len(b.fixed)
	b.fixed = append(b.fixed, nil)
	root, err := buildBlockContainerWithStyle(b, r, BoxBlock, id, style)
	if err != nil {
		return err
	}
	b.fixed[index] = root
	b.trace.record(r.ID, root)
	return nil
}
