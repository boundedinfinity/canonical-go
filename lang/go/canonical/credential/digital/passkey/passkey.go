// Package passkey implements the Passkey entity.
//
// Source of truth: canonical-entities/docs/credential/digital/passkey.md
package passkey

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// credentialIdPattern is the spec's validation rule for Credential ID:
// base64url without padding.
var credentialIdPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

var (
	usernameValidation = validation.String[string]("username").Min(1).Max(254)

	credentialIdValidation = validation.String[string]("credential-id").
				Min(1).
				Max(1024).
				Add(func(value string) error {
			if !credentialIdPattern.MatchString(value) {
				return fmt.Errorf("does not match %s", credentialIdPattern.String())
			}

			return nil
		})

	// ErrInvalid is wrapped by every Passkey validation error.
	ErrInvalid = errorer.New("invalid passkey")
	// ErrId aliases id.ErrInvalid.
	ErrId           = id.ErrInvalid
	ErrUrl          = errorer.New("url")
	ErrUsername     = errorer.New("username")
	ErrCredentialId = errorer.New("credential-id")
	ErrPrivateKey   = errorer.New("private-key")
	ErrDescription  = errorer.New("description")

	errIdFn           = errorer.Func(ErrInvalid, id.ErrInvalid)
	errUrlFn          = errorer.Func(ErrInvalid, ErrUrl)
	errUsernameFn     = errorer.Func(ErrInvalid, ErrUsername)
	errCredentialIdFn = errorer.Func(ErrInvalid, ErrCredentialId)
	errPrivateKeyFn   = errorer.Func(ErrInvalid, ErrPrivateKey)
	errDescriptionFn  = errorer.Func(ErrInvalid, ErrDescription)
)

// Passkey is a passwordless credential for a single site, held as a credential
// ID and its private key and bound to the site's domain.
//
// The private key is opaque to this model and is a secret: it is never logged
// and never repeated in an error message.
type Passkey struct {
	Id           id.ID                                    `json:"id"`
	URL          url.URL                                  `json:"url"`
	Username     optioner.Option[string]                  `json:"username,omitzero"`
	CredentialId string                                   `json:"credential-id"`
	PrivateKey   string                                   `json:"private-key"`
	Description  optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel.
func (this Passkey) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := this.URL.Validate(); err != nil {
		errs = append(errs, errUrlFn("%w", err))
	}

	if this.Username.Defined() {
		if err := usernameValidation.Validate(this.Username.Get()); err != nil {
			errs = append(errs, errUsernameFn("%w", err))
		}
	}

	if err := credentialIdValidation.Validate(this.CredentialId); err != nil {
		errs = append(errs, errCredentialIdFn("%w", err))
	}

	// The key itself is never repeated in the message.
	if strings.TrimSpace(this.PrivateKey) == "" {
		errs = append(errs, errPrivateKeyFn("must not be empty"))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Passkey) MarshalJSON() ([]byte, error) {
	type alias Passkey
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Passkey.
// The receiver is unchanged on error or JSON null.
func (this *Passkey) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Passkey

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := Passkey(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated Passkey with a new ID. An empty username or
// description is treated as not present.
func New(site url.URL, username string, credentialId string, privateKey string, desc string) (Passkey, error) {
	return Create(id.Random(), site, username, credentialId, privateKey, desc)
}

// Create returns a validated Passkey with the given ID.
func Create(identifier id.ID, site url.URL, username string, credentialId string, privateKey string, desc string) (Passkey, error) {
	value := Passkey{
		Id:           identifier,
		URL:          site,
		Username:     optioner.OfZero(strings.TrimSpace(username)),
		CredentialId: strings.TrimSpace(credentialId),
		PrivateKey:   privateKey,
		Description:  optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := value.Validate(); err != nil {
		return Passkey{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the Passkey is invalid.
func MustNew(site url.URL, username string, credentialId string, privateKey string, desc string) Passkey {
	value, err := New(site, username, credentialId, privateKey, desc)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the Passkey is invalid.
func MustCreate(identifier id.ID, site url.URL, username string, credentialId string, privateKey string, desc string) Passkey {
	value, err := Create(identifier, site, username, credentialId, privateKey, desc)

	if err != nil {
		panic(err)
	}

	return value
}
