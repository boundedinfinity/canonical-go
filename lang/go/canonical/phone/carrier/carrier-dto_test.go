package carrier_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/phone/carrier"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_Carrier_ToDto(t *testing.T) {
	model := carrier.MustNewCarrier("Vodafone", "A mobile network operator.")

	assert.Equal(t, carrier.CarrierDto{
		Id:          model.Id,
		Name:        "Vodafone",
		Description: optioner.Some(description.Description("A mobile network operator.")),
	}, model.ToDto())
}

func Test_CarrierDto_ToModel(t *testing.T) {
	model := carrier.MustNewCarrier("Vodafone", "")

	rebuilt, err := model.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, rebuilt)
}

func Test_CarrierDto_Validate(t *testing.T) {
	valid := carrier.MustNewCarrier("Vodafone", "").ToDto()

	tcs := []struct {
		name  string
		input carrier.CarrierDto
		errs  []error
	}{
		{name: "valid", input: valid},
		{name: "empty name", input: carrier.CarrierDto{Name: ""}, errs: []error{carrier.ErrName}},
		{name: "empty description", input: carrier.CarrierDto{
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

func Test_CarrierDto_JSON(t *testing.T) {
	dto := carrier.MustNewCarrier("Vodafone", "").ToDto()

	data, err := json.Marshal(dto)
	assert.NoError(t, err)

	var decoded carrier.CarrierDto
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, dto, decoded)

	assert.Error(t, json.Unmarshal([]byte(`{"name":""}`), &decoded))
}
