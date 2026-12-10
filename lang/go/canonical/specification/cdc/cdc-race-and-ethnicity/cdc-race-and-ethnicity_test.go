package cdcraceandethnicity_test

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

func topLevel() cdcraceandethnicity.CDCRaceAndEthnicity {
	return cdcraceandethnicity.CDCRaceAndEthnicity{
		Id:   id.MustParse(rawId),
		Code: hispanicCode,
		Name: hispanicName,
	}
}

func child() cdcraceandethnicity.CDCRaceAndEthnicity {
	return cdcraceandethnicity.CDCRaceAndEthnicity{
		Id:         id.MustParse(rawId),
		Code:       mexicanCode,
		Name:       mexicanName,
		ParentCode: optioner.Some(hispanicCode),
	}
}

func Test_CDCRaceAndEthnicity_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input cdcraceandethnicity.CDCRaceAndEthnicity
		errs  []error
	}{
		{name: "top level", input: topLevel()},
		{name: "with parent", input: child()},
		{name: "nil id is valid", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := child()
			c.Id = id.Zero()
			return c
		}()},
		{name: "100-rune name differs from the file", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Name = strings.Repeat("é", 100)
			return c
		}(), errs: []error{cdcraceandethnicity.ErrName}},
		{name: "bad code format", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Code = "21352"
			return c
		}(), errs: []error{cdcraceandethnicity.ErrCode}},
		{name: "code not in the file", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Code = "9999-9"
			return c
		}(), errs: []error{cdcraceandethnicity.ErrCode}},
		{name: "empty name", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Name = ""
			return c
		}(), errs: []error{cdcraceandethnicity.ErrName}},
		{name: "name too long", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Name = strings.Repeat("a", 101)
			return c
		}(), errs: []error{cdcraceandethnicity.ErrName}},
		{name: "name differs from the file", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.Name = "Latino"
			return c
		}(), errs: []error{cdcraceandethnicity.ErrName}},
		{name: "parent code bad format", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := child()
			c.ParentCode = optioner.Some("2135")
			return c
		}(), errs: []error{cdcraceandethnicity.ErrParentCode}},
		{name: "parent code differs from the file", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := child()
			c.ParentCode = optioner.Some(notHispanicCode)
			return c
		}(), errs: []error{cdcraceandethnicity.ErrParentCode}},
		{name: "missing parent code", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := child()
			c.ParentCode = optioner.None[string]()
			return c
		}(), errs: []error{cdcraceandethnicity.ErrParentCode}},
		{name: "parent code on a top level code", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := topLevel()
			c.ParentCode = optioner.Some(hispanicCode)
			return c
		}(), errs: []error{cdcraceandethnicity.ErrParentCode}},
		{name: "bad id", input: func() cdcraceandethnicity.CDCRaceAndEthnicity {
			c := child()
			c.Id = id.ID([16]byte{1})
			return c
		}(), errs: []error{cdcraceandethnicity.ErrId}},
		{name: "reports every failure", input: cdcraceandethnicity.CDCRaceAndEthnicity{}, errs: []error{cdcraceandethnicity.ErrCode, cdcraceandethnicity.ErrName}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, cdcraceandethnicity.ErrInvalidCDCRaceAndEthnicity)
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
	actual, err := cdcraceandethnicity.NewCDCRaceAndEthnicity(mexicanCode, mexicanName, hispanicCode)
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some(hispanicCode), actual.ParentCode)

	blank, err := cdcraceandethnicity.NewCDCRaceAndEthnicity(hispanicCode, hispanicName, "")
	assert.NoError(t, err)
	assert.False(t, blank.ParentCode.Defined())

	invalid, err := cdcraceandethnicity.NewCDCRaceAndEthnicity("9999-9", "Nope", "")
	assert.ErrorIs(t, err, cdcraceandethnicity.ErrCode)
	assert.Equal(t, cdcraceandethnicity.CDCRaceAndEthnicity{}, invalid)

	assert.Panics(t, func() {
		cdcraceandethnicity.MustNewCDCRaceAndEthnicity(mexicanCode, mexicanName, "")
	})
}

func Test_CDCRaceAndEthnicity_JSON(t *testing.T) {
	tcs := []struct {
		name     string
		input    cdcraceandethnicity.CDCRaceAndEthnicity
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

			var actual cdcraceandethnicity.CDCRaceAndEthnicity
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
		{name: "missing code", input: `{"name":"Mexican"}`, err: cdcraceandethnicity.ErrCode, wrapsEntity: true},
		{name: "code not in the file", input: `{"code":"9999-9","name":"Mexican"}`, err: cdcraceandethnicity.ErrCode, wrapsEntity: true},
		{name: "name differs from the file", input: `{"code":"2148-5","name":"Latino","parent-code":"2135-2"}`, err: cdcraceandethnicity.ErrName, wrapsEntity: true},
		{name: "missing parent code", input: `{"code":"2148-5","name":"Mexican"}`, err: cdcraceandethnicity.ErrParentCode, wrapsEntity: true},
		{name: "bad id", input: `{"id":"nope","code":"2148-5","name":"Mexican","parent-code":"2135-2"}`, err: id.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			start := child()
			actual := start

			err := json.Unmarshal([]byte(tc.input), &actual)
			assert.ErrorIs(tt, err, tc.err)

			if tc.wrapsEntity {
				assert.ErrorIs(tt, err, cdcraceandethnicity.ErrInvalidCDCRaceAndEthnicity)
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
