package personal_identification_number_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/personal-identification-number"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func valid(fn func(*personal_identification_number.PersonalIdentificationNumber)) personal_identification_number.PersonalIdentificationNumber {
	value := personal_identification_number.PersonalIdentificationNumber{Code: "0123"}
	fn(&value)
	return value
}

func Test_PersonalIdentificationNumber_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input personal_identification_number.PersonalIdentificationNumber
		errs  []error
	}{
		{name: "four digits", input: valid(func(*personal_identification_number.PersonalIdentificationNumber) {})},
		{name: "leading zeroes are kept", input: valid(func(v *personal_identification_number.PersonalIdentificationNumber) { v.Code = "0000" })},
		{name: "twelve digits", input: valid(func(v *personal_identification_number.PersonalIdentificationNumber) { v.Code = "123456789012" })},
		{name: "with description", input: valid(func(v *personal_identification_number.PersonalIdentificationNumber) {
			v.Description = optioner.Some(description.Description("Bank card"))
		})},
		{name: "empty code", input: valid(func(v *personal_identification_number.PersonalIdentificationNumber) { v.Code = "" }), errs: []error{personal_identification_number.ErrCode}},
		{name: "three digits", input: valid(func(v *personal_identification_number.PersonalIdentificationNumber) { v.Code = "123" }), errs: []error{personal_identification_number.ErrCode}},
		{name: "thirteen digits", input: valid(func(v *personal_identification_number.PersonalIdentificationNumber) { v.Code = "1234567890123" }), errs: []error{personal_identification_number.ErrCode}},
		{name: "letters", input: valid(func(v *personal_identification_number.PersonalIdentificationNumber) { v.Code = "12a4" }), errs: []error{personal_identification_number.ErrCode}},
		{name: "spaces inside", input: valid(func(v *personal_identification_number.PersonalIdentificationNumber) { v.Code = "12 4" }), errs: []error{personal_identification_number.ErrCode}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, personal_identification_number.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				// A PIN is a secret: the failure never repeats it.
				if tc.input.Code != "" {
					assert.NotContains(tt, err.Error(), tc.input.Code)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_PersonalIdentificationNumber_New(t *testing.T) {
	actual, err := personal_identification_number.New(" 0123 ", " Bank card ")
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, "0123", actual.Code)
	assert.Equal(t, optioner.Some(description.Description("Bank card")), actual.Description)

	bare, err := personal_identification_number.New("0123", "")
	assert.NoError(t, err)
	assert.False(t, bare.Description.Defined())

	_, err = personal_identification_number.New("123", "")
	assert.ErrorIs(t, err, personal_identification_number.ErrCode)

	assert.Panics(t, func() { personal_identification_number.MustNew("abcd", "") })
}

func Test_PersonalIdentificationNumber_JSON_and_DTO(t *testing.T) {
	actual := valid(func(v *personal_identification_number.PersonalIdentificationNumber) {
		v.Description = optioner.Some(description.Description("Bank card"))
	})

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "code")
	assert.Contains(t, fields, "description")
	assert.JSONEq(t, `"0123"`, string(fields["code"]))

	var decoded personal_identification_number.PersonalIdentificationNumber
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	// A bad code is refused on decode.
	var rejected personal_identification_number.PersonalIdentificationNumber
	err = json.Unmarshal([]byte(`{"code":"`+strings.Repeat("9", 13)+`"}`), &rejected)
	assert.ErrorIs(t, err, personal_identification_number.ErrCode)

	bare := valid(func(*personal_identification_number.PersonalIdentificationNumber) {})

	raw, err = json.Marshal(bare)
	require.NoError(t, err)

	fields = nil
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "description")

	model, err := actual.ToDto().ToModel()
	require.NoError(t, err)
	assert.Equal(t, actual, model)
	require.NoError(t, actual.ToDto().Validate())
}
