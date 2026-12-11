package mailingaddress_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	cc "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/commonwealth-sport/country-code"
	iso3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	iso31662 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func usCountry() country.Country {
	return country.MustNew(
		optioner.Some("United States"),
		optioner.None[[]string](),
		optioner.Some(iso3166.ISO3166{Id: id.Random(), Alpha2Code: "US", Alpha3Code: "USA", NumericCode: "840", ShortName: "United States of America", Independent: true}),
		optioner.None[cc.CountryCode](),
	)
}

func validAddress(fn func(*mailingaddress.MailingAddress)) mailingaddress.MailingAddress {
	a := mailingaddress.MailingAddress{
		Id:           id.MustParse(testId),
		AddressLines: []string{"123 Main St"},
		Country:      usCountry(),
	}
	fn(&a)
	return a
}

func testActivePeriod() optioner.Option[time.DateTimeRange] {
	return optioner.Some(time.MustNewDateTimeRange(
		time.MustParseDateTime("2018-01-01T00:00:00Z"),
		time.MustParseDateTime("2024-12-31T23:59:59Z"),
	))
}

func Test_MailingAddress_Validate(t *testing.T) {
	l := label.MustNew("Home", []string{"HM"}, "")

	tcs := []struct {
		name  string
		input mailingaddress.MailingAddress
		errs  []error
	}{
		{name: "required only", input: validAddress(func(*mailingaddress.MailingAddress) {})},
		{name: "all fields", input: validAddress(func(a *mailingaddress.MailingAddress) {
			a.Name = optioner.Some("John Smith")
			a.Organization = optioner.Some("Example Inc.")
			a.AddressLines = []string{"123 Main St", "Apt 4"}
			a.DependentLocality = optioner.Some("Downtown")
			a.Locality = optioner.Some("Springfield")
			a.PostalCode = optioner.Some("62701")
			a.SortingCode = optioner.Some("CEDEX 1")
			a.DeliveryInstructions = optioner.Some([]string{"Leave at the side door"})
			a.Labels = optioner.Some([]label.Label{l})
			a.ActivePeriod = testActivePeriod()
		})},
		{name: "active period absent", input: validAddress(func(a *mailingaddress.MailingAddress) {
			a.ActivePeriod = optioner.None[time.DateTimeRange]()
		})},
		{name: "country missing", input: validAddress(func(a *mailingaddress.MailingAddress) { a.Country = country.Country{} }), errs: []error{mailingaddress.ErrCountry}},
		{name: "address lines empty", input: validAddress(func(a *mailingaddress.MailingAddress) { a.AddressLines = nil }), errs: []error{mailingaddress.ErrAddressLines}},
		{name: "address lines too many", input: validAddress(func(a *mailingaddress.MailingAddress) { a.AddressLines = []string{"1", "2", "3", "4", "5"} }), errs: []error{mailingaddress.ErrAddressLines}},
		{name: "address line empty", input: validAddress(func(a *mailingaddress.MailingAddress) { a.AddressLines = []string{""} }), errs: []error{mailingaddress.ErrAddressLines}},
		{name: "name too long", input: validAddress(func(a *mailingaddress.MailingAddress) { a.Name = optioner.Some(strings.Repeat("a", 101)) }), errs: []error{mailingaddress.ErrName}},
		{name: "locality too long", input: validAddress(func(a *mailingaddress.MailingAddress) { a.Locality = optioner.Some(strings.Repeat("a", 101)) }), errs: []error{mailingaddress.ErrLocality}},
		{name: "postal code bad", input: validAddress(func(a *mailingaddress.MailingAddress) { a.PostalCode = optioner.Some("-62701") }), errs: []error{mailingaddress.ErrPostalCode}},
		{name: "postal code too long", input: validAddress(func(a *mailingaddress.MailingAddress) { a.PostalCode = optioner.Some(strings.Repeat("1", 21)) }), errs: []error{mailingaddress.ErrPostalCode}},
		{name: "sorting code too long", input: validAddress(func(a *mailingaddress.MailingAddress) { a.SortingCode = optioner.Some(strings.Repeat("1", 21)) }), errs: []error{mailingaddress.ErrSortingCode}},
		{name: "delivery instructions empty", input: validAddress(func(a *mailingaddress.MailingAddress) { a.DeliveryInstructions = optioner.Some([]string{}) }), errs: []error{mailingaddress.ErrDeliveryInstructions}},
		{name: "delivery instruction too long", input: validAddress(func(a *mailingaddress.MailingAddress) {
			a.DeliveryInstructions = optioner.Some([]string{strings.Repeat("a", 251)})
		}), errs: []error{mailingaddress.ErrDeliveryInstructions}},
		{name: "labels empty", input: validAddress(func(a *mailingaddress.MailingAddress) { a.Labels = optioner.Some([]label.Label{}) }), errs: []error{mailingaddress.ErrLabels}},
		{name: "label repeated", input: validAddress(func(a *mailingaddress.MailingAddress) { a.Labels = optioner.Some([]label.Label{l, l}) }), errs: []error{mailingaddress.ErrLabels}},
		{name: "active period zero", input: validAddress(func(a *mailingaddress.MailingAddress) { a.ActivePeriod = optioner.Some(time.DateTimeRange{}) }), errs: []error{mailingaddress.ErrActivePeriod, time.ErrInvalidDateTimeRange}},
		{name: "active period start after end", input: validAddress(func(a *mailingaddress.MailingAddress) {
			a.ActivePeriod = optioner.Some(time.DateTimeRange{
				Start: time.MustParseDateTime("2024-12-31T23:59:59Z"),
				End:   time.MustParseDateTime("2018-01-01T00:00:00Z"),
			})
		}), errs: []error{mailingaddress.ErrActivePeriod, time.ErrDateTimeRangeOrder}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, mailingaddress.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_MailingAddress_JSON(t *testing.T) {
	actual := validAddress(func(a *mailingaddress.MailingAddress) {
		a.PostalCode = optioner.Some("62701")
		a.ActivePeriod = testActivePeriod()
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "active-period")
	assert.JSONEq(t, `"2018-01-01T00:00:00Z/2024-12-31T23:59:59Z"`, string(fields["active-period"]))

	var decoded mailingaddress.MailingAddress
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	// An absent Active Period is omitted, not written as null.
	bare := validAddress(func(a *mailingaddress.MailingAddress) { a.PostalCode = optioner.Some("62701") })

	raw, err = json.Marshal(bare)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "active-period")

	assert.Error(t, json.Unmarshal([]byte(`{"id":"`+testId+`","address-lines":[],"country":{}}`), &decoded))
}

func Test_MailingAddress_SubdivisionCountry(t *testing.T) {
	us := usCountry()
	subdivision := country.MustNewCountrySubdivision(optioner.Some("Illinois"), optioner.None[[]string](), optioner.None[string](), us, optioner.None[iso31662.ISO31662]())
	assert.NoError(t, subdivision.Validate())

	address := mailingaddress.MailingAddress{Id: id.MustParse(testId), AddressLines: []string{"123 Main St"}, Country: us, Subdivision: optioner.Some(subdivision)}
	assert.NoError(t, address.Validate())

	other := country.MustNewCountrySubdivision(optioner.Some("Bavaria"), optioner.None[[]string](), optioner.None[string](), usCountry(), optioner.None[iso31662.ISO31662]())
	address.Subdivision = optioner.Some(other)
	assert.ErrorIs(t, address.Validate(), mailingaddress.ErrSubdivisionCountry)
}

func Test_MailingAddressDto(t *testing.T) {
	l := label.MustNew("Home", []string{"HM"}, "")
	us := usCountry()
	actual := mailingaddress.MustNew(
		[]string{"123 Main St"},
		us,
		optioner.Some("John Smith"),
		optioner.None[string](),
		optioner.None[string](),
		optioner.Some("Springfield"),
		optioner.None[country.CountrySubdivision](),
		optioner.Some("62701"),
		optioner.None[string](),
		optioner.None[[]string](),
		optioner.Some([]label.Label{l}),
		testActivePeriod(),
	)

	dto := actual.ToDto()
	assert.Equal(t, us.Id, dto.Country)
	assert.Equal(t, optioner.Some([]id.ID{l.Id}), dto.Labels)
	assert.Equal(t, testActivePeriod(), dto.ActivePeriod)

	absent := dto
	absent.ActivePeriod = optioner.None[time.DateTimeRange]()
	assert.False(t, absent.ActivePeriod.Defined())

	countries := resolve.Func[id.ID, country.Country](func(key id.ID) (country.Country, error) { return us, nil })
	labels := resolve.Func[id.ID, label.Label](func(key id.ID) (label.Label, error) { return l, nil })

	model, err := dto.ToModel(nil, countries, labels)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	_, err = dto.ToModel(nil, nil, labels)
	assert.ErrorIs(t, err, resolve.ErrResolve)
}
