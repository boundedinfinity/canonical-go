package query

import "github.com/boundedinfinity/go-commoner/functional/optioner"

func newParam[PARAM, BUILDER any](p *optioner.Option[PARAM], b *BUILDER) param[PARAM, BUILDER] {
	return param[PARAM, BUILDER]{p: p, b: b}
}

type param[PARAM any, BUILDER any] struct {
	b *BUILDER
	p *optioner.Option[PARAM]
}

func (this *param[T, B]) Set(t T) *B {
	*this.p = optioner.Some(t)
	return this.b
}

func (this *param[T, B]) Clear() *B {
	*this.p = optioner.None[T]()
	return this.b
}
