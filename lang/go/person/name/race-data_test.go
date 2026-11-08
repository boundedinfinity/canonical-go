package name_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/person/name"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// raceData is the source of truth for the race data set.
const raceData = "../../../../domain-model/person/name/race.json"

func readRaceData(t *testing.T) []byte {
	t.Helper()

	data, err := os.ReadFile(raceData)
	require.NoError(t, err)
	return data
}

// loadRaces collects every race LoadRaces streams from data.
func loadRaces(t *testing.T, data []byte) []name.Race {
	t.Helper()

	stream, errs := name.LoadRaces(context.Background(), data)
	var races []name.Race

	for race := range stream {
		races = append(races, race)
	}

	require.NoError(t, <-errs)
	return races
}

func Test_LoadRaces(t *testing.T) {
	races := loadRaces(t, readRaceData(t))

	var names []string

	for _, race := range races {
		names = append(names, race.Name)
	}

	assert.Equal(t, []string{
		"White",
		"Black or African American",
		"Asian",
		"American Indian or Alaska Native",
		"Native Hawaiian or Other Pacific Islander",
		"Middle Eastern or North African",
		"Multiracial",
		"Other",
	}, names, "in the order of the spec's table")

	assert.Equal(t, id.MustParse("bf959a01-6442-4d5d-b295-f92192c1a2cd"), races[0].Id, "Ids come from the data")
}

func Test_LoadRaces_canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stream, errs := name.LoadRaces(ctx, readRaceData(t))

	first, ok := <-stream
	require.True(t, ok)
	assert.Equal(t, "White", first.Name)

	cancel()

	for range stream {
		// Drain anything sent before the cancel was seen.
	}

	assert.ErrorIs(t, <-errs, context.Canceled)
}

// Test_race_data_round_trips checks that converting the loaded models
// back to DTOs reproduces the data file exactly.
func Test_race_data_round_trips(t *testing.T) {
	races := loadRaces(t, readRaceData(t))

	dtos := make([]name.RaceDto, 0, len(races))

	for _, race := range races {
		dtos = append(dtos, race.ToDto())
	}

	actual, err := json.Marshal(dtos)
	require.NoError(t, err)

	assert.JSONEq(t, string(readRaceData(t)), string(actual))
}

func Test_race_data_is_unique(t *testing.T) {
	races := loadRaces(t, readRaceData(t))

	ids := map[id.ID]bool{}
	names := map[string]bool{}

	for _, race := range races {
		assert.False(t, ids[race.Id], "duplicate id %s", race.Id)
		assert.False(t, names[race.Name], "duplicate name %s", race.Name)
		ids[race.Id] = true
		names[race.Name] = true
	}
}

func Test_LoadRaces_bad_data(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		err   error
	}{
		{name: "empty list", input: `[]`},
		{name: "not JSON", input: `nope`},
		{name: "not a list", input: `{}`},
		{name: "unterminated list", input: `[`},
		{name: "invalid name", input: `[{"id":"bf959a01-6442-4d5d-b295-f92192c1a2cd","name":"ab"}]`, err: name.ErrName},
		{name: "missing id", input: `[{"name":"White"}]`, err: name.ErrId},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			stream, errs := name.LoadRaces(context.Background(), []byte(tc.input))
			var races []name.Race

			for race := range stream {
				races = append(races, race)
			}

			err := <-errs
			assert.Empty(tt, races)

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
