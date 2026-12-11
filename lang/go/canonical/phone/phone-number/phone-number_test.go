package phone_number_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/phone/phone-number"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validRegion() iso_3166.ISO3166 {
	return iso_3166.MustNew("US", "USA", "840", "United States", "", true)
}

func Test_PhoneNumber_Validate(t *testing.T) {
	region := validRegion()

	valid := func(fn func(*phone_number.PhoneNumber)) phone_number.PhoneNumber {
		number := phone_number.PhoneNumber{
			Id:                        id.MustParse("b5a5b96c-5955-44c4-8d53-2c7fd1090a02"),
			CountryCode:               1,
			NationalSignificantNumber: "4155552671",
			E164:                      "+14155552671",
			Region:                    region,
		}
		fn(&number)

		// E.164 is derived, so a row that changes CountryCode or the national
		// number keeps it consistent; rows that want a wrong or missing value
		// overwrite it after calling this.
		number.E164 = "+" + strconv.Itoa(number.CountryCode) + number.NationalSignificantNumber

		return number
	}

	tcs := []struct {
		name  string
		input phone_number.PhoneNumber
		errs  []error
	}{
		{name: "required fields", input: valid(func(p *phone_number.PhoneNumber) {})},
		{name: "with extension", input: valid(func(p *phone_number.PhoneNumber) {
			p.Extension = optioner.Some("1234")
		})},
		{name: "nil id is valid", input: valid(func(n *phone_number.PhoneNumber) { n.Id = id.Zero() })},
		{name: "country code 1", input: valid(func(n *phone_number.PhoneNumber) { n.CountryCode = 1 })},
		{name: "country code 999", input: valid(func(n *phone_number.PhoneNumber) { n.CountryCode = 999 })},
		{name: "leading zero kept", input: valid(func(n *phone_number.PhoneNumber) { n.NationalSignificantNumber = "0123456789" })},
		{name: "extension 40 runes", input: valid(func(n *phone_number.PhoneNumber) { n.Extension = optioner.Some(strings.Repeat("é", 40)) })},
		{name: "country code below minimum", input: valid(func(n *phone_number.PhoneNumber) { n.CountryCode = 0 }), errs: []error{phone_number.ErrCountryCode}},
		{name: "country code above maximum", input: valid(func(n *phone_number.PhoneNumber) { n.CountryCode = 1000 }), errs: []error{phone_number.ErrCountryCode}},
		{name: "national number empty", input: valid(func(n *phone_number.PhoneNumber) { n.NationalSignificantNumber = "" }), errs: []error{phone_number.ErrNationalSignificantNumber}},
		{name: "national number not digits", input: valid(func(n *phone_number.PhoneNumber) { n.NationalSignificantNumber = "415 555 2671" }), errs: []error{phone_number.ErrNationalSignificantNumber}},
		{name: "e164 missing", input: func() phone_number.PhoneNumber {
			n := valid(func(*phone_number.PhoneNumber) {})
			n.E164 = ""
			return n
		}(), errs: []error{phone_number.ErrE164}},
		{name: "e164 disagrees with the derivation", input: func() phone_number.PhoneNumber {
			n := valid(func(*phone_number.PhoneNumber) {})
			n.E164 = "+44" + n.NationalSignificantNumber
			return n
		}(), errs: []error{phone_number.ErrE164}},
		{name: "region missing", input: valid(func(n *phone_number.PhoneNumber) { n.Region = iso_3166.ISO3166{} }), errs: []error{phone_number.ErrRegion, iso_3166.ErrInvalid}},
		{name: "extension empty", input: valid(func(n *phone_number.PhoneNumber) { n.Extension = optioner.Some("") }), errs: []error{phone_number.ErrExtension}},
		{name: "extension 41 runes", input: valid(func(n *phone_number.PhoneNumber) { n.Extension = optioner.Some(strings.Repeat("é", 41)) }), errs: []error{phone_number.ErrExtension}},
		{
			name:  "reports every failure",
			input: phone_number.PhoneNumber{},
			errs:  []error{phone_number.ErrCountryCode, phone_number.ErrNationalSignificantNumber, phone_number.ErrE164, phone_number.ErrRegion},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, phone_number.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewPhoneNumber(t *testing.T) {
	region := validRegion()

	number, err := phone_number.New(1, "4155552671", region, "204")
	require.NoError(t, err)
	assert.False(t, number.Id.IsZero())
	assert.Equal(t, 1, number.CountryCode)
	assert.Equal(t, "4155552671", number.NationalSignificantNumber)
	assert.Equal(t, "+14155552671", number.E164)
	assert.Equal(t, region, number.Region)
	assert.Equal(t, optioner.Some("204"), number.Extension)

	bare, err := phone_number.New(44, "7700900123", region, "")
	require.NoError(t, err)
	assert.Equal(t, "+447700900123", bare.E164)
	assert.False(t, bare.Extension.Defined())

	// Region is not validated against CountryCode: a country code is shared by
	// several countries, so a valid region is accepted with any country code.
	assert.Equal(t, "+4412345", phone_number.MustNew(44, "12345", region, "").E164)

	invalid, err := phone_number.New(0, "", iso_3166.ISO3166{}, "")
	assert.ErrorIs(t, err, phone_number.ErrCountryCode)
	assert.ErrorIs(t, err, phone_number.ErrNationalSignificantNumber)
	assert.ErrorIs(t, err, phone_number.ErrRegion)
	assert.Equal(t, phone_number.PhoneNumber{}, invalid)

	assert.Panics(t, func() { phone_number.MustNew(0, "4155552671", region, "") })
}

func Test_PhoneNumber_E164(t *testing.T) {
	region := validRegion()

	tcs := []struct {
		name        string
		countryCode int
		number      string
		expected    string
	}{
		{name: "country code 1 is not padded", countryCode: 1, number: "4155552671", expected: "+14155552671"},
		{name: "country code 44", countryCode: 44, number: "7700900123", expected: "+447700900123"},
		{name: "three digit country code", countryCode: 999, number: "123", expected: "+999123"},
		{name: "leading zero is part of the number", countryCode: 39, number: "0123456789", expected: "+390123456789"},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			number := phone_number.MustNew(tc.countryCode, tc.number, region, "")
			assert.Equal(tt, tc.expected, number.E164)
			assert.Equal(tt, tc.number, number.NationalSignificantNumber, "E164 is never split back into the number")
		})
	}
}

func Test_PhoneNumber_JSON(t *testing.T) {
	region := validRegion()
	regionJSON, err := json.Marshal(region)
	require.NoError(t, err)

	number := phone_number.MustNew(1, "4155552671", region, "204")

	t.Run("all fields", func(tt *testing.T) {
		data, err := json.Marshal(number)
		require.NoError(tt, err)

		expected := `{"id":"` + number.Id.String() + `","country-code":1,"national-significant-number":"4155552671","e164":"+14155552671","region":` + string(regionJSON) + `,"extension":"204"}`
		assert.JSONEq(tt, expected, string(data))

		var actual phone_number.PhoneNumber
		require.NoError(tt, json.Unmarshal(data, &actual))
		assert.Equal(tt, number, actual)
	})

	t.Run("absent extension is omitted", func(tt *testing.T) {
		bare := phone_number.MustNew(1, "4155552671", region, "")

		data, err := json.Marshal(bare)
		require.NoError(tt, err)
		assert.NotContains(tt, string(data), "extension")
		assert.NotContains(tt, string(data), "null")

		var actual phone_number.PhoneNumber
		require.NoError(tt, json.Unmarshal(data, &actual))
		assert.Equal(tt, bare, actual)
	})

	t.Run("e164 is computed on decode", func(tt *testing.T) {
		payload := `{"country-code":44,"national-significant-number":"7700900123","e164":"+1","region":` + string(regionJSON) + `}`

		var actual phone_number.PhoneNumber
		require.NoError(tt, json.Unmarshal([]byte(payload), &actual))
		assert.Equal(tt, "+447700900123", actual.E164)
		assert.Equal(tt, "7700900123", actual.NationalSignificantNumber)
	})

	t.Run("null leaves the receiver unchanged", func(tt *testing.T) {
		actual := number
		assert.NoError(tt, json.Unmarshal([]byte(`null`), &actual))
		assert.Equal(tt, number, actual)
	})

	t.Run("invalid leaves the receiver unchanged", func(tt *testing.T) {
		payload := `{"country-code":1,"national-significant-number":"415 555 2671","region":` + string(regionJSON) + `}`

		actual := number
		err := json.Unmarshal([]byte(payload), &actual)
		assert.ErrorIs(tt, err, phone_number.ErrNationalSignificantNumber)
		assert.Equal(tt, number, actual)
	})
}
