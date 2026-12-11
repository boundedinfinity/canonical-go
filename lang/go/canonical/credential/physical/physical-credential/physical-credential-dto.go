package physical_credential

// Source of truth: canonical-entities/docs/credential/physical/physical-credential.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// PhysicalCredentialDto is the data transfer object for PhysicalCredential. It is the wire
// shape, not the model: the model is a sealed interface whose concrete type is
// the discriminator, while the DTO carries the discriminator and each variant's
// reference ID.
type PhysicalCredentialDto struct {
	Variant       string                 `json:"variant"`
	DriverLicense optioner.Option[id.ID] `json:"driver-license,omitzero"`
	Passport      optioner.Option[id.ID] `json:"passport,omitzero"`
}

// Validate applies the PhysicalCredential rules to the wire shape: Variant names a
// declared variant, exactly one variant is present, and it is the named one.
func (this PhysicalCredentialDto) Validate() error {
	var errs []error

	if err := variantValidation.Validate(this.Variant); err != nil {
		errs = append(errs, errVariantFn("%w", err))
	}

	present := 0

	if this.DriverLicense.Defined() {
		present++

		if err := this.DriverLicense.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("%s: %w", VariantDriverLicense, err))
		}
	}

	if this.Passport.Defined() {
		present++

		if err := this.Passport.Get().Validate(); err != nil {
			errs = append(errs, errVariantFn("%s: %w", VariantPassport, err))
		}
	}

	if present != 1 {
		errs = append(errs, errVariantFn("exactly one variant must be present, found %d", present))
		return errorer.Join(errs...)
	}

	if this.DriverLicense.Defined() && this.Variant != VariantDriverLicense {
		errs = append(errs, errVariantFn("variant %q does not select %s, which is present", this.Variant, VariantDriverLicense))
	}

	if this.Passport.Defined() && this.Variant != VariantPassport {
		errs = append(errs, errVariantFn("variant %q does not select %s, which is present", this.Variant, VariantPassport))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this PhysicalCredentialDto) MarshalJSON() ([]byte, error) {
	type alias PhysicalCredentialDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PhysicalCredentialDto. The receiver is unchanged on error or JSON null.
func (this *PhysicalCredentialDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PhysicalCredentialDto

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := PhysicalCredentialDto(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// ToModel resolves the present variant through the Resolvers map and returns
// the PhysicalCredential. The registry decides which field to read, so nothing
// here switches over variant names.
func (this PhysicalCredentialDto) ToModel(resolvers Resolvers) (PhysicalCredential, error) {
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
