package layout

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"
)

// Capability identifies an immutable extension declaration, never an executing
// callback. Equal names do not imply compatible capabilities. Copies preserve
// identity; the zero value is invalid. No registry or execution state is retained.
type Capability struct{ id *capabilityIdentity }
type capabilityIdentity struct{ name string }

// NewCapability makes a fresh identity with a nonblank UTF-8 diagnostic name.
func NewCapability(name string) (Capability, error) {
	if strings.TrimSpace(name) == "" || !utf8.ValidString(name) {
		return Capability{}, ErrInvalidCapability
	}
	return Capability{&capabilityIdentity{name}}, nil
}

// Valid reports whether c was created by [NewCapability].
func (c Capability) Valid() bool { return c.id != nil }

// Name returns the diagnostic name, or an empty string for a zero capability.
func (c Capability) Name() string {
	if c.id == nil {
		return ""
	}
	return c.id.name
}

// Extension errors can be classified with [errors.Is].
var (
	ErrInvalidCapability     = errors.New("invalid or unbound extension capability")
	ErrUnsupportedCapability = errors.New("unsupported extension capability")
	ErrExtensionCycle        = errors.New("recursive extension dependency")
	ErrWorkLimit             = errors.New("shared layout work limit exceeded")
)

// ExtensionError preserves the invoked capability and original cause. Content
// adapters may retain more precise source/generated-origin errors beneath it.
type ExtensionError struct {
	Capability Capability
	Op         string
	Err        error
}

// Error includes the capability name and requested operation.
func (e *ExtensionError) Error() string {
	return fmt.Sprintf("extension %q %s: %v", e.Capability.Name(), e.Op, e.Err)
}

// Unwrap exposes the cause of the failed extension call.
func (e *ExtensionError) Unwrap() error { return e.Err }

// ContainerRequest supplies definite containing space in CSS pixels. A finished
// result may retain overflow; composition is not a finite-fit certificate.
type ContainerRequest struct{ Width float32 }

// ContainerExecutor supplies the operations of a [FormattedBlock]. Dispatch
// on the capability itself. Two capabilities with the same name can identify
// different formatters.
type ContainerExecutor interface {
	// ComposeContainer must return a finished box whose allocation width
	// equals the requested content width. Descendants may overflow it.
	ComposeContainer(context.Context, Capability, ContainerRequest) (Box, error)
	// MeasureContainer returns intrinsic widths without placing content.
	// Width is the containing width supplied to the measurement pass.
	MeasureContainer(context.Context, Capability, ContainerRequest) (IntrinsicWidths, error)
}

// FixedBoxIntrinsic measures allocation only, retaining descendant overflow in
// the original Box. It performs no layout, service lookup or paint work.
func FixedBoxIntrinsic(box Box) (IntrinsicWidths, error) {
	i, ok := box.Info()
	if !ok {
		return IntrinsicWidths{}, ErrInvalidBox
	}
	return IntrinsicWidths{MinContent: i.Width, MaxContent: i.Width}, nil
}

type workBudgetKey struct{}
type workBudget struct {
	mu          sync.Mutex
	used, limit uint64
	parent      *workBudget
}

// WithWorkLimit installs one shared cooperative budget. Zero is unlimited.
// Existing outer budgets still apply. ChargeWork counts extension/service calls;
// structural fitting and intrinsic traversal also charge their existing work
// steps/checkpoints. This is not a CPU bound: external callbacks must observe
// context and charge their own loops. As for context.WithValue, ctx must be nonnil.
func WithWorkLimit(ctx context.Context, max uint64) context.Context {
	parent, _ := ctx.Value(workBudgetKey{}).(*workBudget)
	return context.WithValue(ctx, workBudgetKey{}, &workBudget{limit: max, parent: parent})
}

// ChargeWork checks cancellation and charges one unit against all enclosing
// budgets. A context without a budget only checks cancellation.
func ChargeWork(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b, _ := ctx.Value(workBudgetKey{}).(*workBudget)
	for ; b != nil; b = b.parent {
		b.mu.Lock()
		if b.limit > 0 && b.used >= b.limit {
			b.mu.Unlock()
			return ErrWorkLimit
		}
		if b.used < ^uint64(0) {
			b.used++
		}
		b.mu.Unlock()
	}
	return nil
}
