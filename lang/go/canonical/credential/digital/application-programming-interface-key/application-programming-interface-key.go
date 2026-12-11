// Package application_programming_interface_key implements the Application
// Programming Interface Key entity.
//
// Source of truth: canonical-entities/docs/credential/digital/application-programming-interface-key.md
package application_programming_interface_key

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	keyValidation = validation.String[string]("key").Min(1).Max(1024)

	// ErrInvalid is wrapped by every ApplicationProgrammingInterfaceKey
	// validation error.
	ErrInvalid = errorer.New("invalid application programming interface key")
	// ErrId aliases id.ErrInvalid.
	ErrId          = id.ErrInvalid
	ErrKey         = errorer.New("key")
	ErrUrl         = errorer.New("url")
	ErrDescription = errorer.New("description")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errKeyFn         = errorer.Func(ErrInvalid, ErrKey)
	errUrlFn         = errorer.Func(ErrInvalid, ErrUrl)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
)

// ApplicationProgrammingInterfaceKey is a key that a client sends to an API to
// identify itself, in place of a password.
//
// The key is a bearer credential and a secret: it is never logged and never
// repeated in an error message.
type ApplicationProgrammingInterfaceKey struct {
	Id          id.ID                                    `json:"id"`
	Key         string                                   `json:"key"`
	URL         optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel.
func (this ApplicationProgrammingInterfaceKey) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := keyValidation.Validate(this.Key); err != nil {
		errs = append(errs, errKeyFn("%w", err))
	}

	if this.URL.Defined() {
		if err := this.URL.Get().Validate(); err != nil {
			errs = append(errs, errUrlFn("%w", err))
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
func (this ApplicationProgrammingInterfaceKey) MarshalJSON() ([]byte, error) {
	type alias ApplicationProgrammingInterfaceKey
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ApplicationProgrammingInterfaceKey. The receiver is unchanged on error or
// JSON null.
func (this *ApplicationProgrammingInterfaceKey) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ApplicationProgrammingInterfaceKey

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := ApplicationProgrammingInterfaceKey(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated ApplicationProgrammingInterfaceKey with a new ID.
func New(key string, site optioner.Option[url.URL], desc string) (ApplicationProgrammingInterfaceKey, error) {
	return Create(id.Random(), key, site, desc)
}

// Create returns a validated ApplicationProgrammingInterfaceKey with the given
// ID. The key is kept exactly as given.
func Create(identifier id.ID, key string, site optioner.Option[url.URL], desc string) (ApplicationProgrammingInterfaceKey, error) {
	value := ApplicationProgrammingInterfaceKey{
		Id:          identifier,
		Key:         key,
		URL:         site,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := value.Validate(); err != nil {
		return ApplicationProgrammingInterfaceKey{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the value is invalid.
func MustNew(key string, site optioner.Option[url.URL], desc string) ApplicationProgrammingInterfaceKey {
	value, err := New(key, site, desc)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the value is invalid.
func MustCreate(identifier id.ID, key string, site optioner.Option[url.URL], desc string) ApplicationProgrammingInterfaceKey {
	value, err := Create(identifier, key, site, desc)

	if err != nil {
		panic(err)
	}

	return value
}
