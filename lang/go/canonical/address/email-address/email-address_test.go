package email_address_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func validEmail(fn func(*email_address.EmailAddress)) email_address.EmailAddress {
	e := email_address.EmailAddress{Id: id.MustParse(testId), Address: "name@example.com"}
	fn(&e)
	return e
}

func testActivePeriod() optioner.Option[time.DateTimeRange] {
	return optioner.Some(time.MustNewDateTimeRange(
		time.MustParseDateTime("2018-01-01T00:00:00Z"),
		time.MustParseDateTime("2024-12-31T23:59:59Z"),
	))
}

func Test_EmailAddress_Validate(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")
	other := label.MustNew("Home", []string{"HM"}, "")
	local := strings.Repeat("a", 64) + "@example.com"

	tcs := []struct {
		name  string
		input email_address.EmailAddress
		errs  []error
	}{
		{name: "address only", input: validEmail(func(*email_address.EmailAddress) {})},
		{name: "all fields", input: validEmail(func(e *email_address.EmailAddress) {
			e.Name = optioner.Some("John Smith")
			e.Labels = optioner.Some([]label.Label{l})
			e.ActivePeriod = testActivePeriod()
		})},
		{name: "active period absent", input: validEmail(func(e *email_address.EmailAddress) {
			e.ActivePeriod = optioner.None[time.DateTimeRange]()
		})},
		{name: "local part of 64", input: validEmail(func(e *email_address.EmailAddress) { e.Address = local })},
		{name: "plus and dots", input: validEmail(func(e *email_address.EmailAddress) { e.Address = "john.smith+tag@example.co.uk" })},
		{name: "address empty", input: validEmail(func(e *email_address.EmailAddress) { e.Address = "" }), errs: []error{email_address.ErrAddress}},
		{name: "address too short", input: validEmail(func(e *email_address.EmailAddress) { e.Address = "a@" }), errs: []error{email_address.ErrAddress}},
		{name: "address too long", input: validEmail(func(e *email_address.EmailAddress) { e.Address = strings.Repeat("a", 245) + "@example.com" }), errs: []error{email_address.ErrAddress}},
		{name: "address no at", input: validEmail(func(e *email_address.EmailAddress) { e.Address = "name.example.com" }), errs: []error{email_address.ErrAddress}},
		{name: "address non ascii", input: validEmail(func(e *email_address.EmailAddress) { e.Address = "用户@例子.广告" }), errs: []error{email_address.ErrAddress}},
		{name: "local part too long", input: validEmail(func(e *email_address.EmailAddress) { e.Address = strings.Repeat("a", 65) + "@example.com" }), errs: []error{email_address.ErrAddress}},
		{name: "name empty", input: validEmail(func(e *email_address.EmailAddress) { e.Name = optioner.Some("") }), errs: []error{email_address.ErrName}},
		{name: "name too long", input: validEmail(func(e *email_address.EmailAddress) { e.Name = optioner.Some(strings.Repeat("a", 101)) }), errs: []error{email_address.ErrName}},
		{name: "labels empty", input: validEmail(func(e *email_address.EmailAddress) { e.Labels = optioner.Some([]label.Label{}) }), errs: []error{email_address.ErrLabels}},
		{name: "label repeated", input: validEmail(func(e *email_address.EmailAddress) { e.Labels = optioner.Some([]label.Label{l, other, l}) }), errs: []error{email_address.ErrLabels}},
		{name: "label invalid", input: validEmail(func(e *email_address.EmailAddress) { e.Labels = optioner.Some([]label.Label{{Id: id.Random()}}) }), errs: []error{email_address.ErrLabels, label.ErrInvalid, label.ErrName}},
		{name: "active period zero", input: validEmail(func(e *email_address.EmailAddress) { e.ActivePeriod = optioner.Some(time.DateTimeRange{}) }), errs: []error{email_address.ErrActivePeriod, time.ErrInvalidDateTimeRange}},
		{name: "active period start after end", input: validEmail(func(e *email_address.EmailAddress) {
			e.ActivePeriod = optioner.Some(time.DateTimeRange{
				Start: time.MustParseDateTime("2024-12-31T23:59:59Z"),
				End:   time.MustParseDateTime("2018-01-01T00:00:00Z"),
			})
		}), errs: []error{email_address.ErrActivePeriod, time.ErrDateTimeRangeOrder}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, email_address.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewEmailAddress(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")

	actual, err := email_address.New("name@example.com", " John Smith ", []label.Label{l}, testActivePeriod())
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some(" John Smith "), actual.Name)
	assert.Equal(t, optioner.Some([]label.Label{l}), actual.Labels)
	assert.Equal(t, testActivePeriod(), actual.ActivePeriod)

	bare, err := email_address.New("name@example.com", "", nil, optioner.None[time.DateTimeRange]())
	assert.NoError(t, err)
	assert.False(t, bare.Name.Defined())
	assert.False(t, bare.Labels.Defined())
	assert.False(t, bare.ActivePeriod.Defined())

	_, err = email_address.New("nope", "", nil, optioner.None[time.DateTimeRange]())
	assert.ErrorIs(t, err, email_address.ErrAddress)

	_, err = email_address.New("name@example.com", "", nil, optioner.Some(time.DateTimeRange{}))
	assert.ErrorIs(t, err, email_address.ErrActivePeriod)

	assert.Panics(t, func() { email_address.MustNew("nope", "", nil, optioner.None[time.DateTimeRange]()) })
}

func Test_EmailAddress_JSON(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")
	actual := email_address.EmailAddress{Id: id.MustParse(testId), Address: "name@example.com", Labels: optioner.Some([]label.Label{l}), ActivePeriod: testActivePeriod()}

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "active-period")
	assert.JSONEq(t, `"2018-01-01T00:00:00Z/2024-12-31T23:59:59Z"`, string(fields["active-period"]))

	var decoded email_address.EmailAddress
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	// An absent Active Period is omitted, not written as null.
	bare := email_address.EmailAddress{Id: id.MustParse(testId), Address: "name@example.com"}

	raw, err = json.Marshal(bare)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "active-period")

	decoded = email_address.EmailAddress{}
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.False(t, decoded.ActivePeriod.Defined())

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+testId+`","address":"nope"}`), &decoded), email_address.ErrAddress)
}

func Test_EmailAddressDto(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")
	actual := email_address.EmailAddress{Id: id.MustParse(testId), Address: "name@example.com", Labels: optioner.Some([]label.Label{l}), ActivePeriod: testActivePeriod()}
	dto := actual.ToDto()
	assert.Equal(t, optioner.Some([]id.ID{l.Id}), dto.Labels)
	assert.Equal(t, testActivePeriod(), dto.ActivePeriod)

	labels := resolve.Func[id.ID, label.Label](func(key id.ID) (label.Label, error) { return l, nil })
	model, err := dto.ToModel(labels)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	absent := dto
	absent.ActivePeriod = optioner.None[time.DateTimeRange]()

	model, err = absent.ToModel(labels)
	assert.NoError(t, err)
	assert.False(t, model.ActivePeriod.Defined())
	assert.Equal(t, absent, model.ToDto())

	missing := dto
	missing.Labels = optioner.Some([]id.ID{id.Random()})
	_, err = missing.ToModel(resolve.Func[id.ID, label.Label](func(id.ID) (label.Label, error) {
		return label.Label{}, errLabelNotFound
	}))
	assert.ErrorIs(t, err, resolve.ErrResolve)

	bad := email_address.EmailAddressDto{Id: id.MustParse(testId), Address: "nope"}
	assert.ErrorIs(t, bad.Validate(), email_address.ErrAddress)

	badPeriod := email_address.EmailAddressDto{Id: id.MustParse(testId), Address: "name@example.com", ActivePeriod: optioner.Some(time.DateTimeRange{})}
	assert.ErrorIs(t, badPeriod.Validate(), email_address.ErrActivePeriod)
}

var errLabelNotFound = assert.AnError
