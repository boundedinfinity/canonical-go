package access_token_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/access-token"
	idpkg "github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func validToken(fn func(*access_token.AccessToken)) access_token.AccessToken {
	value := access_token.AccessToken{Id: idpkg.MustParse(testId), Value: "ya29.token"}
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
	tcs := []struct {
		name  string
		input access_token.AccessToken
		errs  []error
	}{
		{name: "value only", input: validToken(func(*access_token.AccessToken) {})},
		{name: "all fields", input: validToken(func(t *access_token.AccessToken) {
			t.IssuedAt = issuedAt()
			t.ExpiresAt = expiresAt()
			t.Scopes = optioner.Some([]string{"read", "write"})
			t.URL = optioner.Some(url.MustParse("https://api.example.com/"))
			t.Description = optioner.Some(description.Description("Issued to the reporting client."))
		})},
		{name: "nil id is valid", input: validToken(func(t *access_token.AccessToken) { t.Id = idpkg.Zero() })},
		{name: "value empty", input: validToken(func(t *access_token.AccessToken) { t.Value = "" }), errs: []error{access_token.ErrValue}},
		{name: "expires before issued", input: validToken(func(t *access_token.AccessToken) {
			t.IssuedAt = expiresAt()
			t.ExpiresAt = issuedAt()
		}), errs: []error{access_token.ErrExpiresAt}},
		{name: "expires equal to issued", input: validToken(func(t *access_token.AccessToken) {
			t.IssuedAt = issuedAt()
			t.ExpiresAt = issuedAt()
		}), errs: []error{access_token.ErrExpiresAt}},
		{name: "issued at alone is valid", input: validToken(func(t *access_token.AccessToken) { t.IssuedAt = issuedAt() })},
		{name: "scopes empty", input: validToken(func(t *access_token.AccessToken) { t.Scopes = optioner.Some([]string{}) }), errs: []error{access_token.ErrScopes}},
		{name: "scope empty", input: validToken(func(t *access_token.AccessToken) { t.Scopes = optioner.Some([]string{""}) }), errs: []error{access_token.ErrScopes}},
		{name: "scope too long", input: validToken(func(t *access_token.AccessToken) {
			t.Scopes = optioner.Some([]string{strings.Repeat("a", 101)})
		}), errs: []error{access_token.ErrScopes}},
		{name: "url invalid", input: validToken(func(t *access_token.AccessToken) { t.URL = optioner.Some(url.URL("not-a-url")) }), errs: []error{access_token.ErrUrl}},
		{name: "description empty", input: validToken(func(t *access_token.AccessToken) {
			t.Description = optioner.Some(description.Description(""))
		}), errs: []error{access_token.ErrDescription}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, access_token.ErrInvalid)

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
	actual, err := access_token.New("ya29.token", issuedAt(), expiresAt(), []string{"read"}, optioner.None[url.URL](), " Issued to the reporting client. ")
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, issuedAt(), actual.IssuedAt)
	assert.Equal(t, expiresAt(), actual.ExpiresAt)
	assert.Equal(t, optioner.Some([]string{"read"}), actual.Scopes)
	assert.Equal(t, optioner.Some(description.Description("Issued to the reporting client.")), actual.Description)
	assert.False(t, actual.URL.Defined())

	bare, err := access_token.New("ya29.token", optioner.None[time.DateTime](), optioner.None[time.DateTime](), nil, optioner.None[url.URL](), "")
	assert.NoError(t, err)
	assert.False(t, bare.IssuedAt.Defined())
	assert.False(t, bare.ExpiresAt.Defined())
	assert.False(t, bare.Scopes.Defined())
	assert.False(t, bare.Description.Defined())

	_, err = access_token.New("", optioner.None[time.DateTime](), optioner.None[time.DateTime](), nil, optioner.None[url.URL](), "")
	assert.ErrorIs(t, err, access_token.ErrValue)

	assert.Panics(t, func() {
		access_token.MustNew("", optioner.None[time.DateTime](), optioner.None[time.DateTime](), nil, optioner.None[url.URL](), "")
	})
}

func Test_AccessToken_JSON_and_DTO(t *testing.T) {
	actual := validToken(func(t *access_token.AccessToken) {
		t.IssuedAt = issuedAt()
		t.ExpiresAt = expiresAt()
		t.Scopes = optioner.Some([]string{"read"})
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "issued-at")
	assert.Contains(t, fields, "expires-at")
	assert.Contains(t, fields, "scopes")
	assert.NotContains(t, fields, "labels")

	var decoded access_token.AccessToken
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	bare := validToken(func(*access_token.AccessToken) {})

	raw, err = json.Marshal(bare)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "issued-at")
	assert.NotContains(t, fields, "scopes")

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}
