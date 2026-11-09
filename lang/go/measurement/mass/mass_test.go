package mass_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/mass"
	"github.com/stretchr/testify/assert"
)

func Test_ParseMass(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected mass.Mass
		err      error
	}{
		{name: "whole amount", input: "3 lb", expected: mass.Mass{Amount: 3, Unit: mass.Pound}},
		{name: "decimal amount", input: "12.5 kg", expected: mass.Mass{Amount: 12.5, Unit: mass.Kilogram}},
		{name: "zero", input: "0 g", expected: mass.Mass{Amount: 0, Unit: mass.Gram}},
		{name: "unit name", input: "3 pound", expected: mass.Mass{Amount: 3, Unit: mass.Pound}},
		{name: "multi-word unit name", input: "1 apothecaries ounce", expected: mass.Mass{Amount: 1, Unit: mass.ApothecariesOunce}},
		{name: "empty", input: "", err: mass.ErrInvalidMass},
		{name: "no space", input: "12kg", err: mass.ErrInvalidMass},
		{name: "two spaces", input: "12  kg", err: mass.ErrInvalidMass},
		{name: "trailing space", input: "12 kg ", err: mass.ErrUnit},
		{name: "no unit", input: "12", err: mass.ErrInvalidMass},
		{name: "no amount", input: "kg", err: mass.ErrInvalidMass},
		{name: "negative", input: "-1 kg", err: mass.ErrInvalidMass},
		{name: "plus sign", input: "+1 kg", err: mass.ErrInvalidMass},
		{name: "exponent", input: "1e3 kg", err: mass.ErrInvalidMass},
		{name: "leading dot", input: ".5 kg", err: mass.ErrInvalidMass},
		{name: "trailing dot", input: "5. kg", err: mass.ErrInvalidMass},
		{name: "unknown unit", input: "3 furlong", err: mass.ErrUnit},
		{name: "unit in wrong case", input: "3 KG", err: mass.ErrInvalidMassUnit},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := mass.ParseMass(tc.input)

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
				assert.ErrorIs(tt, err, mass.ErrInvalidMass)
				assert.True(tt, actual.IsZero())
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
			assert.NoError(tt, actual.Validate())
		})
	}
}

func Test_Mass_String(t *testing.T) {
	tcs := []struct {
		input    mass.Mass
		expected string
	}{
		{input: mass.Mass{Amount: 12.5, Unit: mass.Kilogram}, expected: "12.5 kg"},
		{input: mass.Mass{Amount: 3, Unit: mass.Pound}, expected: "3 lb"},
		{input: mass.Mass{Amount: 0.000001, Unit: mass.Gram}, expected: "0.000001 g"},
		{input: mass.Mass{Amount: 1e21, Unit: mass.Microgram}, expected: "1000000000000000000000 µg"},
	}

	for _, tc := range tcs {
		t.Run(tc.expected, func(tt *testing.T) {
			assert.Equal(tt, tc.expected, tc.input.String())

			parsed, err := mass.ParseMass(tc.input.String())
			assert.NoError(tt, err, "round-trips")
			assert.Equal(tt, tc.input, parsed)
		})
	}
}

func Test_Mass_Convert(t *testing.T) {
	tcs := []struct {
		name     string
		input    mass.Mass
		unit     mass.MassUnit
		expected float64
	}{
		{name: "pound to kilogram", input: mass.MustNewMass(1, mass.Pound), unit: mass.Kilogram, expected: 0.45359237},
		{name: "kilogram to gram", input: mass.MustNewMass(1.5, mass.Kilogram), unit: mass.Gram, expected: 1500},
		{name: "stone to pound", input: mass.MustNewMass(1, mass.Stone), unit: mass.Pound, expected: 14},
		{name: "pound to ounce", input: mass.MustNewMass(1, mass.Pound), unit: mass.Ounce, expected: 16},
		{name: "ton to hundredweight", input: mass.MustNewMass(1, mass.Ton), unit: mass.Hundredweight, expected: 20},
		{name: "apothecaries ounce to scruple", input: mass.MustNewMass(1, mass.ApothecariesOunce), unit: mass.Scruple, expected: 24},
		{name: "tonne to kilogram", input: mass.MustNewMass(2, mass.Tonne), unit: mass.Kilogram, expected: 2000},
		{name: "same unit", input: mass.MustNewMass(7, mass.Gram), unit: mass.Gram, expected: 7},
		{name: "zero", input: mass.MustNewMass(0, mass.Ton), unit: mass.Microgram, expected: 0},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual := tc.input.Convert(tc.unit)

			assert.Equal(tt, tc.unit, actual.Unit)
			assert.InDelta(tt, tc.expected, actual.Amount, 1e-9)
			assert.InDelta(tt, tc.input.Amount*tc.input.Unit.Kilograms(), actual.Amount*actual.Unit.Kilograms(), 1e-9,
				"converting keeps the mass, up to floating-point rounding")
		})
	}
}

func Test_Mass_Compare(t *testing.T) {
	tcs := []struct {
		name     string
		a, b     mass.Mass
		expected int
	}{
		{name: "same unit, equal", a: mass.MustNewMass(1, mass.Kilogram), b: mass.MustNewMass(1, mass.Kilogram), expected: 0},
		{name: "same unit, less", a: mass.MustNewMass(1, mass.Kilogram), b: mass.MustNewMass(2, mass.Kilogram), expected: -1},
		{name: "different units, equal", a: mass.MustNewMass(1, mass.Kilogram), b: mass.MustNewMass(1000, mass.Gram), expected: 0},
		{name: "pound is less than kilogram", a: mass.MustNewMass(1, mass.Pound), b: mass.MustNewMass(1, mass.Kilogram), expected: -1},
		{name: "ton is more than tonne", a: mass.MustNewMass(1, mass.Ton), b: mass.MustNewMass(1, mass.Tonne), expected: 1},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			assert.Equal(tt, tc.expected, tc.a.Compare(tc.b))
			assert.Equal(tt, -tc.expected, tc.b.Compare(tc.a), "antisymmetric")
			assert.Equal(tt, tc.expected == 1, tc.a.GreaterThan(tc.b), "GreaterThan")
			assert.Equal(tt, tc.expected == -1, tc.a.LessThan(tc.b), "LessThan")
			assert.Equal(tt, tc.expected == -1, tc.b.GreaterThan(tc.a), "reversed GreaterThan")
			assert.Equal(tt, tc.expected == 1, tc.b.LessThan(tc.a), "reversed LessThan")
		})
	}
}

func Test_Mass_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input mass.Mass
		errs  []error
	}{
		{name: "valid", input: mass.Mass{Amount: 12.5, Unit: mass.Kilogram}},
		{name: "zero amount", input: mass.Mass{Amount: 0, Unit: mass.Kilogram}},
		{name: "negative", input: mass.Mass{Amount: -1, Unit: mass.Kilogram}, errs: []error{mass.ErrInvalidMass, mass.ErrAmount}},
		{name: "not a number", input: mass.Mass{Amount: math.NaN(), Unit: mass.Kilogram}, errs: []error{mass.ErrAmount}},
		{name: "infinite", input: mass.Mass{Amount: math.Inf(1), Unit: mass.Kilogram}, errs: []error{mass.ErrAmount}},
		{name: "missing unit", input: mass.Mass{Amount: 1}, errs: []error{mass.ErrInvalidMass, mass.ErrUnit, mass.ErrInvalidMassUnit}},
		{name: "every failure is reported", input: mass.Mass{Amount: -1}, errs: []error{mass.ErrAmount, mass.ErrUnit}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) == 0 {
				assert.NoError(tt, err)
				return
			}

			for _, expected := range tc.errs {
				assert.ErrorIs(tt, err, expected)
			}
		})
	}
}

func Test_NewMass(t *testing.T) {
	actual, err := mass.NewMass(12.5, mass.Kilogram)
	assert.NoError(t, err)
	assert.Equal(t, mass.Mass{Amount: 12.5, Unit: mass.Kilogram}, actual)

	_, err = mass.NewMass(-1, mass.Kilogram)
	assert.ErrorIs(t, err, mass.ErrAmount)

	assert.Panics(t, func() { mass.MustNewMass(1, mass.ZeroMassUnit) })
}

func Test_Mass_JSON(t *testing.T) {
	type wrapper struct {
		Weight mass.Mass `json:"weight"`
	}

	expected := wrapper{Weight: mass.MustNewMass(12.5, mass.Kilogram)}

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"weight":"12.5 kg"}`, string(data))

	var actual wrapper
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"weight":"12kg"}`), &actual), mass.ErrInvalidMass)
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"weight":{"amount":12.5,"unit":"kg"}}`), &actual), mass.ErrInvalidMass)
	assert.Equal(t, expected, actual, "invalid JSON leaves the value unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`{"weight":null}`), &actual))
	assert.Equal(t, expected, actual, "null leaves the value unchanged")

	_, err = json.Marshal(wrapper{})
	assert.ErrorIs(t, err, mass.ErrInvalidMass, "an unset Mass is not encoded")
}

func Test_Mass_Text(t *testing.T) {
	m := map[mass.Mass]string{mass.MustNewMass(3, mass.Pound): "a"}

	data, err := json.Marshal(m)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"3 lb":"a"}`, string(data))

	var actual map[mass.Mass]string
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, m, actual)
}
