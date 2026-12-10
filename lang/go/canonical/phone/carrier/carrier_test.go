package carrier_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/phone/carrier"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_NewCarrier(t *testing.T) {
	tcs := []struct {
		name  string
		name2 string
		desc  string
		err   error
	}{
		{name: "valid", name2: "Vodafone"},
		{name: "min name", name2: "X"},
		{name: "max name", name2: strings.Repeat("a", 100)},
		{name: "max name counts runes", name2: strings.Repeat("é", 100)},
		{name: "with description", name2: "T-Mobile", desc: "A mobile network operator."},
		{name: "empty name", name2: "", err: carrier.ErrName},
		{name: "name too long", name2: strings.Repeat("a", 101), err: carrier.ErrName},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := carrier.NewCarrier(tc.name2, tc.desc)

			if tc.err != nil {
				assert.ErrorIs(tt, err, carrier.ErrInvalid)
				assert.ErrorIs(tt, err, tc.err)
				assert.True(tt, actual.Id.IsZero())
				return
			}

			assert.NoError(tt, err)
			assert.False(tt, actual.Id.IsZero())
			assert.NoError(tt, actual.Validate())

			if tc.desc == "" {
				assert.True(tt, actual.Description.Empty())
			} else {
				assert.Equal(tt, description.Description(tc.desc), actual.Description.Get())
			}
		})
	}
}

func Test_Carrier_Validate(t *testing.T) {
	valid := carrier.MustNewCarrier("Vodafone", "")

	tcs := []struct {
		name  string
		input carrier.Carrier
		errs  []error
	}{
		{name: "valid", input: valid},
		{name: "empty id is valid", input: carrier.Carrier{Name: "Vodafone"}},
		{name: "empty name", input: carrier.Carrier{Id: valid.Id}, errs: []error{carrier.ErrName}},
		{name: "empty description", input: carrier.Carrier{
			Id:          valid.Id,
			Name:        "Vodafone",
			Description: optioner.Some(description.Description("")),
		}, errs: []error{carrier.ErrDescription}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, carrier.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Carrier_JSON(t *testing.T) {
	model := carrier.MustNewCarrier("Vodafone", "A mobile network operator.")

	data, err := json.Marshal(model)
	assert.NoError(t, err)
	assert.Contains(t, string(data), `"name":"Vodafone"`)

	var decoded carrier.Carrier
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, model, decoded)

	var unchanged = model
	assert.NoError(t, json.Unmarshal([]byte("null"), &unchanged))
	assert.Equal(t, model, unchanged)

	assert.Error(t, json.Unmarshal([]byte(`{"id":"00000000-0000-0000-0000-000000000000","name":""}`), &decoded))
}

func Test_Carrier_MustNew(t *testing.T) {
	assert.NotPanics(t, func() { carrier.MustNewCarrier("Vodafone", "") })
	assert.Panics(t, func() { carrier.MustNewCarrier("", "") })
}
