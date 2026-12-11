// Package identity_provider_credential implements the Faceprint Credential entity.
//
// Source of truth: canonical-entities/docs/credential/digital/identity-provider-credential.md
package identity_provider_credential

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/identity/identity-provider"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	usernameValidation = validation.String[string]("username").Min(1).Max(254)

	// ErrInvalid is wrapped by every IdentityProviderCredential validation error.
	ErrInvalid = errorer.New("invalid faceprint credential")
	// ErrId aliases id.ErrInvalid.
	ErrId               = id.ErrInvalid
	ErrIdentityProvider = errorer.New("biometric")
	ErrUrl              = errorer.New("url")
	ErrUsername         = errorer.New("username")
	ErrDescription      = errorer.New("description")

	errIdFn               = errorer.Func(ErrInvalid, id.ErrInvalid)
	errIdentityProviderFn = errorer.Func(ErrInvalid, ErrIdentityProvider)
	errUrlFn              = errorer.Func(ErrInvalid, ErrUrl)
	errUsernameFn         = errorer.Func(ErrInvalid, ErrUsername)
	errDescriptionFn      = errorer.Func(ErrInvalid, ErrDescription)
)

// IdentityProviderCredential is a credential that signs in to a service by verifying a
// person's face. It owns nothing: the template belongs to the Faceprint.
type IdentityProviderCredential struct {
	Id               id.ID                                    `json:"id"`
	IdentityProvider identity_provider.IdentityProvider       `json:"biometric"`
	URL              optioner.Option[url.URL]                 `json:"url,omitzero"`
	Username         optioner.Option[string]                  `json:"username,omitzero"`
	Description      optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel.
func (this IdentityProviderCredential) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := this.IdentityProvider.Validate(); err != nil {
		errs = append(errs, errIdentityProviderFn("%w", err))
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
func (this IdentityProviderCredential) MarshalJSON() ([]byte, error) {
	type alias IdentityProviderCredential
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// IdentityProviderCredential. The receiver is unchanged on error or JSON null.
func (this *IdentityProviderCredential) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias IdentityProviderCredential

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := IdentityProviderCredential(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated IdentityProviderCredential with a new ID. An empty username
// or description is treated as not present.
func New(biometric identity_provider.IdentityProvider, site optioner.Option[url.URL], username string, desc string) (IdentityProviderCredential, error) {
	return Create(id.Random(), biometric, site, username, desc)
}

// Create returns a validated IdentityProviderCredential with the given ID.
func Create(identifier id.ID, biometric identity_provider.IdentityProvider, site optioner.Option[url.URL], username string, desc string) (IdentityProviderCredential, error) {
	value := IdentityProviderCredential{
		Id:               identifier,
		IdentityProvider: biometric,
		URL:              site,
		Username:         optioner.OfZero(strings.TrimSpace(username)),
		Description:      optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := value.Validate(); err != nil {
		return IdentityProviderCredential{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the credential is invalid.
func MustNew(biometric identity_provider.IdentityProvider, site optioner.Option[url.URL], username string, desc string) IdentityProviderCredential {
	value, err := New(biometric, site, username, desc)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the credential is invalid.
func MustCreate(identifier id.ID, biometric identity_provider.IdentityProvider, site optioner.Option[url.URL], username string, desc string) IdentityProviderCredential {
	value, err := Create(identifier, biometric, site, username, desc)

	if err != nil {
		panic(err)
	}

	return value
}
