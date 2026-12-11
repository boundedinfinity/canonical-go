package voltage_test

import (
	"encoding/json"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"math"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/voltage"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findUnit(t *testing.T, symbol string) voltage.VoltageUnit {
	t.Helper()

	for _, unit := range voltage.VoltageUnits {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit
		}
	}

	t.Fatalf("no voltage unit with symbol %q", symbol)
	return voltage.VoltageUnit{}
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

func Test_VoltageUnit_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input voltage.VoltageUnit
		errs  []error
	}{
		{name: "ucum only", input: voltage.VoltageUnit{UCUM: optioner.Some(findUCUM(t, "V"))}},
		{name: "name only", input: voltage.VoltageUnit{Name: optioner.Some("volt")}},
		{name: "empty", input: voltage.VoltageUnit{}, errs: []error{voltage.ErrInvalidVoltageUnit, voltage.ErrRequired}},
		{name: "name too long", input: voltage.VoltageUnit{Name: optioner.Some(strings.Repeat("a", 51))}, errs: []error{voltage.ErrInvalidVoltageUnit, voltage.ErrName}},
		{name: "description empty", input: voltage.VoltageUnit{Description: optioner.Some(description.Description(""))}, errs: []error{voltage.ErrInvalidVoltageUnit, voltage.ErrDescription, description.ErrInvalid}},
		{name: "invalid ucum", input: voltage.VoltageUnit{UCUM: optioner.Some(ucum.UCUM{Code: "V"})}, errs: []error{voltage.ErrInvalidVoltageUnit, voltage.ErrUCUM}},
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

func Test_Voltage_Validate(t *testing.T) {
	unit := findUnit(t, "V")

	assert.NoError(t, voltage.MustNewVoltage(230, unit).Validate())
	assert.ErrorIs(t, voltage.Voltage{Amount: math.NaN(), Unit: unit}.Validate(), voltage.ErrAmount)
	assert.ErrorIs(t, voltage.Voltage{Amount: 230}.Validate(), voltage.ErrInvalidVoltageUnit)
	assert.NoError(t, voltage.MustNewVoltage(-1.5, findUnit(t, "mV")).Validate())
}

func Test_Voltage_String_and_JSON(t *testing.T) {
	actual := voltage.MustNewVoltage(230, findUnit(t, "V"))
	assert.Equal(t, "230 V", actual.String())

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"230 V"`, string(raw))

	var decoded voltage.Voltage
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"230"`), &decoded), voltage.ErrFormat)

	unchanged := voltage.MustNewVoltage(-1.5, findUnit(t, "mV"))
	assert.NoError(t, json.Unmarshal([]byte(`null`), &unchanged))
	assert.Equal(t, voltage.MustNewVoltage(-1.5, findUnit(t, "mV")), unchanged)
}

func Test_ParseVoltage(t *testing.T) {
	actual, err := voltage.ParseVoltage(" 230 V ")
	assert.NoError(t, err)
	assert.Equal(t, float64(230), actual.Amount)
	assert.Equal(t, "V", mustSymbol(t, actual.Unit))

	actual, err = voltage.ParseVoltage("1.5 mV")
	assert.NoError(t, err)
	assert.Equal(t, "mV", mustSymbol(t, actual.Unit))

	actual, err = voltage.ParseVoltage("1 µV")
	assert.NoError(t, err)
	assert.Equal(t, "µV", mustSymbol(t, actual.Unit))

	for _, invalid := range []string{"230 v", "230", "230 volts"} {
		_, err := voltage.ParseVoltage(invalid)
		assert.ErrorIs(t, err, voltage.ErrFormat, invalid)
	}
}

func Test_Voltage_Convert(t *testing.T) {
	assert.Equal(t, 1000.0, voltage.MustNewVoltage(1, findUnit(t, "kV")).Convert(findUnit(t, "V")).Amount)
	assert.InDelta(t, 0.0015, voltage.MustNewVoltage(1.5, findUnit(t, "mV")).Convert(findUnit(t, "V")).Amount, 1e-12)
	assert.Equal(t, 1000000.0, voltage.MustNewVoltage(1, findUnit(t, "MV")).Convert(findUnit(t, "V")).Amount)
}

func Test_VoltageUnits(t *testing.T) {
	require.NotEmpty(t, voltage.VoltageUnits)

	seen := map[string]bool{}

	for _, unit := range voltage.VoltageUnits {
		symbol, ok := unit.Symbol()

		if !ok {
			continue
		}

		assert.False(t, seen[symbol], "duplicate symbol %q", symbol)
		seen[symbol] = true
	}

	for _, symbol := range []string{"nV", "µV", "mV", "V", "kV", "MV"} {
		assert.True(t, seen[symbol], "missing symbol %q", symbol)
	}
}

func Test_VoltageDto(t *testing.T) {
	unit := findUnit(t, "V")
	model := voltage.MustNewVoltage(230, unit)

	dto := model.ToDto()
	assert.Equal(t, unit.Id, dto.Unit)
	assert.NoError(t, dto.Validate())

	raw, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.NotEmpty(t, raw)

	units := resolve.Func[id.ID, voltage.VoltageUnit](func(key id.ID) (voltage.VoltageUnit, error) {
		if key == unit.Id {
			return unit, nil
		}

		return voltage.VoltageUnit{}, errors.New("not found")
	})

	back, err := dto.ToModel(units)
	assert.NoError(t, err)
	assert.Equal(t, model, back)

	assert.ErrorIs(t, voltage.VoltageDto{Amount: 230, Unit: invalidID()}.Validate(), voltage.ErrUnit)
	assert.ErrorIs(t, voltage.VoltageDto{Amount: math.NaN(), Unit: unit.Id}.Validate(), voltage.ErrAmount)

	_, err = voltage.VoltageDto{Amount: 230, Unit: id.Random()}.ToModel(units)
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

func mustSymbol(t *testing.T, unit voltage.VoltageUnit) string {
	t.Helper()

	symbol, ok := unit.Symbol()
	require.True(t, ok)

	return symbol
}
