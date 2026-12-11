package volume_test

import (
	"encoding/json"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"math"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/volume"
	nist "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	uk "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/uk-weights-and-measures-act-1985"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findUnit(t *testing.T, symbol string) volume.VolumeUnit {
	t.Helper()

	for _, unit := range volume.VolumeUnits {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit
		}
	}

	t.Fatalf("no volume unit with symbol %q", symbol)
	return volume.VolumeUnit{}
}

func findNIST(t *testing.T, name string) nist.NISTHandbook44 {
	t.Helper()

	for _, unit := range nist.NISTHandbook44s {
		if unit.Quantity == "volume" && unit.Name == name {
			return unit
		}
	}

	t.Fatalf("no NIST volume unit %q", name)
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
		if unit.Quantity == "volume" && unit.Name == name {
			return unit
		}
	}

	t.Fatalf("no UK volume unit %q", name)
	return uk.UKWeightsAndMeasuresAct1985{}
}

func Test_VolumeUnit_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input volume.VolumeUnit
		errs  []error
	}{
		{name: "nist only", input: volume.VolumeUnit{NIST: optioner.Some(findNIST(t, "cubic meter"))}},
		{name: "name only", input: volume.VolumeUnit{Name: optioner.Some("litre")}},
		{name: "nist and ucum agree", input: volume.VolumeUnit{NIST: optioner.Some(findNIST(t, "cubic meter")), UCUM: optioner.Some(findUCUM(t, "m3"))}},
		{name: "nist and uk agree", input: volume.VolumeUnit{NIST: optioner.Some(findNIST(t, "cubic meter")), UKWeightsAndMeasuresAct: optioner.Some(findUK(t, "Cubic metre"))}},
		{name: "empty", input: volume.VolumeUnit{}, errs: []error{volume.ErrInvalidVolumeUnit, volume.ErrRequired}},
		{name: "name too long", input: volume.VolumeUnit{Name: optioner.Some(strings.Repeat("a", 51))}, errs: []error{volume.ErrInvalidVolumeUnit, volume.ErrName}},
		{name: "description empty", input: volume.VolumeUnit{Description: optioner.Some(description.Description(""))}, errs: []error{volume.ErrInvalidVolumeUnit, volume.ErrDescription, description.ErrInvalid}},
		{name: "nist and ucum disagree", input: volume.VolumeUnit{NIST: optioner.Some(findNIST(t, "gallon")), UCUM: optioner.Some(findUCUM(t, "[gal_br]"))}, errs: []error{volume.ErrInvalidVolumeUnit, volume.ErrUnitSize}},
		{name: "invalid nist", input: volume.VolumeUnit{NIST: optioner.Some(nist.NISTHandbook44{Name: "cubic meter"})}, errs: []error{volume.ErrInvalidVolumeUnit, volume.ErrNISTHandbook44}},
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

func Test_Volume_Validate(t *testing.T) {
	unit := findUnit(t, "L")

	assert.NoError(t, volume.MustNewVolume(2.5, unit).Validate())
	assert.ErrorIs(t, volume.Volume{Amount: math.NaN(), Unit: unit}.Validate(), volume.ErrAmount)
	assert.ErrorIs(t, volume.Volume{Amount: 2.5}.Validate(), volume.ErrInvalidVolumeUnit)
	assert.ErrorIs(t, volume.Volume{Amount: -1, Unit: unit}.Validate(), volume.ErrAmount)
	_, err := volume.ParseVolume("-1 L")
	assert.ErrorIs(t, err, volume.ErrFormat)
}

func Test_Volume_String_and_JSON(t *testing.T) {
	actual := volume.MustNewVolume(2.5, findUnit(t, "L"))
	assert.Equal(t, "2.5 L", actual.String())

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"2.5 L"`, string(raw))

	var decoded volume.Volume
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"2.5"`), &decoded), volume.ErrFormat)

	unchanged := volume.MustNewVolume(1, findUnit(t, "gal"))
	assert.NoError(t, json.Unmarshal([]byte(`null`), &unchanged))
	assert.Equal(t, volume.MustNewVolume(1, findUnit(t, "gal")), unchanged)
}

func Test_ParseVolume(t *testing.T) {
	actual, err := volume.ParseVolume(" 2.5 L ")
	assert.NoError(t, err)
	assert.Equal(t, float64(2.5), actual.Amount)
	assert.Equal(t, "L", mustSymbol(t, actual.Unit))

	actual, err = volume.ParseVolume("1 fl oz")
	assert.NoError(t, err)
	assert.Equal(t, "fl oz", mustSymbol(t, actual.Unit))

	actual, err = volume.ParseVolume("1 gal")
	assert.NoError(t, err)
	assert.Equal(t, "gal", mustSymbol(t, actual.Unit))

	for _, invalid := range []string{"1 floz", "2.5 l", "2.5 litre"} {
		_, err := volume.ParseVolume(invalid)
		assert.ErrorIs(t, err, volume.ErrFormat, invalid)
	}
}

func Test_Volume_Convert(t *testing.T) {
	assert.InDelta(t, 231.0, volume.MustNewVolume(1, findUnit(t, "gal")).Convert(findUnit(t, "in³")).Amount, 1e-9)
	assert.Equal(t, 1000.0, volume.MustNewVolume(1, findUnit(t, "L")).Convert(findUnit(t, "mL")).Amount)
	assert.InDelta(t, 1.8046875, volume.MustNewVolume(1, findUnit(t, "fl oz")).Convert(findUnit(t, "in³")).Amount, 1e-9)
}

func Test_VolumeUnits(t *testing.T) {
	require.NotEmpty(t, volume.VolumeUnits)

	seen := map[string]bool{}

	for _, unit := range volume.VolumeUnits {
		symbol, ok := unit.Symbol()

		if !ok {
			continue
		}

		assert.False(t, seen[symbol], "duplicate symbol %q", symbol)
		seen[symbol] = true
	}

	for _, symbol := range []string{"mL", "cL", "dL", "L", "daL", "hL", "kL", "mm³", "cm³", "dm³", "m³", "in³", "ft³", "yd³", "cd", "gi", "gal", "fl dr", "fl oz", "pk", "bu"} {
		assert.True(t, seen[symbol], "missing symbol %q", symbol)
	}
}

func Test_VolumeDto(t *testing.T) {
	unit := findUnit(t, "L")
	model := volume.MustNewVolume(2.5, unit)

	dto := model.ToDto()
	assert.Equal(t, unit.Id, dto.Unit)
	assert.NoError(t, dto.Validate())

	raw, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.NotEmpty(t, raw)

	units := resolve.Func[id.ID, volume.VolumeUnit](func(key id.ID) (volume.VolumeUnit, error) {
		if key == unit.Id {
			return unit, nil
		}

		return volume.VolumeUnit{}, errors.New("not found")
	})

	back, err := dto.ToModel(units)
	assert.NoError(t, err)
	assert.Equal(t, model, back)

	assert.ErrorIs(t, volume.VolumeDto{Amount: 2.5, Unit: invalidID()}.Validate(), volume.ErrUnit)
	assert.ErrorIs(t, volume.VolumeDto{Amount: math.NaN(), Unit: unit.Id}.Validate(), volume.ErrAmount)

	_, err = volume.VolumeDto{Amount: 2.5, Unit: id.Random()}.ToModel(units)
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

func mustSymbol(t *testing.T, unit volume.VolumeUnit) string {
	t.Helper()

	symbol, ok := unit.Symbol()
	require.True(t, ok)

	return symbol
}
