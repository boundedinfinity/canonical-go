package passkey_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/passkey"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const privateKey = "pQECAyYgASFYIBsecretCOSEkey"

func valid(fn func(*passkey.Passkey)) passkey.Passkey {
	value := passkey.Passkey{
		URL:          url.MustParse("https://example.com/"),
		CredentialId: "Q3JlZGVudGlhbElk",
		PrivateKey:   privateKey,
	}

	fn(&value)

	return value
}

func Test_Passkey_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input passkey.Passkey
		errs  []error
	}{
		{name: "required fields", input: valid(func(*passkey.Passkey) {})},
		{name: "all fields", input: valid(func(p *passkey.Passkey) {
			p.Username = optioner.Some("ada@example.com")
			p.Description = optioner.Some(description.Description("Work laptop"))
		})},
		{name: "url zero", input: valid(func(p *passkey.Passkey) { p.URL = url.URL("") }), errs: []error{passkey.ErrUrl}},
		{name: "username empty", input: valid(func(p *passkey.Passkey) { p.Username = optioner.Some("") }), errs: []error{passkey.ErrUsername}},
		{name: "username too long", input: valid(func(p *passkey.Passkey) {
			p.Username = optioner.Some(strings.Repeat("a", 255))
		}), errs: []error{passkey.ErrUsername}},
		{name: "credential id empty", input: valid(func(p *passkey.Passkey) { p.CredentialId = "" }), errs: []error{passkey.ErrCredentialId}},
		{name: "credential id padded", input: valid(func(p *passkey.Passkey) { p.CredentialId = "abc==" }), errs: []error{passkey.ErrCredentialId}},
		{name: "credential id plus", input: valid(func(p *passkey.Passkey) { p.CredentialId = "ab+c" }), errs: []error{passkey.ErrCredentialId}},
		{name: "credential id too long", input: valid(func(p *passkey.Passkey) {
			p.CredentialId = strings.Repeat("a", 1025)
		}), errs: []error{passkey.ErrCredentialId}},
		{name: "private key empty", input: valid(func(p *passkey.Passkey) { p.PrivateKey = "  " }), errs: []error{passkey.ErrPrivateKey}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, passkey.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				// The private key is a secret: no failure repeats it.
				if strings.TrimSpace(tc.input.PrivateKey) != "" {
					assert.NotContains(tt, err.Error(), tc.input.PrivateKey)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Passkey_New(t *testing.T) {
	actual, err := passkey.New(url.MustParse("https://example.com/"), " ada@example.com ", " Q3JlZGVudGlhbElk ", " "+privateKey+" ", " Work laptop ")
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some("ada@example.com"), actual.Username)
	assert.Equal(t, "Q3JlZGVudGlhbElk", actual.CredentialId)
	// The private key is kept exactly as given.
	assert.Equal(t, " "+privateKey+" ", actual.PrivateKey)

	discoverable, err := passkey.New(url.MustParse("https://example.com/"), "", "abc", privateKey, "")
	assert.NoError(t, err)
	assert.False(t, discoverable.Username.Defined())

	_, err = passkey.New(url.MustParse("https://example.com/"), "", "", privateKey, "")
	assert.ErrorIs(t, err, passkey.ErrCredentialId)

	assert.Panics(t, func() {
		passkey.MustNew(url.MustParse("https://example.com/"), "", "abc", "", "")
	})
}

func Test_Passkey_JSON_and_DTO(t *testing.T) {
	actual := valid(func(p *passkey.Passkey) {
		p.Username = optioner.Some("ada@example.com")
	})

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "url")
	assert.Contains(t, fields, "credential-id")
	assert.Contains(t, fields, "private-key")
	assert.Contains(t, fields, "username")

	var decoded passkey.Passkey
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	bare := valid(func(*passkey.Passkey) {})

	raw, err = json.Marshal(bare)
	require.NoError(t, err)

	fields = nil
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "username")
	assert.NotContains(t, fields, "description")

	model, err := actual.ToDto().ToModel()
	require.NoError(t, err)
	assert.Equal(t, actual, model)
	require.NoError(t, actual.ToDto().Validate())
}
