package insurance_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/insurance"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_Insurance_Validate(t *testing.T) {
	period := optioner.Some(time.MustNewDateRange(
		optioner.Some(time.MustParseDate("2024-01-01")),
		optioner.Some(time.MustParseDate("2024-12-31")),
	))

	tcs := []struct {
		name  string
		input insurance.Insurance
		errs  []error
	}{
		{name: "required", input: insurance.Insurance{Id: id.Random(), Provider: "Blue Cross", PolicyNumber: "XYZ-1"}},
		{name: "all fields", input: insurance.Insurance{Id: id.Random(), Provider: "Blue Cross", PolicyNumber: "XYZ-1", Period: period}},
		{name: "provider empty", input: insurance.Insurance{Id: id.Random(), PolicyNumber: "X"}, errs: []error{insurance.ErrInvalid, insurance.ErrProvider}},
		{name: "provider too long", input: insurance.Insurance{Id: id.Random(), Provider: strings.Repeat("a", 101), PolicyNumber: "X"}, errs: []error{insurance.ErrInvalid, insurance.ErrProvider}},
		{name: "policy empty", input: insurance.Insurance{Id: id.Random(), Provider: "Blue Cross"}, errs: []error{insurance.ErrInvalid, insurance.ErrPolicyNumber}},
		{name: "policy too long", input: insurance.Insurance{Id: id.Random(), Provider: "Blue Cross", PolicyNumber: strings.Repeat("a", 51)}, errs: []error{insurance.ErrInvalid, insurance.ErrPolicyNumber}},
		{name: "period invalid", input: insurance.Insurance{Id: id.Random(), Provider: "Blue Cross", PolicyNumber: "X", Period: optioner.Some(time.DateRange{})}, errs: []error{insurance.ErrInvalid, insurance.ErrPeriod}},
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

func Test_Insurance_JSON_and_DTO(t *testing.T) {
	actual := insurance.MustNew("Blue Cross", "XYZ-1", optioner.Some(time.MustNewDateRange(optioner.Some(time.MustParseDate("2024-01-01")), optioner.None[time.Date]())))

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded insurance.Insurance
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}
