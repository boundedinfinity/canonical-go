package uk_weights_and_measures_act_1985_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	uk "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/uk-weights-and-measures-act-1985"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func stone() uk.UKWeightsAndMeasuresAct1985 {
	si := 6.35029318
	return uk.MustNewUKWeightsAndMeasuresAct1985("Stone", nil, "14 pounds", "mass", "VI", &si, "")
}

func Test_UKWeightsAndMeasuresAct1985_Validate(t *testing.T) {
	valid := func(fn func(*uk.UKWeightsAndMeasuresAct1985)) uk.UKWeightsAndMeasuresAct1985 {
		u := stone()
		u.Id = id.MustParse(testId)
		fn(&u)
		return u
	}

	tcs := []struct {
		name  string
		input uk.UKWeightsAndMeasuresAct1985
		errs  []error
	}{
		{name: "si value", input: valid(func(*uk.UKWeightsAndMeasuresAct1985) {})},
		{name: "name empty", input: valid(func(u *uk.UKWeightsAndMeasuresAct1985) { u.Name = "" }), errs: []error{uk.ErrName}},
		{name: "name not in data", input: valid(func(u *uk.UKWeightsAndMeasuresAct1985) { u.Name = "Stone-ish" }), errs: []error{uk.ErrName}},
		{name: "definition too long", input: valid(func(u *uk.UKWeightsAndMeasuresAct1985) { u.Definition = strings.Repeat("a", 201) }), errs: []error{uk.ErrDefinition}},
		{name: "definition differs from data", input: valid(func(u *uk.UKWeightsAndMeasuresAct1985) { u.Definition = "13 pounds" }), errs: []error{uk.ErrDefinition}},
		{name: "quantity unknown", input: valid(func(u *uk.UKWeightsAndMeasuresAct1985) { u.Quantity = "time" }), errs: []error{uk.ErrQuantity}},
		{name: "part unknown", input: valid(func(u *uk.UKWeightsAndMeasuresAct1985) { u.Part = "VII" }), errs: []error{uk.ErrPart}},
		{name: "both si", input: valid(func(u *uk.UKWeightsAndMeasuresAct1985) { u.SIRatio = optioner.Some("1/2") }), errs: []error{uk.ErrSIEquivalent}},
		{name: "neither si", input: valid(func(u *uk.UKWeightsAndMeasuresAct1985) { u.SIValue = optioner.None[float64]() }), errs: []error{uk.ErrSIEquivalent}},
		{name: "si ratio", input: valid(func(u *uk.UKWeightsAndMeasuresAct1985) {
			u.SIValue = optioner.None[float64]()
			u.SIRatio = optioner.Some("2/1")
		}), errs: []error{uk.ErrSIValue, uk.ErrSIRatio}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, uk.ErrInvalidUKWeightsAndMeasuresAct1985)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_UKWeightsAndMeasuresAct1985_JSON(t *testing.T) {
	actual := stone()

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded uk.UKWeightsAndMeasuresAct1985
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)
}
