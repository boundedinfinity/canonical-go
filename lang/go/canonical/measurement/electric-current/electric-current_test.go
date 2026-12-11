package electriccurrent_test

import (
	"encoding/json"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"math"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	electriccurrent "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/electric-current"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findUnit(t *testing.T, symbol string) electriccurrent.ElectricCurrentUnit {
	t.Helper()

	for _, unit := range electriccurrent.ElectricCurrentUnits {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit
		}
	}

	t.Fatalf("no electric current unit with symbol %q", symbol)
	return electriccurrent.ElectricCurrentUnit{}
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

func Test_ElectricCurrentUnit_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input electriccurrent.ElectricCurrentUnit
		errs  []error
	}{
		{name: "ucum only", input: electriccurrent.ElectricCurrentUnit{UCUM: optioner.Some(findUCUM(t, "A"))}},
		{name: "name only", input: electriccurrent.ElectricCurrentUnit{Name: optioner.Some("ampere")}},
		{name: "empty", input: electriccurrent.ElectricCurrentUnit{}, errs: []error{electriccurrent.ErrInvalidElectricCurrentUnit, electriccurrent.ErrRequired}},
		{name: "name too long", input: electriccurrent.ElectricCurrentUnit{Name: optioner.Some(strings.Repeat("a", 51))}, errs: []error{electriccurrent.ErrInvalidElectricCurrentUnit, electriccurrent.ErrName}},
		{name: "description empty", input: electriccurrent.ElectricCurrentUnit{Description: optioner.Some(description.Description(""))}, errs: []error{electriccurrent.ErrInvalidElectricCurrentUnit, electriccurrent.ErrDescription, description.ErrInvalid}},
		{name: "invalid ucum", input: electriccurrent.ElectricCurrentUnit{UCUM: optioner.Some(ucum.UCUM{Code: "A"})}, errs: []error{electriccurrent.ErrInvalidElectricCurrentUnit, electriccurrent.ErrUCUM}},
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

func Test_ElectricCurrent_Validate(t *testing.T) {
	unit := findUnit(t, "A")

	assert.NoError(t, electriccurrent.MustNewElectricCurrent(16, unit).Validate())
	assert.ErrorIs(t, electriccurrent.ElectricCurrent{Amount: math.NaN(), Unit: unit}.Validate(), electriccurrent.ErrAmount)
	assert.ErrorIs(t, electriccurrent.ElectricCurrent{Amount: 230}.Validate(), electriccurrent.ErrInvalidElectricCurrentUnit)
	assert.NoError(t, electriccurrent.MustNewElectricCurrent(-1.5, findUnit(t, "mA")).Validate())
}

func Test_ElectricCurrent_String_and_JSON(t *testing.T) {
	actual := electriccurrent.MustNewElectricCurrent(16, findUnit(t, "A"))
	assert.Equal(t, "16 A", actual.String())

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"16 A"`, string(raw))

	var decoded electriccurrent.ElectricCurrent
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"230"`), &decoded), electriccurrent.ErrFormat)

	unchanged := electriccurrent.MustNewElectricCurrent(-1.5, findUnit(t, "mA"))
	assert.NoError(t, json.Unmarshal([]byte(`null`), &unchanged))
	assert.Equal(t, electriccurrent.MustNewElectricCurrent(-1.5, findUnit(t, "mA")), unchanged)
}

func Test_ParseElectricCurrent(t *testing.T) {
	actual, err := electriccurrent.ParseElectricCurrent(" 16 A ")
	assert.NoError(t, err)
	assert.Equal(t, float64(16), actual.Amount)
	assert.Equal(t, "A", mustSymbol(t, actual.Unit))

	actual, err = electriccurrent.ParseElectricCurrent("1.5 mA")
	assert.NoError(t, err)
	assert.Equal(t, "mA", mustSymbol(t, actual.Unit))

	actual, err = electriccurrent.ParseElectricCurrent("1 µA")
	assert.NoError(t, err)
	assert.Equal(t, "µA", mustSymbol(t, actual.Unit))

	for _, invalid := range []string{"230 v", "230", "230 volts"} {
		_, err := electriccurrent.ParseElectricCurrent(invalid)
		assert.ErrorIs(t, err, electriccurrent.ErrFormat, invalid)
	}
}

func Test_ElectricCurrent_Convert(t *testing.T) {
	assert.Equal(t, 1000.0, electriccurrent.MustNewElectricCurrent(1, findUnit(t, "kA")).Convert(findUnit(t, "A")).Amount)
	assert.InDelta(t, 0.0015, electriccurrent.MustNewElectricCurrent(1.5, findUnit(t, "mA")).Convert(findUnit(t, "A")).Amount, 1e-12)
	assert.Equal(t, 0.000000001, electriccurrent.MustNewElectricCurrent(1, findUnit(t, "nA")).Convert(findUnit(t, "A")).Amount)
}

func Test_ElectricCurrentUnits(t *testing.T) {
	require.NotEmpty(t, electriccurrent.ElectricCurrentUnits)

	seen := map[string]bool{}

	for _, unit := range electriccurrent.ElectricCurrentUnits {
		symbol, ok := unit.Symbol()

		if !ok {
			continue
		}

		assert.False(t, seen[symbol], "duplicate symbol %q", symbol)
		seen[symbol] = true
	}

	for _, symbol := range []string{"nA", "µA", "mA", "A", "kA"} {
		assert.True(t, seen[symbol], "missing symbol %q", symbol)
	}
}

func Test_ElectricCurrentDto(t *testing.T) {
	unit := findUnit(t, "A")
	model := electriccurrent.MustNewElectricCurrent(16, unit)

	dto := model.ToDto()
	assert.Equal(t, unit.Id, dto.Unit)
	assert.NoError(t, dto.Validate())

	raw, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.NotEmpty(t, raw)

	units := resolve.Func[id.ID, electriccurrent.ElectricCurrentUnit](func(key id.ID) (electriccurrent.ElectricCurrentUnit, error) {
		if key == unit.Id {
			return unit, nil
		}

		return electriccurrent.ElectricCurrentUnit{}, errors.New("not found")
	})

	back, err := dto.ToModel(units)
	assert.NoError(t, err)
	assert.Equal(t, model, back)

	assert.ErrorIs(t, electriccurrent.ElectricCurrentDto{Amount: 230, Unit: invalidID()}.Validate(), electriccurrent.ErrUnit)
	assert.ErrorIs(t, electriccurrent.ElectricCurrentDto{Amount: math.NaN(), Unit: unit.Id}.Validate(), electriccurrent.ErrAmount)

	_, err = electriccurrent.ElectricCurrentDto{Amount: 230, Unit: id.Random()}.ToModel(units)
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

func mustSymbol(t *testing.T, unit electriccurrent.ElectricCurrentUnit) string {
	t.Helper()

	symbol, ok := unit.Symbol()
	require.True(t, ok)

	return symbol
}
