package mass_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/mass"
	"github.com/stretchr/testify/assert"
)

func Test_ParseMassUnit(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected mass.MassUnit
		err      error
	}{
		{name: "symbol", input: "kg", expected: mass.Kilogram},
		{name: "micro symbol", input: "µg", expected: mass.Microgram},
		{name: "dotted symbol", input: "oz.ap", expected: mass.ApothecariesOunce},
		{name: "name", input: "Kilogram", expected: mass.Kilogram},
		{name: "lowercase name", input: "pound", expected: mass.Pound},
		{name: "multi-word name", input: "apothecaries drachm", expected: mass.ApothecariesDrachm},
		{name: "empty", input: "", err: mass.ErrInvalidMassUnit},
		{name: "symbols match exactly", input: "KG", err: mass.ErrInvalidMassUnit},
		{name: "megagram is not milligram", input: "Mg", err: mass.ErrInvalidMassUnit},
		{name: "plural", input: "pounds", err: mass.ErrInvalidMassUnit},
		{name: "unknown", input: "furlong", err: mass.ErrInvalidMassUnit},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := mass.ParseMassUnit(tc.input)

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
				assert.True(tt, actual.IsZero())
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_MassUnit_Values(t *testing.T) {
	assert.Len(t, mass.MassUnits, 20)

	seen := map[string]bool{}

	for _, u := range mass.MassUnits {
		assert.NoError(t, u.Validate(), u.Name())
		assert.Greater(t, u.Kilograms(), 0.0, u.Name())
		assert.False(t, seen[u.String()], "symbol %q is unique", u.String())
		seen[u.String()] = true

		bySymbol, err := mass.ParseMassUnit(u.String())
		assert.NoError(t, err)
		assert.Equal(t, u, bySymbol, "symbol round-trips")

		byName, err := mass.ParseMassUnit(u.Name())
		assert.NoError(t, err)
		assert.Equal(t, u, byName, "name round-trips")
	}
}

// Test_MassUnit_Factors checks the factors against their definitions: the
// pound is exactly 0.45359237 kg, and the grain is 1/7000 lb.
func Test_MassUnit_Factors(t *testing.T) {
	lb := mass.Pound.Kilograms()
	gr := mass.Grain.Kilograms()

	assert.Equal(t, 0.45359237, lb)
	assert.InDelta(t, lb/7000, gr, 1e-18)

	tcs := []struct {
		unit     mass.MassUnit
		expected float64
	}{
		{unit: mass.Gram, expected: 0.001},
		{unit: mass.Tonne, expected: 1000},
		{unit: mass.Quintal, expected: 100},
		{unit: mass.Dram, expected: lb / 256},
		{unit: mass.Ounce, expected: lb / 16},
		{unit: mass.Stone, expected: lb * 14},
		{unit: mass.Quarter, expected: lb * 28},
		{unit: mass.Cental, expected: lb * 100},
		{unit: mass.Hundredweight, expected: lb * 112},
		{unit: mass.Ton, expected: lb * 2240},
		{unit: mass.Pennyweight, expected: gr * 24},
		{unit: mass.Scruple, expected: gr * 20},
		{unit: mass.ApothecariesDrachm, expected: gr * 60},
		{unit: mass.ApothecariesOunce, expected: gr * 480},
		{unit: mass.Slug, expected: lb * 9.80665 / 0.3048},
	}

	for _, tc := range tcs {
		t.Run(tc.unit.Name(), func(tt *testing.T) {
			assert.InEpsilon(tt, tc.expected, tc.unit.Kilograms(), 1e-12)
		})
	}
}

func Test_MassUnit_Validate(t *testing.T) {
	assert.ErrorIs(t, mass.ZeroMassUnit.Validate(), mass.ErrInvalidMassUnit)
	assert.ErrorIs(t, mass.MassUnit(21).Validate(), mass.ErrInvalidMassUnit)
	assert.Equal(t, "MassUnit(0)", mass.ZeroMassUnit.String())
	assert.Equal(t, "", mass.ZeroMassUnit.Name())
	assert.Equal(t, 0.0, mass.ZeroMassUnit.Kilograms())
}

func Test_MassUnit_JSON(t *testing.T) {
	type wrapper struct {
		Unit mass.MassUnit `json:"unit"`
	}

	expected := wrapper{Unit: mass.Microgram}

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"unit":"µg"}`, string(data))

	var actual wrapper
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	assert.NoError(t, json.Unmarshal([]byte(`{"unit":"stone"}`), &actual), "names are accepted")
	assert.Equal(t, mass.Stone, actual.Unit)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"unit":"furlong"}`), &actual), mass.ErrInvalidMassUnit)
	assert.Equal(t, mass.Stone, actual.Unit, "invalid JSON leaves the value unchanged")

	_, err = json.Marshal(wrapper{})
	assert.ErrorIs(t, err, mass.ErrInvalidMassUnit, "an unset MassUnit is not encoded")
}
