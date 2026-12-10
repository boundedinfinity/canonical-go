package refreshtoken_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/refresh-token"
	idpkg "github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func validToken(fn func(*refreshtoken.RefreshToken)) refreshtoken.RefreshToken {
	value := refreshtoken.RefreshToken{Id: idpkg.MustParse(testId), Value: "bearer.token"}
	fn(&value)
	return value
}

func issuedAt() optioner.Option[time.DateTime] {
	return optioner.Some(time.MustParseDateTime("2024-01-01T00:00:00Z"))
}

func expiresAt() optioner.Option[time.DateTime] {
	return optioner.Some(time.MustParseDateTime("2024-01-01T01:00:00Z"))
}

func Test_RefreshToken_Validate(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")

	tcs := []struct {
		name  string
		input refreshtoken.RefreshToken
		errs  []error
	}{
		{name: "value only", input: validToken(func(*refreshtoken.RefreshToken) {})},
		{name: "all fields", input: validToken(func(t *refreshtoken.RefreshToken) {
			t.IssuedAt = issuedAt()
			t.ExpiresAt = expiresAt()
			t.URL = optioner.Some(url.MustParse("https://api.example.com/"))
			t.Description = optioner.Some(description.Description("Issued to the reporting client."))
			t.Labels = optioner.Some([]label.Label{l})
		})},
		{name: "nil id is valid", input: validToken(func(t *refreshtoken.RefreshToken) { t.Id = idpkg.Zero() })},
		{name: "value empty", input: validToken(func(t *refreshtoken.RefreshToken) { t.Value = "" }), errs: []error{refreshtoken.ErrValue}},
		{name: "expires before issued", input: validToken(func(t *refreshtoken.RefreshToken) {
			t.IssuedAt = expiresAt()
			t.ExpiresAt = issuedAt()
		}), errs: []error{refreshtoken.ErrExpiresAt}},
		{name: "expires equal to issued", input: validToken(func(t *refreshtoken.RefreshToken) {
			t.IssuedAt = issuedAt()
			t.ExpiresAt = issuedAt()
		}), errs: []error{refreshtoken.ErrExpiresAt}},
		{name: "expires at alone is valid", input: validToken(func(t *refreshtoken.RefreshToken) { t.ExpiresAt = expiresAt() })},
		{name: "url invalid", input: validToken(func(t *refreshtoken.RefreshToken) { t.URL = optioner.Some(url.URL("not-a-url")) }), errs: []error{refreshtoken.ErrUrl}},
		{name: "description empty", input: validToken(func(t *refreshtoken.RefreshToken) {
			t.Description = optioner.Some(description.Description(""))
		}), errs: []error{refreshtoken.ErrDescription}},
		{name: "labels empty", input: validToken(func(t *refreshtoken.RefreshToken) { t.Labels = optioner.Some([]label.Label{}) }), errs: []error{refreshtoken.ErrLabels}},
		{name: "label repeated", input: validToken(func(t *refreshtoken.RefreshToken) { t.Labels = optioner.Some([]label.Label{l, l}) }), errs: []error{refreshtoken.ErrLabels}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, refreshtoken.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_RefreshToken_New(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")

	actual, err := refreshtoken.New("bearer.token", issuedAt(), expiresAt(), optioner.None[url.URL](), " Issued to the reporting client. ", []label.Label{l})
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, issuedAt(), actual.IssuedAt)
	assert.Equal(t, expiresAt(), actual.ExpiresAt)
	assert.Equal(t, optioner.Some(description.Description("Issued to the reporting client.")), actual.Description)
	assert.False(t, actual.URL.Defined())

	bare, err := refreshtoken.New("bearer.token", optioner.None[time.DateTime](), optioner.None[time.DateTime](), optioner.None[url.URL](), "", nil)
	assert.NoError(t, err)
	assert.False(t, bare.IssuedAt.Defined())
	assert.False(t, bare.ExpiresAt.Defined())
	assert.False(t, bare.Description.Defined())
	assert.False(t, bare.Labels.Defined())

	_, err = refreshtoken.New("", optioner.None[time.DateTime](), optioner.None[time.DateTime](), optioner.None[url.URL](), "", nil)
	assert.ErrorIs(t, err, refreshtoken.ErrValue)

	assert.Panics(t, func() {
		refreshtoken.MustNew("", optioner.None[time.DateTime](), optioner.None[time.DateTime](), optioner.None[url.URL](), "", nil)
	})
}

func Test_RefreshToken_JSON_and_DTO(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")
	actual := validToken(func(t *refreshtoken.RefreshToken) {
		t.IssuedAt = issuedAt()
		t.ExpiresAt = expiresAt()
		t.Labels = optioner.Some([]label.Label{l})
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "issued-at")
	assert.Contains(t, fields, "expires-at")
	assert.Contains(t, fields, "labels")
	assert.NotContains(t, fields, "scopes")

	var decoded refreshtoken.RefreshToken
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	bare := validToken(func(*refreshtoken.RefreshToken) {})

	raw, err = json.Marshal(bare)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "issued-at")
	assert.NotContains(t, fields, "labels")

	labels := refreshtoken.Func[idpkg.ID, label.Label](func(key idpkg.ID) (label.Label, error) { return l, nil })

	model, err := actual.ToDto().ToModel(labels)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}
