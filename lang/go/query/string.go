package query

import (
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/boundedinfinity/go-commoner/idiomatic/errorer"
)

var (
	ErrStringQuery   = errorer.New("StringQuery")
	errStringQueryFn = errorer.Func(ErrStringQuery)
)

func String[T ~string]() *StringQuery[T] {
	return &StringQuery[T]{}
}

type StringQuery[T ~string] struct {
	Equals        optioner.Option[T]
	NotEquals     optioner.Option[T]
	Contains      optioner.Option[T]
	CaseSensitive optioner.Option[bool]
	Ordered       optioner.Option[bool]
}

func (this *StringQuery[T]) Validate() error {
	var errs []error

	if this.Equals.Defined() && this.NotEquals.Defined() && this.Equals.Get() == this.NotEquals.Get() {
		errs = append(errs, errStringQueryFn(
			"Equals and NotEquals are the same: %s",
			this.Equals.Get(),
		))
	}

	return errorer.Join(errs...)
}

func (this *StringQuery[T]) Build() *stringQueryBuilder[T] {
	b := &stringQueryBuilder[T]{}

	b.Equals = newParam(&this.Equals, b)
	b.NotEquals = newParam(&this.NotEquals, b)
	b.Contains = newParam(&this.Contains, b)
	b.CaseSensitive = newParam(&this.CaseSensitive, b)
	b.Ordered = newParam(&this.Ordered, b)

	return b
}

// /////////////////////////////////////////////////////////////////////////////////////////////////

type stringQueryBuilder[T ~string] struct {
	Equals        param[T, stringQueryBuilder[T]]
	NotEquals     param[T, stringQueryBuilder[T]]
	Contains      param[T, stringQueryBuilder[T]]
	CaseSensitive param[bool, stringQueryBuilder[T]]
	Ordered       param[bool, stringQueryBuilder[T]]
}

func (this *stringQueryBuilder[T]) Clear() *stringQueryBuilder[T] {
	this.Equals.Clear()
	this.Contains.Clear()
	this.CaseSensitive.Clear()
	this.Ordered.Clear()
	return this
}
