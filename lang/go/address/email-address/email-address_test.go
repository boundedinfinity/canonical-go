package emailaddress_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/label"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func validEmail(fn func(*emailaddress.EmailAddress)) emailaddress.EmailAddress {
	e := emailaddress.EmailAddress{Id: id.MustParse(testId), Address: "name@example.com"}
	fn(&e)
	return e
}

func Test_EmailAddress_Validate(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")
	other := label.MustNew("Home", []string{"HM"}, "")
	local := strings.Repeat("a", 64) + "@example.com"

	tcs := []struct {
		name  string
		input emailaddress.EmailAddress
		errs  []error
	}{
		{name: "address only", input: validEmail(func(*emailaddress.EmailAddress) {})},
		{name: "all fields", input: validEmail(func(e *emailaddress.EmailAddress) {
			e.Name = optioner.Some("John Smith")
			e.Labels = optioner.Some([]label.Label{l})
		})},
		{name: "local part of 64", input: validEmail(func(e *emailaddress.EmailAddress) { e.Address = local })},
		{name: "plus and dots", input: validEmail(func(e *emailaddress.EmailAddress) { e.Address = "john.smith+tag@example.co.uk" })},
		{name: "address empty", input: validEmail(func(e *emailaddress.EmailAddress) { e.Address = "" }), errs: []error{emailaddress.ErrAddress}},
		{name: "address too short", input: validEmail(func(e *emailaddress.EmailAddress) { e.Address = "a@" }), errs: []error{emailaddress.ErrAddress}},
		{name: "address too long", input: validEmail(func(e *emailaddress.EmailAddress) { e.Address = strings.Repeat("a", 245) + "@example.com" }), errs: []error{emailaddress.ErrAddress}},
		{name: "address no at", input: validEmail(func(e *emailaddress.EmailAddress) { e.Address = "name.example.com" }), errs: []error{emailaddress.ErrAddress}},
		{name: "address non ascii", input: validEmail(func(e *emailaddress.EmailAddress) { e.Address = "用户@例子.广告" }), errs: []error{emailaddress.ErrAddress}},
		{name: "local part too long", input: validEmail(func(e *emailaddress.EmailAddress) { e.Address = strings.Repeat("a", 65) + "@example.com" }), errs: []error{emailaddress.ErrAddress}},
		{name: "name empty", input: validEmail(func(e *emailaddress.EmailAddress) { e.Name = optioner.Some("") }), errs: []error{emailaddress.ErrName}},
		{name: "name too long", input: validEmail(func(e *emailaddress.EmailAddress) { e.Name = optioner.Some(strings.Repeat("a", 101)) }), errs: []error{emailaddress.ErrName}},
		{name: "labels empty", input: validEmail(func(e *emailaddress.EmailAddress) { e.Labels = optioner.Some([]label.Label{}) }), errs: []error{emailaddress.ErrLabels}},
		{name: "label repeated", input: validEmail(func(e *emailaddress.EmailAddress) { e.Labels = optioner.Some([]label.Label{l, other, l}) }), errs: []error{emailaddress.ErrLabels}},
		{name: "label invalid", input: validEmail(func(e *emailaddress.EmailAddress) { e.Labels = optioner.Some([]label.Label{{Id: id.Random()}}) }), errs: []error{emailaddress.ErrLabels, label.ErrInvalid, label.ErrName}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, emailaddress.ErrInvalid)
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

	actual, err := emailaddress.New("name@example.com", " John Smith ", []label.Label{l})
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some(" John Smith "), actual.Name)
	assert.Equal(t, optioner.Some([]label.Label{l}), actual.Labels)

	bare, err := emailaddress.New("name@example.com", "", nil)
	assert.NoError(t, err)
	assert.False(t, bare.Name.Defined())
	assert.False(t, bare.Labels.Defined())

	_, err = emailaddress.New("nope", "", nil)
	assert.ErrorIs(t, err, emailaddress.ErrAddress)

	assert.Panics(t, func() { emailaddress.MustNew("nope", "", nil) })
}

func Test_EmailAddress_JSON(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")
	actual := emailaddress.EmailAddress{Id: id.MustParse(testId), Address: "name@example.com", Labels: optioner.Some([]label.Label{l})}

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded emailaddress.EmailAddress
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+testId+`","address":"nope"}`), &decoded), emailaddress.ErrAddress)
}

func Test_EmailAddressDto(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")
	actual := emailaddress.EmailAddress{Id: id.MustParse(testId), Address: "name@example.com", Labels: optioner.Some([]label.Label{l})}
	dto := actual.ToDto()
	assert.Equal(t, optioner.Some([]id.ID{l.Id}), dto.Labels)

	labels := resolver.Func[id.ID, label.Label](func(key id.ID) (label.Label, error) { return l, nil })
	model, err := dto.ToModel(labels)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	missing := dto
	missing.Labels = optioner.Some([]id.ID{id.Random()})
	_, err = missing.ToModel(resolver.Func[id.ID, label.Label](func(id.ID) (label.Label, error) {
		return label.Label{}, errLabelNotFound
	}))
	assert.ErrorIs(t, err, resolver.ErrResolve)

	bad := emailaddress.EmailAddressDto{Id: id.MustParse(testId), Address: "nope"}
	assert.ErrorIs(t, bad.Validate(), emailaddress.ErrAddress)
}

var errLabelNotFound = assert.AnError
