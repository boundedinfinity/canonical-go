package mass_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/mass"
	nist "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findUnit(t *testing.T, symbol string) mass.MassUnit {
	t.Helper()

	for _, unit := range mass.MassUnits {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit
		}
	}

	t.Fatalf("no mass unit with symbol %q", symbol)
	return mass.MassUnit{}
}

func findNIST(t *testing.T, name string) nist.NISTHandbook44 {
	t.Helper()

	for _, unit := range nist.NISTHandbook44s {
		if unit.Quantity == "mass" && unit.Name == name {
			return unit
		}
	}

	t.Fatalf("no NIST mass unit %q", name)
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

func Test_MassUnit_Validate(t *testing.T) {
	kilogram := findNIST(t, "kilogram")

	tcs := []struct {
		name  string
		input mass.MassUnit
		errs  []error
	}{
		{name: "nist only", input: mass.MassUnit{NIST: optioner.Some(kilogram)}},
		{name: "name only", input: mass.MassUnit{Name: optioner.Some("kilogram")}},
		{name: "nist and ucum agree", input: mass.MassUnit{NIST: optioner.Some(kilogram), UCUM: optioner.Some(findUCUM(t, "kg"))}},
		{name: "empty", input: mass.MassUnit{}, errs: []error{mass.ErrInvalidMassUnit, mass.ErrRequired}},
		{name: "name too long", input: mass.MassUnit{Name: optioner.Some(strings.Repeat("a", 51))}, errs: []error{mass.ErrInvalidMassUnit, mass.ErrName}},
		{name: "description empty", input: mass.MassUnit{Description: optioner.Some(description.Description(""))}, errs: []error{mass.ErrInvalidMassUnit, mass.ErrDescription, description.ErrInvalid}},
		{name: "nist and ucum disagree", input: mass.MassUnit{NIST: optioner.Some(pound()), UCUM: optioner.Some(findUCUM(t, "kg"))}, errs: []error{mass.ErrInvalidMassUnit, mass.ErrUnitSize}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, mass.ErrInvalidMassUnit)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func pound() nist.NISTHandbook44 {
	for _, unit := range nist.NISTHandbook44s {
		if unit.Quantity == "mass" && unit.Name == "avoirdupois pound" {
			return unit
		}
	}

	return nist.NISTHandbook44{}
}

func Test_Mass_Validate(t *testing.T) {
	kg := findUnit(t, "kg")

	assert.NoError(t, mass.MustNewMass(70.5, kg).Validate())
	assert.ErrorIs(t, mass.Mass{Amount: -1, Unit: kg}.Validate(), mass.ErrAmount)
	assert.ErrorIs(t, mass.Mass{Amount: 1}.Validate(), mass.ErrInvalidMassUnit)
}

func Test_Mass_String_and_JSON(t *testing.T) {
	actual := mass.MustNewMass(70.5, findUnit(t, "kg"))
	assert.Equal(t, "70.5 kg", actual.String())

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"70.5 kg"`, string(raw))

	var decoded mass.Mass
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"70.5"`), &decoded), mass.ErrFormat)
}

func Test_ParseMass(t *testing.T) {
	actual, err := mass.ParseMass(" 70.5 kg ")
	assert.NoError(t, err)
	assert.Equal(t, 70.5, actual.Amount)
	assert.Equal(t, "kg", mustSymbol(t, actual.Unit))

	_, err = mass.ParseMass("70.5")
	assert.ErrorIs(t, err, mass.ErrFormat)

	_, err = mass.ParseMass("70.5 zz")
	assert.ErrorIs(t, err, mass.ErrFormat)
}

func Test_Mass_Convert(t *testing.T) {
	kg := mass.MustNewMass(1, findUnit(t, "kg"))
	pounds := kg.Convert(findUnit(t, "lb"))
	assert.InDelta(t, 2.2046226218, pounds.Amount, 1e-9)

	back := pounds.Convert(findUnit(t, "kg"))
	assert.InDelta(t, 1, back.Amount, 1e-12)
}

func mustSymbol(t *testing.T, unit mass.MassUnit) string {
	t.Helper()
	symbol, ok := unit.Symbol()
	require.True(t, ok)
	return symbol
}
