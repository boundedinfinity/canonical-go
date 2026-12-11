package cdc_race_and_ethnicity_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	rawId = "0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"

	hispanicCode = "2135-2"
	hispanicName = "Hispanic or Latino"

	mexicanCode = "2148-5"
	mexicanName = "Mexican"

	puertoRicanCode = "2180-8"
	puertoRicanName = "Puerto Rican"

	notHispanicCode = "2186-5"
	notHispanicName = "Not Hispanic or Latino"
)

func topLevel() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
	return cdc_race_and_ethnicity.CDCRaceAndEthnicity{
		Id:   id.MustParse(rawId),
		Code: hispanicCode,
		Name: hispanicName,
	}
}

func child() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
	return cdc_race_and_ethnicity.CDCRaceAndEthnicity{
		Id:         id.MustParse(rawId),
		Code:       mexicanCode,
		Name:       mexicanName,
		ParentCode: optioner.Some(hispanicCode),
	}
}

func Test_CDCRaceAndEthnicity_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input cdc_race_and_ethnicity.CDCRaceAndEthnicity
		errs  []error
	}{
		{name: "top level", input: topLevel()},
		{name: "with parent", input: child()},
		{name: "nil id is valid", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := child()
			c.Id = id.Zero()
			return c
		}()},
		{name: "100-rune name differs from the file", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Name = strings.Repeat("é", 100)
			return c
		}(), errs: []error{cdc_race_and_ethnicity.ErrName}},
		{name: "bad code format", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Code = "21352"
			return c
		}(), errs: []error{cdc_race_and_ethnicity.ErrCode}},
		{name: "code not in the file", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Code = "9999-9"
			return c
		}(), errs: []error{cdc_race_and_ethnicity.ErrCode}},
		{name: "empty name", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Name = ""
			return c
		}(), errs: []error{cdc_race_and_ethnicity.ErrName}},
		{name: "name too long", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Name = strings.Repeat("a", 101)
			return c
		}(), errs: []error{cdc_race_and_ethnicity.ErrName}},
		{name: "name differs from the file", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Name = "Latino"
			return c
		}(), errs: []error{cdc_race_and_ethnicity.ErrName}},
		{name: "parent code bad format", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := child()
			c.ParentCode = optioner.Some("2135")
			return c
		}(), errs: []error{cdc_race_and_ethnicity.ErrParentCode}},
		{name: "parent code differs from the file", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := child()
			c.ParentCode = optioner.Some(notHispanicCode)
			return c
		}(), errs: []error{cdc_race_and_ethnicity.ErrParentCode}},
		{name: "missing parent code", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := child()
			c.ParentCode = optioner.None[string]()
			return c
		}(), errs: []error{cdc_race_and_ethnicity.ErrParentCode}},
		{name: "parent code on a top level code", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.ParentCode = optioner.Some(hispanicCode)
			return c
		}(), errs: []error{cdc_race_and_ethnicity.ErrParentCode}},
		{name: "bad id", input: func() cdc_race_and_ethnicity.CDCRaceAndEthnicity {
			c := child()
			c.Id = id.ID([16]byte{1})
			return c
		}(), errs: []error{cdc_race_and_ethnicity.ErrId}},
		{name: "reports every failure", input: cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, errs: []error{cdc_race_and_ethnicity.ErrCode, cdc_race_and_ethnicity.ErrName}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, cdc_race_and_ethnicity.ErrInvalidCDCRaceAndEthnicity)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewCDCRaceAndEthnicity(t *testing.T) {
	actual, err := cdc_race_and_ethnicity.NewCDCRaceAndEthnicity(mexicanCode, mexicanName, hispanicCode)
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some(hispanicCode), actual.ParentCode)

	blank, err := cdc_race_and_ethnicity.NewCDCRaceAndEthnicity(hispanicCode, hispanicName, "")
	assert.NoError(t, err)
	assert.False(t, blank.ParentCode.Defined())

	invalid, err := cdc_race_and_ethnicity.NewCDCRaceAndEthnicity("9999-9", "Nope", "")
	assert.ErrorIs(t, err, cdc_race_and_ethnicity.ErrCode)
	assert.Equal(t, cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, invalid)

	assert.Panics(t, func() {
		cdc_race_and_ethnicity.MustNewCDCRaceAndEthnicity(mexicanCode, mexicanName, "")
	})
}

func Test_CDCRaceAndEthnicity_JSON(t *testing.T) {
	tcs := []struct {
		name     string
		input    cdc_race_and_ethnicity.CDCRaceAndEthnicity
		expected string
	}{
		{
			name:     "absent parent code is omitted",
			input:    topLevel(),
			expected: `{"id":"` + rawId + `","code":"` + hispanicCode + `","name":"` + hispanicName + `"}`,
		},
		{
			name:     "all fields",
			input:    child(),
			expected: `{"id":"` + rawId + `","code":"` + mexicanCode + `","name":"` + mexicanName + `","parent-code":"` + hispanicCode + `"}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			data, err := json.Marshal(tc.input)
			require.NoError(tt, err)
			assert.JSONEq(tt, tc.expected, string(data))

			var actual cdc_race_and_ethnicity.CDCRaceAndEthnicity
			require.NoError(tt, json.Unmarshal(data, &actual))
			assert.Equal(tt, tc.input, actual)
		})
	}
}

func Test_CDCRaceAndEthnicity_UnmarshalJSON_invalid(t *testing.T) {
	tcs := []struct {
		name        string
		input       string
		err         error
		wrapsEntity bool
	}{
		{name: "missing code", input: `{"name":"Mexican"}`, err: cdc_race_and_ethnicity.ErrCode, wrapsEntity: true},
		{name: "code not in the file", input: `{"code":"9999-9","name":"Mexican"}`, err: cdc_race_and_ethnicity.ErrCode, wrapsEntity: true},
		{name: "name differs from the file", input: `{"code":"2148-5","name":"Latino","parent-code":"2135-2"}`, err: cdc_race_and_ethnicity.ErrName, wrapsEntity: true},
		{name: "missing parent code", input: `{"code":"2148-5","name":"Mexican"}`, err: cdc_race_and_ethnicity.ErrParentCode, wrapsEntity: true},
		{name: "bad id", input: `{"id":"nope","code":"2148-5","name":"Mexican","parent-code":"2135-2"}`, err: id.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			start := child()
			actual := start

			err := json.Unmarshal([]byte(tc.input), &actual)
			assert.ErrorIs(tt, err, tc.err)

			if tc.wrapsEntity {
				assert.ErrorIs(tt, err, cdc_race_and_ethnicity.ErrInvalidCDCRaceAndEthnicity)
			}

			assert.Equal(tt, start, actual, "the receiver is unchanged on error")
		})
	}
}

func Test_CDCRaceAndEthnicity_UnmarshalJSON_null(t *testing.T) {
	start := child()
	actual := start

	require.NoError(t, json.Unmarshal([]byte("null"), &actual))
	assert.Equal(t, start, actual)
}
