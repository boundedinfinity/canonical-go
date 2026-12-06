package query

import (
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/boundedinfinity/go-commoner/idiomatic/errorer"
)

var (
	ErrFloatQuery   = errorer.New("FloatQuery")
	errFloatQueryFn = errorer.Func(ErrFloatQuery)
)

func Float[T ~float32 | ~float64]() *FloatQuery[T] {
	return &FloatQuery[T]{}
}

type FloatQuery[T ~float32 | ~float64] struct {
	Exact  optioner.Option[T]
	OneOf  optioner.Option[[]T]
	NoneOf optioner.Option[[]T]
}

func (this *FloatQuery[T]) Validate() error {
	var errs []error

	if this.OneOf.Defined() && this.NoneOf.Defined() {
		for i, oneOf := range this.OneOf.Get() {
			for j, noneOf := range this.NoneOf.Get() {
				if oneOf == noneOf {
					errs = append(errs, errFloatQueryFn(
						"OneOf[%d] = %v overlaps with NoneOf[%d] = %v",
						i, oneOf,
						j, noneOf,
					))
				}
			}
		}
	}

	if this.Exact.Defined() && this.NoneOf.Defined() {
		exact := this.Exact.Get()
		for i, noneOf := range this.NoneOf.Get() {
			if exact == noneOf {
				errs = append(errs, errFloatQueryFn(
					"Exact %v overlaps with NoneOf[%d] = %v",
					exact,
					i, noneOf,
				))
			}
		}
	}

	return errorer.Join(errs...)
}

func (this *FloatQuery[T]) Build() *floatQueryBuilder[T] {
	b := &floatQueryBuilder[T]{}

	b.Exact = newParam(&this.Exact, b)
	b.OneOf = newParam(&this.OneOf, b)
	b.NoneOf = newParam(&this.NoneOf, b)

	return b
}

// /////////////////////////////////////////////////////////////////////////////////////////////////

type floatQueryBuilder[T ~float32 | ~float64] struct {
	Exact  param[T, floatQueryBuilder[T]]
	OneOf  param[[]T, floatQueryBuilder[T]]
	NoneOf param[[]T, floatQueryBuilder[T]]
}

func (this *floatQueryBuilder[T]) Clear() *floatQueryBuilder[T] {
	this.Exact.Clear()
	this.OneOf.Clear()
	this.NoneOf.Clear()
	return this
}
