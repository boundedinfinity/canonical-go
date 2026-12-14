package digital_credential

// Source of truth: canonical-entities/docs/credential/digital/digital-credential.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

type Kind string

type kinds struct {
	AccessToken                     Kind
	ApplicationProgrammingInterface Kind
	BearerToken                     Kind
	FaceprintCredential             Kind
	FingerprintCredential           Kind
	IdentityProviderCredential      Kind
	Passkey                         Kind
	PersonalIdentificationNumber    Kind
	PrettyGoodPrivacyKeyPair        Kind
	RefreshToken                    Kind
	SecureShellKeyPair              Kind
	UsernamePassword                Kind
	X509Certificate                 Kind
}

var Kinds = kinds{
	AccessToken:                     "canonical.credential.digital.access-token",
	ApplicationProgrammingInterface: "canonical.credential.digital.application-programming-interface",
}

// DigitalCredentialDto is the data transfer object for DigitalCredential. It is
// the wire shape, not the model: the model is a sealed interface whose concrete
// type is the discriminator, while the DTO carries the discriminator and each
// variant's reference ID.
type DigitalCredentialDto struct {
	Variant                         string                 `json:"variant"`
	AccessToken                     optioner.Option[id.ID] `json:"access-token,omitzero"`
	ApplicationProgrammingInterface optioner.Option[id.ID] `json:"application-programming-interface-key,omitzero"`
	BearerToken                     optioner.Option[id.ID] `json:"bearer-token,omitzero"`
	FaceprintCredential             optioner.Option[id.ID] `json:"faceprint-credential,omitzero"`
	FingerprintCredential           optioner.Option[id.ID] `json:"fingerprint-credential,omitzero"`
	IdentityProviderCredential      optioner.Option[id.ID] `json:"identity-provider-credential,omitzero"`
	Passkey                         optioner.Option[id.ID] `json:"passkey,omitzero"`
	PersonalIdentificationNumber    optioner.Option[id.ID] `json:"personal-identification-number,omitzero"`
	PrettyGoodPrivacyKeyPair        optioner.Option[id.ID] `json:"pretty-good-privacy-key-pair,omitzero"`
	RefreshToken                    optioner.Option[id.ID] `json:"refresh-token,omitzero"`
	SecureShellKeyPair              optioner.Option[id.ID] `json:"secure-shell-key-pair,omitzero"`
	UsernamePassword                optioner.Option[id.ID] `json:"username-password,omitzero"`
	X509Certificate                 optioner.Option[id.ID] `json:"x509-certificate,omitzero"`
}

// Validate applies the DigitalCredential rules to the wire shape: Variant names a
// declared variant, exactly one variant is present, and it is the named one.
func (this DigitalCredentialDto) Validate() error {
	var errs []error

	if err := variantValidation.Validate(this.Variant); err != nil {
		errs = append(errs, errVariantFn("%w", err))
	}

	present := 0

	if this.AccessToken.Defined() {
		present++

		if err := this.AccessToken.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("access-token: %w", err))
		}
	}

	if this.AccessToken.Defined() && this.Variant != VariantAccessToken {
		errs = append(errs, errVariantFn("variant %q does not select access-token, which is present", this.Variant))
	}

	if this.ApplicationProgrammingInterface.Defined() {
		present++

		if err := this.ApplicationProgrammingInterface.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("application-programming-interface-key: %w", err))
		}
	}

	if this.ApplicationProgrammingInterface.Defined() && this.Variant != VariantApplicationProgrammingInterfaceKey {
		errs = append(errs, errVariantFn("variant %q does not select application-programming-interface-key, which is present", this.Variant))
	}

	if this.BearerToken.Defined() {
		present++

		if err := this.BearerToken.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("bearer-token: %w", err))
		}
	}

	if this.BearerToken.Defined() && this.Variant != VariantBearerToken {
		errs = append(errs, errVariantFn("variant %q does not select bearer-token, which is present", this.Variant))
	}

	if this.FaceprintCredential.Defined() {
		present++

		if err := this.FaceprintCredential.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("faceprint-credential: %w", err))
		}
	}

	if this.FaceprintCredential.Defined() && this.Variant != VariantFaceprintCredential {
		errs = append(errs, errVariantFn("variant %q does not select faceprint-credential, which is present", this.Variant))
	}

	if this.FingerprintCredential.Defined() {
		present++

		if err := this.FingerprintCredential.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("fingerprint-credential: %w", err))
		}
	}

	if this.FingerprintCredential.Defined() && this.Variant != VariantFingerprintCredential {
		errs = append(errs, errVariantFn("variant %q does not select fingerprint-credential, which is present", this.Variant))
	}

	if this.IdentityProviderCredential.Defined() {
		present++

		if err := this.IdentityProviderCredential.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("identity-provider-credential: %w", err))
		}
	}

	if this.IdentityProviderCredential.Defined() && this.Variant != VariantIdentityProviderCredential {
		errs = append(errs, errVariantFn("variant %q does not select identity-provider-credential, which is present", this.Variant))
	}

	if this.Passkey.Defined() {
		present++

		if err := this.Passkey.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("passkey: %w", err))
		}
	}

	if this.Passkey.Defined() && this.Variant != VariantPasskey {
		errs = append(errs, errVariantFn("variant %q does not select passkey, which is present", this.Variant))
	}

	if this.PersonalIdentificationNumber.Defined() {
		present++

		if err := this.PersonalIdentificationNumber.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("personal-identification-number: %w", err))
		}
	}

	if this.PersonalIdentificationNumber.Defined() && this.Variant != VariantPersonalIdentificationNumber {
		errs = append(errs, errVariantFn("variant %q does not select personal-identification-number, which is present", this.Variant))
	}

	if this.PrettyGoodPrivacyKeyPair.Defined() {
		present++

		if err := this.PrettyGoodPrivacyKeyPair.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("pretty-good-privacy-key-pair: %w", err))
		}
	}

	if this.PrettyGoodPrivacyKeyPair.Defined() && this.Variant != VariantPrettyGoodPrivacyKeyPair {
		errs = append(errs, errVariantFn("variant %q does not select pretty-good-privacy-key-pair, which is present", this.Variant))
	}

	if this.RefreshToken.Defined() {
		present++

		if err := this.RefreshToken.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("refresh-token: %w", err))
		}
	}

	if this.RefreshToken.Defined() && this.Variant != VariantRefreshToken {
		errs = append(errs, errVariantFn("variant %q does not select refresh-token, which is present", this.Variant))
	}

	if this.SecureShellKeyPair.Defined() {
		present++

		if err := this.SecureShellKeyPair.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("secure-shell-key-pair: %w", err))
		}
	}

	if this.SecureShellKeyPair.Defined() && this.Variant != VariantSecureShellKeyPair {
		errs = append(errs, errVariantFn("variant %q does not select secure-shell-key-pair, which is present", this.Variant))
	}

	if this.UsernamePassword.Defined() {
		present++

		if err := this.UsernamePassword.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("username-password: %w", err))
		}
	}

	if this.UsernamePassword.Defined() && this.Variant != VariantUsernamePassword {
		errs = append(errs, errVariantFn("variant %q does not select username-password, which is present", this.Variant))
	}

	if this.X509Certificate.Defined() {
		present++

		if err := this.X509Certificate.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("x509-certificate: %w", err))
		}
	}

	if this.X509Certificate.Defined() && this.Variant != VariantX509Certificate {
		errs = append(errs, errVariantFn("variant %q does not select x509-certificate, which is present", this.Variant))
	}

	if present != 1 {
		errs = append(errs, errVariantFn("exactly one variant must be present, found %d", present))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this DigitalCredentialDto) MarshalJSON() ([]byte, error) {
	type alias DigitalCredentialDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO. The
// receiver is unchanged on error or JSON null.
func (this *DigitalCredentialDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias DigitalCredentialDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := DigitalCredentialDto(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// ToModel resolves the present variant through the Resolvers map and returns the
// DigitalCredential. The registry decides which field to read, so nothing here
// switches over variant names.
func (this DigitalCredentialDto) ToModel(resolvers Resolvers) (DigitalCredential, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	variant, ok := variantByName(this.Variant)

	if !ok {
		return nil, errVariantFn("%q is not one of %s", this.Variant, variantNames())
	}

	key, ok := variant.Key(this)

	if !ok {
		return nil, errVariantFn("%s: reference is absent", variant.Name)
	}

	return variant.Resolve(resolvers, key)
}
