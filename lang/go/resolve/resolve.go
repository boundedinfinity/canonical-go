// Package resolve holds the one Resolver interface every repository implements
// and the helpers a DTO uses to turn reference IDs into models.
//
// Source of truth: docs/adr/0007-shared-resolver-package.md
//
// Nothing here imports a model package: DTO conversion signatures name
// resolve.Resolver[id.ID, Country]-style types, so any model import would be an
// import cycle. Keep this package structural — interface, adapter, sentinel,
// and helpers only.
package resolve

import (
	"fmt"

	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// ErrResolve is wrapped by every failure to resolve a key.
	ErrResolve = errorer.New("resolve")
	// ErrNoResolver is returned when a key must be resolved but the resolver is
	// nil.
	ErrNoResolver = errorer.New("no resolver")
)

// Resolver looks up a T by its key K. A repository implements it for the
// entities it stores.
type Resolver[K any, T any] interface {
	Resolve(K) (T, error)
}

// Func adapts an ordinary function to a Resolver.
type Func[K any, T any] func(K) (T, error)

// Resolve calls this(key).
func (this Func[K, T]) Resolve(key K) (T, error) {
	return this(key)
}

// One resolves a single key.
func One[K any, T any](resolver Resolver[K, T], key K) (T, error) {
	var zero T

	if resolver == nil {
		return zero, fmt.Errorf("resolve %v: %w: %w", key, ErrNoResolver, ErrResolve)
	}

	value, err := resolver.Resolve(key)

	if err != nil {
		return zero, fmt.Errorf("resolve %v: %w: %w", key, err, ErrResolve)
	}

	return value, nil
}

// All resolves every key in order, reporting all failures by index.
func All[K any, T any](resolver Resolver[K, T], keys []K) ([]T, error) {
	values := make([]T, len(keys))
	var errs []error

	for i, key := range keys {
		value, err := One(resolver, key)

		if err != nil {
			errs = append(errs, fmt.Errorf("%d: %w", i, err))
			continue
		}

		values[i] = value
	}

	if err := errorer.Join(errs...); err != nil {
		return nil, err
	}

	return values, nil
}

// Option resolves a single optional value. An absent key resolves to absent
// without calling the resolver.
func Option[K any, T any](resolver Resolver[K, T], key optioner.Option[K]) (optioner.Option[T], error) {
	if key.Empty() {
		return optioner.Option[T]{}, nil
	}

	value, err := One(resolver, key.Get())

	if err != nil {
		return optioner.Option[T]{}, err
	}

	return optioner.Some(value), nil
}

// OptionAll resolves each element of an optional list.
func OptionAll[K any, T any](resolver Resolver[K, T], keys optioner.Option[[]K]) (optioner.Option[[]T], error) {
	if keys.Empty() {
		return optioner.Option[[]T]{}, nil
	}

	values, err := All(resolver, keys.Get())

	if err != nil {
		return optioner.Option[[]T]{}, err
	}

	return optioner.Some(values), nil
}
