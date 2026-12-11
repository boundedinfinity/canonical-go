// Package physicalid implements the Physical ID canonical-union.
//
// Source of truth: canonical-entities/docs/credential/physical/physical-id.md
package physicalid

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/driver-license"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/passport"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// Variant names, as written in the spec's `one of:` list. Each is the bare file
// stem of the type it selects.
const (
	VariantDriverLicense = "driver-license"
	VariantPassport      = "passport"
)

var (
	variantValidation = validation.String[string]("variant").
				OneOf(VariantDriverLicense, VariantPassport)

	// ErrInvalid is wrapped by every PhysicalID validation error.
	ErrInvalid = errorer.New("invalid physical id")
	ErrVariant = errorer.New("variant")

	errVariantFn = errorer.Func(ErrInvalid, ErrVariant)
)

// PhysicalID is a physical identification document that is exactly one of
// several kinds, such as a driver's license or a passport.
//
// It has no identity of its own: two PhysicalIDs are equal when the same
// variant holds the same value. Build one through NewDriverLicense or
// NewPassport, which set Variant and the variant's value together.
type PhysicalID struct {
	Variant       string                                       `json:"variant"`
	DriverLicense optioner.Option[driverlicense.DriverLicense] `json:"driver-license,omitzero"`
	Passport      optioner.Option[passport.Passport]           `json:"passport,omitzero"`
}

// Validate checks that Variant names one of the declared variants and that
// exactly one variant is present, the one Variant names. It returns all
// failures joined together, each wrapping ErrInvalid and ErrVariant.
//
// This is the decode-time guard: the constructors make a mismatched PhysicalID
// unrepresentable through the typed API, but JSON is a second entrance, so the
// rule also runs on every decode.
func (this PhysicalID) Validate() error {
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

// MarshalJSON implements json.Marshaler. The form is flat:
// {"variant":"passport","passport":{…}}, with absent variant keys omitted.
func (this PhysicalID) MarshalJSON() ([]byte, error) {
	type alias PhysicalID
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PhysicalID, so a discriminator that disagrees with the populated variant is
// rejected. The receiver is unchanged on error or JSON null.
func (this *PhysicalID) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PhysicalID
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := PhysicalID(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// NewDriverLicense returns a validated PhysicalID holding the driver's license,
// with Variant set to driver-license.
func NewDriverLicense(value driverlicense.DriverLicense) (PhysicalID, error) {
	return create(PhysicalID{
		Variant:       VariantDriverLicense,
		DriverLicense: optioner.Some(value),
	})
}

// MustNewDriverLicense is like NewDriverLicense but panics on error.
func MustNewDriverLicense(value driverlicense.DriverLicense) PhysicalID {
	result, err := NewDriverLicense(value)

	if err != nil {
		panic(err)
	}

	return result
}

// NewPassport returns a validated PhysicalID holding the passport, with Variant
// set to passport.
func NewPassport(value passport.Passport) (PhysicalID, error) {
	return create(PhysicalID{
		Variant:  VariantPassport,
		Passport: optioner.Some(value),
	})
}

// MustNewPassport is like NewPassport but panics on error.
func MustNewPassport(value passport.Passport) PhysicalID {
	result, err := NewPassport(value)

	if err != nil {
		panic(err)
	}

	return result
}

// create validates the union and returns it.
func create(value PhysicalID) (PhysicalID, error) {
	if err := value.Validate(); err != nil {
		return PhysicalID{}, err
	}

	return value, nil
}
