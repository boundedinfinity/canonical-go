package identityprovidercredential_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/identity-provider-credential"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/identity/identity-provider"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleProvider() identityprovider.IdentityProvider {
	return identityprovider.MustNew("Google", optioner.None[id.URI](), []string{"OIDC"}, optioner.None[url.URL]())
}

func valid(fn func(*identityprovidercredential.IdentityProviderCredential)) identityprovidercredential.IdentityProviderCredential {
	value := identityprovidercredential.IdentityProviderCredential{IdentityProvider: sampleProvider()}
	fn(&value)
	return value
}

func Test_IdentityProviderCredential_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input identityprovidercredential.IdentityProviderCredential
		errs  []error
	}{
		{name: "biometric only", input: valid(func(*identityprovidercredential.IdentityProviderCredential) {})},
		{name: "all fields", input: valid(func(c *identityprovidercredential.IdentityProviderCredential) {
			c.URL = optioner.Some(url.MustParse("https://example.com/"))
			c.Username = optioner.Some("ada@example.com")
			c.Description = optioner.Some(description.Description("Work laptop"))
		})},
		{name: "provider missing", input: valid(func(c *identityprovidercredential.IdentityProviderCredential) {
			c.IdentityProvider = identityprovider.IdentityProvider{}
		}), errs: []error{identityprovidercredential.ErrIdentityProvider}},
		{name: "provider name empty", input: valid(func(c *identityprovidercredential.IdentityProviderCredential) {
			c.IdentityProvider.Name = ""
		}), errs: []error{identityprovidercredential.ErrIdentityProvider, identityprovider.ErrName}},
		{name: "url invalid", input: valid(func(c *identityprovidercredential.IdentityProviderCredential) {
			c.URL = optioner.Some(url.URL("nope"))
		}), errs: []error{identityprovidercredential.ErrUrl}},
		{name: "username empty", input: valid(func(c *identityprovidercredential.IdentityProviderCredential) {
			c.Username = optioner.Some("")
		}), errs: []error{identityprovidercredential.ErrUsername}},
		{name: "username too long", input: valid(func(c *identityprovidercredential.IdentityProviderCredential) {
			c.Username = optioner.Some(strings.Repeat("a", 255))
		}), errs: []error{identityprovidercredential.ErrUsername}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, identityprovidercredential.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_IdentityProviderCredential_New_and_JSON(t *testing.T) {
	actual, err := identityprovidercredential.New(sampleProvider(), optioner.None[url.URL](), " ada@example.com ", " Work laptop ")
	require.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some("ada@example.com"), actual.Username)
	assert.Equal(t, optioner.Some(description.Description("Work laptop")), actual.Description)

	assert.Panics(t, func() {
		identityprovidercredential.MustNew(identityprovider.IdentityProvider{}, optioner.None[url.URL](), "", "")
	})

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "biometric")
	assert.Contains(t, fields, "username")

	var decoded identityprovidercredential.IdentityProviderCredential
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	dto := actual.ToDto()
	assert.Equal(t, actual.IdentityProvider.Id, dto.IdentityProvider)

	model, err := dto.ToModel(providerResolver())
	require.NoError(t, err)
	assert.Equal(t, actual, model)
}

func providerResolver() resolve.Resolver[id.ID, identityprovider.IdentityProvider] {
	return resolve.Func[id.ID, identityprovider.IdentityProvider](func(key id.ID) (identityprovider.IdentityProvider, error) {
		value := sampleProvider()
		value.Id = key
		return value, nil
	})
}
