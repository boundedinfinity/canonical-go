package faceprint_credential

// Source of truth: canonical-entities/docs/credential/digital/faceprint-credential.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/biometric/faceprint"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// FaceprintCredentialDto is the data transfer object for FaceprintCredential.
// Biometric holds the ID of the faceprint.Faceprint record instead of the
// record.
type FaceprintCredentialDto struct {
	Id          id.ID                                    `json:"id"`
	Biometric   id.ID                                    `json:"biometric"`
	URL         optioner.Option[url.URL]                 `json:"url,omitzero"`
	Username    optioner.Option[string]                  `json:"username,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the FaceprintCredential rules, with Biometric checked as an
// ID.
func (this FaceprintCredentialDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := this.Biometric.Validate(); err != nil {
		errs = append(errs, errBiometricFn("%w", err))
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
func (this FaceprintCredentialDto) MarshalJSON() ([]byte, error) {
	type alias FaceprintCredentialDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO.
func (this *FaceprintCredentialDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias FaceprintCredentialDto

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := FaceprintCredentialDto(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// ToDto converts the FaceprintCredential to its DTO, replacing the faceprint
// with its ID.
func (this FaceprintCredential) ToDto() FaceprintCredentialDto {
	return FaceprintCredentialDto{
		Id:          this.Id,
		Biometric:   this.Biometric.Id,
		URL:         this.URL,
		Username:    this.Username,
		Description: this.Description,
	}
}

// ToModel resolves Biometric and returns the validated FaceprintCredential.
func (this FaceprintCredentialDto) ToModel(biometrics resolve.Resolver[id.ID, faceprint.Faceprint]) (FaceprintCredential, error) {
	biometric, err := resolve.One(biometrics, this.Biometric)

	if err != nil {
		return FaceprintCredential{}, err
	}

	value := FaceprintCredential{
		Id:          this.Id,
		Biometric:   biometric,
		URL:         this.URL,
		Username:    this.Username,
		Description: this.Description,
	}

	if err := value.Validate(); err != nil {
		return FaceprintCredential{}, err
	}

	return value, nil
}
