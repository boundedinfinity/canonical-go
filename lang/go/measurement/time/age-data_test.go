package time_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_embedded_ages_match_domain_model fails when the embedded copy drifts
// from the source of truth. Run `go generate ./lang/go/measurement/...` to
// refresh it.
func Test_embedded_ages_match_domain_model(t *testing.T) {
	embedded, err := os.ReadFile("age.json")
	require.NoError(t, err)

	source, err := os.ReadFile("../../../../domain-model/measurement/time/age.json")
	require.NoError(t, err)

	assert.Equal(t, string(source), string(embedded), "run go generate to refresh age.json")
}

// Test_age_data_round_trips checks that converting the loaded models back to
// DTOs reproduces the data file exactly.
func Test_age_data_round_trips(t *testing.T) {
	dtos := make([]time.AgeDto, 0)

	for _, age := range time.Ages.All() {
		dtos = append(dtos, age.ToDto())
	}

	expected, err := os.ReadFile("age.json")
	require.NoError(t, err)

	actual, err := json.Marshal(dtos)
	require.NoError(t, err)

	assert.JSONEq(t, string(expected), string(actual))
}

func Test_Ages_All(t *testing.T) {
	all := time.Ages.All()

	assert.Len(t, all, 11)
	assert.Equal(t, "Prehistoric", all[0].Name, "the age with no start is first")
	assert.False(t, all[0].Range.Start.Defined())

	for i := 2; i < len(all); i++ {
		assert.LessOrEqual(t, all[i-1].Range.Start.Get(), all[i].Range.Start.Get(), "sorted by start year")
	}

	last := all[len(all)-1]
	assert.Equal(t, "Contemporary Era", last.Name)
	assert.False(t, last.Range.End.Defined(), "the Contemporary Era is ongoing")

	all[0].Name = "changed"
	assert.Equal(t, "Prehistoric", time.Ages.All()[0].Name, "All returns a copy")
}

func Test_Ages_Get(t *testing.T) {
	actual, ok := time.Ages.Get("bronze age")
	assert.True(t, ok)
	assert.Equal(t, "Bronze Age", actual.Name)
	assert.Equal(t, time.Year(-3000), actual.Range.Start.Get())

	_, ok = time.Ages.Get("Bronze")
	assert.False(t, ok, "Get needs the whole name")
}

func Test_Ages_Find(t *testing.T) {
	tcs := []struct {
		term     string
		expected []string
	}{
		{term: "Iron Age", expected: []string{"Iron Age"}},
		{term: "lithic", expected: []string{"Paleolithic", "Mesolithic", "Neolithic"}},
		{term: "era", expected: []string{"Modern Era", "Contemporary Era"}},
		{term: "Space"},
	}

	for _, tc := range tcs {
		t.Run(tc.term, func(tt *testing.T) {
			var actual []string

			for _, age := range time.Ages.Find(tc.term) {
				actual = append(actual, age.Name)
			}

			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_Ages_During(t *testing.T) {
	tcs := []struct {
		name     string
		year     time.Year
		expected []string
	}{
		{name: "deep prehistory", year: -3000000, expected: []string{"Prehistoric"}},
		{name: "shared boundary", year: -10000, expected: []string{"Paleolithic", "Mesolithic"}},
		{name: "year 0", year: 0, expected: []string{"Iron Age", "Classical Antiquity"}},
		{name: "renaissance overlap", year: 1400, expected: []string{"Middle Ages", "Renaissance"}},
		{name: "today", year: 2026, expected: []string{"Contemporary Era"}},
		{name: "far future", year: 100000, expected: []string{"Contemporary Era"}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			var actual []string

			for _, age := range time.Ages.During(tc.year) {
				actual = append(actual, age.Name)
			}

			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_Ages_Resolve(t *testing.T) {
	var _ resolver.Resolver[string, time.Age] = time.Ages

	actual, err := time.Ages.Resolve("middle ages")
	assert.NoError(t, err)
	assert.Equal(t, "Middle Ages", actual.Name)

	_, err = resolver.One[string, time.Age](time.Ages, "Space Age")
	assert.ErrorIs(t, err, resolver.ErrResolve)
	assert.ErrorIs(t, err, time.ErrNotFound)
}
