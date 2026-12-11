package phonenumber_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/phone/phone-number"
	iso3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_PhoneNumber_ToDto(t *testing.T) {
	region := validRegion()
	model := phonenumber.MustNew(1, "4155552671", region, "204")

	assert.Equal(t, phonenumber.PhoneNumberDto{
		Id:                        model.Id,
		CountryCode:               1,
		NationalSignificantNumber: "4155552671",
		E164:                      "+14155552671",
		Region:                    region.Id,
		Extension:                 optioner.Some("204"),
	}, model.ToDto())
}

func Test_PhoneNumberDto_Validate(t *testing.T) {
	valid := phonenumber.MustNew(1, "4155552671", validRegion(), "204").ToDto()

	modify := func(fn func(*phonenumber.PhoneNumberDto)) phonenumber.PhoneNumberDto {
		dto := valid
		fn(&dto)
		return dto
	}

	tcs := []struct {
		name  string
		input phonenumber.PhoneNumberDto
		errs  []error
	}{
		{name: "valid", input: valid},
		{name: "nil region id is valid", input: modify(func(d *phonenumber.PhoneNumberDto) { d.Region = id.Zero() })},
		{name: "absent extension", input: modify(func(d *phonenumber.PhoneNumberDto) { d.Extension = optioner.None[string]() })},
		{name: "country code below minimum", input: modify(func(d *phonenumber.PhoneNumberDto) { d.CountryCode = 0 }), errs: []error{phonenumber.ErrCountryCode}},
		{name: "national number not digits", input: modify(func(d *phonenumber.PhoneNumberDto) { d.NationalSignificantNumber = "415.555.2671" }), errs: []error{phonenumber.ErrNationalSignificantNumber}},
		{name: "e164 missing", input: modify(func(d *phonenumber.PhoneNumberDto) { d.E164 = "" }), errs: []error{phonenumber.ErrE164}},
		{name: "extension empty", input: modify(func(d *phonenumber.PhoneNumberDto) { d.Extension = optioner.Some("") }), errs: []error{phonenumber.ErrExtension}},
		{name: "extension 41 runes", input: modify(func(d *phonenumber.PhoneNumberDto) { d.Extension = optioner.Some(strings.Repeat("é", 41)) }), errs: []error{phonenumber.ErrExtension}},
		{
			name:  "reports every failure",
			input: phonenumber.PhoneNumberDto{},
			errs:  []error{phonenumber.ErrCountryCode, phonenumber.ErrNationalSignificantNumber, phonenumber.ErrE164},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, phonenumber.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_PhoneNumberDto_ToModel(t *testing.T) {
	region := validRegion()
	invalidRegion := iso3166.ISO3166{Id: id.Random()}
	errNotFound := errors.New("not found")

	regions := resolve.Func[id.ID, iso3166.ISO3166](func(key id.ID) (iso3166.ISO3166, error) {
		switch key {
		case region.Id:
			return region, nil
		case invalidRegion.Id:
			return invalidRegion, nil
		}

		return iso3166.ISO3166{}, errNotFound
	})

	model := phonenumber.MustNew(1, "4155552671", region, "204")

	withRegion := func(r id.ID) phonenumber.PhoneNumberDto {
		dto := model.ToDto()
		dto.Region = r
		return dto
	}

	tcs := []struct {
		name     string
		input    phonenumber.PhoneNumberDto
		expected phonenumber.PhoneNumber
		errs     []error
	}{
		{name: "round trip", input: model.ToDto(), expected: model},
		{name: "e164 is computed", input: func() phonenumber.PhoneNumberDto {
			dto := model.ToDto()
			dto.E164 = "+999"
			return dto
		}(), expected: model},
		{
			name:  "invalid dto",
			input: phonenumber.PhoneNumberDto{},
			errs:  []error{phonenumber.ErrInvalid, phonenumber.ErrCountryCode, phonenumber.ErrNationalSignificantNumber, phonenumber.ErrE164},
		},
		{name: "unknown region", input: withRegion(id.Random()), errs: []error{resolve.ErrResolve, errNotFound}},
		{name: "invalid resolved region", input: withRegion(invalidRegion.Id), errs: []error{phonenumber.ErrInvalid, phonenumber.ErrRegion, iso3166.ErrInvalid}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := tc.input.ToModel(regions)

			if len(tc.errs) > 0 {
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				assert.Equal(tt, phonenumber.PhoneNumber{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_PhoneNumberDto_JSON(t *testing.T) {
	region := validRegion()
	model := phonenumber.MustNew(1, "4155552671", region, "204")
	dto := model.ToDto()

	t.Run("all fields", func(tt *testing.T) {
		data, err := json.Marshal(dto)
		require.NoError(tt, err)

		expected := `{"id":"` + model.Id.String() + `","country-code":1,"national-significant-number":"4155552671","e164":"+14155552671","region":"` + region.Id.String() + `","extension":"204"}`
		assert.JSONEq(tt, expected, string(data))

		var actual phonenumber.PhoneNumberDto
		require.NoError(tt, json.Unmarshal(data, &actual))
		assert.Equal(tt, dto, actual)
	})

	t.Run("absent extension is omitted", func(tt *testing.T) {
		bare := phonenumber.MustNew(1, "4155552671", region, "").ToDto()

		data, err := json.Marshal(bare)
		require.NoError(tt, err)
		assert.NotContains(tt, string(data), "extension")
		assert.NotContains(tt, string(data), "null")
	})

	t.Run("e164 is computed on decode", func(tt *testing.T) {
		payload := `{"country-code":1,"national-significant-number":"4155552671","e164":"+44","region":"` + region.Id.String() + `"}`

		var actual phonenumber.PhoneNumberDto
		require.NoError(tt, json.Unmarshal([]byte(payload), &actual))
		assert.Equal(tt, "+14155552671", actual.E164)
	})

	t.Run("null leaves the receiver unchanged", func(tt *testing.T) {
		actual := dto
		assert.NoError(tt, json.Unmarshal([]byte(`null`), &actual))
		assert.Equal(tt, dto, actual)
	})

	t.Run("invalid leaves the receiver unchanged", func(tt *testing.T) {
		payload := `{"country-code":1,"national-significant-number":"","region":"` + region.Id.String() + `"}`

		actual := dto
		err := json.Unmarshal([]byte(payload), &actual)
		assert.ErrorIs(tt, err, phonenumber.ErrNationalSignificantNumber)
		assert.Equal(tt, dto, actual)
	})
}
