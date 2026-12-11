package physical_credential

// Source of truth: canonical-entities/docs/credential/physical/physical-credential.md,
// docs/global-notes/dto.md

import (
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
)

// Resolvers holds the resolver for each variant, keyed by the variant's name.
//
// A map is what makes the DTO contract scale: a union with fourteen variants
// needs fourteen entries and a one-argument, one-map signature, not a
// fourteen-parameter function. A variant with no entry resolves as
// resolve.ErrNoResolver wrapped in resolve.ErrResolve.
type Resolvers map[string]func(id.ID) (any, error)

// NewResolvers returns an empty resolver set.
func NewResolvers() Resolvers {
	return Resolvers{}
}

// Add registers the resolver for one variant. T is the type that variant holds,
// so the resolver stays typed at the call site and the only untyped step is the
// box inside this method.
func (this Resolvers) Add[T any](variant string, resolver resolve.Resolver[id.ID, T]) Resolvers {
	this[variant] = func(key id.ID) (any, error) {
		value, err := resolve.One(resolver, key)

		if err != nil {
			return nil, err
		}

		return value, nil
	}

	return this
}

// resolve looks up one variant's value.
func (this Resolvers) resolve(variant string, key id.ID) (any, error) {
	fn, ok := this[variant]

	if !ok {
		return nil, fmt.Errorf("%s: %w: %w", variant, resolve.ErrNoResolver, resolve.ErrResolve)
	}

	return fn(key)
}
