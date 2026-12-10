package geographiccoordinate

// Source of truth: canonical-entities/docs/global-notes/dto.md
//
// Resolution is per model: a repository that serves this model satisfies
// Resolver, and the repository package is where the real lookups live.

import (
	"fmt"

	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// ErrResolve is wrapped by every failure to resolve a key.
	ErrResolve = errorer.New("resolve")
	// ErrNoResolver is returned when a key must be resolved but the resolver is nil.
	ErrNoResolver = errorer.New("no resolver")

	errResolveFn = errorer.Func(ErrResolve)
)

// Resolver looks up a T by its key K.
type Resolver[K any, T any] interface {
	Resolve(K) (T, error)
}

// Func adapts an ordinary function to a Resolver.
type Func[K any, T any] func(K) (T, error)

// Resolve calls this(key).
func (this Func[K, T]) Resolve(key K) (T, error) {
	return this(key)
}

// resolveOne resolves a single key.
func resolveOne[K any, T any](resolver Resolver[K, T], key K) (T, error) {
	var zero T

	if resolver == nil {
		return zero, errResolveFn("%v: %w", key, ErrNoResolver)
	}

	value, err := resolver.Resolve(key)

	if err != nil {
		return zero, errResolveFn("%v: %w", key, err)
	}

	return value, nil
}

// resolveAll resolves every key in order, reporting all failures by index.
func resolveAll[K any, T any](resolver Resolver[K, T], keys []K) (values []T, err error) {
	values = make([]T, len(keys))
	var errs []error

	for i, key := range keys {
		value, err := resolveOne(resolver, key)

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

// resolveOption looks up a single optional value.
func resolveOption[K any, T any](resolver Resolver[K, T], key optioner.Option[K]) (optioner.Option[T], error) {
	if key.Empty() {
		return optioner.Option[T]{}, nil
	}

	value, err := resolveOne(resolver, key.Get())

	if err != nil {
		return optioner.Option[T]{}, err
	}

	return optioner.Some(value), nil
}

// resolveOptionAll resolves each element of an optional list.
func resolveOptionAll[K any, T any](resolver Resolver[K, T], keys optioner.Option[[]K]) (optioner.Option[[]T], error) {
	if keys.Empty() {
		return optioner.Option[[]T]{}, nil
	}

	values, err := resolveAll(resolver, keys.Get())

	if err != nil {
		return optioner.Option[[]T]{}, err
	}

	return optioner.Some(values), nil
}
