package fingerprint_credential

// Source of truth: canonical-entities/docs/credential/digital/fingerprint-credential.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/biometric/fingerprint"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// FingerprintCredentialDto is the data transfer object for FingerprintCredential.
// Biometric holds the ID of the fingerprint.Fingerprint record instead of the
// record.
type FingerprintCredentialDto struct {
	Id          id.ID                                    `json:"id"`
	Biometric   id.ID                                    `json:"biometric"`
	URL         optioner.Option[url.URL]                 `json:"url,omitzero"`
	Username    optioner.Option[string]                  `json:"username,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the FingerprintCredential rules, with Biometric checked as an
// ID.
func (this FingerprintCredentialDto) Validate() error {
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
func (this FingerprintCredentialDto) MarshalJSON() ([]byte, error) {
	type alias FingerprintCredentialDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO.
func (this *FingerprintCredentialDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias FingerprintCredentialDto

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := FingerprintCredentialDto(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// ToDto converts the FingerprintCredential to its DTO, replacing the fingerprint
// with its ID.
func (this FingerprintCredential) ToDto() FingerprintCredentialDto {
	return FingerprintCredentialDto{
		Id:          this.Id,
		Biometric:   this.Biometric.Id,
		URL:         this.URL,
		Username:    this.Username,
		Description: this.Description,
	}
}

// ToModel resolves Biometric and returns the validated FingerprintCredential.
func (this FingerprintCredentialDto) ToModel(biometrics resolve.Resolver[id.ID, fingerprint.Fingerprint]) (FingerprintCredential, error) {
	biometric, err := resolve.One(biometrics, this.Biometric)

	if err != nil {
		return FingerprintCredential{}, err
	}

	value := FingerprintCredential{
		Id:          this.Id,
		Biometric:   biometric,
		URL:         this.URL,
		Username:    this.Username,
		Description: this.Description,
	}

	if err := value.Validate(); err != nil {
		return FingerprintCredential{}, err
	}

	return value, nil
}
