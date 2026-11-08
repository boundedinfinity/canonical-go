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

// nameFormatterData is the source of truth for the name formatter data set.
const nameFormatterData = "../../../../domain-model/person/name/name-formatter.json"

func readNameFormatterData(t *testing.T) []byte {
	t.Helper()

	data, err := os.ReadFile(nameFormatterData)
	require.NoError(t, err)
	return data
}

// loadNameFormatters collects every formatter LoadNameFormatters streams from
// data.
func loadNameFormatters(t *testing.T, data []byte) []name.NameFormatter {
	t.Helper()

	stream, errs := name.LoadNameFormatters(context.Background(), data)
	var formatters []name.NameFormatter

	for formatter := range stream {
		formatters = append(formatters, formatter)
	}

	require.NoError(t, <-errs)
	return formatters
}

func Test_LoadNameFormatters(t *testing.T) {
	formatters := loadNameFormatters(t, readNameFormatterData(t))

	var names, patterns []string

	for _, formatter := range formatters {
		names = append(names, formatter.Name)
		patterns = append(patterns, formatter.Pattern)
	}

	assert.Equal(t, []string{"Western", "Eastern"}, names, "in the order of the spec's table")
	assert.Equal(t, []string{westernPattern, easternPattern}, patterns)
	assert.Equal(t, id.MustParse("924ef6d6-3b99-4f6b-8d42-c8d269cb7e2c"), formatters[0].Id, "Ids come from the data")
}

func Test_LoadNameFormatters_canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stream, errs := name.LoadNameFormatters(ctx, readNameFormatterData(t))

	first, ok := <-stream
	require.True(t, ok)
	assert.Equal(t, "Western", first.Name)

	cancel()

	for range stream {
		// Drain anything sent before the cancel was seen.
	}

	assert.ErrorIs(t, <-errs, context.Canceled)
}

// Test_name_formatter_data_round_trips checks that converting the loaded
// models back to DTOs reproduces the data file exactly.
func Test_name_formatter_data_round_trips(t *testing.T) {
	formatters := loadNameFormatters(t, readNameFormatterData(t))

	dtos := make([]name.NameFormatterDto, 0, len(formatters))

	for _, formatter := range formatters {
		dtos = append(dtos, formatter.ToDto())
	}

	actual, err := json.Marshal(dtos)
	require.NoError(t, err)

	assert.JSONEq(t, string(readNameFormatterData(t)), string(actual))
}

func Test_name_formatter_data_is_unique(t *testing.T) {
	formatters := loadNameFormatters(t, readNameFormatterData(t))

	ids := map[id.ID]bool{}
	names := map[string]bool{}

	for _, formatter := range formatters {
		assert.False(t, ids[formatter.Id], "duplicate id %s", formatter.Id)
		assert.False(t, names[formatter.Name], "duplicate name %s", formatter.Name)
		ids[formatter.Id] = true
		names[formatter.Name] = true
	}
}

func Test_LoadNameFormatters_bad_data(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		err   error
	}{
		{name: "empty list", input: `[]`},
		{name: "not JSON", input: `nope`},
		{name: "not a list", input: `{}`},
		{name: "unterminated list", input: `[`},
		{name: "invalid pattern", input: `[{"id":"924ef6d6-3b99-4f6b-8d42-c8d269cb7e2c","name":"Western","pattern":"{given}"}]`, err: name.ErrPattern},
		{name: "missing id", input: `[{"name":"Western","pattern":"{first}"}]`, err: name.ErrId},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			stream, errs := name.LoadNameFormatters(context.Background(), []byte(tc.input))
			var formatters []name.NameFormatter

			for formatter := range stream {
				formatters = append(formatters, formatter)
			}

			err := <-errs
			assert.Empty(tt, formatters)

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
