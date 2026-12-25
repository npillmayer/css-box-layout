package layout

import (
	"errors"
	"fmt"
	"slices"

	"github.com/npillmayer/css-box-layout/text"
)

// Record the declaration independently of the borrowed children. A caller
// changing their shape before fitting must not change the admission rules.
type paragraphOwnerShape uint8

const (
	unconstrainedOwners paragraphOwnerShape = iota
	generatedOwners
	authoredOwners
	prefixedOwners
)

// WithParagraphKeeps returns a private copy of a normalized authored block
// with break constraints over its direct paragraph owners. The host and
// owners must be static BoxBlock nodes with nonzero source IDs, without
// replacements or visible markers. Each owner must have one anonymous
// inline group, which may be empty. Use the Keeps field of [GeneratedContent]
// for generated paragraphs.
//
// The copy owns its child slice and ranges. It shares the read-only styles
// and descendants, preserving box identities. The caller establishes source
// membership and order. An empty slice leaves the copy unconstrained.
// Invalid input, including an attempt to replace existing ranges, returns
// a [FitError] at the host wrapping [ErrInvalidFit].
func WithParagraphKeeps(host *LayoutNode, keeps []ParagraphKeep) (*LayoutNode, error) {
	return withParagraphKeeps(host, keeps, authoredOwners, nil)
}

// WithParagraphPrefix returns a private copy of an authored host as in
// [WithParagraphKeeps], with one generated paragraph before its owners.
// The first keep must cover the prefix (ordinal 0) and at least the first
// authored paragraph (ordinal 1). The original host remains unchanged.
//
// The prefix is a static anonymous block with one anonymous inline group
// and one nonempty generated text leaf. All three have zero NodeID, a
// common positive font size and otherwise default style. Their BoxIDs must
// be distinct and unused in the fitting tree. The caller supplies the text
// source and establishes its association with the host. The copy borrows
// the prefix and authored owners read-only and owns its child and keep slices.
func WithParagraphPrefix(host, prefix *LayoutNode, keeps []ParagraphKeep) (*LayoutNode, error) {
	return withParagraphKeeps(host, keeps, prefixedOwners, prefix)
}

func withParagraphKeeps(host *LayoutNode, keeps []ParagraphKeep, shape paragraphOwnerShape, prefix *LayoutNode) (*LayoutNode, error) {
	if host == nil {
		return nil, fitError(0, ErrInvalidFit, "paragraph keep host required")
	}
	if host.keepShape != unconstrainedOwners {
		return nil, fitError(host.BoxID, ErrInvalidFit, "host already has paragraph keeps")
	}
	out := *host
	if shape == prefixedOwners {
		out.Children = slices.Concat([]*LayoutNode{prefix}, host.Children)
	} else {
		out.Children = slices.Clone(host.Children)
	}
	out.keepShape = shape
	out.paragraphKeeps = slices.Clone(keeps)
	if err := validateParagraphKeepHost(&out); err != nil {
		return nil, err
	}
	if len(keeps) == 0 {
		out.keepShape = unconstrainedOwners
	}
	return &out, nil
}

// Check every owner, including those outside the ranges. Ordinals are
// meaningful only while the host retains the shape it was built for.
func validateParagraphKeepHost(host *LayoutNode) error {
	keeps := host.paragraphKeeps
	if err := ValidateParagraphKeeps(keeps, len(host.Children)); err != nil {
		return &FitError{host.BoxID, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	if host.Box != BoxBlock || len(host.Children) == 0 {
		return fitError(host.BoxID, ErrInvalidFit, "expected a block host with paragraph owners")
	}
	if host.keepShape == generatedOwners {
		for _, owner := range host.Children {
			if !isInlineOnlyBlockContainer(owner) || owner.Box != BoxAnonymousBlock {
				return fitError(host.BoxID, ErrInvalidFit, "paragraph keeps require direct paragraph owners")
			}
		}
		return nil
	}
	if !authoredKeepBlock(host) {
		return fitError(host.BoxID, ErrInvalidFit, "expected a static authored keep host without a visible marker")
	}
	seen := map[BoxID]bool{host.BoxID: true}
	firstAuthored := 0
	if host.keepShape == prefixedOwners {
		if len(keeps) == 0 || keeps[0].Start != 0 || keeps[0].End < 2 {
			return fitError(host.BoxID, ErrInvalidFit, "keep the prefix with the first authored paragraph")
		}
		if !validParagraphPrefix(host.Children[0], seen) {
			return fitError(host.BoxID, ErrInvalidFit, "expected one generated paragraph at child 0")
		}
		firstAuthored = 1
	}
	for i := firstAuthored; i < len(host.Children); i++ {
		owner := host.Children[i]
		if !isInlineOnlyBlockContainer(owner) || !authoredKeepBlock(owner) || seen[owner.BoxID] {
			return fitError(host.BoxID, ErrInvalidFit, fmt.Sprintf("expected a distinct authored paragraph at child %d", i))
		}
		seen[owner.BoxID] = true
		group := owner.Children[0]
		if group.BoxID == 0 || seen[group.BoxID] || group.FC != FCInline || group.NodeID != 0 ||
			group.Replaced != nil || group.Marker != nil || group.Custom.Valid() {
			return fitError(host.BoxID, ErrInvalidFit, fmt.Sprintf("invalid inline group at child %d", i))
		}
		seen[group.BoxID] = true
		// The prefix comes from another build. Even IDs below an inline
		// style boundary must remain unambiguous in the combined tree.
		if host.keepShape == prefixedOwners && !distinctInlineIDs(group.Children, seen) {
			return fitError(host.BoxID, ErrInvalidFit, fmt.Sprintf("invalid or duplicate inline identity at child %d", i))
		}
	}
	return nil
}

func validParagraphPrefix(owner *LayoutNode, seen map[BoxID]bool) bool {
	if !isInlineOnlyBlockContainer(owner) || owner.Box != BoxAnonymousBlock || owner.FC != FCBlock ||
		owner.Style == nil || !finite(owner.Style.FontSizePx) || owner.Style.FontSizePx <= 0 {
		return false
	}
	group := owner.Children[0]
	if group.FC != FCInline || len(group.Children) != 1 {
		return false
	}
	leaf := group.Children[0]
	if leaf == nil || leaf.Box != BoxText || leaf.FC != FCNone || len(leaf.Children) != 0 ||
		!leaf.GeneratedText || leaf.collapsibleText || leaf.Text.Range.Start >= leaf.Text.Range.End {
		return false
	}
	style := DefaultComputedStyle()
	style.FontSizePx = owner.Style.FontSizePx
	for _, n := range []*LayoutNode{owner, group, leaf} {
		if n.NodeID != 0 || n.BoxID == 0 || seen[n.BoxID] || n.Style == nil || *n.Style != style ||
			n.Replaced != nil || n.Marker != nil || n.Custom.Valid() || n.EstablishesBFC ||
			n.AllowTextOverflow || n.keepShape != unconstrainedOwners {
			return false
		}
		if n != leaf && (n.GeneratedText || n.Text != (text.TextRef{})) {
			return false
		}
		seen[n.BoxID] = true
	}
	return true
}

func distinctInlineIDs(nodes []*LayoutNode, seen map[BoxID]bool) bool {
	for _, n := range nodes {
		if n == nil || n.BoxID == 0 || seen[n.BoxID] {
			return false
		}
		seen[n.BoxID] = true
		if !distinctInlineIDs(n.Children, seen) {
			return false
		}
	}
	return true
}

func authoredKeepBlock(n *LayoutNode) bool {
	if n.Box != BoxBlock || n.FC != FCBlock || n.BoxID == 0 || n.NodeID == 0 ||
		n.Replaced != nil || n.Marker != nil || n.Custom.Valid() {
		return false
	}
	s := styleOrDefault(n.Style)
	return s.Position == PositionStatic && s.Fixed == nil && s.Table == nil && (s.List == nil || s.List.Type == ListMarkerNone)
}

// A malformed declaration can fail a parent or whole-tree check before
// the snapshot reaches its host. Locate it only on this error path,
// retaining the earlier cause. Input may contain cycles.
func locateKeepFailure(root *LayoutNode, cause error) error {
	seen := make(map[*LayoutNode]bool)
	counts := make(map[BoxID]int)
	var prefixed []*LayoutNode
	stack := []*LayoutNode{root}
	for len(stack) != 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n == nil {
			continue
		}
		counts[n.BoxID]++
		if seen[n] {
			continue
		}
		seen[n] = true
		if n.keepShape == authoredOwners || n.keepShape == prefixedOwners {
			if err := validateParagraphKeepHost(n); err != nil {
				var at *FitError
				if errors.As(cause, &at) && at.Box == n.BoxID && errors.Is(cause, ErrInvalidFit) {
					return cause
				}
				return fmt.Errorf("%w: %w", err, cause)
			}
			if n.keepShape == prefixedOwners {
				prefixed = append(prefixed, n)
			}
		}
		stack = append(stack, n.Children...)
	}
	// A prefix may be valid within its host and collide only when the
	// caller installs that host in a larger tree. Its shape is checked above.
	for _, host := range prefixed {
		owner := host.Children[0]
		group := owner.Children[0]
		for _, n := range []*LayoutNode{owner, group, group.Children[0]} {
			if counts[n.BoxID] > 1 {
				return &FitError{host.BoxID, fmt.Errorf("%w: duplicate prefix box %d: %w", ErrInvalidFit, n.BoxID, cause)}
			}
		}
	}
	return cause
}
