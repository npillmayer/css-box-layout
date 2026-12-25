package layout

import (
	"errors"
	"fmt"
	"slices"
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
	if host == nil {
		return nil, fitError(0, ErrInvalidFit, "paragraph keep host required")
	}
	if len(host.paragraphKeeps) != 0 {
		return nil, fitError(host.BoxID, ErrInvalidFit, "host already has paragraph keeps")
	}
	if err := validateParagraphKeepHost(host, keeps, true); err != nil {
		return nil, err
	}
	out := *host
	out.Children = slices.Clone(host.Children)
	out.paragraphKeeps = slices.Clone(keeps)
	out.authoredKeeps = len(keeps) != 0
	return &out, nil
}

// Check every owner, including those outside the ranges. Ordinals are
// meaningful only while the host retains the shape it was built for.
func validateParagraphKeepHost(host *LayoutNode, keeps []ParagraphKeep, authored bool) error {
	if err := ValidateParagraphKeeps(keeps, len(host.Children)); err != nil {
		return &FitError{host.BoxID, fmt.Errorf("%w: %w", ErrInvalidFit, err)}
	}
	if host.Box != BoxBlock || len(host.Children) == 0 {
		return fitError(host.BoxID, ErrInvalidFit, "expected a block host with paragraph owners")
	}
	if !authored {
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
	for i, owner := range host.Children {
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
	}
	return nil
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
	stack := []*LayoutNode{root}
	for len(stack) != 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n == nil || seen[n] {
			continue
		}
		seen[n] = true
		if n.authoredKeeps {
			if err := validateParagraphKeepHost(n, n.paragraphKeeps, true); err != nil {
				var at *FitError
				if errors.As(cause, &at) && at.Box == n.BoxID && errors.Is(cause, ErrInvalidFit) {
					return cause
				}
				return fmt.Errorf("%w: %w", err, cause)
			}
		}
		stack = append(stack, n.Children...)
	}
	return cause
}
