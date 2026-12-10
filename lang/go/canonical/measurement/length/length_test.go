package length_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	nist "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findUnit(t *testing.T, symbol string) length.LengthUnit {
	t.Helper()

	for _, unit := range length.LengthUnits {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit
		}
	}

	t.Fatalf("no length unit with symbol %q", symbol)
	return length.LengthUnit{}
}

func findNIST(t *testing.T, name string) nist.NISTHandbook44 {
	t.Helper()

	for _, unit := range nist.NISTHandbook44s {
		if unit.Quantity == "length" && unit.Name == name {
			return unit
		}
	}

	t.Fatalf("no NIST length unit %q", name)
	return nist.NISTHandbook44{}
}

func findUCUM(t *testing.T, code string) ucum.UCUM {
	t.Helper()

	for _, unit := range ucum.UCUMs {
		if unit.Code == code {
			return unit
		}
	}

	t.Fatalf("no UCUM unit %q", code)
	return ucum.UCUM{}
}

func Test_LengthUnit_Validate(t *testing.T) {
	meter := findNIST(t, "meter")
	foot := findNIST(t, "foot")

	tcs := []struct {
		name  string
		input length.LengthUnit
		errs  []error
	}{
		{name: "nist only", input: length.LengthUnit{NIST: optioner.Some(meter)}},
		{name: "name only", input: length.LengthUnit{Name: optioner.Some("metre")}},
		{name: "nist and ucum agree", input: length.LengthUnit{NIST: optioner.Some(meter), UCUM: optioner.Some(findUCUM(t, "m"))}},
		{name: "empty", input: length.LengthUnit{}, errs: []error{length.ErrInvalidLengthUnit, length.ErrRequired}},
		{name: "name too long", input: length.LengthUnit{Name: optioner.Some(strings.Repeat("a", 51))}, errs: []error{length.ErrInvalidLengthUnit, length.ErrName}},
		{name: "description empty", input: length.LengthUnit{Description: optioner.Some(description.Description(""))}, errs: []error{length.ErrInvalidLengthUnit, length.ErrDescription, description.ErrInvalid}},
		{name: "nist and ucum disagree", input: length.LengthUnit{NIST: optioner.Some(meter), UCUM: optioner.Some(findUCUM(t, "[ft_i]"))}, errs: []error{length.ErrInvalidLengthUnit, length.ErrUnitSize}},
		{name: "invalid nist entry", input: length.LengthUnit{NIST: optioner.Some(foot)}, errs: []error{length.ErrInvalidLengthUnit, length.ErrNISTHandbook44}},
	}

	// The last case is only invalid when the NIST entry itself is invalid.
	tcs[len(tcs)-1].input.NIST = optioner.Some(nist.NISTHandbook44{Name: foot.Name})

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, length.ErrInvalidLengthUnit)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Length_Validate(t *testing.T) {
	meter := findUnit(t, "m")

	assert.NoError(t, length.MustNewLength(1.8, meter).Validate())
	assert.ErrorIs(t, length.Length{Amount: -1, Unit: meter}.Validate(), length.ErrAmount)
	assert.ErrorIs(t, length.Length{Amount: 1}.Validate(), length.ErrInvalidLengthUnit)
}

func Test_Length_String_and_JSON(t *testing.T) {
	actual := length.MustNewLength(1.8, findUnit(t, "m"))
	assert.Equal(t, "1.8 m", actual.String())

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"1.8 m"`, string(raw))

	var decoded length.Length
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"1.8"`), &decoded), length.ErrFormat)

	unchanged := length.MustNewLength(2, findUnit(t, "m"))
	assert.NoError(t, json.Unmarshal([]byte(`null`), &unchanged))
	assert.Equal(t, length.MustNewLength(2, findUnit(t, "m")), unchanged)
}

func Test_ParseLength(t *testing.T) {
	actual, err := length.ParseLength(" 1.8 m ")
	assert.NoError(t, err)
	assert.Equal(t, 1.8, actual.Amount)
	assert.Equal(t, "m", mustSymbol(t, actual.Unit))

	_, err = length.ParseLength("1.8")
	assert.ErrorIs(t, err, length.ErrFormat)

	_, err = length.ParseLength("1.8 zz")
	assert.ErrorIs(t, err, length.ErrFormat)
}

func Test_Length_Convert(t *testing.T) {
	meter := length.MustNewLength(1, findUnit(t, "m"))
	foot := meter.Convert(findUnit(t, "ft"))
	assert.InDelta(t, 3.280839895, foot.Amount, 1e-9)

	back := foot.Convert(findUnit(t, "m"))
	assert.InDelta(t, 1, back.Amount, 1e-12)

	survey := length.MustNewLength(1, findUnit(t, "mi"))
	assert.InDelta(t, 1, survey.Amount, 0)
}

func mustSymbol(t *testing.T, unit length.LengthUnit) string {
	t.Helper()
	symbol, ok := unit.Symbol()
	require.True(t, ok)
	return symbol
}
