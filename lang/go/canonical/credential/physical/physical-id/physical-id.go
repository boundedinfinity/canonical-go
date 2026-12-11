// Package physicalid implements the Physical ID canonical-union.
//
// Source of truth: canonical-entities/docs/credential/physical/physical-id.md
//
// The union is a sealed interface: the concrete type is the discriminant, so a
// discriminator that disagrees with its payload cannot be built or decoded.
// JSON keeps the flat wire form {"variant":"passport","passport":{…}}; use
// Parse to decode it, since an interface value cannot unmarshal itself.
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
// stem of the type it selects and the JSON key that variant is written under.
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
// several kinds. It has no identity of its own: two Physical IDs are equal when
// the same variant holds the same value.
//
// The interface is sealed by the unexported physicalID method, so the only
// implementations are the ones this package declares — DriverLicenseVariant and
// PassportVariant. Because the concrete type *is* the variant, a Physical ID
// whose Variant and payload disagree cannot be represented.
type PhysicalID interface {
	// Variant returns the variant name, one of the spec's `one of:` values.
	Variant() string
	// ToDto returns the data transfer object for this variant.
	ToDto() PhysicalIDDto
	// Validate checks the held value.
	Validate() error
	// MarshalJSON writes the flat wire form for this variant.
	MarshalJSON() ([]byte, error)

	physicalID()
}

// DriverLicenseVariant is a Physical ID holding a driver's license.
type DriverLicenseVariant struct {
	License driverlicense.DriverLicense
}

var _ PhysicalID = DriverLicenseVariant{}

// Variant returns driver-license.
func (this DriverLicenseVariant) Variant() string {
	return VariantDriverLicense
}

// Validate checks the held driver's license.
func (this DriverLicenseVariant) Validate() error {
	if err := this.License.Validate(); err != nil {
		return errVariantFn("%s: %w", VariantDriverLicense, err)
	}

	return nil
}

// MarshalJSON writes {"variant":"driver-license","driver-license":{…}}.
func (this DriverLicenseVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant       string                      `json:"variant"`
		DriverLicense driverlicense.DriverLicense `json:"driver-license"`
	}

	return json.Marshal(wire{Variant: VariantDriverLicense, DriverLicense: this.License})
}

// ToDto returns the DTO holding the license's ID.
func (this DriverLicenseVariant) ToDto() PhysicalIDDto {
	return PhysicalIDDto{
		Variant:       VariantDriverLicense,
		DriverLicense: optioner.Some(this.License.Id),
	}
}

func (this DriverLicenseVariant) physicalID() {}

// PassportVariant is a Physical ID holding a passport.
type PassportVariant struct {
	Passport passport.Passport
}

var _ PhysicalID = PassportVariant{}

// Variant returns passport.
func (this PassportVariant) Variant() string {
	return VariantPassport
}

// Validate checks the held passport.
func (this PassportVariant) Validate() error {
	if err := this.Passport.Validate(); err != nil {
		return errVariantFn("%s: %w", VariantPassport, err)
	}

	return nil
}

// MarshalJSON writes {"variant":"passport","passport":{…}}.
func (this PassportVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant  string            `json:"variant"`
		Passport passport.Passport `json:"passport"`
	}

	return json.Marshal(wire{Variant: VariantPassport, Passport: this.Passport})
}

// ToDto returns the DTO holding the passport's ID.
func (this PassportVariant) ToDto() PhysicalIDDto {
	return PhysicalIDDto{
		Variant:  VariantPassport,
		Passport: optioner.Some(this.Passport.Id),
	}
}

func (this PassportVariant) physicalID() {}

// NewDriverLicense returns a validated Physical ID holding the driver's license.
func NewDriverLicense(value driverlicense.DriverLicense) (PhysicalID, error) {
	return create(DriverLicenseVariant{License: value})
}

// MustNewDriverLicense is like NewDriverLicense but panics on error.
func MustNewDriverLicense(value driverlicense.DriverLicense) PhysicalID {
	result, err := NewDriverLicense(value)

	if err != nil {
		panic(err)
	}

	return result
}

// NewPassport returns a validated Physical ID holding the passport.
func NewPassport(value passport.Passport) (PhysicalID, error) {
	return create(PassportVariant{Passport: value})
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
		return nil, err
	}

	return value, nil
}
