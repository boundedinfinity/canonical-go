package query

import (
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/boundedinfinity/go-commoner/idiomatic/errorer"
)

var (
	ErrIntegerQuery   = errorer.New("IntegerQuery")
	errIntegerQueryFn = errorer.Func(ErrStringQuery)
)

func Integer[T ~int | ~int32 | ~int64]() *IntegerQuery[T] {
	return &IntegerQuery[T]{}
}

type IntegerQuery[T ~int | ~int32 | ~int64] struct {
	Exact  optioner.Option[T]
	OneOf  optioner.Option[[]T]
	NoneOf optioner.Option[[]T]
}

func (this *IntegerQuery[T]) Validate() error {
	var errs []error

	if this.OneOf.Defined() && this.NoneOf.Defined() {
		for i, oneOf := range this.OneOf.Get() {
			for j, noneOf := range this.NoneOf.Get() {
				if oneOf == noneOf {
					errs = append(errs, errIntegerQueryFn(
						"OneOf[%d] = %d overlaps with NoneOf[%d] = %d",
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
				errs = append(errs, errIntegerQueryFn(
					"Exact %d overlaps with NoneOf[%d] = %d",
					exact,
					i, noneOf,
				))
			}
		}
	}

	return errorer.Join(errs...)
}

func (this *IntegerQuery[T]) Build() *integerQueryBuilder[T] {
	b := &integerQueryBuilder[T]{}

	b.Exact = newParam(&this.Exact, b)
	b.OneOf = newParam(&this.OneOf, b)
	b.NoneOf = newParam(&this.NoneOf, b)

	return b
}

// /////////////////////////////////////////////////////////////////////////////////////////////////

type integerQueryBuilder[T ~int | ~int32 | ~int64] struct {
	Exact  param[T, integerQueryBuilder[T]]
	OneOf  param[[]T, integerQueryBuilder[T]]
	NoneOf param[[]T, integerQueryBuilder[T]]
}

func (this *integerQueryBuilder[T]) Clear() *integerQueryBuilder[T] {
	this.Exact.Clear()
	this.OneOf.Clear()
	this.NoneOf.Clear()
	return this
}
