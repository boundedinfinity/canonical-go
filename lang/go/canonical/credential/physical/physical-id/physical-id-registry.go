package physicalid

// Source of truth: canonical-entities/docs/credential/physical/physical-id.md
//
// The registry is the one place that maps a variant name to its type. Decode
// goes through it, so the discriminator is the concrete type and a mismatch
// cannot be represented on the way in either.

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/driver-license"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/passport"
	"github.com/boundedinfinity/go-commoner/errorer"
)

// Variant is one entry of the registry: the spec's variant name and the decode
// that turns its payload into a PhysicalID.
type Variant struct {
	// Name is the variant name, the spec's `one of:` value and the JSON key.
	Name string
	// Decode reads the variant's payload.
	Decode func(payload json.RawMessage) (PhysicalID, error)
}

// Variants is the registry, in the spec's declared order.
var Variants = []Variant{
	{
		Name: VariantDriverLicense,
		Decode: func(payload json.RawMessage) (PhysicalID, error) {
			var value driverlicense.DriverLicense

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("%s: %w", VariantDriverLicense, err)
			}

			return DriverLicenseVariant{License: value}, nil
		},
	},
	{
		Name: VariantPassport,
		Decode: func(payload json.RawMessage) (PhysicalID, error) {
			var value passport.Passport

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("%s: %w", VariantPassport, err)
			}

			return PassportVariant{Passport: value}, nil
		},
	},
}

// variantWire is one variant's key in the flat wire form.
type variantWire struct {
	Variant       *string         `json:"variant"`
	DriverLicense json.RawMessage `json:"driver-license"`
	Passport      json.RawMessage `json:"passport"`
}

// payload returns the raw JSON of the named variant, or nil when its key is
// absent.
func (this variantWire) payload(name string) json.RawMessage {
	var payload json.RawMessage

	switch name {
	case VariantDriverLicense:
		payload = this.DriverLicense
	case VariantPassport:
		payload = this.Passport
	}

	// An absent key and an explicit null are the same thing: no value.
	if len(payload) == 0 || string(payload) == "null" {
		return nil
	}

	return payload
}

// Parse reads the flat wire form and returns the union. It reports every failure
// joined together: a missing or unknown discriminator, a variant key that is
// absent when its discriminator is named, and more than one variant present.
//
// Decoding is a second entrance, so this is where the exactly-one rule is
// enforced; the constructors already make a mismatch unrepresentable.
func Parse(data []byte) (PhysicalID, error) {
	if string(data) == "null" {
		return nil, errVariantFn("must not be null")
	}

	var wire variantWire

	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, errVariantFn("%w", err)
	}

	var errs []error

	if wire.Variant == nil {
		errs = append(errs, errVariantFn("variant is required"))
	} else if err := variantValidation.Validate(*wire.Variant); err != nil {
		errs = append(errs, errVariantFn("%w", err))
	}

	present := 0

	for _, variant := range Variants {
		if len(wire.payload(variant.Name)) > 0 {
			present++
		}
	}

	if present != 1 {
		errs = append(errs, errVariantFn("exactly one variant must be present, found %d", present))
	}

	if err := errorer.Join(errs...); err != nil {
		return nil, err
	}

	for _, variant := range Variants {
		payload := wire.payload(variant.Name)

		if len(payload) == 0 {
			continue
		}

		if *wire.Variant != variant.Name {
			return nil, errVariantFn("variant %q does not select %s, which is present", *wire.Variant, variant.Name)
		}

		value, err := variant.Decode(payload)

		if err != nil {
			return nil, err
		}

		return create(value)
	}

	return nil, fmt.Errorf("%w: no variant", ErrInvalid)
}

// ParseVariant reads one variant's payload directly, for callers that already
// know the variant and hold only its object.
func ParseVariant(name string, payload []byte) (PhysicalID, error) {
	for _, variant := range Variants {
		if variant.Name != name {
			continue
		}

		value, err := variant.Decode(payload)

		if err != nil {
			return nil, err
		}

		return create(value)
	}

	return nil, errVariantFn("%q is not one of %s, %s", name, VariantDriverLicense, VariantPassport)
}
