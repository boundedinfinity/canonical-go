// Package secure_shell_key_algorithm implements the Secure Shell Key Algorithm
// entity, and the catalog of algorithms in secure-shell-key-algorithm.json.
//
// Source of truth: canonical-entities/docs/credential/digital/secure-shell-key-algorithm.md
package secure_shell_key_algorithm

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// codePattern is the spec's validation rule for Code: the key type token that
// starts a public key, including OpenSSH's own sk- security-key types.
var codePattern = regexp.MustCompile(`^(ssh-[a-z0-9-]+|ecdsa-sha2-nistp[0-9]{3}|sk-[a-z0-9-]+@openssh\.com)$`)

var (
	codeValidation = validation.String[string]("code").Match(codePattern)
	nameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalid is wrapped by every SecureShellKeyAlgorithm validation error.
	ErrInvalid = errorer.New("invalid secure shell key algorithm")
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

// SecureShellKeyAlgorithm is an algorithm a Secure Shell key pair uses, such as
// Ed25519 or RSA, identified by the key type that starts its public key.
//
// Code is the natural key: no two algorithms share one.
type SecureShellKeyAlgorithm struct {
	Id          id.ID                                    `json:"id"`
	Code        string                                   `json:"code"`
	Name        optioner.Option[string]                  `json:"name,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel.
func (this SecureShellKeyAlgorithm) Validate() error {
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
func (this SecureShellKeyAlgorithm) MarshalJSON() ([]byte, error) {
	type alias SecureShellKeyAlgorithm
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *SecureShellKeyAlgorithm) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias SecureShellKeyAlgorithm
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := SecureShellKeyAlgorithm(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated algorithm with a new ID. An empty name or description
// is treated as not present.
func New(code string, name string, desc string) (SecureShellKeyAlgorithm, error) {
	return Create(id.Random(), code, name, desc)
}

// Create returns a validated algorithm with the given ID.
func Create(identifier id.ID, code string, name string, desc string) (SecureShellKeyAlgorithm, error) {
	value := SecureShellKeyAlgorithm{
		Id:          identifier,
		Code:        strings.TrimSpace(code),
		Name:        optioner.OfZero(strings.TrimSpace(name)),
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := value.Validate(); err != nil {
		return SecureShellKeyAlgorithm{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the algorithm is invalid.
func MustNew(code string, name string, desc string) SecureShellKeyAlgorithm {
	value, err := New(code, name, desc)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the algorithm is invalid.
func MustCreate(identifier id.ID, code string, name string, desc string) SecureShellKeyAlgorithm {
	value, err := Create(identifier, code, name, desc)

	if err != nil {
		panic(err)
	}

	return value
}
