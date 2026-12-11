package electric_current_test

import (
	"encoding/json"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"math"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	electric_current "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/electric-current"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findUnit(t *testing.T, symbol string) electric_current.ElectricCurrentUnit {
	t.Helper()

	for _, unit := range electric_current.ElectricCurrentUnits {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit
		}
	}

	t.Fatalf("no electric current unit with symbol %q", symbol)
	return electric_current.ElectricCurrentUnit{}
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
		input electric_current.ElectricCurrentUnit
		errs  []error
	}{
		{name: "ucum only", input: electric_current.ElectricCurrentUnit{UCUM: optioner.Some(findUCUM(t, "A"))}},
		{name: "name only", input: electric_current.ElectricCurrentUnit{Name: optioner.Some("ampere")}},
		{name: "empty", input: electric_current.ElectricCurrentUnit{}, errs: []error{electric_current.ErrInvalidElectricCurrentUnit, electric_current.ErrRequired}},
		{name: "name too long", input: electric_current.ElectricCurrentUnit{Name: optioner.Some(strings.Repeat("a", 51))}, errs: []error{electric_current.ErrInvalidElectricCurrentUnit, electric_current.ErrName}},
		{name: "description empty", input: electric_current.ElectricCurrentUnit{Description: optioner.Some(description.Description(""))}, errs: []error{electric_current.ErrInvalidElectricCurrentUnit, electric_current.ErrDescription, description.ErrInvalid}},
		{name: "invalid ucum", input: electric_current.ElectricCurrentUnit{UCUM: optioner.Some(ucum.UCUM{Code: "A"})}, errs: []error{electric_current.ErrInvalidElectricCurrentUnit, electric_current.ErrUCUM}},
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

	assert.NoError(t, electric_current.MustNewElectricCurrent(16, unit).Validate())
	assert.ErrorIs(t, electric_current.ElectricCurrent{Amount: math.NaN(), Unit: unit}.Validate(), electric_current.ErrAmount)
	assert.ErrorIs(t, electric_current.ElectricCurrent{Amount: 230}.Validate(), electric_current.ErrInvalidElectricCurrentUnit)
	assert.NoError(t, electric_current.MustNewElectricCurrent(-1.5, findUnit(t, "mA")).Validate())
}

func Test_ElectricCurrent_String_and_JSON(t *testing.T) {
	actual := electric_current.MustNewElectricCurrent(16, findUnit(t, "A"))
	assert.Equal(t, "16 A", actual.String())

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"16 A"`, string(raw))

	var decoded electric_current.ElectricCurrent
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"230"`), &decoded), electric_current.ErrFormat)

	unchanged := electric_current.MustNewElectricCurrent(-1.5, findUnit(t, "mA"))
	assert.NoError(t, json.Unmarshal([]byte(`null`), &unchanged))
	assert.Equal(t, electric_current.MustNewElectricCurrent(-1.5, findUnit(t, "mA")), unchanged)
}

func Test_ParseElectricCurrent(t *testing.T) {
	actual, err := electric_current.ParseElectricCurrent(" 16 A ")
	assert.NoError(t, err)
	assert.Equal(t, float64(16), actual.Amount)
	assert.Equal(t, "A", mustSymbol(t, actual.Unit))

	actual, err = electric_current.ParseElectricCurrent("1.5 mA")
	assert.NoError(t, err)
	assert.Equal(t, "mA", mustSymbol(t, actual.Unit))

	actual, err = electric_current.ParseElectricCurrent("1 µA")
	assert.NoError(t, err)
	assert.Equal(t, "µA", mustSymbol(t, actual.Unit))

	for _, invalid := range []string{"230 v", "230", "230 volts"} {
		_, err := electric_current.ParseElectricCurrent(invalid)
		assert.ErrorIs(t, err, electric_current.ErrFormat, invalid)
	}
}

func Test_ElectricCurrent_Convert(t *testing.T) {
	assert.Equal(t, 1000.0, electric_current.MustNewElectricCurrent(1, findUnit(t, "kA")).Convert(findUnit(t, "A")).Amount)
	assert.InDelta(t, 0.0015, electric_current.MustNewElectricCurrent(1.5, findUnit(t, "mA")).Convert(findUnit(t, "A")).Amount, 1e-12)
	assert.Equal(t, 0.000000001, electric_current.MustNewElectricCurrent(1, findUnit(t, "nA")).Convert(findUnit(t, "A")).Amount)
}

func Test_ElectricCurrentUnits(t *testing.T) {
	require.NotEmpty(t, electric_current.ElectricCurrentUnits)

	seen := map[string]bool{}

	for _, unit := range electric_current.ElectricCurrentUnits {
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
	model := electric_current.MustNewElectricCurrent(16, unit)

	dto := model.ToDto()
	assert.Equal(t, unit.Id, dto.Unit)
	assert.NoError(t, dto.Validate())

	raw, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.NotEmpty(t, raw)

	units := resolve.Func[id.ID, electric_current.ElectricCurrentUnit](func(key id.ID) (electric_current.ElectricCurrentUnit, error) {
		if key == unit.Id {
			return unit, nil
		}

		return electric_current.ElectricCurrentUnit{}, errors.New("not found")
	})

	back, err := dto.ToModel(units)
	assert.NoError(t, err)
	assert.Equal(t, model, back)

	assert.ErrorIs(t, electric_current.ElectricCurrentDto{Amount: 230, Unit: invalidID()}.Validate(), electric_current.ErrUnit)
	assert.ErrorIs(t, electric_current.ElectricCurrentDto{Amount: math.NaN(), Unit: unit.Id}.Validate(), electric_current.ErrAmount)

	_, err = electric_current.ElectricCurrentDto{Amount: 230, Unit: id.Random()}.ToModel(units)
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

func mustSymbol(t *testing.T, unit electric_current.ElectricCurrentUnit) string {
	t.Helper()

	symbol, ok := unit.Symbol()
	require.True(t, ok)

	return symbol
}
