package person_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/person"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ethnicityData is the source of truth for the ethnicity data set.
const ethnicityData = "../../../domain-model/person/ethnicity.json"

func readEthnicityData(t *testing.T) []byte {
	t.Helper()

	data, err := os.ReadFile(ethnicityData)
	require.NoError(t, err)
	return data
}

// loadEthnicities collects every ethnicity LoadEthnicities streams from data.
func loadEthnicities(t *testing.T, data []byte) []person.Ethnicity {
	t.Helper()

	stream, errs := person.LoadEthnicities(context.Background(), data)
	var ethnicities []person.Ethnicity

	for ethnicity := range stream {
		ethnicities = append(ethnicities, ethnicity)
	}

	require.NoError(t, <-errs)
	return ethnicities
}

func Test_LoadEthnicities(t *testing.T) {
	ethnicities := loadEthnicities(t, readEthnicityData(t))

	var names []string

	for _, ethnicity := range ethnicities {
		names = append(names, ethnicity.Name)
	}

	assert.Equal(t, []string{
		"Africa",
		"Europe",
		"Middle East",
		"South Asia",
		"East Asia",
		"Southeast Asia",
		"Indigenous peoples of the Americas",
		"Oceania",
	}, names, "in the order of the spec's table")

	assert.Equal(t, id.MustParse("51c764da-0c1f-410e-bb3e-0707e695049e"), ethnicities[0].Id, "Ids come from the data")
}

func Test_LoadEthnicities_canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stream, errs := person.LoadEthnicities(ctx, readEthnicityData(t))

	first, ok := <-stream
	require.True(t, ok)
	assert.Equal(t, "Africa", first.Name)

	cancel()

	for range stream {
		// Drain anything sent before the cancel was seen.
	}

	assert.ErrorIs(t, <-errs, context.Canceled)
}

// Test_ethnicity_data_round_trips checks that converting the loaded models
// back to DTOs reproduces the data file exactly.
func Test_ethnicity_data_round_trips(t *testing.T) {
	ethnicities := loadEthnicities(t, readEthnicityData(t))

	dtos := make([]person.EthnicityDto, 0, len(ethnicities))

	for _, ethnicity := range ethnicities {
		dtos = append(dtos, ethnicity.ToDto())
	}

	actual, err := json.Marshal(dtos)
	require.NoError(t, err)

	assert.JSONEq(t, string(readEthnicityData(t)), string(actual))
}

func Test_ethnicity_data_is_unique(t *testing.T) {
	ethnicities := loadEthnicities(t, readEthnicityData(t))

	ids := map[id.ID]bool{}
	names := map[string]bool{}

	for _, ethnicity := range ethnicities {
		assert.False(t, ids[ethnicity.Id], "duplicate id %s", ethnicity.Id)
		assert.False(t, names[ethnicity.Name], "duplicate name %s", ethnicity.Name)
		ids[ethnicity.Id] = true
		names[ethnicity.Name] = true
	}
}

func Test_LoadEthnicities_bad_data(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		err   error
	}{
		{name: "empty list", input: `[]`},
		{name: "not JSON", input: `nope`},
		{name: "not a list", input: `{}`},
		{name: "unterminated list", input: `[`},
		{name: "invalid name", input: `[{"id":"51c764da-0c1f-410e-bb3e-0707e695049e","name":"ab"}]`, err: person.ErrName},
		{name: "missing id", input: `[{"name":"Africa"}]`, err: person.ErrId},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			stream, errs := person.LoadEthnicities(context.Background(), []byte(tc.input))
			var ethnicities []person.Ethnicity

			for ethnicity := range stream {
				ethnicities = append(ethnicities, ethnicity)
			}

			err := <-errs
			assert.Empty(tt, ethnicities)

			switch {
			case tc.name == "empty list":
				assert.NoError(tt, err)
			case tc.err != nil:
				assert.ErrorIs(tt, err, tc.err)
			default:
				assert.Error(tt, err)
			}
		})
	}
}
