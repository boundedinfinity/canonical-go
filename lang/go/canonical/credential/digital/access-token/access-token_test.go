package accesstoken_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/access-token"
	idpkg "github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func validToken(fn func(*accesstoken.AccessToken)) accesstoken.AccessToken {
	value := accesstoken.AccessToken{Id: idpkg.MustParse(testId), Value: "ya29.token"}
	fn(&value)
	return value
}

func issuedAt() optioner.Option[time.DateTime] {
	return optioner.Some(time.MustParseDateTime("2024-01-01T00:00:00Z"))
}

func expiresAt() optioner.Option[time.DateTime] {
	return optioner.Some(time.MustParseDateTime("2024-01-01T01:00:00Z"))
}

func Test_AccessToken_Validate(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")

	tcs := []struct {
		name  string
		input accesstoken.AccessToken
		errs  []error
	}{
		{name: "value only", input: validToken(func(*accesstoken.AccessToken) {})},
		{name: "all fields", input: validToken(func(t *accesstoken.AccessToken) {
			t.IssuedAt = issuedAt()
			t.ExpiresAt = expiresAt()
			t.Scopes = optioner.Some([]string{"read", "write"})
			t.URL = optioner.Some(url.MustParse("https://api.example.com/"))
			t.Description = optioner.Some(description.Description("Issued to the reporting client."))
			t.Labels = optioner.Some([]label.Label{l})
		})},
		{name: "nil id is valid", input: validToken(func(t *accesstoken.AccessToken) { t.Id = idpkg.Zero() })},
		{name: "value empty", input: validToken(func(t *accesstoken.AccessToken) { t.Value = "" }), errs: []error{accesstoken.ErrValue}},
		{name: "expires before issued", input: validToken(func(t *accesstoken.AccessToken) {
			t.IssuedAt = expiresAt()
			t.ExpiresAt = issuedAt()
		}), errs: []error{accesstoken.ErrExpiresAt}},
		{name: "expires equal to issued", input: validToken(func(t *accesstoken.AccessToken) {
			t.IssuedAt = issuedAt()
			t.ExpiresAt = issuedAt()
		}), errs: []error{accesstoken.ErrExpiresAt}},
		{name: "issued at alone is valid", input: validToken(func(t *accesstoken.AccessToken) { t.IssuedAt = issuedAt() })},
		{name: "scopes empty", input: validToken(func(t *accesstoken.AccessToken) { t.Scopes = optioner.Some([]string{}) }), errs: []error{accesstoken.ErrScopes}},
		{name: "scope empty", input: validToken(func(t *accesstoken.AccessToken) { t.Scopes = optioner.Some([]string{""}) }), errs: []error{accesstoken.ErrScopes}},
		{name: "scope too long", input: validToken(func(t *accesstoken.AccessToken) {
			t.Scopes = optioner.Some([]string{strings.Repeat("a", 101)})
		}), errs: []error{accesstoken.ErrScopes}},
		{name: "url invalid", input: validToken(func(t *accesstoken.AccessToken) { t.URL = optioner.Some(url.URL("not-a-url")) }), errs: []error{accesstoken.ErrUrl}},
		{name: "description empty", input: validToken(func(t *accesstoken.AccessToken) {
			t.Description = optioner.Some(description.Description(""))
		}), errs: []error{accesstoken.ErrDescription}},
		{name: "labels empty", input: validToken(func(t *accesstoken.AccessToken) { t.Labels = optioner.Some([]label.Label{}) }), errs: []error{accesstoken.ErrLabels}},
		{name: "label repeated", input: validToken(func(t *accesstoken.AccessToken) { t.Labels = optioner.Some([]label.Label{l, l}) }), errs: []error{accesstoken.ErrLabels}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, accesstoken.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_AccessToken_New(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")

	actual, err := accesstoken.New("ya29.token", issuedAt(), expiresAt(), []string{"read"}, optioner.None[url.URL](), " Issued to the reporting client. ", []label.Label{l})
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, issuedAt(), actual.IssuedAt)
	assert.Equal(t, expiresAt(), actual.ExpiresAt)
	assert.Equal(t, optioner.Some([]string{"read"}), actual.Scopes)
	assert.Equal(t, optioner.Some(description.Description("Issued to the reporting client.")), actual.Description)
	assert.False(t, actual.URL.Defined())

	bare, err := accesstoken.New("ya29.token", optioner.None[time.DateTime](), optioner.None[time.DateTime](), nil, optioner.None[url.URL](), "", nil)
	assert.NoError(t, err)
	assert.False(t, bare.IssuedAt.Defined())
	assert.False(t, bare.ExpiresAt.Defined())
	assert.False(t, bare.Scopes.Defined())
	assert.False(t, bare.Description.Defined())
	assert.False(t, bare.Labels.Defined())

	_, err = accesstoken.New("", optioner.None[time.DateTime](), optioner.None[time.DateTime](), nil, optioner.None[url.URL](), "", nil)
	assert.ErrorIs(t, err, accesstoken.ErrValue)

	assert.Panics(t, func() {
		accesstoken.MustNew("", optioner.None[time.DateTime](), optioner.None[time.DateTime](), nil, optioner.None[url.URL](), "", nil)
	})
}

func Test_AccessToken_JSON_and_DTO(t *testing.T) {
	l := label.MustNew("Work", []string{"WK"}, "")
	actual := validToken(func(t *accesstoken.AccessToken) {
		t.IssuedAt = issuedAt()
		t.ExpiresAt = expiresAt()
		t.Scopes = optioner.Some([]string{"read"})
		t.Labels = optioner.Some([]label.Label{l})
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "issued-at")
	assert.Contains(t, fields, "expires-at")
	assert.Contains(t, fields, "scopes")
	assert.Contains(t, fields, "labels")

	var decoded accesstoken.AccessToken
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	// Absent optional parts are omitted, not written as null.
	bare := validToken(func(*accesstoken.AccessToken) {})

	raw, err = json.Marshal(bare)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "issued-at")
	assert.NotContains(t, fields, "scopes")
	assert.NotContains(t, fields, "labels")

	labels := accesstoken.Func[idpkg.ID, label.Label](func(key idpkg.ID) (label.Label, error) { return l, nil })

	model, err := actual.ToDto().ToModel(labels)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	model, err = bare.ToDto().ToModel(nil)
	assert.NoError(t, err)
	assert.Equal(t, bare, model)
}
