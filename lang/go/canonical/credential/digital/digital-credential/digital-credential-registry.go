package digital_credential

// Source of truth: canonical-entities/docs/credential/digital/digital-credential.md
//
// The registry is the one place that maps a variant name to its type, in both
// directions: Decode reads a payload, and Parse walks the same list to see which
// variant key is present. There is deliberately no second wire struct and no
// name switch — adding a variant is one entry here plus its wrapper, and a
// variant whose registry entry was forgotten is reported as an unknown key, not
// as a miscounted payload.

import (
	"encoding/json"

	access_token "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/access-token"
	application_programming_interface_key "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/application-programming-interface-key"
	bearer_token "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/bearer-token"
	faceprint_credential "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/faceprint-credential"
	fingerprint_credential "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/fingerprint-credential"
	identity_provider_credential "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/identity-provider-credential"
	passkey "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/passkey"
	personal_identification_number "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/personal-identification-number"
	pretty_good_privacy_key_pair "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-pair"
	refresh_token "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/refresh-token"
	secure_shell_key_pair "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-pair"
	username_password "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/username-password"
	x509_certificate "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/x509-certificate"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

// Variant is one entry of the registry: the spec's variant name and the decode
// that turns its payload into a DigitalCredential.
type Variant struct {
	// Name is the variant name, the spec's `one of:` value and the JSON key its
	// payload is written under.
	Name string
	// Decode reads the variant's payload.
	Decode func(payload json.RawMessage) (DigitalCredential, error)
	// Key returns the variant's reference from a DTO. Each entry reads its own
	// field, so no code outside the registry switches over variant names.
	Key func(value DigitalCredentialDto) (id.ID, bool)
	// Resolve reads the variant's reference through the Resolvers map.
	Resolve func(resolvers Resolvers, key id.ID) (DigitalCredential, error)
}

// Variants is the registry, in the spec's declared order.
var Variants = []Variant{
	{
		Name: VariantAccessToken,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value access_token.AccessToken

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("access-token: %w", err)
			}

			return AccessTokenVariant{AccessToken: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.AccessToken.Defined() {
				return id.Zero(), false
			}

			return value.AccessToken.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantAccessToken, key)

			if err != nil {
				return nil, errVariantFn("access-token: %w", err)
			}

			value, ok := raw.(access_token.AccessToken)

			if !ok {
				return nil, errVariantFn("access-token: resolver returned %T", raw)
			}

			return AccessTokenVariant{AccessToken: value}, nil
		},
	},
	{
		Name: VariantApplicationProgrammingInterfaceKey,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value application_programming_interface_key.ApplicationProgrammingInterfaceKey

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("application-programming-interface-key: %w", err)
			}

			return ApplicationProgrammingInterfaceKeyVariant{ApplicationProgrammingInterfaceKey: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.ApplicationProgrammingInterfaceKey.Defined() {
				return id.Zero(), false
			}

			return value.ApplicationProgrammingInterfaceKey.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantApplicationProgrammingInterfaceKey, key)

			if err != nil {
				return nil, errVariantFn("application-programming-interface-key: %w", err)
			}

			value, ok := raw.(application_programming_interface_key.ApplicationProgrammingInterfaceKey)

			if !ok {
				return nil, errVariantFn("application-programming-interface-key: resolver returned %T", raw)
			}

			return ApplicationProgrammingInterfaceKeyVariant{ApplicationProgrammingInterfaceKey: value}, nil
		},
	},
	{
		Name: VariantBearerToken,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value bearer_token.BearerToken

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("bearer-token: %w", err)
			}

			return BearerTokenVariant{BearerToken: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.BearerToken.Defined() {
				return id.Zero(), false
			}

			return value.BearerToken.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantBearerToken, key)

			if err != nil {
				return nil, errVariantFn("bearer-token: %w", err)
			}

			value, ok := raw.(bearer_token.BearerToken)

			if !ok {
				return nil, errVariantFn("bearer-token: resolver returned %T", raw)
			}

			return BearerTokenVariant{BearerToken: value}, nil
		},
	},
	{
		Name: VariantFaceprintCredential,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value faceprint_credential.FaceprintCredential

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("faceprint-credential: %w", err)
			}

			return FaceprintCredentialVariant{FaceprintCredential: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.FaceprintCredential.Defined() {
				return id.Zero(), false
			}

			return value.FaceprintCredential.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantFaceprintCredential, key)

			if err != nil {
				return nil, errVariantFn("faceprint-credential: %w", err)
			}

			value, ok := raw.(faceprint_credential.FaceprintCredential)

			if !ok {
				return nil, errVariantFn("faceprint-credential: resolver returned %T", raw)
			}

			return FaceprintCredentialVariant{FaceprintCredential: value}, nil
		},
	},
	{
		Name: VariantFingerprintCredential,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value fingerprint_credential.FingerprintCredential

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("fingerprint-credential: %w", err)
			}

			return FingerprintCredentialVariant{FingerprintCredential: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.FingerprintCredential.Defined() {
				return id.Zero(), false
			}

			return value.FingerprintCredential.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantFingerprintCredential, key)

			if err != nil {
				return nil, errVariantFn("fingerprint-credential: %w", err)
			}

			value, ok := raw.(fingerprint_credential.FingerprintCredential)

			if !ok {
				return nil, errVariantFn("fingerprint-credential: resolver returned %T", raw)
			}

			return FingerprintCredentialVariant{FingerprintCredential: value}, nil
		},
	},
	{
		Name: VariantIdentityProviderCredential,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value identity_provider_credential.IdentityProviderCredential

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("identity-provider-credential: %w", err)
			}

			return IdentityProviderCredentialVariant{IdentityProviderCredential: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.IdentityProviderCredential.Defined() {
				return id.Zero(), false
			}

			return value.IdentityProviderCredential.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantIdentityProviderCredential, key)

			if err != nil {
				return nil, errVariantFn("identity-provider-credential: %w", err)
			}

			value, ok := raw.(identity_provider_credential.IdentityProviderCredential)

			if !ok {
				return nil, errVariantFn("identity-provider-credential: resolver returned %T", raw)
			}

			return IdentityProviderCredentialVariant{IdentityProviderCredential: value}, nil
		},
	},
	{
		Name: VariantPasskey,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value passkey.Passkey

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("passkey: %w", err)
			}

			return PasskeyVariant{Passkey: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.Passkey.Defined() {
				return id.Zero(), false
			}

			return value.Passkey.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantPasskey, key)

			if err != nil {
				return nil, errVariantFn("passkey: %w", err)
			}

			value, ok := raw.(passkey.Passkey)

			if !ok {
				return nil, errVariantFn("passkey: resolver returned %T", raw)
			}

			return PasskeyVariant{Passkey: value}, nil
		},
	},
	{
		Name: VariantPersonalIdentificationNumber,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value personal_identification_number.PersonalIdentificationNumber

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("personal-identification-number: %w", err)
			}

			return PersonalIdentificationNumberVariant{PersonalIdentificationNumber: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.PersonalIdentificationNumber.Defined() {
				return id.Zero(), false
			}

			return value.PersonalIdentificationNumber.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantPersonalIdentificationNumber, key)

			if err != nil {
				return nil, errVariantFn("personal-identification-number: %w", err)
			}

			value, ok := raw.(personal_identification_number.PersonalIdentificationNumber)

			if !ok {
				return nil, errVariantFn("personal-identification-number: resolver returned %T", raw)
			}

			return PersonalIdentificationNumberVariant{PersonalIdentificationNumber: value}, nil
		},
	},
	{
		Name: VariantPrettyGoodPrivacyKeyPair,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("pretty-good-privacy-key-pair: %w", err)
			}

			return PrettyGoodPrivacyKeyPairVariant{PrettyGoodPrivacyKeyPair: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.PrettyGoodPrivacyKeyPair.Defined() {
				return id.Zero(), false
			}

			return value.PrettyGoodPrivacyKeyPair.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantPrettyGoodPrivacyKeyPair, key)

			if err != nil {
				return nil, errVariantFn("pretty-good-privacy-key-pair: %w", err)
			}

			value, ok := raw.(pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair)

			if !ok {
				return nil, errVariantFn("pretty-good-privacy-key-pair: resolver returned %T", raw)
			}

			return PrettyGoodPrivacyKeyPairVariant{PrettyGoodPrivacyKeyPair: value}, nil
		},
	},
	{
		Name: VariantRefreshToken,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value refresh_token.RefreshToken

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("refresh-token: %w", err)
			}

			return RefreshTokenVariant{RefreshToken: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.RefreshToken.Defined() {
				return id.Zero(), false
			}

			return value.RefreshToken.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantRefreshToken, key)

			if err != nil {
				return nil, errVariantFn("refresh-token: %w", err)
			}

			value, ok := raw.(refresh_token.RefreshToken)

			if !ok {
				return nil, errVariantFn("refresh-token: resolver returned %T", raw)
			}

			return RefreshTokenVariant{RefreshToken: value}, nil
		},
	},
	{
		Name: VariantSecureShellKeyPair,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value secure_shell_key_pair.SecureShellKeyPair

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("secure-shell-key-pair: %w", err)
			}

			return SecureShellKeyPairVariant{SecureShellKeyPair: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.SecureShellKeyPair.Defined() {
				return id.Zero(), false
			}

			return value.SecureShellKeyPair.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantSecureShellKeyPair, key)

			if err != nil {
				return nil, errVariantFn("secure-shell-key-pair: %w", err)
			}

			value, ok := raw.(secure_shell_key_pair.SecureShellKeyPair)

			if !ok {
				return nil, errVariantFn("secure-shell-key-pair: resolver returned %T", raw)
			}

			return SecureShellKeyPairVariant{SecureShellKeyPair: value}, nil
		},
	},
	{
		Name: VariantUsernamePassword,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value username_password.UsernamePassword

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("username-password: %w", err)
			}

			return UsernamePasswordVariant{UsernamePassword: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.UsernamePassword.Defined() {
				return id.Zero(), false
			}

			return value.UsernamePassword.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantUsernamePassword, key)

			if err != nil {
				return nil, errVariantFn("username-password: %w", err)
			}

			value, ok := raw.(username_password.UsernamePassword)

			if !ok {
				return nil, errVariantFn("username-password: resolver returned %T", raw)
			}

			return UsernamePasswordVariant{UsernamePassword: value}, nil
		},
	},
	{
		Name: VariantX509Certificate,
		Decode: func(payload json.RawMessage) (DigitalCredential, error) {
			var value x509_certificate.X509Certificate

			if err := json.Unmarshal(payload, &value); err != nil {
				return nil, errVariantFn("x509-certificate: %w", err)
			}

			return X509CertificateVariant{X509Certificate: value}, nil
		},
		Key: func(value DigitalCredentialDto) (id.ID, bool) {
			if !value.X509Certificate.Defined() {
				return id.Zero(), false
			}

			return value.X509Certificate.Get(), true
		},
		Resolve: func(resolvers Resolvers, key id.ID) (DigitalCredential, error) {
			raw, err := resolvers.resolve(VariantX509Certificate, key)

			if err != nil {
				return nil, errVariantFn("x509-certificate: %w", err)
			}

			value, ok := raw.(x509_certificate.X509Certificate)

			if !ok {
				return nil, errVariantFn("x509-certificate: resolver returned %T", raw)
			}

			return X509CertificateVariant{X509Certificate: value}, nil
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
func Parse(data []byte) (DigitalCredential, error) {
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
func ParseVariant(name string, payload []byte) (DigitalCredential, error) {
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
