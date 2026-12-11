package x509_certificate_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/x509-certificate"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const pemBlock = "-----BEGIN CERTIFICATE-----\nMIIBszCCAVmgAwIBAgIU\n-----END CERTIFICATE-----"

func valid(fn func(*x509_certificate.X509Certificate)) x509_certificate.X509Certificate {
	value := x509_certificate.X509Certificate{Certificate: pemBlock}
	fn(&value)
	return value
}

func Test_X509Certificate_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input x509_certificate.X509Certificate
		errs  []error
	}{
		{name: "pem block", input: valid(func(*x509_certificate.X509Certificate) {})},
		{name: "all fields", input: valid(func(c *x509_certificate.X509Certificate) {
			c.URL = optioner.Some(url.MustParse("https://example.com/"))
			c.Description = optioner.Some(description.Description("TLS for example.com"))
		})},
		{name: "surrounding whitespace", input: valid(func(c *x509_certificate.X509Certificate) {
			c.Certificate = "\n" + pemBlock + "\n"
		})},
		{name: "empty", input: valid(func(c *x509_certificate.X509Certificate) { c.Certificate = "" }), errs: []error{x509_certificate.ErrCertificate}},
		{name: "begin only", input: valid(func(c *x509_certificate.X509Certificate) {
			c.Certificate = "-----BEGIN CERTIFICATE-----\nMIIBszCCAVmgAwIBAgIU"
		}), errs: []error{x509_certificate.ErrCertificate}},
		{name: "end only", input: valid(func(c *x509_certificate.X509Certificate) {
			c.Certificate = "MIIBszCCAVmgAwIBAgIU\n-----END CERTIFICATE-----"
		}), errs: []error{x509_certificate.ErrCertificate}},
		{name: "url invalid", input: valid(func(c *x509_certificate.X509Certificate) {
			c.URL = optioner.Some(url.URL("not a url"))
		}), errs: []error{x509_certificate.ErrUrl}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, x509_certificate.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_X509Certificate_New_and_JSON(t *testing.T) {
	actual, err := x509_certificate.New(pemBlock, optioner.None[url.URL](), " example.com ")
	require.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some(description.Description("example.com")), actual.Description)

	_, err = x509_certificate.New("not a certificate", optioner.None[url.URL](), "")
	assert.ErrorIs(t, err, x509_certificate.ErrCertificate)

	assert.Panics(t, func() {
		x509_certificate.MustNew("", optioner.None[url.URL](), "")
	})

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var fields map[string]any
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "certificate")
	assert.NotContains(t, fields, "url")

	var decoded x509_certificate.X509Certificate
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	require.NoError(t, err)
	assert.Equal(t, actual, model)
}
