package physical_credential

// Source of truth: canonical-entities/docs/credential/physical/physical-credential.md
//
// The registry is the one place that maps a variant name to its type, in both
// directions: Decode reads a payload, and Parse walks the same list to see which
// variant key is present. There is deliberately no second wire struct and no
// name switch — adding a variant is one entry here plus its wrapper, and a
// variant whose registry entry was forgotten is reported as an unknown key, not
// as a miscounted payload.

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/driver-license"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/passport"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

// Variant is one entry of the registry: the spec's variant name and the decode
// that turns its payload into a PhysicalCredential.
type Variant struct {
	// Name is the variant name, the spec's `one of:` value and the JSON key its
	// payload is written under.
	Name string
	// Decode reads the variant's payload.
	Decode func(payload json.RawMessage) (PhysicalCredential, error)
	// Key returns the variant's reference from a DTO. Each entry reads its own
	// field, so no code outside the registry switches over variant names.
	Key func(value PhysicalCredentialDto) (id.ID, bool)
	// Resolve reads the variant's reference through the Resolvers map.
	Resolve func(resolvers Resolvers, key id.ID) (PhysicalCredential, error)
}

// Variants is the registry, in the spec's declared order.
var Variants = []Variant{
	{
		Name: VariantDriverLicense,
		Decode: func(payload json.RawMessage) (PhysicalCredential, error) {
			var value driver_license.DriverLicense

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("%s: %w", VariantDriverLicense, err)
			}

			return DriverLicenseVariant{License: value}, nil
		},
		Key: func(value PhysicalCredentialDto) (id.ID, bool) {
			if !value.DriverLicense.Defined() {
				return id.Zero(), false
			}

			return value.DriverLicense.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (PhysicalCredential, error) {
			raw, err := resolvers.resolve(VariantDriverLicense, key)

			if err != nil {
				return nil, errVariantFn("%s: %w", VariantDriverLicense, err)
			}

			value, ok := raw.(driver_license.DriverLicense)

			if !ok {
				return nil, errVariantFn("%s: resolver returned %T", VariantDriverLicense, raw)
			}

			return DriverLicenseVariant{License: value}, nil
		},
	},
	{
		Name: VariantPassport,
		Decode: func(payload json.RawMessage) (PhysicalCredential, error) {
			var value passport.Passport

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("%s: %w", VariantPassport, err)
			}

			return PassportVariant{Passport: value}, nil
		},
		Key: func(value PhysicalCredentialDto) (id.ID, bool) {
			if !value.Passport.Defined() {
				return id.Zero(), false
			}

			return value.Passport.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (PhysicalCredential, error) {
			raw, err := resolvers.resolve(VariantPassport, key)

			if err != nil {
				return nil, errVariantFn("%s: %w", VariantPassport, err)
			}

			value, ok := raw.(passport.Passport)

			if !ok {
				return nil, errVariantFn("%s: resolver returned %T", VariantPassport, raw)
			}

			return PassportVariant{Passport: value}, nil
		},
	},
}

// variantByName returns the registry entry for a name.
func variantByName(name string) (Variant, bool) {
	for _, variant := range Variants {
		if variant.Name == name {
			return variant, true
		}
	}

	return Variant{}, false
}

// payloadOf returns the raw JSON of the named field, treating an absent key and
// an explicit null the same way: no value.
func payloadOf(fields map[string]json.RawMessage, name string) json.RawMessage {
	payload, ok := fields[name]

	if !ok || string(payload) == "null" {
		return nil
	}

	return payload
}

// Parse reads the flat wire form and returns the union. It reports every failure
// joined together: a missing or unknown discriminator, a variant key that is
// absent when its discriminator is named, an unknown variant key, and more than
// one variant present.
//
// Decoding is a second entrance, so this is where the exactly-one rule is
// enforced; the constructors already make a mismatch unrepresentable.
func Parse(data []byte) (PhysicalCredential, error) {
	if string(data) == "null" {
		return nil, errVariantFn("must not be null")
	}

	var fields map[string]json.RawMessage

	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, errVariantFn("%w", err)
	}

	var errs []error

	discriminator := ""

	if raw := payloadOf(fields, "variant"); raw == nil {
		errs = append(errs, errVariantFn("variant is required"))
	} else if err := json.Unmarshal(raw, &discriminator); err != nil {
		errs = append(errs, errVariantFn("variant: %w", err))
	} else if err := variantValidation.Validate(discriminator); err != nil {
		errs = append(errs, errVariantFn("%w", err))
	}

	present := []string{}

	for name := range fields {
		if name == "variant" || payloadOf(fields, name) == nil {
			continue
		}

		// A payload under an undeclared key is counted as present — it is a
		// value the caller supplied — and also reported as unknown, so the
		// count never claims a payload is missing when one is there.
		if _, ok := variantByName(name); !ok {
			errs = append(errs, errVariantFn("%q is not one of %s", name, variantNames()))
		}

		present = append(present, name)
	}

	if len(present) != 1 {
		errs = append(errs, errVariantFn("exactly one variant must be present, found %d", len(present)))
	}

	if err := errorer.Join(errs...); err != nil {
		return nil, err
	}

	if discriminator != present[0] {
		return nil, errVariantFn("variant %q does not select %s, which is present", discriminator, present[0])
	}

	variant, _ := variantByName(present[0])

	value, err := variant.Decode(payloadOf(fields, present[0]))

	if err != nil {
		return nil, err
	}

	return create(value)
}

// variantNames lists the declared variants for error messages.
func variantNames() string {
	names := ""

	for i, variant := range Variants {
		if i > 0 {
			names += ", "
		}

		names += variant.Name
	}

	return names
}

// ParseVariant reads one variant's payload directly, for callers that already
// know the variant and hold only its object.
func ParseVariant(name string, payload []byte) (PhysicalCredential, error) {
	variant, ok := variantByName(name)

	if !ok {
		return nil, errVariantFn("%q is not one of %s", name, variantNames())
	}

	value, err := variant.Decode(payload)

	if err != nil {
		return nil, err
	}

	return create(value)
}
