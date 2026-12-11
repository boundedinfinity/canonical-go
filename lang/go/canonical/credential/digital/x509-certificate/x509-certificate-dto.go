package x509_certificate

// Source of truth: canonical-entities/docs/credential/digital/x509-certificate.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// X509CertificateDto is the data transfer object for X509Certificate. It refers
// to no other model, so every field is copied as-is.
type X509CertificateDto struct {
	Id          id.ID                                    `json:"id"`
	Certificate string                                   `json:"certificate"`
	URL         optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the model's rules.
func (this X509CertificateDto) Validate() error {
	value, err := this.ToModel()

	if err != nil {
		return err
	}

	return value.Validate()
}

// MarshalJSON implements json.Marshaler.
func (this X509CertificateDto) MarshalJSON() ([]byte, error) {
	type alias X509CertificateDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO.
func (this *X509CertificateDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias X509CertificateDto

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := X509CertificateDto(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// ToDto converts the model to its DTO.
func (this X509Certificate) ToDto() X509CertificateDto {
	return X509CertificateDto{
		Id:          this.Id,
		Certificate: this.Certificate,
		URL:         this.URL,
		Description: this.Description,
	}
}

// ToModel returns the model. It refers to nothing, so it takes no resolvers.
func (this X509CertificateDto) ToModel() (X509Certificate, error) {
	return X509Certificate{
		Id:          this.Id,
		Certificate: this.Certificate,
		URL:         this.URL,
		Description: this.Description,
	}, nil
}
