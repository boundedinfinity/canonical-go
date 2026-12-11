package faceprint_credential_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/biometric/faceprint"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/faceprint-credential"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleFaceprint() faceprint.Faceprint {
	return faceprint.MustNew("template-bytes", optioner.None[person.Person](), "", nil)
}

func valid(fn func(*faceprint_credential.FaceprintCredential)) faceprint_credential.FaceprintCredential {
	value := faceprint_credential.FaceprintCredential{Biometric: sampleFaceprint()}
	fn(&value)
	return value
}

func Test_FaceprintCredential_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input faceprint_credential.FaceprintCredential
		errs  []error
	}{
		{name: "biometric only", input: valid(func(*faceprint_credential.FaceprintCredential) {})},
		{name: "all fields", input: valid(func(c *faceprint_credential.FaceprintCredential) {
			c.URL = optioner.Some(url.MustParse("https://example.com/"))
			c.Username = optioner.Some("ada@example.com")
			c.Description = optioner.Some(description.Description("Work laptop"))
		})},
		{name: "biometric missing", input: valid(func(c *faceprint_credential.FaceprintCredential) {
			c.Biometric = faceprint.Faceprint{}
		}), errs: []error{faceprint_credential.ErrBiometric}},
		{name: "biometric template empty", input: valid(func(c *faceprint_credential.FaceprintCredential) {
			c.Biometric.Template = ""
		}), errs: []error{faceprint_credential.ErrBiometric, faceprint.ErrTemplate}},
		{name: "url invalid", input: valid(func(c *faceprint_credential.FaceprintCredential) {
			c.URL = optioner.Some(url.URL("nope"))
		}), errs: []error{faceprint_credential.ErrUrl}},
		{name: "username empty", input: valid(func(c *faceprint_credential.FaceprintCredential) {
			c.Username = optioner.Some("")
		}), errs: []error{faceprint_credential.ErrUsername}},
		{name: "username too long", input: valid(func(c *faceprint_credential.FaceprintCredential) {
			c.Username = optioner.Some(strings.Repeat("a", 255))
		}), errs: []error{faceprint_credential.ErrUsername}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, faceprint_credential.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_FaceprintCredential_New_and_JSON(t *testing.T) {
	actual, err := faceprint_credential.New(sampleFaceprint(), optioner.None[url.URL](), " ada@example.com ", " Work laptop ")
	require.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some("ada@example.com"), actual.Username)
	assert.Equal(t, optioner.Some(description.Description("Work laptop")), actual.Description)

	assert.Panics(t, func() {
		faceprint_credential.MustNew(faceprint.Faceprint{}, optioner.None[url.URL](), "", "")
	})

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "biometric")
	assert.Contains(t, fields, "username")

	var decoded faceprint_credential.FaceprintCredential
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	dto := actual.ToDto()
	assert.Equal(t, actual.Biometric.Id, dto.Biometric)

	model, err := dto.ToModel(biometricResolver())
	require.NoError(t, err)
	assert.Equal(t, actual, model)
}

func biometricResolver() resolve.Resolver[id.ID, faceprint.Faceprint] {
	return resolve.Func[id.ID, faceprint.Faceprint](func(key id.ID) (faceprint.Faceprint, error) {
		value := sampleFaceprint()
		value.Id = key
		return value, nil
	})
}
