package iso_iec_5218_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_New(t *testing.T) {
	tcs := []struct {
		name  string
		code  string
		nname string
		desc  string
		errs  []error
	}{
		{name: "not known", code: "0", nname: "Not Known"},
		{name: "male", code: "1", nname: "Male"},
		{name: "female with description", code: "2", nname: "Female", desc: "The person is female."},
		{name: "not applicable", code: "9", nname: "Not Applicable"},
		{name: "description is trimmed", code: "1", nname: "Male", desc: "  Male.  "},
		{name: "name empty", code: "1", nname: "", errs: []error{iso_iec_5218.ErrName}},
		{name: "name too long", code: "1", nname: strings.Repeat("a", 51), errs: []error{iso_iec_5218.ErrName}},
		{name: "name does not match the file", code: "1", nname: "Female", errs: []error{iso_iec_5218.ErrName}},
		{name: "code not in the file", code: "3", nname: "Male", errs: []error{iso_iec_5218.ErrCode}},
		{name: "code empty", code: "", nname: "Male", errs: []error{iso_iec_5218.ErrCode}},
		{name: "description too long", code: "1", nname: "Male", desc: strings.Repeat("a", 251), errs: []error{iso_iec_5218.ErrDescription}},
		{
			name:  "reports every failure",
			code:  "3",
			nname: "",
			desc:  strings.Repeat("a", 251),
			errs:  []error{iso_iec_5218.ErrCode, iso_iec_5218.ErrName, iso_iec_5218.ErrDescription},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := iso_iec_5218.NewISOIEC5218(tc.code, tc.nname, tc.desc)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, iso_iec_5218.ErrInvalidISOIEC5218)

				for _, expected := range tc.errs {
					assert.ErrorIs(tt, err, expected)
				}

				assert.Equal(tt, iso_iec_5218.ISOIEC5218{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.False(tt, actual.Id.IsZero())
			assert.Equal(tt, tc.code, actual.Code)
			assert.Equal(tt, tc.nname, actual.Name)
			assert.Equal(tt, optioner.OfZero(description.Description(strings.TrimSpace(tc.desc))), actual.Description)
		})
	}
}

func Test_MustNew_panics(t *testing.T) {
	assert.Panics(t, func() {
		iso_iec_5218.MustNewISOIEC5218("1", "Female", "")
	})
}

func Test_Validate_bad_id(t *testing.T) {
	err := iso_iec_5218.ISOIEC5218{Id: id.ID{1}, Code: "1", Name: "Male"}.Validate()

	assert.ErrorIs(t, err, iso_iec_5218.ErrInvalidISOIEC5218)
	assert.ErrorIs(t, err, iso_iec_5218.ErrId)
	assert.ErrorIs(t, err, id.ErrInvalid)
}

func Test_JSON(t *testing.T) {
	value := iso_iec_5218.MustNewISOIEC5218("2", "Female", "The person is female.")

	data, err := json.Marshal(value)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+value.Id.String()+`","code":"2","name":"Female","description":"The person is female."}`, string(data))

	var actual iso_iec_5218.ISOIEC5218
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, value, actual)

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, value, actual, "unchanged on null")

	err = json.Unmarshal([]byte(`{"code":"2","name":"Male"}`), &actual)
	assert.ErrorIs(t, err, iso_iec_5218.ErrName)
	assert.Equal(t, value, actual, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`{"code":"1","name":"Male"}`), &actual))
	assert.False(t, actual.Description.Defined(), "description is optional")
}

func Test_MarshalJSON_omits_absent_description(t *testing.T) {
	data, err := json.Marshal(iso_iec_5218.MustNewISOIEC5218("1", "Male", ""))
	assert.NoError(t, err)
	assert.NotContains(t, string(data), "description")
}
