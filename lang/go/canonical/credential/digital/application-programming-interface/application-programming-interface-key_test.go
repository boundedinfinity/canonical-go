package application_programming_interface_test

import (
	"encoding/json"
	"strings"
	"testing"

	application_programming_interface "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/application-programming-interface"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const secret = "sk_live_9f8e7d6c5b4a"

func valid(fn func(*application_programming_interface.ApplicationProgrammingInterfaceKey)) application_programming_interface.ApplicationProgrammingInterfaceKey {
	value := application_programming_interface.ApplicationProgrammingInterfaceKey{Key: secret}
	fn(&value)
	return value
}

func Test_ApplicationProgrammingInterfaceKey_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input application_programming_interface.ApplicationProgrammingInterfaceKey
		errs  []error
	}{
		{name: "key only", input: valid(func(*application_programming_interface.ApplicationProgrammingInterfaceKey) {})},
		{name: "all fields", input: valid(func(k *application_programming_interface.ApplicationProgrammingInterfaceKey) {
			k.URL = optioner.Some(url.MustParse("https://api.example.com/"))
			k.Description = optioner.Some(description.Description("Reporting client"))
		})},
		{name: "key of 1024", input: valid(func(k *application_programming_interface.ApplicationProgrammingInterfaceKey) {
			k.Key = strings.Repeat("a", 1024)
		})},
		{name: "key empty", input: valid(func(k *application_programming_interface.ApplicationProgrammingInterfaceKey) { k.Key = "" }), errs: []error{application_programming_interface.ErrKey}},
		{name: "key of 1025", input: valid(func(k *application_programming_interface.ApplicationProgrammingInterfaceKey) {
			k.Key = strings.Repeat("a", 1025)
		}), errs: []error{application_programming_interface.ErrKey}},
		{name: "url invalid", input: valid(func(k *application_programming_interface.ApplicationProgrammingInterfaceKey) {
			k.URL = optioner.Some(url.URL("nope"))
		}), errs: []error{application_programming_interface.ErrUrl}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, application_programming_interface.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				// The key is a secret: no failure repeats it.
				if tc.input.Key != "" {
					assert.NotContains(tt, err.Error(), tc.input.Key)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_ApplicationProgrammingInterfaceKey_New_and_JSON(t *testing.T) {
	actual, err := application_programming_interface.New(secret, optioner.None[url.URL](), " Reporting client ")
	require.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	// The key is kept exactly as issued.
	assert.Equal(t, secret, actual.Key)
	assert.Equal(t, optioner.Some(description.Description("Reporting client")), actual.Description)

	_, err = application_programming_interface.New("", optioner.None[url.URL](), "")
	assert.ErrorIs(t, err, application_programming_interface.ErrKey)

	assert.Panics(t, func() {
		application_programming_interface.MustNew("", optioner.None[url.URL](), "")
	})

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "key")
	assert.Contains(t, fields, "description")
	assert.NotContains(t, fields, "url")

	var decoded application_programming_interface.ApplicationProgrammingInterfaceKey
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	require.NoError(t, err)
	assert.Equal(t, actual, model)
}
