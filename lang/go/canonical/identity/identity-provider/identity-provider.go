// Package identity_provider implements the Identity Provider entity.
//
// Source of truth: canonical-entities/docs/identity/identity-provider.md
package identity_provider

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	nameValidation      = validation.String[string]("name").Min(1).Max(100)
	protocolValidation  = validation.String[string]("").Min(1).Max(50)
	protocolsValidation = validation.Slice[string]("protocols").Min(1).Each(protocolValidation)

	// ErrInvalid is wrapped by every IdentityProvider validation error.
	ErrInvalid     = errorer.New("invalid identity provider")
	ErrId          = id.ErrInvalid
	ErrName        = errorer.New("name")
	ErrIssuer      = errorer.New("issuer")
	ErrProtocols   = errorer.New("protocols")
	ErrMetadataUrl = errorer.New("metadata-url")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNameFn        = errorer.Func(ErrInvalid, ErrName)
	errIssuerFn      = errorer.Func(ErrInvalid, ErrIssuer)
	errProtocolsFn   = errorer.Func(ErrInvalid, ErrProtocols)
	errMetadataUrlFn = errorer.Func(ErrInvalid, ErrMetadataUrl)
)

// IdentityProvider is a service that authenticates users and asserts their
// identity to relying parties, e.g. Okta, Auth0 or Google Sign-In.
type IdentityProvider struct {
	Id          id.ID                     `json:"id"`
	Name        string                    `json:"name"`
	Issuer      optioner.Option[id.URI]   `json:"issuer,omitzero"`
	Protocols   optioner.Option[[]string] `json:"protocols,omitzero"`
	MetadataURL optioner.Option[url.URL]  `json:"metadata-url,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. A present Protocols must
// have at least 1 element and no repeated protocol identifier.
func (this IdentityProvider) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := nameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFn("%w", err))
	}

	if this.Issuer.Defined() {
		if err := this.Issuer.Get().Validate(); err != nil {
			errs = append(errs, errIssuerFn("%w", err))
		}
	}

	if this.Protocols.Defined() {
		protocols := this.Protocols.Get()

		if err := protocolsValidation.Validate(protocols); err != nil {
			errs = append(errs, errProtocolsFn("%w", err))
		}

		seen := map[string]int{}

		for i, protocol := range protocols {
			if j, ok := seen[protocol]; ok {
				errs = append(errs, errProtocolsFn("[%d] %q repeats [%d]", i, protocol, j))
			} else {
				seen[protocol] = i
			}
		}
	}

	if this.MetadataURL.Defined() {
		if err := this.MetadataURL.Get().Validate(); err != nil {
			errs = append(errs, errMetadataUrlFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this IdentityProvider) MarshalJSON() ([]byte, error) {
	type alias IdentityProvider
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// IdentityProvider. The receiver is unchanged on error or JSON null.
func (this *IdentityProvider) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias IdentityProvider
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := IdentityProvider(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated IdentityProvider with a new ID.
func New(name string, issuer optioner.Option[id.URI], protocols []string, metadataUrl optioner.Option[url.URL]) (IdentityProvider, error) {
	return Create(id.Random(), name, issuer, protocols, metadataUrl)
}

// Create returns a validated IdentityProvider with the given ID.
func Create(identifier id.ID, name string, issuer optioner.Option[id.URI], protocols []string, metadataUrl optioner.Option[url.URL]) (IdentityProvider, error) {
	value := IdentityProvider{
		Id:          identifier,
		Name:        name,
		Issuer:      issuer,
		Protocols:   optioner.OfSlice(protocols),
		MetadataURL: metadataUrl,
	}

	if err := value.Validate(); err != nil {
		return IdentityProvider{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the IdentityProvider is invalid.
func MustNew(name string, issuer optioner.Option[id.URI], protocols []string, metadataUrl optioner.Option[url.URL]) IdentityProvider {
	value, err := New(name, issuer, protocols, metadataUrl)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the IdentityProvider is invalid.
func MustCreate(identifier id.ID, name string, issuer optioner.Option[id.URI], protocols []string, metadataUrl optioner.Option[url.URL]) IdentityProvider {
	value, err := Create(identifier, name, issuer, protocols, metadataUrl)

	if err != nil {
		panic(err)
	}

	return value
}
