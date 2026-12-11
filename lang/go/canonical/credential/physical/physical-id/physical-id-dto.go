package physicalid

// Source of truth: canonical-entities/docs/credential/physical/physical-id.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/driver-license"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/passport"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// PhysicalIDDto is the data transfer object for PhysicalID. Driver License and
// Passport hold the IDs of the entity records instead of the records.
type PhysicalIDDto struct {
	Variant       string                 `json:"variant"`
	DriverLicense optioner.Option[id.ID] `json:"driver-license,omitzero"`
	Passport      optioner.Option[id.ID] `json:"passport,omitzero"`
}

// Validate applies the PhysicalID rules, with each variant checked as an ID.
func (this PhysicalIDDto) Validate() error {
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
		errs = append(errs, errVariantFn("variant %q does not select %s, which is present",
			this.Variant, VariantDriverLicense))
	}

	if this.Passport.Defined() && this.Variant != VariantPassport {
		errs = append(errs, errVariantFn("variant %q does not select %s, which is present",
			this.Variant, VariantPassport))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this PhysicalIDDto) MarshalJSON() ([]byte, error) {
	type alias PhysicalIDDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PhysicalIDDto. The receiver is unchanged on error or JSON null.
func (this *PhysicalIDDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PhysicalIDDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := PhysicalIDDto(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// ToDto converts the PhysicalID to its DTO, replacing the populated variant
// with its ID.
func (this PhysicalID) ToDto() PhysicalIDDto {
	return PhysicalIDDto{
		Variant:       this.Variant,
		DriverLicense: optioner.Map(this.DriverLicense, func(v driverlicense.DriverLicense) id.ID { return v.Id }),
		Passport:      optioner.Map(this.Passport, func(v passport.Passport) id.ID { return v.Id }),
	}
}

// ToModel resolves Driver License and Passport in field order and returns the
// validated PhysicalID.
func (this PhysicalIDDto) ToModel(driverLicenses resolve.Resolver[id.ID, driverlicense.DriverLicense], passports resolve.Resolver[id.ID, passport.Passport]) (PhysicalID, error) {
	var errs []error

	driverLicense, err := resolve.Option(driverLicenses, this.DriverLicense)

	if err != nil {
		errs = append(errs, errVariantFn("%s: %w", VariantDriverLicense, err))
	}

	passportValue, err := resolve.Option(passports, this.Passport)

	if err != nil {
		errs = append(errs, errVariantFn("%s: %w", VariantPassport, err))
	}

	if err := errorer.Join(errs...); err != nil {
		return PhysicalID{}, err
	}

	value := PhysicalID{
		Variant:       this.Variant,
		DriverLicense: driverLicense,
		Passport:      passportValue,
	}

	if err := value.Validate(); err != nil {
		return PhysicalID{}, err
	}

	return value, nil
}
