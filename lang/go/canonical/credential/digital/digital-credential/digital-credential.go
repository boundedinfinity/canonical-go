// Package digital_credential implements the Digital Credential canonical-union.
//
// Source of truth: canonical-entities/docs/credential/digital/digital-credential.md
//
// The union is a sealed interface: the concrete type is the discriminant, so a
// discriminator that disagrees with its payload cannot be built or decoded.
// JSON keeps the flat wire form {"variant":"passkey","passkey":{...}}; use Parse
// to decode it, since an interface value cannot unmarshal itself.
package digital_credential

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
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// Variant names, as written in the spec's `one of:` list. Each is the bare file
// stem of the type it selects and the JSON key that variant is written under.
const (
	VariantAccessToken                        = "access-token"
	VariantApplicationProgrammingInterfaceKey = "application-programming-interface-key"
	VariantBearerToken                        = "bearer-token"
	VariantFaceprintCredential                = "faceprint-credential"
	VariantFingerprintCredential              = "fingerprint-credential"
	VariantIdentityProviderCredential         = "identity-provider-credential"
	VariantPasskey                            = "passkey"
	VariantPersonalIdentificationNumber       = "personal-identification-number"
	VariantPrettyGoodPrivacyKeyPair           = "pretty-good-privacy-key-pair"
	VariantRefreshToken                       = "refresh-token"
	VariantSecureShellKeyPair                 = "secure-shell-key-pair"
	VariantUsernamePassword                   = "username-password"
	VariantX509Certificate                    = "x509-certificate"
)

var (
	variantValidation = validation.String[string]("variant").OneOf(
		VariantAccessToken, VariantApplicationProgrammingInterfaceKey,
		VariantBearerToken, VariantFaceprintCredential,
		VariantFingerprintCredential, VariantIdentityProviderCredential,
		VariantPasskey, VariantPersonalIdentificationNumber,
		VariantPrettyGoodPrivacyKeyPair, VariantRefreshToken,
		VariantSecureShellKeyPair, VariantUsernamePassword,
		VariantX509Certificate,
	)

	// ErrInvalid is wrapped by every DigitalCredential validation error.
	ErrInvalid = errorer.New("invalid digital credential")
	ErrVariant = errorer.New("variant")

	errVariantFn = errorer.Func(ErrInvalid, ErrVariant)
)

// DigitalCredential is a credential that is exactly one of several kinds. It has
// no identity of its own: two Digital Credentials are equal when the same
// variant holds the same value.
//
// The interface is sealed by the unexported digitalCredential method, so the
// only implementations are the ones this package declares. Because the concrete
// type *is* the variant, a Digital Credential whose Variant and payload disagree
// cannot be represented.
type DigitalCredential interface {
	// Variant returns the variant name, one of the spec's `one of:` values.
	Variant() string
	// ToDto returns the data transfer object for this variant.
	ToDto() DigitalCredentialDto
	// Validate checks the held value.
	Validate() error
	// MarshalJSON writes the flat wire form for this variant.
	MarshalJSON() ([]byte, error)

	digitalCredential()
}

// AccessTokenVariant is a Digital Credential holding access-token.
type AccessTokenVariant struct {
	AccessToken access_token.AccessToken
}

var _ DigitalCredential = AccessTokenVariant{}

// Variant returns access-token.
func (this AccessTokenVariant) Variant() string {
	return VariantAccessToken
}

// Validate checks the held value.
func (this AccessTokenVariant) Validate() error {
	if err := this.AccessToken.Validate(); err != nil {
		return errVariantFn("access-token: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for access-token.
func (this AccessTokenVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                   `json:"variant"`
		Value   access_token.AccessToken `json:"access-token"`
	}

	return json.Marshal(wire{Variant: VariantAccessToken, Value: this.AccessToken})
}

// ToDto returns the DTO holding the access-token identifier.
func (this AccessTokenVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:     VariantAccessToken,
		AccessToken: optioner.Some(this.AccessToken.Id),
	}
}

func (this AccessTokenVariant) digitalCredential() {}

// NewAccessToken returns a validated Digital Credential holding the access-token.
func NewAccessToken(value access_token.AccessToken) (DigitalCredential, error) {
	return create(AccessTokenVariant{AccessToken: value})
}

// MustNewAccessToken is like NewAccessToken but panics on error.
func MustNewAccessToken(value access_token.AccessToken) DigitalCredential {
	result, err := NewAccessToken(value)

	if err != nil {
		panic(err)
	}

	return result
}

// ApplicationProgrammingInterfaceKeyVariant is a Digital Credential holding application-programming-interface-key.
type ApplicationProgrammingInterfaceKeyVariant struct {
	ApplicationProgrammingInterfaceKey application_programming_interface_key.ApplicationProgrammingInterfaceKey
}

var _ DigitalCredential = ApplicationProgrammingInterfaceKeyVariant{}

// Variant returns application-programming-interface-key.
func (this ApplicationProgrammingInterfaceKeyVariant) Variant() string {
	return VariantApplicationProgrammingInterfaceKey
}

// Validate checks the held value.
func (this ApplicationProgrammingInterfaceKeyVariant) Validate() error {
	if err := this.ApplicationProgrammingInterfaceKey.Validate(); err != nil {
		return errVariantFn("application-programming-interface-key: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for application-programming-interface-key.
func (this ApplicationProgrammingInterfaceKeyVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                                                                   `json:"variant"`
		Value   application_programming_interface_key.ApplicationProgrammingInterfaceKey `json:"application-programming-interface-key"`
	}

	return json.Marshal(wire{Variant: VariantApplicationProgrammingInterfaceKey, Value: this.ApplicationProgrammingInterfaceKey})
}

// ToDto returns the DTO holding the application-programming-interface-key identifier.
func (this ApplicationProgrammingInterfaceKeyVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:                            VariantApplicationProgrammingInterfaceKey,
		ApplicationProgrammingInterfaceKey: optioner.Some(this.ApplicationProgrammingInterfaceKey.Id),
	}
}

func (this ApplicationProgrammingInterfaceKeyVariant) digitalCredential() {}

// NewApplicationProgrammingInterfaceKey returns a validated Digital Credential holding the application-programming-interface-key.
func NewApplicationProgrammingInterfaceKey(value application_programming_interface_key.ApplicationProgrammingInterfaceKey) (DigitalCredential, error) {
	return create(ApplicationProgrammingInterfaceKeyVariant{ApplicationProgrammingInterfaceKey: value})
}

// MustNewApplicationProgrammingInterfaceKey is like NewApplicationProgrammingInterfaceKey but panics on error.
func MustNewApplicationProgrammingInterfaceKey(value application_programming_interface_key.ApplicationProgrammingInterfaceKey) DigitalCredential {
	result, err := NewApplicationProgrammingInterfaceKey(value)

	if err != nil {
		panic(err)
	}

	return result
}

// BearerTokenVariant is a Digital Credential holding bearer-token.
type BearerTokenVariant struct {
	BearerToken bearer_token.BearerToken
}

var _ DigitalCredential = BearerTokenVariant{}

// Variant returns bearer-token.
func (this BearerTokenVariant) Variant() string {
	return VariantBearerToken
}

// Validate checks the held value.
func (this BearerTokenVariant) Validate() error {
	if err := this.BearerToken.Validate(); err != nil {
		return errVariantFn("bearer-token: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for bearer-token.
func (this BearerTokenVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                   `json:"variant"`
		Value   bearer_token.BearerToken `json:"bearer-token"`
	}

	return json.Marshal(wire{Variant: VariantBearerToken, Value: this.BearerToken})
}

// ToDto returns the DTO holding the bearer-token identifier.
func (this BearerTokenVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:     VariantBearerToken,
		BearerToken: optioner.Some(this.BearerToken.Id),
	}
}

func (this BearerTokenVariant) digitalCredential() {}

// NewBearerToken returns a validated Digital Credential holding the bearer-token.
func NewBearerToken(value bearer_token.BearerToken) (DigitalCredential, error) {
	return create(BearerTokenVariant{BearerToken: value})
}

// MustNewBearerToken is like NewBearerToken but panics on error.
func MustNewBearerToken(value bearer_token.BearerToken) DigitalCredential {
	result, err := NewBearerToken(value)

	if err != nil {
		panic(err)
	}

	return result
}

// FaceprintCredentialVariant is a Digital Credential holding faceprint-credential.
type FaceprintCredentialVariant struct {
	FaceprintCredential faceprint_credential.FaceprintCredential
}

var _ DigitalCredential = FaceprintCredentialVariant{}

// Variant returns faceprint-credential.
func (this FaceprintCredentialVariant) Variant() string {
	return VariantFaceprintCredential
}

// Validate checks the held value.
func (this FaceprintCredentialVariant) Validate() error {
	if err := this.FaceprintCredential.Validate(); err != nil {
		return errVariantFn("faceprint-credential: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for faceprint-credential.
func (this FaceprintCredentialVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                                   `json:"variant"`
		Value   faceprint_credential.FaceprintCredential `json:"faceprint-credential"`
	}

	return json.Marshal(wire{Variant: VariantFaceprintCredential, Value: this.FaceprintCredential})
}

// ToDto returns the DTO holding the faceprint-credential identifier.
func (this FaceprintCredentialVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:             VariantFaceprintCredential,
		FaceprintCredential: optioner.Some(this.FaceprintCredential.Id),
	}
}

func (this FaceprintCredentialVariant) digitalCredential() {}

// NewFaceprintCredential returns a validated Digital Credential holding the faceprint-credential.
func NewFaceprintCredential(value faceprint_credential.FaceprintCredential) (DigitalCredential, error) {
	return create(FaceprintCredentialVariant{FaceprintCredential: value})
}

// MustNewFaceprintCredential is like NewFaceprintCredential but panics on error.
func MustNewFaceprintCredential(value faceprint_credential.FaceprintCredential) DigitalCredential {
	result, err := NewFaceprintCredential(value)

	if err != nil {
		panic(err)
	}

	return result
}

// FingerprintCredentialVariant is a Digital Credential holding fingerprint-credential.
type FingerprintCredentialVariant struct {
	FingerprintCredential fingerprint_credential.FingerprintCredential
}

var _ DigitalCredential = FingerprintCredentialVariant{}

// Variant returns fingerprint-credential.
func (this FingerprintCredentialVariant) Variant() string {
	return VariantFingerprintCredential
}

// Validate checks the held value.
func (this FingerprintCredentialVariant) Validate() error {
	if err := this.FingerprintCredential.Validate(); err != nil {
		return errVariantFn("fingerprint-credential: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for fingerprint-credential.
func (this FingerprintCredentialVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                                       `json:"variant"`
		Value   fingerprint_credential.FingerprintCredential `json:"fingerprint-credential"`
	}

	return json.Marshal(wire{Variant: VariantFingerprintCredential, Value: this.FingerprintCredential})
}

// ToDto returns the DTO holding the fingerprint-credential identifier.
func (this FingerprintCredentialVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:               VariantFingerprintCredential,
		FingerprintCredential: optioner.Some(this.FingerprintCredential.Id),
	}
}

func (this FingerprintCredentialVariant) digitalCredential() {}

// NewFingerprintCredential returns a validated Digital Credential holding the fingerprint-credential.
func NewFingerprintCredential(value fingerprint_credential.FingerprintCredential) (DigitalCredential, error) {
	return create(FingerprintCredentialVariant{FingerprintCredential: value})
}

// MustNewFingerprintCredential is like NewFingerprintCredential but panics on error.
func MustNewFingerprintCredential(value fingerprint_credential.FingerprintCredential) DigitalCredential {
	result, err := NewFingerprintCredential(value)

	if err != nil {
		panic(err)
	}

	return result
}

// IdentityProviderCredentialVariant is a Digital Credential holding identity-provider-credential.
type IdentityProviderCredentialVariant struct {
	IdentityProviderCredential identity_provider_credential.IdentityProviderCredential
}

var _ DigitalCredential = IdentityProviderCredentialVariant{}

// Variant returns identity-provider-credential.
func (this IdentityProviderCredentialVariant) Variant() string {
	return VariantIdentityProviderCredential
}

// Validate checks the held value.
func (this IdentityProviderCredentialVariant) Validate() error {
	if err := this.IdentityProviderCredential.Validate(); err != nil {
		return errVariantFn("identity-provider-credential: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for identity-provider-credential.
func (this IdentityProviderCredentialVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                                                  `json:"variant"`
		Value   identity_provider_credential.IdentityProviderCredential `json:"identity-provider-credential"`
	}

	return json.Marshal(wire{Variant: VariantIdentityProviderCredential, Value: this.IdentityProviderCredential})
}

// ToDto returns the DTO holding the identity-provider-credential identifier.
func (this IdentityProviderCredentialVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:                    VariantIdentityProviderCredential,
		IdentityProviderCredential: optioner.Some(this.IdentityProviderCredential.Id),
	}
}

func (this IdentityProviderCredentialVariant) digitalCredential() {}

// NewIdentityProviderCredential returns a validated Digital Credential holding the identity-provider-credential.
func NewIdentityProviderCredential(value identity_provider_credential.IdentityProviderCredential) (DigitalCredential, error) {
	return create(IdentityProviderCredentialVariant{IdentityProviderCredential: value})
}

// MustNewIdentityProviderCredential is like NewIdentityProviderCredential but panics on error.
func MustNewIdentityProviderCredential(value identity_provider_credential.IdentityProviderCredential) DigitalCredential {
	result, err := NewIdentityProviderCredential(value)

	if err != nil {
		panic(err)
	}

	return result
}

// PasskeyVariant is a Digital Credential holding passkey.
type PasskeyVariant struct {
	Passkey passkey.Passkey
}

var _ DigitalCredential = PasskeyVariant{}

// Variant returns passkey.
func (this PasskeyVariant) Variant() string {
	return VariantPasskey
}

// Validate checks the held value.
func (this PasskeyVariant) Validate() error {
	if err := this.Passkey.Validate(); err != nil {
		return errVariantFn("passkey: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for passkey.
func (this PasskeyVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string          `json:"variant"`
		Value   passkey.Passkey `json:"passkey"`
	}

	return json.Marshal(wire{Variant: VariantPasskey, Value: this.Passkey})
}

// ToDto returns the DTO holding the passkey identifier.
func (this PasskeyVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant: VariantPasskey,
		Passkey: optioner.Some(this.Passkey.Id),
	}
}

func (this PasskeyVariant) digitalCredential() {}

// NewPasskey returns a validated Digital Credential holding the passkey.
func NewPasskey(value passkey.Passkey) (DigitalCredential, error) {
	return create(PasskeyVariant{Passkey: value})
}

// MustNewPasskey is like NewPasskey but panics on error.
func MustNewPasskey(value passkey.Passkey) DigitalCredential {
	result, err := NewPasskey(value)

	if err != nil {
		panic(err)
	}

	return result
}

// PersonalIdentificationNumberVariant is a Digital Credential holding personal-identification-number.
type PersonalIdentificationNumberVariant struct {
	PersonalIdentificationNumber personal_identification_number.PersonalIdentificationNumber
}

var _ DigitalCredential = PersonalIdentificationNumberVariant{}

// Variant returns personal-identification-number.
func (this PersonalIdentificationNumberVariant) Variant() string {
	return VariantPersonalIdentificationNumber
}

// Validate checks the held value.
func (this PersonalIdentificationNumberVariant) Validate() error {
	if err := this.PersonalIdentificationNumber.Validate(); err != nil {
		return errVariantFn("personal-identification-number: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for personal-identification-number.
func (this PersonalIdentificationNumberVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                                                      `json:"variant"`
		Value   personal_identification_number.PersonalIdentificationNumber `json:"personal-identification-number"`
	}

	return json.Marshal(wire{Variant: VariantPersonalIdentificationNumber, Value: this.PersonalIdentificationNumber})
}

// ToDto returns the DTO holding the personal-identification-number identifier.
func (this PersonalIdentificationNumberVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:                      VariantPersonalIdentificationNumber,
		PersonalIdentificationNumber: optioner.Some(this.PersonalIdentificationNumber.Id),
	}
}

func (this PersonalIdentificationNumberVariant) digitalCredential() {}

// NewPersonalIdentificationNumber returns a validated Digital Credential holding the personal-identification-number.
func NewPersonalIdentificationNumber(value personal_identification_number.PersonalIdentificationNumber) (DigitalCredential, error) {
	return create(PersonalIdentificationNumberVariant{PersonalIdentificationNumber: value})
}

// MustNewPersonalIdentificationNumber is like NewPersonalIdentificationNumber but panics on error.
func MustNewPersonalIdentificationNumber(value personal_identification_number.PersonalIdentificationNumber) DigitalCredential {
	result, err := NewPersonalIdentificationNumber(value)

	if err != nil {
		panic(err)
	}

	return result
}

// PrettyGoodPrivacyKeyPairVariant is a Digital Credential holding pretty-good-privacy-key-pair.
type PrettyGoodPrivacyKeyPairVariant struct {
	PrettyGoodPrivacyKeyPair pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair
}

var _ DigitalCredential = PrettyGoodPrivacyKeyPairVariant{}

// Variant returns pretty-good-privacy-key-pair.
func (this PrettyGoodPrivacyKeyPairVariant) Variant() string {
	return VariantPrettyGoodPrivacyKeyPair
}

// Validate checks the held value.
func (this PrettyGoodPrivacyKeyPairVariant) Validate() error {
	if err := this.PrettyGoodPrivacyKeyPair.Validate(); err != nil {
		return errVariantFn("pretty-good-privacy-key-pair: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for pretty-good-privacy-key-pair.
func (this PrettyGoodPrivacyKeyPairVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                                                `json:"variant"`
		Value   pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair `json:"pretty-good-privacy-key-pair"`
	}

	return json.Marshal(wire{Variant: VariantPrettyGoodPrivacyKeyPair, Value: this.PrettyGoodPrivacyKeyPair})
}

// ToDto returns the DTO holding the pretty-good-privacy-key-pair identifier.
func (this PrettyGoodPrivacyKeyPairVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:                  VariantPrettyGoodPrivacyKeyPair,
		PrettyGoodPrivacyKeyPair: optioner.Some(this.PrettyGoodPrivacyKeyPair.Id),
	}
}

func (this PrettyGoodPrivacyKeyPairVariant) digitalCredential() {}

// NewPrettyGoodPrivacyKeyPair returns a validated Digital Credential holding the pretty-good-privacy-key-pair.
func NewPrettyGoodPrivacyKeyPair(value pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair) (DigitalCredential, error) {
	return create(PrettyGoodPrivacyKeyPairVariant{PrettyGoodPrivacyKeyPair: value})
}

// MustNewPrettyGoodPrivacyKeyPair is like NewPrettyGoodPrivacyKeyPair but panics on error.
func MustNewPrettyGoodPrivacyKeyPair(value pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair) DigitalCredential {
	result, err := NewPrettyGoodPrivacyKeyPair(value)

	if err != nil {
		panic(err)
	}

	return result
}

// RefreshTokenVariant is a Digital Credential holding refresh-token.
type RefreshTokenVariant struct {
	RefreshToken refresh_token.RefreshToken
}

var _ DigitalCredential = RefreshTokenVariant{}

// Variant returns refresh-token.
func (this RefreshTokenVariant) Variant() string {
	return VariantRefreshToken
}

// Validate checks the held value.
func (this RefreshTokenVariant) Validate() error {
	if err := this.RefreshToken.Validate(); err != nil {
		return errVariantFn("refresh-token: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for refresh-token.
func (this RefreshTokenVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                     `json:"variant"`
		Value   refresh_token.RefreshToken `json:"refresh-token"`
	}

	return json.Marshal(wire{Variant: VariantRefreshToken, Value: this.RefreshToken})
}

// ToDto returns the DTO holding the refresh-token identifier.
func (this RefreshTokenVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:      VariantRefreshToken,
		RefreshToken: optioner.Some(this.RefreshToken.Id),
	}
}

func (this RefreshTokenVariant) digitalCredential() {}

// NewRefreshToken returns a validated Digital Credential holding the refresh-token.
func NewRefreshToken(value refresh_token.RefreshToken) (DigitalCredential, error) {
	return create(RefreshTokenVariant{RefreshToken: value})
}

// MustNewRefreshToken is like NewRefreshToken but panics on error.
func MustNewRefreshToken(value refresh_token.RefreshToken) DigitalCredential {
	result, err := NewRefreshToken(value)

	if err != nil {
		panic(err)
	}

	return result
}

// SecureShellKeyPairVariant is a Digital Credential holding secure-shell-key-pair.
type SecureShellKeyPairVariant struct {
	SecureShellKeyPair secure_shell_key_pair.SecureShellKeyPair
}

var _ DigitalCredential = SecureShellKeyPairVariant{}

// Variant returns secure-shell-key-pair.
func (this SecureShellKeyPairVariant) Variant() string {
	return VariantSecureShellKeyPair
}

// Validate checks the held value.
func (this SecureShellKeyPairVariant) Validate() error {
	if err := this.SecureShellKeyPair.Validate(); err != nil {
		return errVariantFn("secure-shell-key-pair: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for secure-shell-key-pair.
func (this SecureShellKeyPairVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                                   `json:"variant"`
		Value   secure_shell_key_pair.SecureShellKeyPair `json:"secure-shell-key-pair"`
	}

	return json.Marshal(wire{Variant: VariantSecureShellKeyPair, Value: this.SecureShellKeyPair})
}

// ToDto returns the DTO holding the secure-shell-key-pair identifier.
func (this SecureShellKeyPairVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:            VariantSecureShellKeyPair,
		SecureShellKeyPair: optioner.Some(this.SecureShellKeyPair.Id),
	}
}

func (this SecureShellKeyPairVariant) digitalCredential() {}

// NewSecureShellKeyPair returns a validated Digital Credential holding the secure-shell-key-pair.
func NewSecureShellKeyPair(value secure_shell_key_pair.SecureShellKeyPair) (DigitalCredential, error) {
	return create(SecureShellKeyPairVariant{SecureShellKeyPair: value})
}

// MustNewSecureShellKeyPair is like NewSecureShellKeyPair but panics on error.
func MustNewSecureShellKeyPair(value secure_shell_key_pair.SecureShellKeyPair) DigitalCredential {
	result, err := NewSecureShellKeyPair(value)

	if err != nil {
		panic(err)
	}

	return result
}

// UsernamePasswordVariant is a Digital Credential holding username-password.
type UsernamePasswordVariant struct {
	UsernamePassword username_password.UsernamePassword
}

var _ DigitalCredential = UsernamePasswordVariant{}

// Variant returns username-password.
func (this UsernamePasswordVariant) Variant() string {
	return VariantUsernamePassword
}

// Validate checks the held value.
func (this UsernamePasswordVariant) Validate() error {
	if err := this.UsernamePassword.Validate(); err != nil {
		return errVariantFn("username-password: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for username-password.
func (this UsernamePasswordVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                             `json:"variant"`
		Value   username_password.UsernamePassword `json:"username-password"`
	}

	return json.Marshal(wire{Variant: VariantUsernamePassword, Value: this.UsernamePassword})
}

// ToDto returns the DTO holding the username-password identifier.
func (this UsernamePasswordVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:          VariantUsernamePassword,
		UsernamePassword: optioner.Some(this.UsernamePassword.Id),
	}
}

func (this UsernamePasswordVariant) digitalCredential() {}

// NewUsernamePassword returns a validated Digital Credential holding the username-password.
func NewUsernamePassword(value username_password.UsernamePassword) (DigitalCredential, error) {
	return create(UsernamePasswordVariant{UsernamePassword: value})
}

// MustNewUsernamePassword is like NewUsernamePassword but panics on error.
func MustNewUsernamePassword(value username_password.UsernamePassword) DigitalCredential {
	result, err := NewUsernamePassword(value)

	if err != nil {
		panic(err)
	}

	return result
}

// X509CertificateVariant is a Digital Credential holding x509-certificate.
type X509CertificateVariant struct {
	X509Certificate x509_certificate.X509Certificate
}

var _ DigitalCredential = X509CertificateVariant{}

// Variant returns x509-certificate.
func (this X509CertificateVariant) Variant() string {
	return VariantX509Certificate
}

// Validate checks the held value.
func (this X509CertificateVariant) Validate() error {
	if err := this.X509Certificate.Validate(); err != nil {
		return errVariantFn("x509-certificate: %w", err)
	}

	return nil
}

// MarshalJSON writes the flat wire form for x509-certificate.
func (this X509CertificateVariant) MarshalJSON() ([]byte, error) {
	type wire struct {
		Variant string                           `json:"variant"`
		Value   x509_certificate.X509Certificate `json:"x509-certificate"`
	}

	return json.Marshal(wire{Variant: VariantX509Certificate, Value: this.X509Certificate})
}

// ToDto returns the DTO holding the x509-certificate identifier.
func (this X509CertificateVariant) ToDto() DigitalCredentialDto {
	return DigitalCredentialDto{
		Variant:         VariantX509Certificate,
		X509Certificate: optioner.Some(this.X509Certificate.Id),
	}
}

func (this X509CertificateVariant) digitalCredential() {}

// NewX509Certificate returns a validated Digital Credential holding the x509-certificate.
func NewX509Certificate(value x509_certificate.X509Certificate) (DigitalCredential, error) {
	return create(X509CertificateVariant{X509Certificate: value})
}

// MustNewX509Certificate is like NewX509Certificate but panics on error.
func MustNewX509Certificate(value x509_certificate.X509Certificate) DigitalCredential {
	result, err := NewX509Certificate(value)

	if err != nil {
		panic(err)
	}

	return result
}

// create validates the union and returns it.
func create(value DigitalCredential) (DigitalCredential, error) {
	if err := value.Validate(); err != nil {
		return nil, err
	}

	return value, nil
}
