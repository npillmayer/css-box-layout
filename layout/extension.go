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
func (c Capability) Valid() bool { return c.id != nil }
func (c Capability) Name() string {
	if c.id == nil {
		return ""
	}
	return c.id.name
}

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

func (e *ExtensionError) Error() string {
	return fmt.Sprintf("extension %q %s: %v", e.Capability.Name(), e.Op, e.Err)
}
func (e *ExtensionError) Unwrap() error { return e.Err }

// ContainerRequest supplies definite containing space in CSS pixels. A finished
// result may retain overflow; composition is not a finite-fit certificate.
type ContainerRequest struct{ Width float32 }

// ContainerExecutor is the engine-owned hook boundary. The application injects
// an implementation and binds capabilities per run. Engines do not import a
// facade, Content model or callback declarations. Flow embedding is separate.
type ContainerExecutor interface {
	ComposeContainer(context.Context, Capability, ContainerRequest) (Box, error)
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
