package angle_test

import (
	"encoding/json"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"math"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/angle"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findUnit(t *testing.T, symbol string) angle.AngleUnit {
	t.Helper()

	for _, unit := range angle.AngleUnits {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit
		}
	}

	t.Fatalf("no angle unit with symbol %q", symbol)
	return angle.AngleUnit{}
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

func Test_AngleUnit_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input angle.AngleUnit
		errs  []error
	}{
		{name: "ucum only", input: angle.AngleUnit{UCUM: optioner.Some(findUCUM(t, "deg"))}},
		{name: "name only", input: angle.AngleUnit{Name: optioner.Some("degree")}},
		{name: "empty", input: angle.AngleUnit{}, errs: []error{angle.ErrInvalidAngleUnit, angle.ErrRequired}},
		{name: "name too long", input: angle.AngleUnit{Name: optioner.Some(strings.Repeat("a", 51))}, errs: []error{angle.ErrInvalidAngleUnit, angle.ErrName}},
		{name: "description empty", input: angle.AngleUnit{Description: optioner.Some(description.Description(""))}, errs: []error{angle.ErrInvalidAngleUnit, angle.ErrDescription, description.ErrInvalid}},
		{name: "invalid ucum", input: angle.AngleUnit{UCUM: optioner.Some(ucum.UCUM{Code: "deg"})}, errs: []error{angle.ErrInvalidAngleUnit, angle.ErrUCUM}},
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

func Test_Angle_Validate(t *testing.T) {
	unit := findUnit(t, "°")

	assert.NoError(t, angle.MustNewAngle(45, unit).Validate())
	assert.ErrorIs(t, angle.Angle{Amount: math.NaN(), Unit: unit}.Validate(), angle.ErrAmount)
	assert.ErrorIs(t, angle.Angle{Amount: 45}.Validate(), angle.ErrInvalidAngleUnit)
	assert.NoError(t, angle.MustNewAngle(-1.5, unit).Validate())
}

func Test_Angle_String_and_JSON(t *testing.T) {
	actual := angle.MustNewAngle(45, findUnit(t, "°"))
	assert.Equal(t, "45°", actual.String())

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"45°"`, string(raw))

	var decoded angle.Angle
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"45"`), &decoded), angle.ErrFormat)

	unchanged := angle.MustNewAngle(-1.5, findUnit(t, "rad"))
	assert.NoError(t, json.Unmarshal([]byte(`null`), &unchanged))
	assert.Equal(t, angle.MustNewAngle(-1.5, findUnit(t, "rad")), unchanged)
}

func Test_ParseAngle(t *testing.T) {
	actual, err := angle.ParseAngle(" 45° ")
	assert.NoError(t, err)
	assert.Equal(t, float64(45), actual.Amount)
	assert.Equal(t, "°", mustSymbol(t, actual.Unit))

	actual, err = angle.ParseAngle("1 µrad")
	assert.NoError(t, err)
	assert.Equal(t, "µrad", mustSymbol(t, actual.Unit))

	for _, invalid := range []string{"12°34′56″", "1.5 deg", "45'"} {
		_, err := angle.ParseAngle(invalid)
		assert.ErrorIs(t, err, angle.ErrFormat, invalid)
	}
}

func Test_Angle_Convert(t *testing.T) {
	deg := findUnit(t, "°")
	gon := findUnit(t, "gon")
	rad := findUnit(t, "rad")

	assert.Equal(t, 50.0, angle.MustNewAngle(45, deg).Convert(gon).Amount)
	assert.InDelta(t, math.Pi, angle.MustNewAngle(180, deg).Convert(rad).Amount, 1e-12)
	assert.InDelta(t, 57.29577951308232, angle.MustNewAngle(1, rad).Convert(deg).Amount, 1e-9)
	assert.InDelta(t, 0.001, angle.MustNewAngle(1, findUnit(t, "mrad")).Convert(rad).Amount, 1e-12)
	assert.Equal(t, 360.0, angle.MustNewAngle(1, findUnit(t, "circ")).Convert(deg).Amount)
	assert.InDelta(t, math.Pi, angle.MustNewAngle(200, gon).Convert(rad).Amount, 1e-12)
}

func Test_AngleUnits(t *testing.T) {
	require.NotEmpty(t, angle.AngleUnits)

	seen := map[string]bool{}

	for _, unit := range angle.AngleUnits {
		symbol, ok := unit.Symbol()

		if !ok {
			continue
		}

		assert.False(t, seen[symbol], "duplicate symbol %q", symbol)
		seen[symbol] = true
	}

	for _, symbol := range []string{"rad", "mrad", "µrad", "gon", "°", "′", "″"} {
		assert.True(t, seen[symbol], "missing symbol %q", symbol)
	}
}

func Test_AngleDto(t *testing.T) {
	unit := findUnit(t, "°")
	model := angle.MustNewAngle(45, unit)

	dto := model.ToDto()
	assert.Equal(t, unit.Id, dto.Unit)
	assert.NoError(t, dto.Validate())

	raw, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.NotEmpty(t, raw)

	units := resolve.Func[id.ID, angle.AngleUnit](func(key id.ID) (angle.AngleUnit, error) {
		if key == unit.Id {
			return unit, nil
		}

		return angle.AngleUnit{}, errors.New("not found")
	})

	back, err := dto.ToModel(units)
	assert.NoError(t, err)
	assert.Equal(t, model, back)

	assert.ErrorIs(t, angle.AngleDto{Amount: 45, Unit: invalidID()}.Validate(), angle.ErrUnit)
	assert.ErrorIs(t, angle.AngleDto{Amount: math.NaN(), Unit: unit.Id}.Validate(), angle.ErrAmount)

	_, err = angle.AngleDto{Amount: 45, Unit: id.Random()}.ToModel(units)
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

func mustSymbol(t *testing.T, unit angle.AngleUnit) string {
	t.Helper()

	symbol, ok := unit.Symbol()
	require.True(t, ok)

	return symbol
}
