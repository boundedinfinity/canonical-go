package digital_credential_test

import (
	"encoding/json"
	"testing"

	digitalcredential "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/digital-credential"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/passkey"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const privateKey = "pQECAyYgASFYIBsecretCOSEkey"

func aPasskey() passkey.Passkey {
	return passkey.Passkey{
		Id:           id.Random(),
		URL:          url.MustParse("https://example.com/"),
		CredentialId: "Q3JlZGVudGlhbElk",
		PrivateKey:   privateKey,
	}
}

func Test_DigitalCredential_variants(t *testing.T) {
	held := aPasskey()

	union, err := digitalcredential.NewPasskey(held)
	require.NoError(t, err)
	assert.NoError(t, union.Validate())
	assert.Equal(t, digitalcredential.VariantPasskey, union.Variant())

	dto := union.ToDto()
	assert.Equal(t, digitalcredential.VariantPasskey, dto.Variant)
	assert.NoError(t, dto.Validate())

	resolvers := digitalcredential.NewResolvers().Add(digitalcredential.VariantPasskey,
		resolve.Func[id.ID, passkey.Passkey](func(key id.ID) (passkey.Passkey, error) {
			if key == held.Id {
				return held, nil
			}
			return passkey.Passkey{}, resolve.ErrResolve
		}),
	)

	model, err := dto.ToModel(resolvers)
	require.NoError(t, err)
	assert.Equal(t, union, model)

	// An invalid payload is refused at construction.
	bad := held
	bad.PrivateKey = ""
	_, err = digitalcredential.NewPasskey(bad)
	assert.Error(t, err)
}

func Test_DigitalCredential_Parse(t *testing.T) {
	union, err := digitalcredential.NewPasskey(aPasskey())
	require.NoError(t, err)

	raw, err := json.Marshal(union)
	require.NoError(t, err)

	parsed, err := digitalcredential.Parse(raw)
	require.NoError(t, err)
	assert.Equal(t, union, parsed)

	// Exactly one variant: two payloads are refused.
	_, err = digitalcredential.Parse([]byte(`{"variant":"passkey","passkey":{},"refresh-token":{}}`))
	assert.ErrorIs(t, err, digitalcredential.ErrVariant)

	// An undeclared variant name is refused.
	_, err = digitalcredential.Parse([]byte(`{"variant":"magic-key","magic-key":{}}`))
	assert.ErrorIs(t, err, digitalcredential.ErrVariant)

	// A discriminator that disagrees with the payload is refused.
	_, err = digitalcredential.Parse([]byte(`{"variant":"refresh-token","passkey":{}}`))
	assert.ErrorIs(t, err, digitalcredential.ErrVariant)

	// Null is not a credential.
	_, err = digitalcredential.Parse([]byte(`null`))
	assert.ErrorIs(t, err, digitalcredential.ErrVariant)
}

func Test_DigitalCredential_Resolvers_absent(t *testing.T) {
	union, err := digitalcredential.NewPasskey(aPasskey())
	require.NoError(t, err)

	dto := union.ToDto()

	_, err = dto.ToModel(digitalcredential.NewResolvers())
	assert.Error(t, err)

	// A DTO naming no value fails its own validation.
	empty := digitalcredential.DigitalCredentialDto{Variant: digitalcredential.VariantPasskey}
	assert.ErrorIs(t, empty.Validate(), digitalcredential.ErrVariant)
}
