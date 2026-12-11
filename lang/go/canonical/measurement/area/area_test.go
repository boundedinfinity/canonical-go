package area_test

import (
	"encoding/json"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"math"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/area"
	nist "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	uk "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/uk-weights-and-measures-act-1985"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findUnit(t *testing.T, symbol string) area.AreaUnit {
	t.Helper()

	for _, unit := range area.AreaUnits {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit
		}
	}

	t.Fatalf("no area unit with symbol %q", symbol)
	return area.AreaUnit{}
}

func findNIST(t *testing.T, name string) nist.NISTHandbook44 {
	t.Helper()

	for _, unit := range nist.NISTHandbook44s {
		if unit.Quantity == "area" && unit.Name == name {
			return unit
		}
	}

	t.Fatalf("no NIST area unit %q", name)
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

func findUK(t *testing.T, name string) uk.UKWeightsAndMeasuresAct1985 {
	t.Helper()

	for _, unit := range uk.UKWeightsAndMeasuresAct1985s {
		if unit.Quantity == "area" && unit.Name == name {
			return unit
		}
	}

	t.Fatalf("no UK area unit %q", name)
	return uk.UKWeightsAndMeasuresAct1985{}
}

func Test_AreaUnit_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input area.AreaUnit
		errs  []error
	}{
		{name: "nist only", input: area.AreaUnit{NIST: optioner.Some(findNIST(t, "square meter"))}},
		{name: "name only", input: area.AreaUnit{Name: optioner.Some("acre")}},
		{name: "nist and ucum agree", input: area.AreaUnit{NIST: optioner.Some(findNIST(t, "square meter")), UCUM: optioner.Some(findUCUM(t, "m2"))}},
		{name: "nist and uk agree", input: area.AreaUnit{NIST: optioner.Some(findNIST(t, "square meter")), UKWeightsAndMeasuresAct: optioner.Some(findUK(t, "Square metre"))}},
		{name: "empty", input: area.AreaUnit{}, errs: []error{area.ErrInvalidAreaUnit, area.ErrRequired}},
		{name: "name too long", input: area.AreaUnit{Name: optioner.Some(strings.Repeat("a", 51))}, errs: []error{area.ErrInvalidAreaUnit, area.ErrName}},
		{name: "description empty", input: area.AreaUnit{Description: optioner.Some(description.Description(""))}, errs: []error{area.ErrInvalidAreaUnit, area.ErrDescription, description.ErrInvalid}},
		{name: "nist and ucum disagree", input: area.AreaUnit{NIST: optioner.Some(findNIST(t, "acre")), UCUM: optioner.Some(findUCUM(t, "[acr_us]"))}, errs: []error{area.ErrInvalidAreaUnit, area.ErrUnitSize}},
		{name: "invalid nist", input: area.AreaUnit{NIST: optioner.Some(nist.NISTHandbook44{Name: "square meter"})}, errs: []error{area.ErrInvalidAreaUnit, area.ErrNISTHandbook44}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Area_Validate(t *testing.T) {
	unit := findUnit(t, "ha")

	assert.NoError(t, area.MustNewArea(2.5, unit).Validate())
	assert.ErrorIs(t, area.Area{Amount: math.NaN(), Unit: unit}.Validate(), area.ErrAmount)
	assert.ErrorIs(t, area.Area{Amount: 2.5}.Validate(), area.ErrInvalidAreaUnit)
	assert.ErrorIs(t, area.Area{Amount: -1, Unit: unit}.Validate(), area.ErrAmount)
	_, err := area.ParseArea("-1 ac")
	assert.ErrorIs(t, err, area.ErrFormat)
}

func Test_Area_String_and_JSON(t *testing.T) {
	actual := area.MustNewArea(2.5, findUnit(t, "ha"))
	assert.Equal(t, "2.5 ha", actual.String())

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"2.5 ha"`, string(raw))

	var decoded area.Area
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"2.5"`), &decoded), area.ErrFormat)

	unchanged := area.MustNewArea(1, findUnit(t, "ac"))
	assert.NoError(t, json.Unmarshal([]byte(`null`), &unchanged))
	assert.Equal(t, area.MustNewArea(1, findUnit(t, "ac")), unchanged)
}

func Test_ParseArea(t *testing.T) {
	actual, err := area.ParseArea(" 2.5 ha ")
	assert.NoError(t, err)
	assert.Equal(t, float64(2.5), actual.Amount)
	assert.Equal(t, "ha", mustSymbol(t, actual.Unit))

	actual, err = area.ParseArea("1 ac")
	assert.NoError(t, err)
	assert.Equal(t, "ac", mustSymbol(t, actual.Unit))

	actual, err = area.ParseArea("1 m²")
	assert.NoError(t, err)
	assert.Equal(t, "m²", mustSymbol(t, actual.Unit))

	for _, invalid := range []string{"5 m2", "1.8", "2.5 hectare"} {
		_, err := area.ParseArea(invalid)
		assert.ErrorIs(t, err, area.ErrFormat, invalid)
	}
}

func Test_Area_Convert(t *testing.T) {
	assert.Equal(t, 640.0, area.MustNewArea(1, findUnit(t, "mi²")).Convert(findUnit(t, "ac")).Amount)
	assert.Equal(t, 10000.0, area.MustNewArea(1, findUnit(t, "ha")).Convert(findUnit(t, "m²")).Amount)
	assert.InDelta(t, 4046.8564224, area.MustNewArea(1, findUnit(t, "ac")).Convert(findUnit(t, "m²")).Amount, 1e-6)
}

func Test_AreaUnits(t *testing.T) {
	require.NotEmpty(t, area.AreaUnits)

	seen := map[string]bool{}

	for _, unit := range area.AreaUnits {
		symbol, ok := unit.Symbol()

		if !ok {
			continue
		}

		assert.False(t, seen[symbol], "duplicate symbol %q", symbol)
		seen[symbol] = true
	}

	for _, symbol := range []string{"mm²", "m²", "a", "ha", "km²", "in²", "ft²", "yd²", "rd²", "ch²", "ac", "mi²"} {
		assert.True(t, seen[symbol], "missing symbol %q", symbol)
	}
}

func Test_AreaDto(t *testing.T) {
	unit := findUnit(t, "ha")
	model := area.MustNewArea(2.5, unit)

	dto := model.ToDto()
	assert.Equal(t, unit.Id, dto.Unit)
	assert.NoError(t, dto.Validate())

	raw, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.NotEmpty(t, raw)

	units := resolve.Func[id.ID, area.AreaUnit](func(key id.ID) (area.AreaUnit, error) {
		if key == unit.Id {
			return unit, nil
		}

		return area.AreaUnit{}, errors.New("not found")
	})

	back, err := dto.ToModel(units)
	assert.NoError(t, err)
	assert.Equal(t, model, back)

	assert.ErrorIs(t, area.AreaDto{Amount: 2.5, Unit: invalidID()}.Validate(), area.ErrUnit)
	assert.ErrorIs(t, area.AreaDto{Amount: math.NaN(), Unit: unit.Id}.Validate(), area.ErrAmount)

	_, err = area.AreaDto{Amount: 2.5, Unit: id.Random()}.ToModel(units)
	assert.ErrorIs(t, err, resolve.ErrResolve)

	unitDto := unit.ToDto()
	assert.NoError(t, unitDto.Validate())
	assert.Equal(t, unit.Id, unitDto.Id)

	backUnit, err := unitDto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, unit, backUnit)
}

// invalidID returns an ID that is not a UUID version 4, so it fails Validate.
func invalidID() id.ID {
	var value id.ID

	for i := range value {
		value[i] = 0xff
	}

	return value
}

func mustSymbol(t *testing.T, unit area.AreaUnit) string {
	t.Helper()

	symbol, ok := unit.Symbol()
	require.True(t, ok)

	return symbol
}
