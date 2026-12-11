// Package x509_certificate implements the X.509 Certificate entity.
//
// Source of truth: canonical-entities/docs/credential/digital/x509-certificate.md
package x509_certificate

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

const (
	certificateBegin = "-----BEGIN CERTIFICATE-----"
	certificateEnd   = "-----END CERTIFICATE-----"
)

var (
	// ErrInvalid is wrapped by every X509Certificate validation error.
	ErrInvalid = errorer.New("invalid x509 certificate")
	// ErrId aliases id.ErrInvalid.
	ErrId          = id.ErrInvalid
	ErrCertificate = errorer.New("certificate")
	ErrUrl         = errorer.New("url")
	ErrDescription = errorer.New("description")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errCertificateFn = errorer.Func(ErrInvalid, ErrCertificate)
	errUrlFn         = errorer.Func(ErrInvalid, ErrUrl)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
)

// X509Certificate is an X.509 public-key certificate, as issued and signed by a
// certificate authority, e.g. a web server's TLS certificate. It is public
// information; the private key paired with it is the secret.
type X509Certificate struct {
	Id          id.ID                                    `json:"id"`
	Certificate string                                   `json:"certificate"`
	URL         optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. The certificate must be a
// PEM block: it starts with the BEGIN line and ends with the END line.
func (this X509Certificate) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	trimmed := strings.TrimSpace(this.Certificate)

	if !strings.HasPrefix(trimmed, certificateBegin) || !strings.HasSuffix(trimmed, certificateEnd) {
		errs = append(errs, errCertificateFn("must be a PEM block between %q and %q", certificateBegin, certificateEnd))
	}

	if this.URL.Defined() {
		if err := this.URL.Get().Validate(); err != nil {
			errs = append(errs, errUrlFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this X509Certificate) MarshalJSON() ([]byte, error) {
	type alias X509Certificate
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// X509Certificate. The receiver is unchanged on error or JSON null.
func (this *X509Certificate) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias X509Certificate

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := X509Certificate(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated X509Certificate with a new ID.
func New(certificate string, site optioner.Option[url.URL], desc string) (X509Certificate, error) {
	return Create(id.Random(), certificate, site, desc)
}

// Create returns a validated X509Certificate with the given ID.
func Create(identifier id.ID, certificate string, site optioner.Option[url.URL], desc string) (X509Certificate, error) {
	value := X509Certificate{
		Id:          identifier,
		Certificate: certificate,
		URL:         site,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := value.Validate(); err != nil {
		return X509Certificate{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the certificate is invalid.
func MustNew(certificate string, site optioner.Option[url.URL], desc string) X509Certificate {
	value, err := New(certificate, site, desc)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the certificate is invalid.
func MustCreate(identifier id.ID, certificate string, site optioner.Option[url.URL], desc string) X509Certificate {
	value, err := Create(identifier, certificate, site, desc)

	if err != nil {
		panic(err)
	}

	return value
}
