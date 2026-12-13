// Package pretty_good_privacy_key_algorithm implements the Pretty Good Privacy
// Key Algorithm entity, and the catalog of algorithms in
// pretty-good-privacy-key-algorithm.json.
//
// Source of truth: canonical-entities/docs/credential/digital/pretty-good-privacy-key-algorithm.md
package pretty_good_privacy_key_algorithm

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// The OpenPGP public key algorithm identifiers in RFC 9580 section 9.1.
	codeValidation = validation.String[string]("code").OneOf(
		"1", "2", "3", "16", "17", "18", "19", "22", "25", "26", "27", "28",
	)
	nameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalid is wrapped by every PrettyGoodPrivacyKeyAlgorithm validation error.
	ErrInvalid = errorer.New("invalid pretty good privacy key algorithm")
	// ErrId aliases id.ErrInvalid.
	ErrId          = id.ErrInvalid
	ErrCode        = errorer.New("code")
	ErrName        = errorer.New("name")
	ErrDescription = errorer.New("description")

	errIdFn          = errorer.Func(ErrInvalid, ErrId)
	errCodeFn        = errorer.Func(ErrInvalid, ErrCode)
	errNameFn        = errorer.Func(ErrInvalid, ErrName)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
)

// PrettyGoodPrivacyKeyAlgorithm is an algorithm a Pretty Good Privacy key pair
// uses, identified by its OpenPGP algorithm identifier, such as Ed25519.
//
// Code is the natural key: no two algorithms share one.
type PrettyGoodPrivacyKeyAlgorithm struct {
	Id          id.ID                                    `json:"id"`
	Code        string                                   `json:"code"`
	Name        optioner.Option[string]                  `json:"name,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel.
func (this PrettyGoodPrivacyKeyAlgorithm) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := codeValidation.Validate(this.Code); err != nil {
		errs = append(errs, errCodeFn("%w", err))
	}

	if this.Name.Defined() {
		if err := nameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errNameFn("%w", err))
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
func (this PrettyGoodPrivacyKeyAlgorithm) MarshalJSON() ([]byte, error) {
	type alias PrettyGoodPrivacyKeyAlgorithm
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *PrettyGoodPrivacyKeyAlgorithm) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PrettyGoodPrivacyKeyAlgorithm
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := PrettyGoodPrivacyKeyAlgorithm(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated algorithm with a new ID. An empty name or description
// is treated as not present.
func New(code string, name string, desc string) (PrettyGoodPrivacyKeyAlgorithm, error) {
	return Create(id.Random(), code, name, desc)
}

// Create returns a validated algorithm with the given ID.
func Create(identifier id.ID, code string, name string, desc string) (PrettyGoodPrivacyKeyAlgorithm, error) {
	value := PrettyGoodPrivacyKeyAlgorithm{
		Id:          identifier,
		Code:        strings.TrimSpace(code),
		Name:        optioner.OfZero(strings.TrimSpace(name)),
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := value.Validate(); err != nil {
		return PrettyGoodPrivacyKeyAlgorithm{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the algorithm is invalid.
func MustNew(code string, name string, desc string) PrettyGoodPrivacyKeyAlgorithm {
	value, err := New(code, name, desc)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the algorithm is invalid.
func MustCreate(identifier id.ID, code string, name string, desc string) PrettyGoodPrivacyKeyAlgorithm {
	value, err := Create(identifier, code, name, desc)

	if err != nil {
		panic(err)
	}

	return value
}
