package business_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/business"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_Business_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input business.Business
		errs  []error
	}{
		{name: "name", input: business.Business{Id: id.Random(), Name: "Acme Bakery"}},
		{name: "all fields", input: business.Business{Id: id.Random(), Name: "Acme Bakery", Description: optioner.Some(description.Description("A bakery."))}},
		{name: "name empty", input: business.Business{Id: id.Random()}, errs: []error{business.ErrInvalid, business.ErrName}},
		{name: "name too long", input: business.Business{Id: id.Random(), Name: strings.Repeat("a", 101)}, errs: []error{business.ErrInvalid, business.ErrName}},
		{name: "description empty", input: business.Business{Id: id.Random(), Name: "Acme Bakery", Description: optioner.Some(description.Description(""))}, errs: []error{business.ErrInvalid, business.ErrDescription, description.ErrInvalid}},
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

func Test_Business_JSON_and_DTO(t *testing.T) {
	actual := business.MustNew("Acme Bakery", "A bakery.")

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded business.Business
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}
