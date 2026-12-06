package query_test

import (
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/query"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

type customString string

func Test_String_New(t *testing.T) {
	q := query.String[string]()

	assert.NotNil(t, q)
	assert.Equal(t, query.StringQuery[string]{}, *q)
	assert.True(t, q.Equals.Empty())
	assert.True(t, q.Contains.Empty())
	assert.True(t, q.CaseSensitive.Empty())
	assert.True(t, q.Ordered.Empty())
}

func Test_String_NewReturnsDistinctQueries(t *testing.T) {
	q1 := query.String[string]()
	q2 := query.String[string]()

	assert.NotSame(t, q1, q2)
}

func Test_String_Build_LeavesQueryUnchanged(t *testing.T) {
	q := query.StringQuery[string]{
		Equals:        optioner.Some("exact"),
		Contains:      optioner.Some("contains"),
		CaseSensitive: optioner.Some(true),
		Ordered:       optioner.Some(false),
	}
	expected := q

	b := q.Build()

	assert.NotNil(t, b)
	assert.Equal(t, expected, q)
}

func Test_String_Builder(t *testing.T) {
	tcs := []struct {
		name     string
		input    query.StringQuery[string]
		run      func(*query.StringQuery[string])
		expected query.StringQuery[string]
	}{
		{
			name: "nothing set",
			run: func(q *query.StringQuery[string]) {
				q.Build()
			},
			expected: query.StringQuery[string]{},
		},
		{
			name: "set exact",
			run: func(q *query.StringQuery[string]) {
				q.Build().Equals.Set("exact")
			},
			expected: query.StringQuery[string]{Equals: optioner.Some("exact")},
		},
		{
			name: "set contains",
			run: func(q *query.StringQuery[string]) {
				q.Build().Contains.Set("contains")
			},
			expected: query.StringQuery[string]{Contains: optioner.Some("contains")},
		},
		{
			name: "set case sensitive true",
			run: func(q *query.StringQuery[string]) {
				q.Build().CaseSensitive.Set(true)
			},
			expected: query.StringQuery[string]{CaseSensitive: optioner.Some(true)},
		},
		{
			name: "set case sensitive false",
			run: func(q *query.StringQuery[string]) {
				q.Build().CaseSensitive.Set(false)
			},
			expected: query.StringQuery[string]{CaseSensitive: optioner.Some(false)},
		},
		{
			name: "set ordered",
			run: func(q *query.StringQuery[string]) {
				q.Build().Ordered.Set(true)
			},
			expected: query.StringQuery[string]{Ordered: optioner.Some(true)},
		},
		{
			name: "set empty string",
			run: func(q *query.StringQuery[string]) {
				q.Build().Equals.Set("")
			},
			expected: query.StringQuery[string]{Equals: optioner.Some("")},
		},
		{
			name: "chain all setters",
			run: func(q *query.StringQuery[string]) {
				q.Build().
					Equals.Set("exact").
					Contains.Set("contains").
					CaseSensitive.Set(true).
					Ordered.Set(false)
			},
			expected: query.StringQuery[string]{
				Equals:        optioner.Some("exact"),
				Contains:      optioner.Some("contains"),
				CaseSensitive: optioner.Some(true),
				Ordered:       optioner.Some(false),
			},
		},
		{
			name: "last set wins",
			run: func(q *query.StringQuery[string]) {
				q.Build().Equals.Set("first").Equals.Set("second")
			},
			expected: query.StringQuery[string]{Equals: optioner.Some("second")},
		},
		{
			name: "clear one field",
			run: func(q *query.StringQuery[string]) {
				q.Build().
					Equals.Set("exact").
					Contains.Set("contains").
					Equals.Clear()
			},
			expected: query.StringQuery[string]{Contains: optioner.Some("contains")},
		},
		{
			name: "clear unset field",
			run: func(q *query.StringQuery[string]) {
				q.Build().Ordered.Clear()
			},
			expected: query.StringQuery[string]{},
		},
		{
			name: "clear all",
			run: func(q *query.StringQuery[string]) {
				q.Build().
					Equals.Set("exact").
					Contains.Set("contains").
					CaseSensitive.Set(true).
					Ordered.Set(true).
					Clear()
			},
			expected: query.StringQuery[string]{},
		},
		{
			name: "set after clear",
			run: func(q *query.StringQuery[string]) {
				q.Build().
					Equals.Set("exact").
					Clear().
					Contains.Set("contains")
			},
			expected: query.StringQuery[string]{Contains: optioner.Some("contains")},
		},
		{
			name: "clear fields set on the query",
			input: query.StringQuery[string]{
				Equals:        optioner.Some("exact"),
				Contains:      optioner.Some("contains"),
				CaseSensitive: optioner.Some(false),
				Ordered:       optioner.Some(false),
			},
			run: func(q *query.StringQuery[string]) {
				q.Build().Clear()
			},
			expected: query.StringQuery[string]{},
		},
		{
			name: "clear one field set on the query",
			input: query.StringQuery[string]{
				Equals:   optioner.Some("exact"),
				Contains: optioner.Some("contains"),
			},
			run: func(q *query.StringQuery[string]) {
				q.Build().Contains.Clear()
			},
			expected: query.StringQuery[string]{Equals: optioner.Some("exact")},
		},
		{
			name:  "set overwrites a value set on the query",
			input: query.StringQuery[string]{Equals: optioner.Some("direct")},
			run: func(q *query.StringQuery[string]) {
				q.Build().Equals.Set("builder")
			},
			expected: query.StringQuery[string]{Equals: optioner.Some("builder")},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			q := tc.input
			tc.run(&q)
			assert.Equal(tt, tc.expected, q)
		})
	}
}

func Test_String_Builder_ReturnsSameBuilder(t *testing.T) {
	b := query.String[string]().Build()

	assert.Same(t, b, b.Equals.Set("exact"))
	assert.Same(t, b, b.Contains.Set("contains"))
	assert.Same(t, b, b.CaseSensitive.Set(true))
	assert.Same(t, b, b.Ordered.Set(true))
	assert.Same(t, b, b.Equals.Clear())
	assert.Same(t, b, b.Contains.Clear())
	assert.Same(t, b, b.CaseSensitive.Clear())
	assert.Same(t, b, b.Ordered.Clear())
	assert.Same(t, b, b.Clear())
	assert.Same(t, b, b.Clear().Clear())
}

func Test_String_Builder_OnlyAffectsItsQuery(t *testing.T) {
	q1 := query.String[string]()
	q2 := query.String[string]()
	q2.Build().Equals.Set("two")

	q1.Build().Equals.Set("one").Contains.Set("one")
	q1.Build().Clear()

	assert.True(t, q1.Equals.Empty())
	assert.True(t, q1.Contains.Empty())
	assert.Equal(t, optioner.Some("two"), q2.Equals)
}

func Test_String_Builder_MultipleBuildersShareQuery(t *testing.T) {
	q := query.String[string]()
	b1 := q.Build()
	b2 := q.Build()

	b1.Equals.Set("from b1")
	assert.Equal(t, optioner.Some("from b1"), q.Equals)

	b2.Equals.Set("from b2")
	assert.Equal(t, optioner.Some("from b2"), q.Equals)

	b1.Clear()
	assert.True(t, q.Equals.Empty())
}

func Test_String_Builder_ClearAfterReassignment(t *testing.T) {
	q := query.String[string]()
	b := q.Build()

	q.Equals = optioner.Some("later")
	q.Ordered = optioner.Some(true)
	b.Clear()

	assert.True(t, q.Equals.Empty())
	assert.True(t, q.Ordered.Empty())
}

func Test_String_CustomStringType(t *testing.T) {
	q := query.String[customString]()

	q.Build().
		Equals.Set(customString("exact")).
		Contains.Set("contains")

	assert.Equal(t, optioner.Some(customString("exact")), q.Equals)
	assert.Equal(t, optioner.Some(customString("contains")), q.Contains)

	q.Build().Clear()

	assert.True(t, q.Equals.Empty())
	assert.True(t, q.Contains.Empty())
}
