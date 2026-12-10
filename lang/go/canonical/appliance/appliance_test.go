package appliance_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/appliance"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_Appliance_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input appliance.Appliance
		errs  []error
	}{
		{name: "name", input: appliance.Appliance{Id: id.Random(), Name: "Dishwasher"}},
		{name: "all fields", input: appliance.Appliance{Id: id.Random(), Name: "Dishwasher", Model: optioner.Some("WDT780SAEM")}},
		{name: "name empty", input: appliance.Appliance{Id: id.Random()}, errs: []error{appliance.ErrInvalidAppliance, appliance.ErrName}},
		{name: "name too long", input: appliance.Appliance{Id: id.Random(), Name: strings.Repeat("a", 101)}, errs: []error{appliance.ErrInvalidAppliance, appliance.ErrName}},
		{name: "model empty", input: appliance.Appliance{Id: id.Random(), Name: "Dishwasher", Model: optioner.Some("")}, errs: []error{appliance.ErrInvalidAppliance, appliance.ErrModel}},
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

func Test_Appliance_JSON_and_DTO(t *testing.T) {
	actual := appliance.MustNew("Dishwasher", "WDT780SAEM")

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded appliance.Appliance
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}

func Test_AppliancePart_Validate_and_DTO(t *testing.T) {
	actual := appliance.MustNewAppliancePart("Water filter", "A replacement filter.")
	assert.NoError(t, actual.Validate())

	part := appPartMust("Water filter")
	raw, err := json.Marshal(part)
	assert.NoError(t, err)

	var decoded appPart
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, part, decoded)

	assert.ErrorIs(t, appliance.AppliancePart{Id: id.MustParse("0b7c6c2e-0000-4000-8000-000000000000")}.Validate(), appliance.ErrInvalidAppliancePart)
}

func appPartMust(name string) appliance.AppliancePart {
	return appliance.AppliancePart{Id: id.Random(), Name: name, Description: optioner.Some(description.Description("A part."))}
}

type appPart = appliance.AppliancePart
