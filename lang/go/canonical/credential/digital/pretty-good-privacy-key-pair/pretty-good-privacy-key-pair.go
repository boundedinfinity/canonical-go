// Package pretty_good_privacy_key_pair implements the Pretty Good Privacy Key
// Pair entity.
//
// Source of truth: canonical-entities/docs/credential/digital/pretty-good-privacy-key-pair.md
//
// TODO: the spec's two cross-field rules — the Algorithm must be the primary
// key's algorithm, and the public key must be the one derived from the private
// key — need OpenPGP packet parsing, which this repository has no dependency
// for. Validate checks each field's own rules and the armor framing; the
// derivation rules stay unchecked until a parser is added.
package pretty_good_privacy_key_pair

import (
	"encoding/json"
	"strings"

	pgpalgorithm "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-algorithm"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

const (
	// The ASCII armor that frames a PGP public key block.
	publicKeyBegin = "-----BEGIN PGP PUBLIC KEY BLOCK-----"
	publicKeyEnd   = "-----END PGP PUBLIC KEY BLOCK-----"
	// The ASCII armor that frames a PGP private key block.
	privateKeyBegin = "-----BEGIN PGP PRIVATE KEY BLOCK-----"
	privateKeyEnd   = "-----END PGP PRIVATE KEY BLOCK-----"
)

var (
	// ErrInvalid is wrapped by every PrettyGoodPrivacyKeyPair validation error.
	ErrInvalid = errorer.New("invalid pretty good privacy key pair")
	// ErrId aliases id.ErrInvalid.
	ErrId          = id.ErrInvalid
	ErrAlgorithm   = errorer.New("algorithm")
	ErrPublicKey   = errorer.New("public-key")
	ErrPrivateKey  = errorer.New("private-key")
	ErrDescription = errorer.New("description")

	errIdFn          = errorer.Func(ErrInvalid, ErrId)
	errAlgorithmFn   = errorer.Func(ErrInvalid, ErrAlgorithm)
	errPublicKeyFn   = errorer.Func(ErrInvalid, ErrPublicKey)
	errPrivateKeyFn  = errorer.Func(ErrInvalid, ErrPrivateKey)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
)

// PrettyGoodPrivacyKeyPair is a public key and its matching private key that
// encrypt and sign data in Pretty Good Privacy, e.g. for email or software
// releases.
//
// Both halves are kept exactly as written, ASCII armor and line breaks
// included. The private key is a secret: it is never logged and never repeated
// in an error message.
type PrettyGoodPrivacyKeyPair struct {
	Id          id.ID                                      `json:"id"`
	Algorithm   pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm `json:"algorithm"`
	PublicKey   string                                     `json:"public-key"`
	PrivateKey  string                                     `json:"private-key"`
	Description optioner.Option[description.Description]   `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. The armor check is the
// spec's own rule: each block starts and ends with its PGP armor line.
func (this PrettyGoodPrivacyKeyPair) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := this.Algorithm.Validate(); err != nil {
		errs = append(errs, errAlgorithmFn("%w", err))
	}

	if !armsAs(this.PublicKey, publicKeyBegin, publicKeyEnd) {
		errs = append(errs, errPublicKeyFn("must be an armored PGP public key block"))
	}

	// The key itself is never repeated in the message.
	if !armsAs(this.PrivateKey, privateKeyBegin, privateKeyEnd) {
		errs = append(errs, errPrivateKeyFn("must be an armored PGP private key block"))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this PrettyGoodPrivacyKeyPair) MarshalJSON() ([]byte, error) {
	type alias PrettyGoodPrivacyKeyPair
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *PrettyGoodPrivacyKeyPair) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PrettyGoodPrivacyKeyPair
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := PrettyGoodPrivacyKeyPair(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated key pair with a new identity. An empty description is
// treated as not present.
func New(algorithm pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm, publicKey string, privateKey string, desc string) (PrettyGoodPrivacyKeyPair, error) {
	return Create(id.Random(), algorithm, publicKey, privateKey, desc)
}

// Create returns a validated key pair with the given identity.
func Create(identifier id.ID, algorithm pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm, publicKey string, privateKey string, desc string) (PrettyGoodPrivacyKeyPair, error) {
	value := PrettyGoodPrivacyKeyPair{
		Id:          identifier,
		Algorithm:   algorithm,
		PublicKey:   publicKey,
		PrivateKey:  privateKey,
		Description: emptyIfBlank(desc),
	}

	if err := value.Validate(); err != nil {
		return PrettyGoodPrivacyKeyPair{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the key pair is invalid.
func MustNew(algorithm pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm, publicKey string, privateKey string, desc string) PrettyGoodPrivacyKeyPair {
	value, err := New(algorithm, publicKey, privateKey, desc)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the key pair is invalid.
func MustCreate(identifier id.ID, algorithm pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm, publicKey string, privateKey string, desc string) PrettyGoodPrivacyKeyPair {
	value, err := Create(identifier, algorithm, publicKey, privateKey, desc)

	if err != nil {
		panic(err)
	}

	return value
}

// emptyIfBlank turns a blank description into an undefined option.
func emptyIfBlank(desc string) optioner.Option[description.Description] {
	return optioner.OfZero(description.Description(strings.TrimSpace(desc)))
}

// armsAs reports whether value is framed by the armor lines. Surrounding
// whitespace is ignored so a file's trailing newline does not fail the check;
// the value itself is stored exactly as written.
func armsAs(value string, begin string, end string) bool {
	trimmed := strings.TrimSpace(value)
	return strings.HasPrefix(trimmed, begin) && strings.HasSuffix(trimmed, end)
}
