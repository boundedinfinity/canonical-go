package query

type Querier[T any, Q any] interface {
	Query(Q) ([]T, error)
}
