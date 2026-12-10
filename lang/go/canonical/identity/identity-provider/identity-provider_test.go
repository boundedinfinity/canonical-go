package identityprovider_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/identity/identity-provider"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func validProvider(fn func(*identityprovider.IdentityProvider)) identityprovider.IdentityProvider {
	value := identityprovider.IdentityProvider{Id: id.MustParse(testId), Name: "Google"}
	fn(&value)
	return value
}

func Test_IdentityProvider_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input identityprovider.IdentityProvider
		errs  []error
	}{
		{name: "name only", input: validProvider(func(*identityprovider.IdentityProvider) {})},
		{name: "all fields", input: validProvider(func(p *identityprovider.IdentityProvider) {
			p.Issuer = optioner.Some(id.MustParseURI("https://accounts.google.com"))
			p.Protocols = optioner.Some([]string{"OAuth 2.0", "OIDC"})
			p.MetadataURL = optioner.Some(url.MustParse("https://accounts.google.com/.well-known/openid-configuration"))
		})},
		{name: "nil id is valid", input: validProvider(func(p *identityprovider.IdentityProvider) { p.Id = id.Zero() })},
		{name: "name empty", input: validProvider(func(p *identityprovider.IdentityProvider) { p.Name = "" }), errs: []error{identityprovider.ErrName}},
		{name: "name too long", input: validProvider(func(p *identityprovider.IdentityProvider) { p.Name = strings.Repeat("a", 101) }), errs: []error{identityprovider.ErrName}},
		{name: "issuer invalid", input: validProvider(func(p *identityprovider.IdentityProvider) { p.Issuer = optioner.Some(id.URI("not a uri")) }), errs: []error{identityprovider.ErrIssuer}},
		{name: "protocols empty", input: validProvider(func(p *identityprovider.IdentityProvider) { p.Protocols = optioner.Some([]string{}) }), errs: []error{identityprovider.ErrProtocols}},
		{name: "protocol empty", input: validProvider(func(p *identityprovider.IdentityProvider) { p.Protocols = optioner.Some([]string{""}) }), errs: []error{identityprovider.ErrProtocols}},
		{name: "protocol too long", input: validProvider(func(p *identityprovider.IdentityProvider) {
			p.Protocols = optioner.Some([]string{strings.Repeat("a", 51)})
		}), errs: []error{identityprovider.ErrProtocols}},
		{name: "protocol repeated", input: validProvider(func(p *identityprovider.IdentityProvider) {
			p.Protocols = optioner.Some([]string{"OIDC", "OIDC"})
		}), errs: []error{identityprovider.ErrProtocols}},
		{name: "metadata url invalid", input: validProvider(func(p *identityprovider.IdentityProvider) {
			p.MetadataURL = optioner.Some(url.URL("not-a-url"))
		}), errs: []error{identityprovider.ErrMetadataUrl}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, identityprovider.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_IdentityProvider_New(t *testing.T) {
	actual, err := identityprovider.New("Okta", optioner.None[id.URI](), []string{"SAML"}, optioner.None[url.URL]())
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some([]string{"SAML"}), actual.Protocols)
	assert.False(t, actual.Issuer.Defined())
	assert.False(t, actual.MetadataURL.Defined())

	_, err = identityprovider.New("", optioner.None[id.URI](), nil, optioner.None[url.URL]())
	assert.ErrorIs(t, err, identityprovider.ErrName)

	assert.Panics(t, func() { identityprovider.MustNew("", optioner.None[id.URI](), nil, optioner.None[url.URL]()) })
}

func Test_IdentityProvider_JSON_and_DTO(t *testing.T) {
	actual := validProvider(func(p *identityprovider.IdentityProvider) {
		p.Issuer = optioner.Some(id.MustParseURI("https://accounts.google.com"))
		p.Protocols = optioner.Some([]string{"OAuth 2.0", "OIDC"})
		p.MetadataURL = optioner.Some(url.MustParse("https://accounts.google.com/.well-known/openid-configuration"))
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "issuer")
	assert.Contains(t, fields, "protocols")
	assert.Contains(t, fields, "metadata-url")

	var decoded identityprovider.IdentityProvider
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	// Absent optional parts are omitted, not written as null.
	bare := validProvider(func(*identityprovider.IdentityProvider) {})

	raw, err = json.Marshal(bare)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "issuer")
	assert.NotContains(t, fields, "protocols")
	assert.NotContains(t, fields, "metadata-url")

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
	assert.Equal(t, actual, identityprovider.IdentityProvider(actual.ToDto()))
}

func Test_IdentityProvider_data_loads(t *testing.T) {
	require.NotEmpty(t, identityprovider.IdentityProviders)

	ids := map[id.ID]int{}
	names := map[string]int{}

	for i, value := range identityprovider.IdentityProviders {
		assert.NoError(t, value.Validate())

		if j, ok := ids[value.Id]; ok {
			t.Fatalf("identity provider id %s repeats [%d]", value.Id, j)
		}

		ids[value.Id] = i

		if j, ok := names[value.Name]; ok {
			t.Fatalf("identity provider %q repeats [%d]", value.Name, j)
		}

		names[value.Name] = i
	}
}
