package person_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/mass"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func meter() length.LengthUnit {
	for _, unit := range length.LengthUnits {
		if symbol, ok := unit.Symbol(); ok && symbol == "m" {
			return unit
		}
	}

	panic("no metre")
}

func kilogram() mass.MassUnit {
	for _, unit := range mass.MassUnits {
		if symbol, ok := unit.Symbol(); ok && symbol == "kg" {
			return unit
		}
	}

	panic("no kilogram")
}

func Test_BodyMeasurement_Validate(t *testing.T) {
	meter := length.MustNewLength(1.8, mustLengthUnit(t))
	kg := mustMass(70.5)

	tcs := []struct {
		name  string
		input person.BodyMeasurement
		errs  []error
	}{
		{name: "empty", input: person.BodyMeasurement{}},
		{name: "height and weight", input: person.BodyMeasurement{Height: optioner.Some(meter), Weight: optioner.Some(kg)}},
		{name: "height zero", input: person.BodyMeasurement{Height: optioner.Some(zeroLength())}, errs: []error{person.ErrInvalidBodyMeasurement, person.ErrHeight}},
		{name: "weight zero", input: person.BodyMeasurement{Weight: optioner.Some(zeroMass())}, errs: []error{person.ErrInvalidBodyMeasurement, person.ErrWeight}},
		{name: "waist girth zero", input: person.BodyMeasurement{WaistGirth: optioner.Some(zeroLength())}, errs: []error{person.ErrInvalidBodyMeasurement, person.ErrWaistGirth}},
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

func zeroLength() length.Length {
	return length.Length{}
}

func zeroMass() mass.Mass {
	return mass.Mass{}
}

func Test_BodyMeasurement_JSON_and_DTO(t *testing.T) {
	meter := mustLengthUnit(t)
	kg := mustMassUnit(t)
	actual := person.BodyMeasurement{
		Height:    optioner.Some(length.MustNewLength(1.75, meter)),
		Weight:    optioner.Some(mass.MustNewMass(70.5, kg)),
		NeckGirth: optioner.Some(length.MustNewLength(0.4, meter)),
	}

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded person.BodyMeasurement
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	dto := actual.ToDto()
	lengthUnits := resolve.Func[id.ID, length.LengthUnit](func(id.ID) (length.LengthUnit, error) { return meter, nil })
	massUnits := resolve.Func[id.ID, mass.MassUnit](func(id.ID) (mass.MassUnit, error) { return kg, nil })

	model, err := dto.ToModel(lengthUnits, massUnits)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	_, err = dto.ToModel(nil, massUnits)
	assert.Error(t, err)

	require.NotEmpty(t, length.LengthUnits)
}

func mustLengthUnit(t *testing.T) length.LengthUnit {
	t.Helper()
	return meter()
}

func mustMassUnit(t *testing.T) mass.MassUnit {
	t.Helper()
	return kilogram()
}

func mustMass(amount float64) mass.Mass {
	return mass.MustNewMass(amount, kilogram())
}
