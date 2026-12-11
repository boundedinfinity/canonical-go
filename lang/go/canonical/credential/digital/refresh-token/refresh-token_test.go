package refresh_token_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/refresh-token"
	idpkg "github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func validToken(fn func(*refresh_token.RefreshToken)) refresh_token.RefreshToken {
	value := refresh_token.RefreshToken{Id: idpkg.MustParse(testId), Value: "bearer.token"}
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
	tcs := []struct {
		name  string
		input refresh_token.RefreshToken
		errs  []error
	}{
		{name: "value only", input: validToken(func(*refresh_token.RefreshToken) {})},
		{name: "all fields", input: validToken(func(t *refresh_token.RefreshToken) {
			t.IssuedAt = issuedAt()
			t.ExpiresAt = expiresAt()
			t.URL = optioner.Some(url.MustParse("https://api.example.com/"))
			t.Description = optioner.Some(description.Description("Issued to the reporting client."))
		})},
		{name: "nil id is valid", input: validToken(func(t *refresh_token.RefreshToken) { t.Id = idpkg.Zero() })},
		{name: "value empty", input: validToken(func(t *refresh_token.RefreshToken) { t.Value = "" }), errs: []error{refresh_token.ErrValue}},
		{name: "expires before issued", input: validToken(func(t *refresh_token.RefreshToken) {
			t.IssuedAt = expiresAt()
			t.ExpiresAt = issuedAt()
		}), errs: []error{refresh_token.ErrExpiresAt}},
		{name: "expires equal to issued", input: validToken(func(t *refresh_token.RefreshToken) {
			t.IssuedAt = issuedAt()
			t.ExpiresAt = issuedAt()
		}), errs: []error{refresh_token.ErrExpiresAt}},
		{name: "expires at alone is valid", input: validToken(func(t *refresh_token.RefreshToken) { t.ExpiresAt = expiresAt() })},
		{name: "url invalid", input: validToken(func(t *refresh_token.RefreshToken) { t.URL = optioner.Some(url.URL("not-a-url")) }), errs: []error{refresh_token.ErrUrl}},
		{name: "description empty", input: validToken(func(t *refresh_token.RefreshToken) {
			t.Description = optioner.Some(description.Description(""))
		}), errs: []error{refresh_token.ErrDescription}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, refresh_token.ErrInvalid)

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
	actual, err := refresh_token.New("bearer.token", issuedAt(), expiresAt(), optioner.None[url.URL](), " Issued to the reporting client. ")
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, issuedAt(), actual.IssuedAt)
	assert.Equal(t, expiresAt(), actual.ExpiresAt)
	assert.Equal(t, optioner.Some(description.Description("Issued to the reporting client.")), actual.Description)
	assert.False(t, actual.URL.Defined())

	bare, err := refresh_token.New("bearer.token", optioner.None[time.DateTime](), optioner.None[time.DateTime](), optioner.None[url.URL](), "")
	assert.NoError(t, err)
	assert.False(t, bare.IssuedAt.Defined())
	assert.False(t, bare.ExpiresAt.Defined())
	assert.False(t, bare.Description.Defined())

	_, err = refresh_token.New("", optioner.None[time.DateTime](), optioner.None[time.DateTime](), optioner.None[url.URL](), "")
	assert.ErrorIs(t, err, refresh_token.ErrValue)

	assert.Panics(t, func() {
		refresh_token.MustNew("", optioner.None[time.DateTime](), optioner.None[time.DateTime](), optioner.None[url.URL](), "")
	})
}

func Test_RefreshToken_JSON_and_DTO(t *testing.T) {
	actual := validToken(func(t *refresh_token.RefreshToken) {
		t.IssuedAt = issuedAt()
		t.ExpiresAt = expiresAt()
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "issued-at")
	assert.Contains(t, fields, "expires-at")
	assert.NotContains(t, fields, "labels")
	assert.NotContains(t, fields, "scopes")

	var decoded refresh_token.RefreshToken
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	bare := validToken(func(*refresh_token.RefreshToken) {})

	raw, err = json.Marshal(bare)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "issued-at")

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}
