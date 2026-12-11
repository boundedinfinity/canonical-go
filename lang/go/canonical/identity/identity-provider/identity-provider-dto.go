package identity_provider

// Source of truth: canonical-entities/docs/identity/identity-provider.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// IdentityProviderDto is the data transfer object for IdentityProvider. An
// IdentityProvider refers to no other entity, so the DTO has the same fields,
// and its Validate reuses the model's.
type IdentityProviderDto struct {
	Id          id.ID                     `json:"id"`
	Name        string                    `json:"name"`
	Issuer      optioner.Option[id.URI]   `json:"issuer,omitzero"`
	Protocols   optioner.Option[[]string] `json:"protocols,omitzero"`
	MetadataURL optioner.Option[url.URL]  `json:"metadata-url,omitzero"`
}

// Validate applies the IdentityProvider rules.
func (this IdentityProviderDto) Validate() error {
	return IdentityProvider(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this IdentityProviderDto) MarshalJSON() ([]byte, error) {
	type alias IdentityProviderDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// IdentityProviderDto. The receiver is unchanged on error or JSON null.
func (this *IdentityProviderDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias IdentityProviderDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := IdentityProviderDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated IdentityProvider for this IdentityProviderDto.
func (this IdentityProviderDto) ToModel() (IdentityProvider, error) {
	value := IdentityProvider(this)

	if err := value.Validate(); err != nil {
		return IdentityProvider{}, err
	}

	return value, nil
}

// ToDto returns the IdentityProviderDto for this IdentityProvider.
func (this IdentityProvider) ToDto() IdentityProviderDto {
	return IdentityProviderDto(this)
}
