package identity_provider_credential

// Source of truth: canonical-entities/docs/credential/digital/identity-provider-credential.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/identity/identity-provider"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// IdentityProviderCredentialDto is the data transfer object for IdentityProviderCredential.
// IdentityProvider holds the ID of the identity_provider.IdentityProvider record instead of the
// record.
type IdentityProviderCredentialDto struct {
	Id               id.ID                                    `json:"id"`
	IdentityProvider id.ID                                    `json:"biometric"`
	URL              optioner.Option[url.URL]                 `json:"url,omitzero"`
	Username         optioner.Option[string]                  `json:"username,omitzero"`
	Description      optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the IdentityProviderCredential rules, with IdentityProvider checked as an
// ID.
func (this IdentityProviderCredentialDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := this.IdentityProvider.Validate(); err != nil {
		errs = append(errs, errIdentityProviderFn("%w", err))
	}

	if this.URL.Defined() {
		if err := this.URL.Get().Validate(); err != nil {
			errs = append(errs, errUrlFn("%w", err))
		}
	}

	if this.Username.Defined() {
		if err := usernameValidation.Validate(this.Username.Get()); err != nil {
			errs = append(errs, errUsernameFn("%w", err))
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
func (this IdentityProviderCredentialDto) MarshalJSON() ([]byte, error) {
	type alias IdentityProviderCredentialDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO.
func (this *IdentityProviderCredentialDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias IdentityProviderCredentialDto

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := IdentityProviderCredentialDto(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// ToDto converts the IdentityProviderCredential to its DTO, replacing the faceprint
// with its ID.
func (this IdentityProviderCredential) ToDto() IdentityProviderCredentialDto {
	return IdentityProviderCredentialDto{
		Id:               this.Id,
		IdentityProvider: this.IdentityProvider.Id,
		URL:              this.URL,
		Username:         this.Username,
		Description:      this.Description,
	}
}

// ToModel resolves IdentityProvider and returns the validated IdentityProviderCredential.
func (this IdentityProviderCredentialDto) ToModel(biometrics resolve.Resolver[id.ID, identity_provider.IdentityProvider]) (IdentityProviderCredential, error) {
	biometric, err := resolve.One(biometrics, this.IdentityProvider)

	if err != nil {
		return IdentityProviderCredential{}, err
	}

	value := IdentityProviderCredential{
		Id:               this.Id,
		IdentityProvider: biometric,
		URL:              this.URL,
		Username:         this.Username,
		Description:      this.Description,
	}

	if err := value.Validate(); err != nil {
		return IdentityProviderCredential{}, err
	}

	return value, nil
}
