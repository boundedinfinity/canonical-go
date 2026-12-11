package fingerprintcredential_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/biometric/fingerprint"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/fingerprint-credential"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleFingerprint() fingerprint.Fingerprint {
	return fingerprint.MustNew("template-bytes", optioner.None[person.Person](), "", nil)
}

func valid(fn func(*fingerprintcredential.FingerprintCredential)) fingerprintcredential.FingerprintCredential {
	value := fingerprintcredential.FingerprintCredential{Biometric: sampleFingerprint()}
	fn(&value)
	return value
}

func Test_FingerprintCredential_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input fingerprintcredential.FingerprintCredential
		errs  []error
	}{
		{name: "biometric only", input: valid(func(*fingerprintcredential.FingerprintCredential) {})},
		{name: "all fields", input: valid(func(c *fingerprintcredential.FingerprintCredential) {
			c.URL = optioner.Some(url.MustParse("https://example.com/"))
			c.Username = optioner.Some("ada@example.com")
			c.Description = optioner.Some(description.Description("Work laptop"))
		})},
		{name: "biometric missing", input: valid(func(c *fingerprintcredential.FingerprintCredential) {
			c.Biometric = fingerprint.Fingerprint{}
		}), errs: []error{fingerprintcredential.ErrBiometric}},
		{name: "biometric template empty", input: valid(func(c *fingerprintcredential.FingerprintCredential) {
			c.Biometric.Template = ""
		}), errs: []error{fingerprintcredential.ErrBiometric, fingerprint.ErrTemplate}},
		{name: "url invalid", input: valid(func(c *fingerprintcredential.FingerprintCredential) {
			c.URL = optioner.Some(url.URL("nope"))
		}), errs: []error{fingerprintcredential.ErrUrl}},
		{name: "username empty", input: valid(func(c *fingerprintcredential.FingerprintCredential) {
			c.Username = optioner.Some("")
		}), errs: []error{fingerprintcredential.ErrUsername}},
		{name: "username too long", input: valid(func(c *fingerprintcredential.FingerprintCredential) {
			c.Username = optioner.Some(strings.Repeat("a", 255))
		}), errs: []error{fingerprintcredential.ErrUsername}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, fingerprintcredential.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_FingerprintCredential_New_and_JSON(t *testing.T) {
	actual, err := fingerprintcredential.New(sampleFingerprint(), optioner.None[url.URL](), " ada@example.com ", " Work laptop ")
	require.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some("ada@example.com"), actual.Username)
	assert.Equal(t, optioner.Some(description.Description("Work laptop")), actual.Description)

	assert.Panics(t, func() {
		fingerprintcredential.MustNew(fingerprint.Fingerprint{}, optioner.None[url.URL](), "", "")
	})

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "biometric")
	assert.Contains(t, fields, "username")

	var decoded fingerprintcredential.FingerprintCredential
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	dto := actual.ToDto()
	assert.Equal(t, actual.Biometric.Id, dto.Biometric)

	model, err := dto.ToModel(fingerprintResolver())
	require.NoError(t, err)
	assert.Equal(t, actual, model)
}

func fingerprintResolver() resolve.Resolver[id.ID, fingerprint.Fingerprint] {
	return resolve.Func[id.ID, fingerprint.Fingerprint](func(key id.ID) (fingerprint.Fingerprint, error) {
		value := sampleFingerprint()
		value.Id = key
		return value, nil
	})
}
